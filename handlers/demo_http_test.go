package handlers_test

// Demo mode (handlers/demo.go), tested the way an attacker would use it:
// requests sent straight to the server, skipping the pages.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"isley/demo"
	"isley/handlers"
	"isley/tests/testutil"
)

type demoEnv struct {
	server *testutil.TestServer
	client *testutil.Client
	token  string
	plant  int
	strain int
	zone   int
	water  int
	sensor int
	drying int
}

func newDemo(t *testing.T) *demoEnv {
	t.Helper()
	db := testutil.NewTestDB(t)
	testutil.SeedAdmin(t, db, "demo-pass-unused")
	breeder := testutil.SeedBreeder(t, db, "Seed Junky")
	strain := testutil.SeedStrain(t, db, breeder, "Permanent Marker")
	zone := testutil.SeedZone(t, db, "3x3 Tent")
	plant := testutil.SeedPlant(t, db, "Permanent Marker #1", strain, zone)
	sensor := testutil.SeedSensor(t, db, "acinfinity", "D1", "CO2")
	server := testutil.NewTestServer(t, db, testutil.WithDemo())
	client := server.NewClient(t)
	return &demoEnv{server: server, client: client, token: client.FetchMetaCSRFToken("/plants"),
		plant: plant, strain: strain, zone: zone, water: activityIDByName(t, db, "Water"), sensor: sensor,
		drying: statusIDByName(t, db, "Drying")}
}

// send makes a request with any body, like a hand-made attack would.
func (e *demoEnv) send(t *testing.T, method, path, contentType string, body []byte) (int, map[string]any) {
	t.Helper()
	req, err := http.NewRequest(method, e.client.BaseURL+path, bytes.NewReader(body))
	require.NoError(t, err)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set("X-CSRF-Token", e.token)
	resp, err := e.client.Do(req)
	require.NoError(t, err)
	defer testutil.DrainAndClose(resp)
	raw, _ := io.ReadAll(resp.Body)
	out := map[string]any{}
	_ = json.Unmarshal(raw, &out)
	return resp.StatusCode, out
}

func (e *demoEnv) json(t *testing.T, method, path string, body any) (int, map[string]any) {
	t.Helper()
	b, err := json.Marshal(body)
	require.NoError(t, err)
	return e.send(t, method, path, "application/json", b)
}

func (e *demoEnv) getJSON(t *testing.T, path string, out any) {
	t.Helper()
	resp := e.client.Get(path)
	defer testutil.DrainAndClose(resp)
	require.Equal(t, http.StatusOK, resp.StatusCode, path)
	require.NoError(t, json.NewDecoder(resp.Body).Decode(out))
}

func assertRefused(t *testing.T, code int, out map[string]any, what string) {
	t.Helper()
	assert.Equal(t, http.StatusForbidden, code, what)
	assert.Equal(t, true, out["demo"], what+": refused by the demo, not something else")
}

func TestDemo_SignsVisitorsInAndHidesLogin(t *testing.T) {
	t.Parallel()
	e := newDemo(t)

	resp := e.client.Get("/")
	body, _ := io.ReadAll(resp.Body)
	testutil.DrainAndClose(resp)
	require.Equal(t, http.StatusOK, resp.StatusCode, "no password needed")
	assert.Contains(t, string(body), "bm-demo-banner")
	assert.Contains(t, string(body), `content="noindex, nofollow"`)
	assert.Equal(t, "noindex, nofollow", resp.Header.Get("X-Robots-Tag"))

	for _, p := range []string{"/login", "/change-password"} {
		resp := e.client.Get(p)
		testutil.DrainAndClose(resp)
		assert.Equal(t, http.StatusFound, resp.StatusCode, p)
		assert.Equal(t, "/", resp.Header.Get("Location"), p)
	}
}

