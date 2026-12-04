package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"isley/logger"
	"isley/model"

	"github.com/gin-gonic/gin"
)

// A zone can stop saving its sensors' readings while it's empty (Edit Zone's
// "Record sensor readings", the Move to Drying/Curing window, the Sensors
// page's Turn on recording). model.SaveReading drops the readings; a sensor
// with a sensor alert that's on keeps recording. Recording turns back on when
// a plant is added to the zone or moved into it.

// setZoneRecording turns a zone's recording on or off.
func setZoneRecording(db *sql.DB, zoneID int, on bool) error {
	if on {
		return model.ResumeZoneRecording(db, &zoneID)
	}
	return model.StopZoneRecording(db, zoneID)
}

// ZoneRecordingHandler is POST /zones/:id/recording {"recording": true|false}.
func ZoneRecordingHandler(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		apiBadRequest(c, "api_invalid_payload")
		return
	}
	var in struct {
		Recording *bool `json:"recording"`
	}
	if err := c.ShouldBindJSON(&in); err != nil || in.Recording == nil {
		apiBadRequest(c, "api_invalid_payload")
		return
	}
	db := DBFromContext(c)
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM zones WHERE id = $1", id).Scan(&n); err != nil || n == 0 {
		apiError(c, http.StatusNotFound, "api_zone_not_found")
		return
	}
	if err := setZoneRecording(db, id, *in.Recording); err != nil {
		logger.Log.WithError(err).WithField("zone", id).Error("Failed to update zone recording")
		apiInternalError(c, "api_failed_to_update_zone")
		return
	}
	apiOK(c, "api_zone_updated")
}

// ZoneRecording describes a zone that isn't recording, for the pages.
type ZoneRecording struct {
	Since time.Time `json:"since"`
	// Kept are the zone's sensors still recorded (they have a sensor alert).
	Kept []int `json:"kept"`
}

// ZonesNotRecording maps each zone that isn't recording to when it stopped
// and the sensors it still records.
func ZonesNotRecording(db *sql.DB) map[int]ZoneRecording {
	out := map[int]ZoneRecording{}
	rows, err := db.Query("SELECT id, recording_off_since FROM zones WHERE recording_off_since IS NOT NULL")
	if err != nil {
		logger.Log.WithError(err).Warn("Failed to read zone recording")
		return out
	}
	for rows.Next() {
		var id int
		var since sql.NullTime
		if rows.Scan(&id, &since) == nil && since.Valid {
			out[id] = ZoneRecording{Since: since.Time.UTC(), Kept: []int{}}
		}
	}
	rows.Close()
	if len(out) == 0 {
		return out
	}
	for zone, ids := range alertSensorsByZone(db) {
		if r, ok := out[zone]; ok {
			for _, s := range ids {
				r.Kept = append(r.Kept, s.id)
			}
			out[zone] = r
		}
	}
	return out
}

type zoneAlertSensor struct {
	id   int
	name string
}

// alertSensorsByZone lists, per zone, the sensors with a sensor alert that's
// on: they keep recording when the zone doesn't.
func alertSensorsByZone(db *sql.DB) map[int][]zoneAlertSensor {
	out := map[int][]zoneAlertSensor{}
	rows, err := db.Query(`SELECT DISTINCT s.id, s.name, s.zone_id FROM sensors s
		JOIN alert_rule r ON r.sensor_id = s.id AND r.enabled = 1
		WHERE s.zone_id IS NOT NULL ORDER BY s.name`)
	if err != nil {
		logger.Log.WithError(err).Warn("Failed to read sensor alerts by zone")
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var s zoneAlertSensor
		var zone int
		if rows.Scan(&s.id, &s.name, &zone) == nil {
			out[zone] = append(out[zone], s)
		}
	}
	return out
}
