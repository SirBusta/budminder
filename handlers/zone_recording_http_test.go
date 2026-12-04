package handlers_test

// A zone can stop saving its sensors' readings while it's empty. Readings
// are dropped in model.SaveReading (every poller and the ingest API use it),
// a sensor with a sensor alert keeps recording, and a plant added to the
// zone or moved into it turns recording back on.

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"isley/handlers"
	"isley/model"
	"isley/model/types"
	"isley/tests/testutil"
)

func readingsOf(t *testing.T, db *sql.DB, sensor int) int {
	t.Helper()
	var n int
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM sensor_data WHERE sensor_id = $1`, sensor).Scan(&n))
	return n
}

func recordingOff(t *testing.T, db *sql.DB, zone int) bool {
	t.Helper()
	var off sql.NullTime
	require.NoError(t, db.QueryRow(`SELECT recording_off_since FROM zones WHERE id = $1`, zone).Scan(&off))
	return off.Valid
}

// runRecordingChecks is shared with the Postgres test.
func runRecordingChecks(t *testing.T, db *sql.DB) {
	t.Helper()
	exec := func(q string, args ...any) {
		_, err := db.Exec(q, args...)
		require.NoError(t, err)
	}
	tent := testutil.SeedZone(t, db, "Tent")
	other := testutil.SeedZone(t, db, "Other")
	temp := testutil.SeedSensor(t, db, "acinfinity", "D1", "ACI.1.0")
	alerted := testutil.SeedSensor(t, db, "acinfinity", "D1", "ACI.1.2")
	elsewhere := testutil.SeedSensor(t, db, "acinfinity", "D2", "ACI.2.0")
	nozone := testutil.SeedSensor(t, db, "acinfinity", "D3", "ACI.3.0")
	exec(`UPDATE sensors SET zone_id = $1 WHERE id IN ($2, $3)`, tent, temp, alerted)
	exec(`UPDATE sensors SET zone_id = $1 WHERE id = $2`, other, elsewhere)
	exec(`UPDATE sensors SET zone_id = NULL WHERE id = $1`, nozone)
	exec(`INSERT INTO alert_rule (sensor_id, side, limit_value, enabled) VALUES ($1, 'high', 80, 1)`, alerted)

	save := func(id int, v any) bool {
		ok, err := model.SaveReading(db, id, v)
		require.NoError(t, err)
		return ok
	}
	for _, id := range []int{temp, alerted, elsewhere, nozone} {
		assert.True(t, save(id, 70.5), "recording by default")
	}

	require.NoError(t, model.StopZoneRecording(db, tent))
	assert.True(t, recordingOff(t, db, tent))
	assert.False(t, save(temp, 71), "the zone isn't recording")
	assert.False(t, save(temp, "71.5"), "text values from pollers too")
	assert.True(t, save(alerted, 72), "a sensor with a sensor alert keeps recording")
	assert.True(t, save(elsewhere, 72), "other zones keep recording")
	assert.True(t, save(nozone, 72), "sensors with no zone keep recording")
	assert.Equal(t, 1, readingsOf(t, db, temp))
	assert.Equal(t, 2, readingsOf(t, db, alerted))

	// A sensor alert that's off doesn't keep the sensor recording.
	exec(`UPDATE alert_rule SET enabled = 0 WHERE sensor_id = $1`, alerted)
	assert.False(t, save(alerted, 73))
	exec(`UPDATE alert_rule SET enabled = 1 WHERE sensor_id = $1`, alerted)

	notRec := handlers.ZonesNotRecording(db)
	require.Contains(t, notRec, tent)
	assert.NotContains(t, notRec, other)
	assert.Equal(t, []int{alerted}, notRec[tent].Kept)
	assert.False(t, notRec[tent].Since.IsZero())

	setups, err := handlers.LoadZoneSetups(db)
	require.NoError(t, err)
	assert.NotNil(t, setups[tent].RecordingOffSince)
	assert.Nil(t, setups[other].RecordingOffSince)

	// Stopping again keeps the first time.
	exec(`UPDATE zones SET recording_off_since = '2026-11-01 08:00:00' WHERE id = $1`, tent)
	require.NoError(t, model.StopZoneRecording(db, tent))
	setups, err = handlers.LoadZoneSetups(db)
	require.NoError(t, err)
	assert.Equal(t, "2026-11-01 08:00", setups[tent].RecordingOffSince.Format("2006-01-02 15:04"))

	require.NoError(t, model.ResumeZoneRecording(db, &tent))
	assert.False(t, recordingOff(t, db, tent))
	assert.True(t, save(temp, 74))
	require.NoError(t, model.ResumeZoneRecording(db, nil), "no zone: nothing to do")
}

func TestZoneRecording_SaveReading(t *testing.T) {
	t.Parallel()
	runRecordingChecks(t, testutil.NewTestDB(t))
}

func TestZoneRecording_EditZoneAndSensorsPageButton(t *testing.T) {
	t.Parallel()
	e := newSensorEnv(t)
	tent := testutil.SeedZone(t, e.db, "Tent")
	path := "/zones/" + strconv.Itoa(tent)
	put := func(body map[string]any) int {
		resp := e.client.SessionPutJSON(t, path, e.token, body)
		defer testutil.DrainAndClose(resp)
		return resp.StatusCode
	}
	post := func(p string, body map[string]any) int {
		resp := e.client.SessionPostJSON(t, p, e.token, body)
		defer testutil.DrainAndClose(resp)
		return resp.StatusCode
	}

	require.Equal(t, http.StatusOK, put(map[string]any{"zone_name": "Tent", "recording": false}))
	assert.True(t, recordingOff(t, e.db, tent))
	require.Equal(t, http.StatusOK, put(map[string]any{"zone_name": "Tent"}), "left out: unchanged")
	assert.True(t, recordingOff(t, e.db, tent))
	require.Equal(t, http.StatusOK, put(map[string]any{"zone_name": "Tent", "recording": true}))
	assert.False(t, recordingOff(t, e.db, tent))

	require.Equal(t, http.StatusOK, post(path+"/recording", map[string]any{"recording": false}))
	assert.True(t, recordingOff(t, e.db, tent))
	require.Equal(t, http.StatusOK, post(path+"/recording", map[string]any{"recording": true}))
	assert.False(t, recordingOff(t, e.db, tent))
	assert.Equal(t, http.StatusBadRequest, post(path+"/recording", map[string]any{}))
	assert.Equal(t, http.StatusNotFound, post("/zones/99999/recording", map[string]any{"recording": false}))
}

func TestZoneRecording_PlantMoves(t *testing.T) {
	t.Parallel()
	e := newAttentionEnv(t)
	tent := testutil.SeedZone(t, e.db, "Tent")
	vcure := testutil.SeedZone(t, e.db, "Vcure")
	closet := testutil.SeedZone(t, e.db, "Closet")
	one := livingPlant(t, e.sensorEnv, "PM #1", tent, "Flower")
	two := livingPlant(t, e.sensorEnv, "PM #2", tent, "Flower")
	livingPlant(t, e.sensorEnv, "Old grow", tent, "Dead") // finished plants don't count
	drying := statusIDByName(t, e.db, "Drying")
	move := func(plant, zone int, stop bool) {
		code, _ := e.post(t, "/plant/status", map[string]any{"plant_id": plant, "status_id": drying,
			"date": "2026-12-02T10:00:00", "zone_id": zone, "stop_recording": stop})
		require.Equal(t, http.StatusOK, code)
	}

	move(one, vcure, true)
	assert.False(t, recordingOff(t, e.db, tent), "another plant is still in the tent")
	move(two, vcure, true)
	assert.True(t, recordingOff(t, e.db, tent), "the last plant left")

	// Off by default: moving the last plant out leaves recording alone.
	move(two, closet, false)
	assert.False(t, recordingOff(t, e.db, vcure), "PM #1 is still in Vcure")
	move(one, closet, false)
	assert.False(t, recordingOff(t, e.db, vcure))

	// A plant moved into a zone that isn't recording turns it back on.
	move(one, tent, false)
	assert.False(t, recordingOff(t, e.db, tent))

	// Staying in the same zone never stops it.
	move(two, closet, true)
	assert.False(t, recordingOff(t, e.db, closet))
}

func TestZoneRecording_IngestAcceptsAndDrops(t *testing.T) {
	t.Parallel()
	db := testutil.NewTestDB(t)
	server := testutil.NewTestServer(t, db, testutil.WithConfigStore(newStoreWithAPIIngest(1)))
	const apiKey = "ingest-recording-key"
	testutil.SeedAPIKey(t, db, apiKey)
	tent := testutil.SeedZone(t, db, "Tent")
	_, err := db.Exec(`UPDATE zones SET recording_off_since = CURRENT_TIMESTAMP WHERE id = $1`, tent)
	require.NoError(t, err)

	c := server.NewClient(t)
	resp, err := c.Do(testutil.APIReq(t, http.MethodPost, c.BaseURL+"/api/sensors/ingest", apiKey,
		testutil.JSONBody(t, map[string]any{"source": "custom", "device": "esp", "type": "temp", "value": 21.5, "zone_id": tent}),
		"application/json"))
	require.NoError(t, err)
	defer testutil.DrainAndClose(resp)
	assert.Equal(t, http.StatusOK, resp.StatusCode, "the device sees no error")
	var id int
	require.NoError(t, db.QueryRow(`SELECT id FROM sensors WHERE device = 'esp'`).Scan(&id))
	assert.Equal(t, 0, readingsOf(t, db, id), "the reading is dropped")
}

// The pages: Today marks the zone's sensors as not recording (never stale),
// Settings, the Sensors pages and the plant page carry the state, the zone
// gets no "choose climate sensors" warning, and an integration whose only
// readings are in that zone doesn't count as stale.
func TestZoneRecording_Pages(t *testing.T) {
	t.Parallel()
	e := newAttentionEnv(t)
	require.NoError(t, handlers.EnsureClimateTargets(e.db))
	tent := testutil.SeedZone(t, e.db, "Tent")
	temp := testutil.SeedSensor(t, e.db, "acinfinity", "D1", "ACI.1.0")
	alerted := testutil.SeedSensor(t, e.db, "acinfinity", "D1", "ACI.1.2")
	e.exec(t, `UPDATE sensors SET zone_id = $1, unit = '°F' WHERE id IN ($2, $3)`, tent, temp, alerted)
	e.exec(t, `UPDATE sensors SET name = 'Room temp' WHERE id = $1`, alerted)
	e.exec(t, `INSERT INTO alert_rule (sensor_id, side, limit_value, enabled) VALUES ($1, 'high', 80, 1)`, alerted)
	e.exec(t, `INSERT INTO sensor_data (sensor_id, value, create_dt) VALUES ($1, 70, $2)`, temp, time.Now().UTC().Add(-3*time.Hour))
	plant := livingPlant(t, e.sensorEnv, "PM", tent, "Veg")
	store := e.server.ConfigStore
	store.SetACIEnabled(1)
	store.SetACIToken("token")
	require.Len(t, handlers.ClimateUnchecked(e.db, handlers.ListManagedSensors(e.db, 60), time.UTC), 1)
	assert.Equal(t, "stale", handlers.IntegrationStatuses(e.db, store)["acinfinity"].State)

	require.NoError(t, model.StopZoneRecording(e.db, tent))
	assert.Empty(t, handlers.ClimateUnchecked(e.db, handlers.ListManagedSensors(e.db, 60), time.UTC))
	assert.NotEqual(t, "stale", handlers.IntegrationStatuses(e.db, store)["acinfinity"].State)

	var d struct {
		Tents []handlers.HomeTent `json:"tents"`
	}
	resp := e.client.Get("/home/data")
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&d))
	testutil.DrainAndClose(resp)
	found := 0
	for _, tn := range d.Tents {
		for _, r := range append(append(tn.Readings, tn.Quiet...), tn.Ports...) {
			switch r.ID {
			case temp:
				found++
				assert.True(t, r.NotRecording)
				assert.False(t, r.Stale, "no stopped-reporting line")
			case alerted:
				found++
				assert.False(t, r.NotRecording, "kept by its sensor alert")
			}
		}
	}
	assert.Equal(t, 2, found)

	settings := e.page(t, "/settings")
	assert.Contains(t, settings, `"keeps_recording":["Room temp"]`)
	assert.Contains(t, settings, `id="dzRec"`)
	// The test server's settings store doesn't load zones from the database.
	store.SetZones([]types.Zone{{ID: uint(tent), Name: "Tent"}})
	sensors := e.page(t, "/sensors")
	assert.Contains(t, sensors, `recording_off_since`)
	assert.Contains(t, sensors, `kept`)
	assert.Contains(t, e.page(t, "/sensors/manage"), `recording_off_since`)
	assert.Contains(t, e.page(t, "/plant/"+strconv.Itoa(plant)), `plants`)
}
