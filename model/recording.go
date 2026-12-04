package model

import "database/sql"

// PausedSensorsSQL lists the sensors whose readings are not saved: those in a
// zone whose recording is off (zones.recording_off_since set), except sensors
// with a sensor alert that's on, which keep recording so the alert works.
const PausedSensorsSQL = `SELECT s.id FROM sensors s JOIN zones z ON z.id = s.zone_id
	WHERE z.recording_off_since IS NOT NULL
	  AND NOT EXISTS (SELECT 1 FROM alert_rule r WHERE r.sensor_id = s.id AND r.enabled = 1)`

// Querier is what SaveReading needs from a *sql.DB or *sql.Tx.
type Querier interface {
	Exec(query string, args ...any) (sql.Result, error)
	QueryRow(query string, args ...any) *sql.Row
}

// ReadingPaused reports whether a sensor's readings are not saved now.
func ReadingPaused(db Querier, sensorID int) (bool, error) {
	var n int
	err := db.QueryRow(`SELECT COUNT(*) FROM (`+PausedSensorsSQL+`) p WHERE p.id = $1`, sensorID).Scan(&n)
	return n > 0, err
}

// SaveReading saves one reading, unless the sensor's zone isn't recording.
// saved is false when the reading was dropped on purpose.
func SaveReading(db Querier, sensorID int, value any) (saved bool, err error) {
	paused, err := ReadingPaused(db, sensorID)
	if err != nil {
		return false, err
	}
	if paused {
		return false, nil
	}
	if _, err := db.Exec("INSERT INTO sensor_data (sensor_id, value) VALUES ($1, $2)", sensorID, value); err != nil {
		return false, err
	}
	return true, nil
}

// ResumeZoneRecording turns a zone's recording back on (a plant was added to
// it or moved into it). A nil or unknown zone does nothing.
func ResumeZoneRecording(db Querier, zoneID *int) error {
	if zoneID == nil || *zoneID == 0 {
		return nil
	}
	_, err := db.Exec("UPDATE zones SET recording_off_since = NULL WHERE id = $1 AND recording_off_since IS NOT NULL", *zoneID)
	return err
}

// StopZoneRecording turns a zone's recording off, keeping the first time it
// stopped if it was already off.
func StopZoneRecording(db Querier, zoneID int) error {
	_, err := db.Exec("UPDATE zones SET recording_off_since = CURRENT_TIMESTAMP WHERE id = $1 AND recording_off_since IS NULL", zoneID)
	return err
}