func TestDemo_RefusesEverythingNotOnTheList(t *testing.T) {
	t.Parallel()
	e := newDemo(t)
	for _, r := range []struct{ method, path string }{
		{"POST", "/login"}, {"POST", "/setup"}, {"POST", "/change-password"}, {"POST", "/settings"},
		{"POST", "/settings/backup/create"}, {"POST", "/settings/backup/restore"}, {"POST", "/settings/backup/sqlite/upload"},
		{"POST", "/settings/upload-logo"}, {"POST", "/settings/homeassistant/test"},
		{"POST", "/sensors/scanACI"}, {"POST", "/sensors/scanEC"}, {"POST", "/sensors/scanHA"}, {"POST", "/sensors/scanVivosun"},
		{"POST", "/streams"}, {"POST", "/aci/login"}, {"POST", "/vivosun/login"}, {"POST", "/vivosun/forget"}, {"POST", "/zones"}, {"POST", "/activities"},
		{"POST", "/breeders"}, {"POST", "/breeders/reference/refresh"}, {"DELETE", "/strains/1"},
		{"DELETE", "/plant/delete/1"}, {"POST", "/plant/1/images/upload"}, {"POST", "/decorateImage"},
		{"POST", "/smoke/1/photos/url"}, {"POST", "/smoke/1/photos"}, {"DELETE", "/smoke/1"},
		{"POST", "/strains/import/save"}, {"POST", "/api/sensors/ingest"}, {"POST", "/plant"},
	} {
		code, out := e.json(t, r.method, r.path, map[string]any{})
		assertRefused(t, code, out, r.method+" "+r.path)
	}
}

func TestDemo_APIKeyDoesNotSkipTheChecks(t *testing.T) {
	t.Parallel()
	e := newDemo(t)
	req, err := http.NewRequest("POST", e.client.BaseURL+"/api/sensors/ingest", strings.NewReader(`{}`))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-KEY", "anything")
	resp, err := e.client.Do(req)
	require.NoError(t, err)
	testutil.DrainAndClose(resp)
	assert.Equal(t, http.StatusForbidden, resp.StatusCode, "no CSRF token: the key no longer skips the check")
}

func TestDemo_NoExportsLogsOrBackups(t *testing.T) {
	t.Parallel()
	e := newDemo(t)
	for _, p := range []string{"/activities/export/csv?plant_id=1", "/activities/export/xlsx?plant_id=1",
		"/settings/logs", "/settings/logs/download", "/settings/backup/list", "/settings/backup/sqlite/download",
		"/sensors/dumpACI", "/sensors/dumpVivosun", "/strains/cannadb/search?q=grape", "/settings/alerts/ha-phones",
		"/sensors/export?ids=1&from=2026-11-01T00:00&to=2026-11-02T00:00", "/sensors/export/preview?ids=1&from=2026-11-01T00:00&to=2026-11-02T00:00"} {
		resp := e.client.Get(p)
		testutil.DrainAndClose(resp)
		assert.Equal(t, http.StatusForbidden, resp.StatusCode, p)
	}
}

func TestDemo_StageChangeMayMoveThePlant(t *testing.T) {
	t.Parallel()
	e := newDemo(t)
	move := func(zone any) (int, map[string]any) {
		return e.json(t, "POST", "/plant/status", map[string]any{
			"plant_id": e.plant, "status_id": e.drying, "date": "2026-10-01T10:00:00", "zone_id": zone,
		})
	}
	for _, bad := range []any{"3x3 Tent", -1, 1.5} {
		code, out := move(bad)
		assertRefused(t, code, out, "zone_id")
	}
	code, _ := move(e.zone)
	assert.Equal(t, http.StatusOK, code, "a zone id is allowed")
}

func TestDemo_NotesCanBeTypedButAreShort(t *testing.T) {
	t.Parallel()
	e := newDemo(t)
	day := func(date string, note any) (int, map[string]any) {
		return e.json(t, "POST", "/plants/day", map[string]any{
			"plant_ids": []int{e.plant}, "date": date, "activity_ids": []int{e.water}, "note": note,
		})
	}
	for _, bad := range []any{42, strings.Repeat("x", handlers.DemoMaxNote+1)} {
		code, out := day("2026-10-01", bad)
		assertRefused(t, code, out, "note")
	}
	// Typed notes are stored as plain text, even ones that look like attacks.
	notes := map[string]string{
		"2026-10-02": "Watered until runoff.",
		"2026-10-03": "'; DROP TABLE plant; --",
		"2026-10-04": "<script>alert(1)</script>",
		"2026-10-05": strings.Repeat("é", handlers.DemoMaxNote),
	}
	for date, note := range notes {
		code, out := day(date, note)
		require.Equal(t, http.StatusOK, code, out)
	}
	var nb struct {
		Days []struct {
			Date string `json:"date"`
			Note string `json:"note"`
		} `json:"days"`
	}
	e.getJSON(t, "/plant/"+itoa(e.plant)+"/notebook", &nb)
	got := map[string]string{}
	for _, d := range nb.Days {
		got[d.Date] = d.Note
	}
	for date, note := range notes {
		assert.Equal(t, note, got[date], "stored exactly, as text")
	}
}

