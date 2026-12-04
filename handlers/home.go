package handlers

import (
	"database/sql"
	"fmt"
	"isley/climate"
	"isley/logger"
	"isley/model/types"
	"isley/utils"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// The Home ("Today") page, mockup H1: what needs attention, each tent with
// its readings, camera and plant cards, and recent activity.

const (
	homeRecentLimit = 8
	// Seed batches older than this show in "Needs attention".
	homeOldSeedYears = 2
)

// HomePlant is a growing plant's card: the Plants page row plus its latest
// photo date and the last value recorded for each measurement (so the Log
// window can prefill e.g. the last water amount).
type HomePlant struct {
	PlantListRow
	PhotoDate string          `json:"photo_date"`
	Last      map[int]float64 `json:"last"` // metric id -> last value
}

// HomeReading is a Home-visible sensor in a tent.
type HomeReading struct {
	ID     int      `json:"id"`
	Name   string   `json:"name"`
	Type   string   `json:"type"`
	Unit   string   `json:"unit"`
	Value  *float64 `json:"value"`
	LastAt int64    `json:"last_at"`
	Stale  bool     `json:"stale"`
	// NotRecording: the zone's recording is off and this sensor isn't kept
	// (no sensor alert), so its value is the last one saved. Never stale.
	NotRecording bool `json:"not_recording,omitempty"`
	// Climate: "ok", "toward" or "reached" for a zone's chosen climate sensors.
	Climate climate.State `json:"climate,omitempty"`
}

// HomeCamera is a visible camera stream with its latest snapshot.
type HomeCamera struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	URL      string `json:"url"`
	Snapshot string `json:"snapshot"` // "" when no snapshot has been taken yet
	SnapAt   int64  `json:"snap_at"`  // epoch ms
}

// HomeTent is one section of the page.
type HomeTent struct {
	ID       int           `json:"id"` // 0 = plants without a tent
	Name     string        `json:"name"`
	Readings []HomeReading `json:"readings"`
	Ports    []HomeReading `json:"ports"` // AC Infinity ports (lights, fans)
	Quiet    []HomeReading `json:"quiet"` // off the summary but stopped reporting
	Cameras  []HomeCamera  `json:"cameras"`
	Plants   []int         `json:"plants"`
}

// HomeRecent is one recent notebook entry; entries logged for several
// plants at once (same day, types, note and measurements) are merged.
type HomeRecent struct {
	Date         string                      `json:"date"`
	PlantIDs     []int                       `json:"plant_ids"`
	Types        []types.NotebookType        `json:"types"`
	Note         string                      `json:"note"`
	Measurements []types.NotebookMeasurement `json:"measurements"`
}

// HomePageData is the JSON the Home page draws from (and /home/data
// returns for its refresh). Guests get the same page without alerts.
func HomePageData(c *gin.Context, loggedIn bool, lang string, translations map[string]string) (gin.H, error) {
	db := DBFromContext(c)
	store := ConfigStoreFromContext(c)

	all, err := LoadPlantsList(db)
	if err != nil {
		return nil, err
	}
	var plants []HomePlant
	var ids []int
	for _, p := range all {
		if p.Group == "living" {
			plants = append(plants, HomePlant{PlantListRow: p, Last: map[int]float64{}})
			ids = append(ids, p.ID)
		}
	}
	if plants == nil {
		plants = []HomePlant{}
	}
	if err := addHomePlantExtras(db, plants); err != nil {
		return nil, err
	}

	tents := homeTents(c, db, store.PollingInterval(), plants)

	recent, err := homeRecent(db, ids)
	if err != nil {
		return nil, err
	}

	t := map[string]string{}
	for k, v := range translations {
		if strings.HasPrefix(k, "hm_") {
			t[k] = v
		}
	}
	today := attentionToday(c)
	settings := LoadAttentionSettings(db)
	data := gin.H{
		"plants":  plants,
		"tents":   tents,
		"recent":  recent,
		"types":   GetActivities(db),
		"metrics": GetMetrics(db),
		"stages":  plantStages(db, translations),
		"units":   utils.NormalizeUnits(store.Units()),
		"poll":    store.PollingInterval(),
		"today":   today,
		// Watered / Fed tag colors (the Needs attention settings' days).
		"care_days": careDays(settings),
		"now":       time.Now().UnixMilli(),
		"logged_in": loggedIn,
		"lang":      lang,
		"t":         t,
	}
	if loggedIn {
		// No strains yet: Today's empty state starts with "add a strain", not "add plant".
		var strains int
		if err := db.QueryRow("SELECT COUNT(*) FROM strain").Scan(&strains); err == nil {
			data["strain_count"] = strains
		}
		oldSeeds := oldSeedStrains(db, time.Now())
		data["old_seeds"] = oldSeeds
		data["old_seed_batches"] = len(oldSeeds)
		data["integrations"] = IntegrationStatuses(db, store)
		data["attention"] = attentionPageData(c, db, all, today)
	}
	return data, nil
}

