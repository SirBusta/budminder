package handlers

import (
	"database/sql"
	"errors"
	"isley/utils"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"isley/logger"
	model "isley/model"
)

func updatePlantStatusLog(db *sql.DB, plantID int, statusID int, date string) (bool, int, error) {
	if date == "" {
		date = time.Now().Format(utils.LayoutDateTimeLocal)
	}
	date = utils.NormalizeDateTimeLocal(date)

	var currentStatus int
	err := db.QueryRow("SELECT status_id FROM plant_status_log WHERE plant_id = $1 ORDER BY date DESC LIMIT 1", plantID).Scan(&currentStatus)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, 0, err
	}
	if err == nil && currentStatus == statusID {
		return false, 0, nil
	}

	// Insert and return new id in a driver-specific way
	if model.IsPostgres() {
		var newID int
		err = db.QueryRow("INSERT INTO plant_status_log (plant_id, status_id, date) VALUES ($1, $2, $3) RETURNING id", plantID, statusID, date).Scan(&newID)
		if err != nil {
			return false, 0, err
		}
		return true, newID, nil
	} else {
		// SQLite (or other) - use Exec and LastInsertId
		res, err := db.Exec("INSERT INTO plant_status_log (plant_id, status_id, date) VALUES (?, ?, ?)", plantID, statusID, date)
		if err != nil {
			return false, 0, err
		}
		lastId, err := res.LastInsertId()
		if err != nil {
			// Insert succeeded but couldn't get id; return updated=true with zero id
			return true, 0, nil
		}
		return true, int(lastId), nil
	}
}

func UpdatePlantStatus(c *gin.Context) {
	fieldLogger := logger.Log.WithFields(logrus.Fields{
		"handler": "UpdatePlantStatus",
	})

	var input struct {
		PlantID  int    `json:"plant_id"`
		StatusID int    `json:"status_id"`
		Date     string `json:"date"`
		// Optional: the tent or zone the plant moves to with this change (the
		// Move to Drying/Curing window's "Where will it dry?"). 0 = stays.
		ZoneID int `json:"zone_id"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		fieldLogger.WithError(err).Error("Invalid input")
		apiBadRequest(c, "api_invalid_input")
		return
	}

	fieldLogger = fieldLogger.WithFields(logrus.Fields{
		"plant_id":  input.PlantID,
		"status_id": input.StatusID,
	})

	if input.PlantID == 0 || input.StatusID == 0 {
		fieldLogger.Error("Plant ID and status ID are required")
		apiBadRequest(c, "api_plant_id_status_id_required")
		return
	}

	if err := utils.ValidateDate("date", input.Date); err != nil {
		apiBadRequest(c, err.Error())
		return
	}

	db := DBFromContext(c)

	if input.ZoneID != 0 {
		var one int
		err := db.QueryRow("SELECT 1 FROM zones WHERE id = $1", input.ZoneID).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			apiBadRequest(c, "api_invalid_input")
			return
		}
		if err != nil {
			fieldLogger.WithError(err).Error("Failed to read zone")
			apiInternalError(c, "api_failed_to_update_plant_status")
			return
		}
	}

	updated, newID, err := updatePlantStatusLog(db, input.PlantID, input.StatusID, input.Date)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to update plant status")
		apiInternalError(c, "api_failed_to_update_plant_status")
		return
	}

	if input.ZoneID != 0 {
		if _, err := db.Exec("UPDATE plant SET zone_id = $1 WHERE id = $2", input.ZoneID, input.PlantID); err != nil {
			fieldLogger.WithError(err).Error("Failed to move plant")
			apiInternalError(c, "api_failed_to_update_plant")
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"updated": updated, "id": newID})
}