func TestDemo_RefusesOddRequests(t *testing.T) {
	t.Parallel()
	e := newDemo(t)
	path := "/strains/" + itoa(e.strain) + "/wanted"
	cases := []struct {
		name, ctype string
		body        []byte
	}{
		{"unknown field", "application/json", []byte(`{"wanted": true, "admin": true}`)},
		{"wrong type", "application/json", []byte(`{"wanted": "yes"}`)},
		{"not JSON", "application/x-www-form-urlencoded", []byte(`wanted=true`)},
		{"two objects", "application/json", []byte(`{"wanted": true}{"wanted": false}`)},
		{"broken JSON", "application/json", []byte(`{"wanted": tru`)},
		{"huge body", "application/json", append([]byte(`{"wanted": true, "x": "`), bytes.Repeat([]byte("a"), 100<<10)...)},
	}
	for _, c := range cases {
		code, _ := e.send(t, "POST", path, c.ctype, c.body)
		assert.Contains(t, []int{http.StatusForbidden, http.StatusRequestEntityTooLarge}, code, c.name)
	}
	code, _ := e.send(t, "POST", path, "application/json", []byte(`{"wanted": true}`))
	assert.Equal(t, http.StatusOK, code)
}

func TestDemo_NumbersHaveLimits(t *testing.T) {
	t.Parallel()
	e := newDemo(t)
	path := "/strains/" + itoa(e.strain) + "/seeds"
	for _, n := range []any{0, -5, 101, 1e9, 2.5} {
		code, out := e.json(t, "POST", path, map[string]any{"count": n})
		assertRefused(t, code, out, "seed count")
	}
	code, out := e.json(t, "POST", path, map[string]any{"count": 3, "seed_location": "Under the floorboards"})
	assertRefused(t, code, out, "a new seed location is typed text")
	code, _ = e.json(t, "POST", path, map[string]any{"count": 3})
	assert.Equal(t, http.StatusOK, code)

	for _, p := range []any{
		map[string]any{"price_cents": -1, "free": false}, map[string]any{"price_cents": 1_000_001, "free": false},
		map[string]any{"price_cents": 500, "free": "yes"}, map[string]any{"price_cents": 500, "free": false, "note": "x"}, "150",
	} {
		code, out := e.json(t, "POST", path, map[string]any{"count": 1, "pack": p})
		assertRefused(t, code, out, "pack price")
	}
	code, _ = e.json(t, "POST", path, map[string]any{"count": 1, "pack": map[string]any{"price_cents": 15000, "free": true}})
	assert.Equal(t, http.StatusOK, code)
	code, _ = e.json(t, "POST", path, map[string]any{"count": 1, "pack": map[string]any{"price_cents": nil, "free": false}})
	assert.Equal(t, http.StatusOK, code)
}