// careDays is the Watering and Feeding Due/Overdue days for tag colors,
// {"water": [due, over], "feed": [due, over], "off": ["feed"]}. A reminder
// type that is off is listed in "off": its tags show no Due/Overdue color
// (a grower who never feeds doesn't want a red Feed tag on every plant).
func careDays(s AttentionSettings) gin.H {
	off := []string{}
	if !s.Water.On {
		off = append(off, "water")
	}
	if !s.Feed.On {
		off = append(off, "feed")
	}
	return gin.H{"water": []int{s.Water.Due, s.Water.Over}, "feed": []int{s.Feed.Due, s.Feed.Over}, "off": off}
}

// HomeDataHandler serves HomePageData for the page's refresh (GET /home/data).
func HomeDataHandler(c *gin.Context) {
	lang := utils.GetLanguage(c)
	loggedIn := sessions.Default(c).Get("logged_in") != nil
	data, err := HomePageData(c, loggedIn, lang, utils.TranslationService.GetTranslations(lang))
	if err != nil {
		logger.Log.WithField("handler", "HomeDataHandler").WithError(err).Error("Failed to load home data")
		apiInternalError(c, "api_database_error")
		return
	}
	c.JSON(200, data)
}

// addHomePlantExtras fills each plant's latest photo date and last value
// per measurement (compared as times in Go, like the rest of the notebook).
func addHomePlantExtras(db *sql.DB, plants []HomePlant) error {
	if len(plants) == 0 {
		return nil
	}
	byID := map[int]*HomePlant{}
	ids := make([]int, 0, len(plants))
	for i := range plants {
		byID[plants[i].ID] = &plants[i]
		ids = append(ids, plants[i].ID)
	}
	in, args := inPlaceholders(ids)

	rows, err := db.Query(`SELECT plant_id, image_date FROM plant_images WHERE plant_id IN (`+in+`)`, args...)
	if err != nil {
		return fmt.Errorf("query photo dates: %w", err)
	}
	latestPhoto := map[int]time.Time{}
	for rows.Next() {
		var id int
		var when sql.NullTime
		if err := rows.Scan(&id, &when); err != nil {
			rows.Close()
			return fmt.Errorf("scan photo date: %w", err)
		}
		if when.Valid && when.Time.After(latestPhoto[id]) {
			latestPhoto[id] = when.Time
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for id, when := range latestPhoto {
		byID[id].PhotoDate = utils.AsLocal(when).Format(dayLayout)
	}

	rows, err = db.Query(`SELECT plant_id, metric_id, value, date FROM plant_measurements WHERE plant_id IN (`+in+`)`, args...)
	if err != nil {
		return fmt.Errorf("query measurements: %w", err)
	}
	type key struct{ plant, metric int }
	lastAt := map[key]time.Time{}
	for rows.Next() {
		var plant, metric int
		var value float64
		var when time.Time
		if err := rows.Scan(&plant, &metric, &value, &when); err != nil {
			rows.Close()
			return fmt.Errorf("scan measurement: %w", err)
		}
		k := key{plant, metric}
		if prev, ok := lastAt[k]; !ok || !when.Before(prev) {
			lastAt[k] = when
			byID[plant].Last[metric] = value
		}
	}
	rows.Close()
	return rows.Err()
}

// homeTents builds a section per tent that has growing plants, with its
// Home-visible readings, ports, cameras and any other sensor that stopped
// reporting; plants without a tent come next. A tent with no growing plants
// gets a section too when one of its readings is ticked for the Home page
// (a curing box, a drying room): those come last.
func homeTents(c *gin.Context, db *sql.DB, pollSeconds int, plants []HomePlant) []HomeTent {
	byZone := map[int]*HomeTent{}
	var order []int
	add := func(id int, name string) *HomeTent {
		t := &HomeTent{ID: id, Name: name, Readings: []HomeReading{}, Ports: []HomeReading{}, Quiet: []HomeReading{}, Cameras: []HomeCamera{}, Plants: []int{}}
		byZone[id] = t
		order = append(order, id)
		return t
	}
	for _, p := range plants {
		t := byZone[p.ZoneID]
		if t == nil {
			t = add(p.ZoneID, p.Zone)
		}
		t.Plants = append(t.Plants, p.ID)
	}

	sensors := withClimate(db, ListManagedSensors(db, pollSeconds), requestLocation(c))
	off := ZonesNotRecording(db)
	for _, s := range sensors {
		if byZone[s.ZoneID] == nil && s.ZoneID != 0 && !s.Hidden && s.ShowHome && !isPortType(s.Type) && s.Value != nil {
			add(s.ZoneID, s.Zone)
		}
	}

	for _, s := range sensors {
		t := byZone[s.ZoneID]
		if t == nil || s.ZoneID == 0 || s.Hidden {
			continue
		}
		r := HomeReading{ID: s.ID, Name: s.Name, Type: s.Type, Unit: s.Unit, Value: s.Value, LastAt: s.LastAt, Stale: s.Stale}
		if s.Climate != nil {
			r.Climate = s.Climate.State
		}
		if z, ok := off[s.ZoneID]; ok && !slices.Contains(z.Kept, s.ID) {
			r.NotRecording, r.Stale, r.Climate = true, false, ""
		}
		if isPortType(s.Type) {
			t.Ports = append(t.Ports, r)
		} else if s.ShowHome {
			t.Readings = append(t.Readings, r)
		} else if r.Stale && s.LastAt > 0 {
			t.Quiet = append(t.Quiet, r)
		}
	}

	streamDir := StreamDirFromContext(c)
	for _, s := range GetStreams(db) {
		t := byZone[int(s.ZoneID)]
		if t == nil || !s.Visible {
			continue
		}
		cam := HomeCamera{ID: int(s.ID), Name: s.Name, URL: s.URL}
		file := fmt.Sprintf("stream_%d_latest.jpg", s.ID)
		if fi, err := os.Stat(filepath.Join(streamDir, file)); err == nil {
			cam.Snapshot = StreamSnapshotURL(int(s.ID))
			cam.SnapAt = fi.ModTime().UnixMilli()
		}
		t.Cameras = append(t.Cameras, cam)
	}

	out := make([]HomeTent, 0, len(order))
	for _, id := range order {
		out = append(out, *byZone[id])
	}
	// Tents with plants, then "No tent", then tents with only readings.
	rank := func(t HomeTent) int {
		switch {
		case len(t.Plants) == 0:
			return 2
		case t.ID == 0:
			return 1
		}
		return 0
	}
	sort.SliceStable(out, func(i, j int) bool {
		if ri, rj := rank(out[i]), rank(out[j]); ri != rj {
			return ri < rj
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

// homeRecent returns the latest notebook entries across the given plants,
// newest first, merging entries logged for several plants at once.
func homeRecent(db *sql.DB, plantIDs []int) ([]HomeRecent, error) {
	out := []HomeRecent{}
	if len(plantIDs) == 0 {
		return out, nil
	}
	days, err := LoadPlantNotebook(db, plantIDs)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(days, func(i, j int) bool { return days[i].Date > days[j].Date })
	seen := map[string]int{}
	for _, d := range days {
		if len(d.Types) == 0 && d.Note == "" && len(d.Measurements) == 0 {
			continue // photo-only days
		}
		key := recentKey(d)
		if i, ok := seen[key]; ok {
			out[i].PlantIDs = append(out[i].PlantIDs, d.PlantID)
			continue
		}
		if len(out) == homeRecentLimit {
			continue
		}
		seen[key] = len(out)
		ms := d.Measurements
		if ms == nil {
			ms = []types.NotebookMeasurement{}
		}
		out = append(out, HomeRecent{Date: d.Date, PlantIDs: []int{d.PlantID}, Types: d.Types, Note: d.Note, Measurements: ms})
	}
	return out, nil
}

func recentKey(d types.NotebookDay) string {
	var b strings.Builder
	b.WriteString(d.Date + "|" + d.Note + "|")
	for _, t := range d.Types {
		fmt.Fprintf(&b, "%d,", t.ActivityID)
	}
	b.WriteString("|")
	for _, m := range d.Measurements {
		fmt.Fprintf(&b, "%d=%g,", m.MetricID, m.Value)
	}
	return b.String()
}
