package handlers_test

// The Move to Drying/Curing window asks where the plant will be: the plant
// page lists every zone with whether its climate is checked, and POST
// /plant/status moves the plant with the stage change.

import (
	"encoding/json"
	"html"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"isley/handlers"
	"isley/model"
	"isley/model/types"
	"isley/tests/testutil"
)

func plantPageZones(t *testing.T, body string) []handlers.PlantPageZone {
	t.Helper()
	const open = `data-page='`
	i := strings.Index(body, open)
	require.GreaterOrEqual(t, i, 0, "page data")
	rest := body[i+len(open):]
	j := strings.Index(rest, `'`)
	require.GreaterOrEqual(t, j, 0)
	var p struct {
		Zones []handlers.PlantPageZone `json:"zones"`
	}
	require.NoError(t, json.Unmarshal([]byte(html.UnescapeString(rest[:j])), &p))
	return p.Zones
}

func TestPlantPage_ZonesWithClimateSensorState(t *testing.T) {
	t.Parallel()
	e := newAttentionEnv(t)
	sensor := func(zone int, kind, unit string) int {
		id := testutil.SeedSensor(t, e.db, "acinfinity", "D"+strconv.Itoa(zone), kind)
		e.exec(t, `UPDATE sensors SET zone_id = $1, unit = $2 WHERE id = $3`, zone, unit, id)
		return id
	}
	tent := testutil.SeedZone(t, e.db, "Tent")          // a climate sensor chosen
	vcure := testutil.SeedZone(t, e.db, "vcure")        // sensors, none chosen
	closet := testutil.SeedZone(t, e.db, "Dry closet")  // only a CO2 sensor
	moved := testutil.SeedZone(t, e.db, "Moved sensor") // chosen sensor now sits in another zone
	temp := sensor(tent, "ACI.1.0", "°F")
	sensor(vcure, "ACI.1.2", "%")
	sensor(closet, "ACI.2.11", "ppm")
	e.exec(t, `UPDATE zones SET vpd_temp_sensor_id = $1 WHERE id IN ($2, $3)`, temp, tent, moved)
	plant := livingPlant(t, e.sensorEnv, "PM #1", tent, "Flower")

	got := plantPageZones(t, e.page(t, "/plant/"+strconv.Itoa(plant)))
	assert.Equal(t, []handlers.PlantPageZone{
		{ID: closet, Name: "Dry closet", Sensors: "none", Recording: true},
		{ID: moved, Name: "Moved sensor", Sensors: "none", Recording: true},
		{ID: tent, Name: "Tent", Sensors: "chosen", Plants: 1, Recording: true},
		{ID: vcure, Name: "vcure", Sensors: "unchosen", Recording: true},
	}, got, "sorted by name, ignoring case")

	// The window offers to stop recording a zone its last plant leaves, and
	// says when a zone isn't recording.
	require.NoError(t, model.StopZoneRecording(e.db, vcure))
	got = plantPageZones(t, e.page(t, "/plant/"+strconv.Itoa(plant)))
	assert.False(t, got[3].Recording)

	// Guests can't move plants: no zones for them.
	d, err := handlers.BuildPlantPageData(e.db, types.Plant{ID: uint(plant), ZoneID: tent}, false, "en", map[string]string{})
	require.NoError(t, err)
	assert.Empty(t, d.Zones)
}

func TestPlantStatus_MovesZoneWithStage(t *testing.T) {
	t.Parallel()
	e := newAttentionEnv(t)
	tent := testutil.SeedZone(t, e.db, "Tent")
	vcure := testutil.SeedZone(t, e.db, "Vcure")
	plant := livingPlant(t, e.sensorEnv, "PM #1", tent, "Flower")
	drying := statusIDByName(t, e.db, "Drying")
	zoneOf := func() int {
		var z int
		require.NoError(t, e.db.QueryRow(`SELECT zone_id FROM plant WHERE id = $1`, plant).Scan(&z))
		return z
	}
	stages := func() int {
		var n int
		require.NoError(t, e.db.QueryRow(`SELECT COUNT(*) FROM plant_status_log WHERE plant_id = $1`, plant).Scan(&n))
		return n
	}

	// An unknown zone is refused before anything is saved.
	code, _ := e.post(t, "/plant/status", map[string]any{"plant_id": plant, "status_id": drying, "date": "2026-12-02T10:00:00", "zone_id": 99999})
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Equal(t, 1, stages())
	assert.Equal(t, tent, zoneOf())

	code, _ = e.post(t, "/plant/status", map[string]any{"plant_id": plant, "status_id": drying, "date": "2026-12-02T10:00:00", "zone_id": vcure})
	require.Equal(t, http.StatusOK, code)
	assert.Equal(t, 2, stages())
	assert.Equal(t, vcure, zoneOf(), "the plant moves with the stage change")

	// Without zone_id the plant stays where it is.
	code, _ = e.post(t, "/plant/status", map[string]any{"plant_id": plant, "status_id": statusIDByName(t, e.db, "Curing"), "date": "2026-12-09T10:00:00"})
	require.Equal(t, http.StatusOK, code)
	assert.Equal(t, vcure, zoneOf())
}