func TestDemo_PhotoSettingsButNotCompressingExisting(t *testing.T) {
	t.Parallel()
	e := newDemo(t)
	for _, q := range []any{47, 95, 72, "75", 75.5} {
		code, out := e.json(t, "POST", "/settings/photos", map[string]any{"quality": q})
		assertRefused(t, code, out, "photo quality")
	}
	code, out := e.json(t, "POST", "/settings/photos", map[string]any{"compress": "yes"})
	assertRefused(t, code, out, "compress must be true or false")
	code, out = e.json(t, "POST", "/settings/photos", map[string]any{"compress": true, "quality": 75, "extra": 1})
	assertRefused(t, code, out, "unknown field")
	code, _ = e.json(t, "POST", "/settings/photos", map[string]any{"compress": true, "quality": 70})
	assert.Equal(t, http.StatusOK, code)

	for _, r := range []struct{ method, path string }{
		{"POST", "/settings/photos/existing/start"}, {"POST", "/settings/photos/existing/stop"},
		{"POST", "/settings/photos/existing/resume"}, {"POST", "/settings/photos/existing/finish"},
		{"DELETE", "/settings/photos/existing/backup"}, {"POST", "/settings/photos/existing/backup/open"},
		{"POST", "/settings/photos/existing/backup/restore"},
		// Alert notifications would reach real mail servers, phones and webhooks.
		{"POST", "/settings/alerts/email"}, {"POST", "/settings/alerts/email/test"}, {"POST", "/settings/alerts/link"},
		{"POST", "/settings/alerts/methods/pushover"}, {"POST", "/settings/alerts/methods/ntfy/test"},
		{"POST", "/settings/alerts/methods/webhook"}, {"POST", "/settings/alerts/methods/discord/test"},
	} {
		code, out := e.json(t, r.method, r.path, map[string]any{"backup": true})
		assertRefused(t, code, out, r.method+" "+r.path)
	}

	// The compare page and the estimate still work.
	var est map[string]any
	e.getJSON(t, "/settings/photos/existing?quality=70", &est)
	var sizes map[string]any
	e.getJSON(t, "/settings/photos/compare/sizes?src=sample:1", &sizes)
	assert.Len(t, sizes["sizes"], 9)
	resp := e.client.Get("/settings/photos/compare")
	testutil.DrainAndClose(resp)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestDemo_AddPlantIsNamedByTheServer(t *testing.T) {
	t.Parallel()
	e := newDemo(t)
	var veg int
	require.NoError(t, e.server.DB.QueryRow(`SELECT id FROM plant_status WHERE status = 'Veg'`).Scan(&veg))
	base := map[string]any{"name": "<b>mine</b>", "strain_id": e.strain, "zone_id": e.zone, "status_id": veg, "date": "2026-10-01", "sensors": "[]"}
	code, out := e.json(t, "POST", "/plants", base)
	require.Equal(t, http.StatusOK, code, out)
	var living []struct {
		Name string `json:"name"`
	}
	e.getJSON(t, "/plants/living", &living)
	names := []string{}
	for _, p := range living {
		names = append(names, p.Name)
	}
	assert.Contains(t, names, "Permanent Marker #2", "named by the server, in the visitor's copy")

	for k, v := range map[string]any{"new_zone": "Evil tent", "new_strain": map[string]any{"name": "x"}} {
		bad := map[string]any{}
		for bk, bv := range base {
			bad[bk] = bv
		}
		bad[k] = v
		code, out := e.json(t, "POST", "/plants", bad)
		assertRefused(t, code, out, k)
	}
}

func TestDemo_StrainEditKeepsTheText(t *testing.T) {
	t.Parallel()
	e := newDemo(t)
	code, _ := e.json(t, "PUT", "/strains/"+itoa(e.strain), map[string]any{
		"name": "Hacked", "description": "<img src=x onerror=alert(1)>", "url": "http://evil.example",
		"indica": 70, "sativa": 30, "autoflower": false, "seed_count": 4, "cycle_time": 63,
		"growing": map[string]any{"height_indoor": "tall"},
	})
	require.Equal(t, http.StatusOK, code)
	var got struct {
		Name   string `json:"name"`
		Indica int    `json:"indica"`
	}
	e.getJSON(t, "/strains/"+itoa(e.strain), &got)
	assert.Equal(t, "Permanent Marker", got.Name, "the name can't change")
	assert.Equal(t, 70, got.Indica, "numbers can")

	code, out := e.json(t, "PUT", "/strains/"+itoa(e.strain), map[string]any{"indica": 170})
	assertRefused(t, code, out, "indica over 100")
}

func TestDemo_StrainEditPicksListedNames(t *testing.T) {
	t.Parallel()
	e := newDemo(t)
	put := func(attrs map[string]any) (int, map[string]any) {
		return e.json(t, "PUT", "/strains/"+itoa(e.strain), map[string]any{
			"indica": 50, "sativa": 50, "autoflower": false, "seed_count": 4, "cycle_time": 63, "attributes": attrs,
		})
	}
	code, _ := put(map[string]any{
		"effects":  []map[string]any{{"name": "Relaxed"}, {"name": "Happy", "intensity": 70}},
		"terpenes": []map[string]any{{"name": "Myrcene", "level": "high"}},
	})
	require.Equal(t, http.StatusOK, code)
	resp := e.client.Get("/strain/" + itoa(e.strain))
	body, err := io.ReadAll(resp.Body)
	testutil.DrainAndClose(resp)
	require.NoError(t, err)
	assert.Contains(t, string(body), "<span>Relaxed</span>", "listed names save in the visitor's copy")
	assert.Contains(t, string(body), "<span>Myrcene</span>")

	for why, attrs := range map[string]map[string]any{
		"a typed name":  {"flavors": []map[string]any{{"name": "<b>Anything</b>"}}},
		"a bad level":   {"terpenes": []map[string]any{{"name": "Myrcene", "level": "huge"}}},
		"an odd field":  {"effects": []map[string]any{{"name": "Happy", "note": "x"}}},
		"an odd group":  {"smells": []map[string]any{{"name": "Pine"}}},
		"strength >100": {"effects": []map[string]any{{"name": "Happy", "intensity": 900}}},
	} {
		code, out := put(attrs)
		assertRefused(t, code, out, why)
	}
}

func TestDemo_StrainLookupUsesTheRecording(t *testing.T) {
	t.Parallel()
	e := newDemo(t)
	resp := e.client.Get("/strains/straincompass/search?q=Grape%20OG")
	var found struct {
		Results []struct {
			Slug, Name string
		} `json:"results"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&found))
	testutil.DrainAndClose(resp)
	require.NotEmpty(t, found.Results, "answered from the recording, offline")

	code, out := e.json(t, "POST", "/strains/straincompass/import", map[string]any{"slug": "not-recorded", "name": "x"})
	assertRefused(t, code, out, "a slug outside the recording")

	code, out = e.json(t, "POST", "/strains/straincompass/import", map[string]any{"slug": "grape-og", "name": "Anything"})
	require.Equal(t, http.StatusOK, code, out)
	assert.Equal(t, "Grape OG", out["name"], "the name comes from the recording")
}

func TestDemo_SmokeReportsUseBuiltInChoices(t *testing.T) {
	t.Parallel()
	e := newDemo(t)
	report := func(extra map[string]any) map[string]any {
		r := map[string]any{"source": "grown", "plant_id": e.plant, "strain_id": e.strain, "strain_name": "Permanent Marker",
			"smoked_on": "2026-10-10", "score_bud": 8, "score_taste": 9, "notes": "Smooth, sweet grape finish."}
		for k, v := range extra {
			r[k] = v
		}
		return r
	}
	code, out := e.json(t, "POST", "/smoke", report(nil))
	require.Equal(t, http.StatusOK, code, out)

	for name, extra := range map[string]map[string]any{
		"note too long":  {"notes": strings.Repeat("x", handlers.DemoMaxNote+1)},
		"custom tag":     {"tags": []any{map[string]any{"kind": "effects", "name": "Hacked", "custom": true}}},
		"score over 10":  {"score_bud": 11},
		"typed strain":   {"strain_name": "Made Up Kush"},
		"typed lights":   {"lights": "1000W of evil"},
		"bad percentage": {"thc": "22; DROP TABLE strain"},
	} {
		code, out := e.json(t, "POST", "/smoke", report(extra))
		assertRefused(t, code, out, name)
	}
}

func TestDemo_LimitsChangesPerVisitor(t *testing.T) {
	t.Parallel()
	e := newDemo(t)
	path := "/strains/" + itoa(e.strain) + "/wanted"
	last := 0
	for i := 0; i <= handlers.DemoWritesPerMinute; i++ {
		last, _ = e.json(t, "POST", path, map[string]any{"wanted": i%2 == 0})
	}
	assert.Equal(t, http.StatusTooManyRequests, last)
}

func itoa(n int) string { return strconv.Itoa(n) }

func TestDemo_EachVisitorHasTheirOwnCopy(t *testing.T) {
	t.Parallel()
	e := newDemo(t)
	other := e.server.NewClient(t)
	other.FetchMetaCSRFToken("/plants")
	seeds := func(c *testutil.Client) int {
		var s struct {
			SeedCount int `json:"seed_count"`
		}
		resp := c.Get("/strains/" + itoa(e.strain))
		defer testutil.DrainAndClose(resp)
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&s))
		return s.SeedCount
	}
	before := seeds(other)
	assert.Zero(t, e.server.DemoCopies.Count(), "reading makes no copy")

	code, _ := e.json(t, "POST", "/strains/"+itoa(e.strain)+"/seeds", map[string]any{"count": 3})
	require.Equal(t, http.StatusOK, code)
	assert.Equal(t, 1, e.server.DemoCopies.Count(), "the first change makes this visitor's copy")
	assert.Equal(t, before+3, seeds(e.client), "the visitor sees their change")
	assert.Equal(t, before, seeds(other), "another visitor doesn't")

	var base int
	require.NoError(t, e.server.DB.QueryRow(`SELECT seed_count FROM strain WHERE id = $1`, e.strain).Scan(&base))
	assert.Equal(t, before, base, "the shared demo is never written")
}

func TestDemo_LimitsNewCopiesPerAddress(t *testing.T) {
	t.Parallel()
	e := newDemo(t)
	path := "/strains/" + itoa(e.strain) + "/wanted"
	last := 0
	for i := 0; i <= demo.CopiesPerIPPerHour; i++ {
		c := e.server.NewClient(t) // a new visitor each time, from the same address
		token := c.FetchMetaCSRFToken("/plants")
		resp := c.SessionPostJSON(t, path, token, map[string]any{"wanted": true})
		last = resp.StatusCode
		testutil.DrainAndClose(resp)
	}
	assert.Equal(t, http.StatusTooManyRequests, last)
	assert.Equal(t, demo.CopiesPerIPPerHour, e.server.DemoCopies.Count())
}

func TestDemo_RecentAlertsClear(t *testing.T) {
	t.Parallel()
	e := newDemo(t)
	for _, path := range []string{"/settings/alerts/events/1/clear", "/settings/alerts/events/1/restore", "/settings/alerts/clear-ended"} {
		code, _ := e.json(t, "POST", path, map[string]any{})
		assert.Equal(t, http.StatusOK, code, path)
		code, out := e.json(t, "POST", path, map[string]any{"note": "hi"})
		assertRefused(t, code, out, path)
	}
	// Clear All Ended with a Zone or Type filter sends the ids it shows.
	code, _ := e.json(t, "POST", "/settings/alerts/clear-ended", map[string]any{"ids": []int{1, 2}})
	assert.Equal(t, http.StatusOK, code)
	for what, ids := range map[string]any{"not a list": "1,2", "a word": []any{"x"}, "zero": []int{0}, "too many": make([]int, 51)} {
		code, out := e.json(t, "POST", "/settings/alerts/clear-ended", map[string]any{"ids": ids})
		assertRefused(t, code, out, what)
	}
	code, out := e.json(t, "POST", "/settings/alerts/climate", map[string]any{"mode": "email"})
	assertRefused(t, code, out, "the old route")
}

func TestDemo_SensorAlerts(t *testing.T) {
	t.Parallel()
	e := newDemo(t)
	rule := func(mod func(m map[string]any)) map[string]any {
		m := map[string]any{"sensor_id": e.sensor, "side": "high", "limit": 1000, "enabled": true}
		if mod != nil {
			mod(m)
		}
		return m
	}
	code, out := e.json(t, "POST", "/settings/alerts/rules", rule(nil))
	require.Equal(t, http.StatusOK, code)
	id := fmt.Sprint(out["id"])
	code, _ = e.json(t, "PUT", "/settings/alerts/rules/"+id, rule(func(m map[string]any) { m["limit"] = 1200 }))
	assert.Equal(t, http.StatusOK, code)
	for what, mod := range map[string]func(m map[string]any){
		"unknown field":    func(m map[string]any) { m["note"] = "hi" },
		"unknown side":     func(m map[string]any) { m["side"] = "<b>" },
		"out of range":     func(m map[string]any) { m["limit"] = 1e12 },
		"text in a number": func(m map[string]any) { m["limit"] = "lots" },
	} {
		code, out := e.json(t, "POST", "/settings/alerts/rules", rule(mod))
		assertRefused(t, code, out, what)
	}
	code, _ = e.json(t, "DELETE", "/settings/alerts/rules/"+id, nil)
	assert.Equal(t, http.StatusOK, code)
}

func TestDemo_ClimateTargetsAndEditZone(t *testing.T) {
	t.Parallel()
	e := newDemo(t)
	card := func(mod func(m map[string]any)) map[string]any {
		m := map[string]any{
			"split_lights": []bool{true, false, false}, "flower_phases": []bool{true, false, false}, "temp_by_stage": false, "rh_by_stage": false,
			"phase_weeks": []int{4, 8}, "temp_limits": []any{12.5, nil}, "rh_limits": []any{25, 80},
			"targets": []map[string]any{{"stage": "flower", "phase": "bloom", "measure": "vpd", "lights": "on", "low": 1.2, "target": 1.35, "high": 1.5}},
		}
		if mod != nil {
			mod(m)
		}
		return m
	}
	code, _ := e.json(t, "POST", "/settings/climate", card(nil))
	assert.Equal(t, http.StatusOK, code)
	for what, mod := range map[string]func(m map[string]any){
		"unknown field": func(m map[string]any) { m["note"] = "hi" },
		"unknown stage": func(m map[string]any) {
			m["targets"] = []map[string]any{{"stage": "<b>", "phase": "", "measure": "vpd", "lights": "on"}}
		},
		"week out of range": func(m map[string]any) { m["phase_weeks"] = []int{4, 99} },
		"three limits":      func(m map[string]any) { m["rh_limits"] = []any{1, 2, 3} },
		"text in a number":  func(m map[string]any) { m["temp_limits"] = []any{"warm", nil} },
		"extra target field": func(m map[string]any) {
			m["targets"] = []map[string]any{{"stage": "veg", "phase": "", "measure": "vpd", "lights": "on", "x": 1}}
		},
	} {
		code, out := e.json(t, "POST", "/settings/climate", card(mod))
		assertRefused(t, code, out, what)
	}

	zone := "/zones/" + strconv.Itoa(e.zone)
	ok := func() map[string]any {
		return map[string]any{
			"zone_name": "3x3 Tent", "light_schedule": map[string]any{"flower": []string{"06:00", "18:00"}},
			"light_sensor_id": nil, "light_on_above": 0, "stage_plant_id": e.plant,
			"vpd_temp_sensor_id": nil, "vpd_humidity_sensor_id": nil, "vpd_source": "calc", "vpd_sensor_id": nil, "leaf_temp_offset": -2,
		}
	}
	code, _ = e.json(t, "PUT", zone, ok())
	assert.Equal(t, http.StatusOK, code)
	for what, mod := range map[string]func(m map[string]any){
		"a new zone name": func(m map[string]any) { m["zone_name"] = "My grow room" },
		"bad time":        func(m map[string]any) { m["light_schedule"] = map[string]any{"veg": []string{"6 AM", "00:00"}} },
		"drying schedule": func(m map[string]any) { m["light_schedule"] = map[string]any{"drying": []string{"06:00", "18:00"}} },
		"three times": func(m map[string]any) {
			m["light_schedule"] = map[string]any{"veg": []string{"06:00", "12:00", "18:00"}}
		},
		"unknown source":     func(m map[string]any) { m["vpd_source"] = "guess" },
		"huge leaf offset":   func(m map[string]any) { m["leaf_temp_offset"] = 50 },
		"unknown zone field": func(m map[string]any) { m["color"] = "red" },
	} {
		m := ok()
		mod(m)
		code, out := e.json(t, "PUT", zone, m)
		assertRefused(t, code, out, what)
	}
}

// Recording on/off: Edit Zone's switch, the Sensors page's button and the
// Move to Drying window's switch.
func TestDemo_ZoneRecording(t *testing.T) {
	t.Parallel()
	e := newDemo(t)
	zone := "/zones/" + strconv.Itoa(e.zone)
	code, _ := e.json(t, "PUT", zone, map[string]any{"zone_name": "3x3 Tent", "recording": false})
	assert.Equal(t, http.StatusOK, code)
	code, out := e.json(t, "PUT", zone, map[string]any{"zone_name": "3x3 Tent", "recording": "off"})
	assertRefused(t, code, out, "recording as text")
	code, _ = e.json(t, "POST", zone+"/recording", map[string]any{"recording": true})
	assert.Equal(t, http.StatusOK, code)
	for what, body := range map[string]map[string]any{
		"text value":  {"recording": "on"},
		"extra field": {"recording": true, "zone_name": "x"},
	} {
		code, out := e.json(t, "POST", zone+"/recording", body)
		assertRefused(t, code, out, what)
	}
}
