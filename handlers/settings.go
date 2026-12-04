package handlers

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"isley/climate"
	"isley/config"
	"isley/homeassistant"
	"isley/logger"
	"isley/model/types"
	"isley/utils"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func GenerateAPIKey() string {
	// Generate a random 32-character hex string
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return ""
	}
	return hex.EncodeToString(bytes)
}

// HashAPIKey returns a bcrypt hash of the given plaintext API key.
// bcrypt is preferred over fast hashes like SHA-256 for secret storage
// because its adaptive cost factor resists brute-force attacks.
func HashAPIKey(plaintext string) string {
	hash, err := bcrypt.GenerateFromPassword([]byte(plaintext), utils.BcryptCost)
	if err != nil {
		logger.Log.WithError(err).Error("Failed to hash API key")
		return ""
	}
	return string(hash)
}

// CheckAPIKey compares a plaintext API key against a stored hash.
// It supports bcrypt hashes (preferred), legacy SHA-256 hex digests,
// and plaintext matches for backward compatibility.
// Returns (match bool, legacy bool) — legacy is true when the key matched
// via SHA-256 or plaintext so the caller can auto-upgrade to bcrypt.
func CheckAPIKey(plaintext, stored string) (match bool, legacy bool) {
	// Try bcrypt first (hashes start with "$2a$" or "$2b$")
	if strings.HasPrefix(stored, "$2a$") || strings.HasPrefix(stored, "$2b$") {
		return bcrypt.CompareHashAndPassword([]byte(stored), []byte(plaintext)) == nil, false
	}
	// Fall back to SHA-256 hex comparison for legacy hashes (64 hex chars)
	if len(stored) == 64 {
		h := sha256.Sum256([]byte(plaintext))
		incomingHex := hex.EncodeToString(h[:])
		if subtle.ConstantTimeCompare([]byte(incomingHex), []byte(stored)) == 1 {
			return true, true
		}
		return false, false
	}
	// Fall back to direct comparison for very old plaintext keys
	if subtle.ConstantTimeCompare([]byte(plaintext), []byte(stored)) == 1 {
		return true, true
	}
	return false, false
}

// Range accepted for polling_interval, in seconds (the Settings slider's).
const (
	minPollingInterval = 15
	maxPollingInterval = 300
)

func SaveSettings(c *gin.Context) {
	fieldLogger := logger.Log.WithField("func", "SaveSettings")
	var settings types.Settings
	if err := c.ShouldBindJSON(&settings); err != nil {
		fieldLogger.WithError(err).Error("Failed to save settings")
		apiBadRequest(c, "api_invalid_settings_payload")
		return
	}
	// The polling interval paces the sensor loop: 0 would make it run
	// nonstop. Left out, it stays as it is.
	if settings.PollingInterval != "" {
		if v, err := strconv.Atoi(settings.PollingInterval); err != nil || v < minPollingInterval || v > maxPollingInterval {
			apiBadRequest(c, "api_invalid_settings_payload")
			return
		}
	}

	db := DBFromContext(c)
	store := ConfigStoreFromContext(c)

	// Generate new API key if requested
	if settings.APIKey == "generate" {
		plaintextKey := GenerateAPIKey()
		hashedKey := HashAPIKey(plaintextKey)

		// Store the hashed key in the database
		err := UpdateSetting(db, store, "api_key", hashedKey)
		if err != nil {
			fieldLogger.WithError(err).Error("Failed to save API key")
			apiInternalError(c, "api_failed_to_save_api_key")
			return
		}
		store.SetAPIKey(hashedKey)

		// Return the plaintext key only once — it cannot be retrieved again
		c.JSON(http.StatusOK, gin.H{
			"message": T(c, "api_api_key_generated"),
			"api_key": plaintextKey,
		})
		return
	}

	// saveBool persists a boolean setting as "1"/"0" and pushes the
	// matching value into the Store via the supplied setter. Replaces
	// the prev/cleanup pattern that mutated package globals directly.
	saveBool := func(key string, val bool, set func(int)) error {
		dbVal := "0"
		cfgVal := 0
		if val {
			dbVal = "1"
			cfgVal = 1
		}
		if err := UpdateSetting(db, store, key, dbVal); err != nil {
			return err
		}
		set(cfgVal)
		return nil
	}

	boolSettings := []struct {
		key string
		val bool
		set func(int)
	}{
		{"aci.enabled", settings.ACI.Enabled, store.SetACIEnabled},
		{"ec.enabled", settings.EC.Enabled, store.SetECEnabled},
		{"cannadb.enabled", settings.Cannadb.Enabled, store.SetCannadbEnabled},
		{"straincompass.enabled", settings.Straincompass.Enabled, store.SetStraincompassEnabled},
		{"guest_mode", settings.GuestMode, store.SetGuestMode},
		{"stream_grab_enabled", settings.StreamGrabEnabled, store.SetStreamGrabEnabled},
		{"api_ingest_enabled", !settings.DisableAPIIngest, store.SetAPIIngestEnabled},
		{UpdateCheckDisabledSetting, settings.DisableUpdateCheck, func(int) {}}, // read per check, nothing to cache
	}

	for _, bs := range boolSettings {
		if err := saveBool(bs.key, bs.val, bs.set); err != nil {
			fieldLogger.WithError(err).Error("Failed to save settings")
			apiInternalError(c, "api_failed_to_save_settings")
			return
		}
	}

	if settings.PollingInterval != "" {
		if err := UpdateSetting(db, store, "polling_interval", settings.PollingInterval); err != nil {
			fieldLogger.WithError(err).Error("Failed to save settings")
			apiInternalError(c, "api_failed_to_save_settings")
			return
		}
		if v, convErr := strconv.Atoi(settings.PollingInterval); convErr == nil {
			store.SetPollingInterval(v)
		}
	}

	err := UpdateSetting(db, store, "stream_grab_interval", settings.StreamGrabInterval)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to save settings")
		apiInternalError(c, "api_failed_to_save_settings")
		return
	}
	if v, convErr := strconv.Atoi(settings.StreamGrabInterval); convErr == nil {
		store.SetStreamGrabInterval(v)
	}

	// API key is managed separately via the "generate" flow.
	// Only update if a non-empty value is explicitly provided (backward compat).
	if settings.APIKey != "" {
		apiKeyToStore := settings.APIKey
		// Hash plaintext keys; skip if already a bcrypt hash or legacy SHA-256 hex digest.
		isBcrypt := strings.HasPrefix(settings.APIKey, "$2a$") || strings.HasPrefix(settings.APIKey, "$2b$")
		isSHA256 := len(settings.APIKey) == 64
		if !isBcrypt && !isSHA256 {
			apiKeyToStore = HashAPIKey(settings.APIKey)
		}
		err = UpdateSetting(db, store, "api_key", apiKeyToStore)
		if err != nil {
			fieldLogger.WithError(err).Error("Failed to save API key")
			apiInternalError(c, "api_failed_to_save_api_key")
			return
		}
		store.SetAPIKey(apiKeyToStore)
	}

	err = UpdateSetting(db, store, "sensor_retention_days", settings.SensorRetentionDays)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to save sensor retention setting")
		apiInternalError(c, "api_failed_to_save_settings")
		return
	}
	if v, convErr := strconv.Atoi(settings.SensorRetentionDays); convErr == nil {
		store.SetSensorRetention(v)
	}

	err = UpdateSetting(db, store, "log_level", settings.LogLevel)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to save log level setting")
		apiInternalError(c, "api_failed_to_save_settings")
		return
	}
	store.SetLogLevel(settings.LogLevel)
	logger.SetLevel(settings.LogLevel)

	if settings.MaxBackupSizeMB != "" {
		if mb, convErr := strconv.Atoi(settings.MaxBackupSizeMB); convErr == nil && mb >= MinBackupSizeMB {
			err = UpdateSetting(db, store, "max_backup_size_mb", settings.MaxBackupSizeMB)
			if err != nil {
				fieldLogger.WithError(err).Error("Failed to save max backup size setting")
				apiInternalError(c, "api_failed_to_save_settings")
				return
			}
			store.SetMaxBackupSize(int64(mb) * 1024 * 1024)
		}
	}

	// CannaDB base-URL override — always persist (empty = use the default
	// api.cannadb.net endpoint baked into the client).
	err = UpdateSetting(db, store, "cannadb.base_url", settings.Cannadb.BaseURL)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to save CannaDB base URL setting")
		apiInternalError(c, "api_failed_to_save_settings")
		return
	}
	store.SetCannadbBaseURL(settings.Cannadb.BaseURL)

	// StrainCompass base-URL override — always persist (empty = use the
	// default straincompass.com/api/ endpoint baked into the client).
	err = UpdateSetting(db, store, "straincompass.base_url", settings.Straincompass.BaseURL)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to save StrainCompass base URL setting")
		apiInternalError(c, "api_failed_to_save_settings")
		return
	}
	store.SetStraincompassBaseURL(settings.Straincompass.BaseURL)

	// StrainCompass API key is optional (keyless access is a valid mode).
	// Only update if a non-empty value is explicitly provided, so leaving
	// the field blank on save doesn't clear an existing key.
	if settings.Straincompass.APIKey != "" {
		err = UpdateSetting(db, store, "straincompass.api_key", settings.Straincompass.APIKey)
		if err != nil {
			fieldLogger.WithError(err).Error("Failed to save StrainCompass API key")
			apiInternalError(c, "api_failed_to_save_settings")
			return
		}
		store.SetStraincompassAPIKey(settings.Straincompass.APIKey)
	}

	// Home Assistant: only when the save includes it. The address is kept as
	// typed (Test connection explains a bad one); a blank token keeps the
	// stored one, like the StrainCompass API key.
	if ha := settings.HomeAssistant; ha != nil {
		if err := saveBool("homeassistant.enabled", ha.Enabled, store.SetHAEnabled); err != nil {
			fieldLogger.WithError(err).Error("Failed to save Home Assistant setting")
			apiInternalError(c, "api_failed_to_save_settings")
			return
		}
		haURL := strings.TrimSpace(ha.URL)
		if err := utils.ValidateStringLength("homeassistant.url", haURL, utils.MaxNameLength); err != nil {
			apiBadRequest(c, err.Error())
			return
		}
		if err := UpdateSetting(db, store, "homeassistant.url", haURL); err != nil {
			fieldLogger.WithError(err).Error("Failed to save Home Assistant address")
			apiInternalError(c, "api_failed_to_save_settings")
			return
		}
		if tok := strings.TrimSpace(ha.Token); tok != "" {
			if len(tok) > maxHATokenLength {
				apiBadRequest(c, "api_invalid_input")
				return
			}
			if err := UpdateSetting(db, store, "homeassistant.token", tok); err != nil {
				fieldLogger.Error("Failed to save Home Assistant token")
				apiInternalError(c, "api_failed_to_save_settings")
				return
			}
			store.ClearIntegrationError(homeassistant.Source)
		}
	}

	if vs := settings.Vivosun; vs != nil {
		if err := saveBool("vivosun.enabled", vs.Enabled, store.SetVSEnabled); err != nil {
			fieldLogger.WithError(err).Error("Failed to save Vivosun setting")
			apiInternalError(c, "api_failed_to_save_settings")
			return
		}
	}

	// Timezone setting — always persist (empty = system default)
	err = UpdateSetting(db, store, "timezone", settings.Timezone)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to save timezone setting")
		apiInternalError(c, "api_failed_to_save_settings")
		return
	}
	store.SetTimezone(settings.Timezone)
	// Capture shadow metadata for future UTC migration
	if settings.Timezone != "" {
		captureTimezoneMetadata(db, store, settings.Timezone)
	}

	// Measurement units: only when sent, so an older form can't reset it.
	if settings.Units != "" {
		units := utils.NormalizeUnits(settings.Units)
		if err = UpdateSetting(db, store, "units", units); err != nil {
			fieldLogger.WithError(err).Error("Failed to save units setting")
			apiInternalError(c, "api_failed_to_save_settings")
			return
		}
		store.SetUnits(units)
	}

	//Load Settings
	LoadSettings(db, store)

	apiOK(c, "api_settings_saved")
}

// UpdateSetting persists a key-value setting to the settings table and
// reloads the in-memory Store from DB so handlers see the new value
// immediately. The store argument is required when callers expect the
// reload behavior; main.go's first-boot bootstrap path passes the
// engine's Store, and SaveSettings does the same.
func UpdateSetting(db *sql.DB, store *config.Store, name string, value string) error {
	fieldLogger := logger.Log.WithField("func", "UpdateSetting")
	existId := 0
	// Query settings table and write result to console
	rows, err := db.Query("SELECT * FROM settings where name = $1", name)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to read settings")
		return err
	}
	// Iterate over rows
	for rows.Next() {
		//update existId with id of row
		var id int
		var name string
		var value string
		var create_dt string
		var update_dt string
		err = rows.Scan(&id, &name, &value, &create_dt, &update_dt)
		if err != nil {
			fieldLogger.WithError(err).Error("Failed to read settings")
			return err
		}
		existId = id
	}

	if existId == 0 {
		//Insert new setting
		_, err = db.Exec("INSERT INTO settings (name, value) VALUES ($1, $2)", name, value)
		if err != nil {
			fieldLogger.WithError(err).Error("Failed to insert setting")
			return err
		}
	} else {
		//Update existing setting
		_, err = db.Exec("UPDATE settings SET value = $1 WHERE id = $2", value, existId)
		if err != nil {
			fieldLogger.WithError(err).Error("Failed to update setting")
			return err
		}
	}

	// Reload settings if a Store was provided. Some callers (e.g. the
	// first-boot bootstrap or tests touching settings without a Store)
	// pass nil to skip the reload.
	if store != nil {
		LoadSettings(db, store)
	}

	return nil
}

func GetSettings(db *sql.DB) types.SettingsData {
	fieldLogger := logger.Log.WithField("func", "GetSettings")

	settingsData := types.SettingsData{UpdateCheck: true}

	rows, err := db.Query("SELECT * FROM settings")
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to read settings")
		return types.SettingsData{}
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var name, value, createDt, updateDt string
		err = rows.Scan(&id, &name, &value, &createDt, &updateDt)
		if err != nil {
			fieldLogger.WithError(err).Error("Failed to read settings")
			continue
		}

		switch name {
		case "aci.enabled":
			settingsData.ACI.Enabled = value == "1"
		case "ec.enabled":
			settingsData.EC.Enabled = value == "1"
		case "cannadb.enabled":
			settingsData.Cannadb.Enabled = value == "1"
		case "cannadb.base_url":
			settingsData.Cannadb.BaseURL = value
		case "straincompass.enabled":
			settingsData.Straincompass.Enabled = value == "1"
		case "straincompass.base_url":
			settingsData.Straincompass.BaseURL = value
		case "straincompass.api_key":
			// Only indicate that a key is set; never reveal the stored value.
			if value != "" {
				settingsData.Straincompass.APIKeySet = true
			}
		case "aci.token":
			if value != "" {
				settingsData.ACI.TokenSet = true
			}
		case "aci.password":
			settingsData.ACI.StaySignedIn = value != ""
		case "vivosun.enabled":
			settingsData.Vivosun.Enabled = value == "1"
		case "vivosun.access_token":
			settingsData.Vivosun.SignedIn = value != ""
		case "vivosun.password":
			settingsData.Vivosun.StaySignedIn = value != ""
		case "homeassistant.enabled":
			settingsData.HomeAssistant.Enabled = value == "1"
		case "homeassistant.url":
			settingsData.HomeAssistant.URL = value
		case "homeassistant.token":
			// Only indicate that a token is set; never reveal it.
			settingsData.HomeAssistant.TokenSet = value != ""
		case "polling_interval":
			settingsData.PollingInterval, _ = strconv.Atoi(value)
		case "guest_mode":
			settingsData.GuestMode = value == "1"
		case UpdateCheckDisabledSetting:
			settingsData.UpdateCheck = value != "1"
		case "stream_grab_enabled":
			settingsData.StreamGrabEnabled = value == "1"
		case "stream_grab_interval":
			iValue, err := strconv.Atoi(value)
			if err != nil {
				iValue = DefaultStreamGrabIntervalMs
			}
			settingsData.StreamGrabInterval = iValue
		case "api_key":
			// Only indicate that a key is set; never reveal the stored hash
			if value != "" {
				settingsData.APIKey = "********"
			}
		case "api_ingest_enabled":
			settingsData.APIIngestEnabled = value == "1"
		case "sensor_retention_days":
			settingsData.SensorRetentionDays, _ = strconv.Atoi(value)
		case "log_level":
			settingsData.LogLevel = value
		case "max_backup_size_mb":
			settingsData.MaxBackupSizeMB, _ = strconv.Atoi(value)
		case "timezone":
			settingsData.Timezone = value
		case "units":
			settingsData.Units = utils.NormalizeUnits(value)
		default:
			fieldLogger.WithField("name", name).Debug("Unrecognised setting skipped")
		}
	}

	return settingsData
}
func AddZoneHandler(c *gin.Context) {
	fieldLogger := logger.Log.WithField("func", "AddZoneHandler")
	var zone struct {
		Name string `json:"zone_name"`
	}
	if err := c.ShouldBindJSON(&zone); err != nil {
		fieldLogger.WithError(err).Error("Failed to add zone")
		apiBadRequest(c, "api_invalid_payload")
		return
	}
	if err := utils.ValidateRequiredString("zone_name", zone.Name, utils.MaxNameLength); err != nil {
		apiBadRequest(c, err.Error())
		return
	}

	// Add zone to database
	db := DBFromContext(c)

	// Insert new zone and return new id
	var id int
	err := db.QueryRow("INSERT INTO zones (name) VALUES ($1) RETURNING id", zone.Name).Scan(&id)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to add zone")
		apiInternalError(c, "api_failed_to_add_zone")
		return
	}
	//Add the new zone to the config
	ConfigStoreFromContext(c).AppendZone(types.Zone{ID: uint(id), Name: zone.Name})

	c.JSON(http.StatusCreated, gin.H{"id": id})
}

func GetMetricsHandler(c *gin.Context) {
	c.JSON(http.StatusOK, ConfigStoreFromContext(c).Metrics())
}

func AddMetricHandler(c *gin.Context) {
	fieldLogger := logger.Log.WithField("func", "AddMetricHandler")
	var metric struct {
		Name string `json:"metric_name"`
		Unit string `json:"metric_unit"`
	}

	if err := c.ShouldBindJSON(&metric); err != nil {
		fieldLogger.WithError(err).Error("Failed to add metric")
		apiBadRequest(c, "api_invalid_payload")
		return
	}
	if err := utils.ValidateRequiredString("metric_name", metric.Name, utils.MaxNameLength); err != nil {
		apiBadRequest(c, err.Error())
		return
	}
	if err := utils.ValidateStringLength("metric_unit", metric.Unit, utils.MaxUnitLength); err != nil {
		apiBadRequest(c, err.Error())
		return
	}

	// metric name of "Height" is reserved
	// if metric.Name == "Height" {
	// 	fieldLogger.Error("Failed to add metric")
	// 	c.JSON(http.StatusBadRequest, gin.H{"error": "This metric name is reserved and can't be added."})
	// 	return
	// }
	// No reserved metric names; treat like other metrics

	// Add metric to database
	db := DBFromContext(c)
	// Insert new metric and return new id
	var id int
	err := db.QueryRow("INSERT INTO metric (name, unit) VALUES ($1, $2) RETURNING id", metric.Name, metric.Unit).Scan(&id)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to add metric")
		apiInternalError(c, "api_failed_to_add_metric")
		return
	}
	ConfigStoreFromContext(c).AppendMetric(types.Metric{ID: id, Name: metric.Name, Unit: metric.Unit})

	c.JSON(http.StatusCreated, gin.H{"id": id})
}

type activityMetricInput struct {
	MetricID int  `json:"metric_id"`
	Required bool `json:"required"`
}

// normalizeActivityMetrics takes a list of activityMetricInput and returns a normalized list where each metric ID appears only once with the required flag set to true if any of the inputs for that metric ID had required set to true
func normalizeActivityMetrics(metrics []activityMetricInput) []activityMetricInput {
	normalizedMetrics := make(map[int]bool)
	for _, metric := range metrics {
		if metric.MetricID <= 0 {
			continue
		}
		if metric.Required {
			normalizedMetrics[metric.MetricID] = true
		} else if _, exists := normalizedMetrics[metric.MetricID]; !exists {
			normalizedMetrics[metric.MetricID] = false
		}
	}

	output := make([]activityMetricInput, 0, len(normalizedMetrics))
	for metricID, required := range normalizedMetrics {
		output = append(output, activityMetricInput{
			MetricID: metricID,
			Required: required,
		})
	}

	return output
}

func saveActivityMetricLinks(tx *sql.Tx, activityID int, metrics []activityMetricInput) error {
	// Delete existing links for this activity
	if _, err := tx.Exec("DELETE FROM activity_metric WHERE activity_id = $1", activityID); err != nil {
		return err
	}

	normalizedMetrics := normalizeActivityMetrics(metrics)
	if len(normalizedMetrics) == 0 {
		return nil
	}

	// Bulk insert all links in a single statement
	valueClauses := make([]string, len(normalizedMetrics))
	insertArgs := make([]any, 0, len(normalizedMetrics)*3)
	for i, m := range normalizedMetrics {
		base := i * 3
		valueClauses[i] = fmt.Sprintf("($%d, $%d, $%d)", base+1, base+2, base+3)
		insertArgs = append(insertArgs, activityID, m.MetricID, m.Required)
	}
	_, err := tx.Exec(
		fmt.Sprintf("INSERT INTO activity_metric (activity_id, metric_id, required) VALUES %s", strings.Join(valueClauses, ",")),
		insertArgs...,
	)
	return err
}

// ActivityIcons are the Font Awesome icons offered for activity types in
// Settings (shown in the Plant page notebook); the handlers accept only
// these. ActivityColors are the offered swatches (any #rrggbb is accepted).
var ActivityIcons = []string{
	"fa-droplet", "fa-flask", "fa-note-sticky", "fa-ruler", "fa-hand", "fa-scissors",
	"fa-seedling", "fa-leaf", "fa-bug", "fa-spray-can", "fa-temperature-half", "fa-sun",
	"fa-fan", "fa-bucket", "fa-faucet-drip", "fa-shower", "fa-vial", "fa-mortar-pestle",
	"fa-scale-balanced", "fa-wind", "fa-recycle", "fa-eye", "fa-camera", "fa-tag",
	"fa-trowel",
}

var ActivityColors = []string{
	"#2f80ed", "#0ea5e9", "#27ae60", "#16a34a", "#ca8a04", "#e67e22",
	"#e11d48", "#9b59b6", "#92400e", "#64748b",
}

const (
	defaultActivityIcon  = "fa-tag"
	defaultActivityColor = "#64748b"
)

var hexColorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func validActivityLook(icon, color string) bool {
	known := false
	for _, i := range ActivityIcons {
		known = known || i == icon
	}
	return known && hexColorRe.MatchString(color)
}

// reservedActivityName reports whether name is one of the built-in activity
// types ("Water", "Feed", "Note", "Height"), which no other type may use.
func reservedActivityName(name string) bool {
	name = strings.TrimSpace(name)
	for _, r := range []string{"Water", "Feed", "Note", "Height"} {
		if strings.EqualFold(name, r) {
			return true
		}
	}
	return false
}

func AddActivityHandler(c *gin.Context) {
	fieldLogger := logger.Log.WithField("func", "AddActivityHandler")
	var activity struct {
		Name       string                `json:"activity_name"`
		IsWatering bool                  `json:"is_watering"`
		IsFeeding  bool                  `json:"is_feeding"`
		Icon       string                `json:"icon"`
		Color      string                `json:"color"`
		Metrics    []activityMetricInput `json:"activity_metrics"`
	}
	if err := c.ShouldBindJSON(&activity); err != nil {
		fieldLogger.WithError(err).Error("Failed to add activity")
		apiBadRequest(c, "api_invalid_payload")
		return
	}
	if err := utils.ValidateRequiredString("activity_name", activity.Name, utils.MaxNameLength); err != nil {
		apiBadRequest(c, err.Error())
		return
	}

	if reservedActivityName(activity.Name) {
		fieldLogger.Error("Failed to add activity")
		apiBadRequest(c, "api_activity_name_reserved")
		return
	}

	if activity.Icon == "" {
		activity.Icon = defaultActivityIcon
	}
	if activity.Color == "" {
		activity.Color = defaultActivityColor
	}
	if !validActivityLook(activity.Icon, activity.Color) {
		apiBadRequest(c, "api_invalid_payload")
		return
	}

	// Add activity to database
	db := DBFromContext(c)
	tx, err := db.Begin()
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to start activity create transaction")
		apiInternalError(c, "api_failed_to_start_tx")
		return
	}
	defer tx.Rollback()

	// Insert new activity and return new id
	var id int
	err = tx.QueryRow(`
		INSERT INTO activity (name, is_watering, is_feeding, icon, color)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`, activity.Name, activity.IsWatering, activity.IsFeeding, activity.Icon, activity.Color).Scan(&id)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to add activity")
		apiInternalError(c, "api_failed_to_add_activity")
		return
	}

	if err := saveActivityMetricLinks(tx, id, activity.Metrics); err != nil {
		fieldLogger.WithError(err).Error("Failed to save activity metrics")
		apiInternalError(c, "api_failed_to_add_activity")
		return
	}

	if err := tx.Commit(); err != nil {
		fieldLogger.WithError(err).Error("Failed to commit activity create transaction")
		apiInternalError(c, "api_failed_to_add_activity")
		return
	}

	ConfigStoreFromContext(c).SetActivities(GetActivities(db))

	c.JSON(http.StatusCreated, gin.H{"id": id})
}

// UpdateZoneHandler saves the Edit zone window: name, light schedule,
// light check sensor, the plant whose stage the zone follows, and the
// climate sensors. Sensors must be in this zone and the plant must be too.
// Route: PUT /zones/:id
func UpdateZoneHandler(c *gin.Context) {
	fieldLogger := logger.Log.WithField("func", "UpdateZoneHandler")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		apiBadRequest(c, "api_invalid_payload")
		return
	}
	var zone struct {
		Name                string           `json:"zone_name"`
		LeafTempOffset      *float64         `json:"leaf_temp_offset"`
		VPDTempSensorID     *int             `json:"vpd_temp_sensor_id"`
		VPDHumiditySensorID *int             `json:"vpd_humidity_sensor_id"`
		VPDSource           *string          `json:"vpd_source"`
		VPDSensorID         *int             `json:"vpd_sensor_id"`
		LightSchedule       climate.Schedule `json:"light_schedule"`
		LightSensorID       *int             `json:"light_sensor_id"`
		LightOnAbove        *float64         `json:"light_on_above"`
		StagePlantID        *int             `json:"stage_plant_id"`
		// Recording: false stops saving the zone's sensor readings, true
		// starts again; left out = unchanged.
		Recording *bool `json:"recording"`
	}
	if err := c.ShouldBindJSON(&zone); err != nil {
		fieldLogger.WithError(err).Error("Failed to update zone")
		apiBadRequest(c, "api_invalid_payload")
		return
	}
	if err := utils.ValidateRequiredString("zone_name", zone.Name, utils.MaxNameLength); err != nil {
		apiBadRequest(c, err.Error())
		return
	}
	// Older callers send only a leaf offset: that meant a calculated VPD.
	source := ""
	if zone.VPDSource != nil {
		source = *zone.VPDSource
	} else if zone.LeafTempOffset != nil {
		source = "calc"
	}
	if source != "" && source != "sensor" && source != "calc" {
		apiBadRequest(c, "api_invalid_payload")
		return
	}
	if source != "calc" {
		zone.LeafTempOffset = nil // the derived VPD sensor stops updating
	} else if *zone.LeafTempOffset < -20 || *zone.LeafTempOffset > 20 {
		apiBadRequest(c, "api_invalid_payload")
		return
	}
	if source != "sensor" {
		zone.VPDSensorID = nil
	}
	if zone.LightOnAbove != nil && (math.IsNaN(*zone.LightOnAbove) || math.Abs(*zone.LightOnAbove) > 1e6) {
		apiBadRequest(c, "api_invalid_payload")
		return
	}
	var schedule sql.NullString
	if zone.LightSchedule != nil {
		for stage, t := range zone.LightSchedule {
			_, ok1 := climate.ParseClock(t[0])
			_, ok2 := climate.ParseClock(t[1])
			if !ok1 || !ok2 || (stage != climate.Seedling && stage != climate.Veg && stage != climate.Flower) {
				apiBadRequest(c, "api_zone_bad_schedule")
				return
			}
		}
		b, _ := json.Marshal(zone.LightSchedule)
		schedule = sql.NullString{String: string(b), Valid: true}
	} else {
		zone.LightSensorID = nil // the light check compares with a schedule
	}

	db := DBFromContext(c)
	for _, sid := range []*int{zone.VPDTempSensorID, zone.VPDHumiditySensorID, zone.VPDSensorID, zone.LightSensorID} {
		if sid == nil {
			continue
		}
		var n int
		if err := db.QueryRow("SELECT COUNT(*) FROM sensors WHERE id = $1 AND zone_id = $2", *sid, id).Scan(&n); err != nil || n == 0 {
			apiBadRequest(c, "api_zone_sensor_not_here")
			return
		}
	}
	if zone.StagePlantID != nil {
		var n int
		if err := db.QueryRow("SELECT COUNT(*) FROM plant WHERE id = $1 AND zone_id = $2", *zone.StagePlantID, id).Scan(&n); err != nil || n == 0 {
			apiBadRequest(c, "api_zone_plant_not_here")
			return
		}
	}

	var vpdSource sql.NullString
	if source != "" {
		vpdSource = sql.NullString{String: source, Valid: true}
	}
	res, err := db.Exec(`UPDATE zones SET name = $1, leaf_temp_offset = $2, vpd_temp_sensor_id = $3, vpd_humidity_sensor_id = $4,
		vpd_source = $5, vpd_sensor_id = $6, light_schedule = $7, light_sensor_id = $8, light_on_above = $9, stage_plant_id = $10
		WHERE id = $11`,
		zone.Name, zone.LeafTempOffset, zone.VPDTempSensorID, zone.VPDHumiditySensorID,
		vpdSource, zone.VPDSensorID, schedule, zone.LightSensorID, zone.LightOnAbove, zone.StagePlantID, id,
	)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to update zone")
		apiInternalError(c, "api_failed_to_update_zone")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		apiError(c, http.StatusNotFound, "api_zone_not_found")
		return
	}
	if zone.Recording != nil {
		if err := setZoneRecording(db, id, *zone.Recording); err != nil {
			fieldLogger.WithError(err).Error("Failed to update zone recording")
			apiInternalError(c, "api_failed_to_update_zone")
			return
		}
	}

	// A calculated VPD needs its derived sensor row.
	if source == "calc" {
		idStr := strconv.Itoa(id)
		if _, sErr := findOrCreateSensor(db, "VPD (Zone "+idStr+")", "derived", idStr, "VPD", &id, "kPa"); sErr != nil {
			fieldLogger.WithError(sErr).Warn("Failed to ensure derived VPD sensor for zone")
		}
	}

	ConfigStoreFromContext(c).SetZones(GetZones(db))

	apiOK(c, "api_zone_updated")
}

func UpdateMetricHandler(c *gin.Context) {
	fieldLogger := logger.Log.WithField("func", "UpdateMetricHandler")
	id := c.Param("id")
	var metric struct {
		Name string `json:"metric_name"`
		Unit string `json:"metric_unit"`
	}
	if err := c.ShouldBindJSON(&metric); err != nil {
		fieldLogger.WithError(err).Error("Failed to update metric")
		apiBadRequest(c, "api_invalid_payload")
		return
	}
	if err := utils.ValidateRequiredString("metric_name", metric.Name, utils.MaxNameLength); err != nil {
		apiBadRequest(c, err.Error())
		return
	}
	if err := utils.ValidateStringLength("metric_unit", metric.Unit, utils.MaxUnitLength); err != nil {
		apiBadRequest(c, err.Error())
		return
	}

	// Update metric in database
	db := DBFromContext(c)

	// A locked (built-in) metric keeps its name; its unit can change.
	var lock bool
	var name string
	err := db.QueryRow("SELECT name, COALESCE(lock, FALSE) FROM metric WHERE id = $1", id).Scan(&name, &lock)
	if errors.Is(err, sql.ErrNoRows) {
		apiNotFound(c, "api_metric_not_found")
		return
	}
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to update metric")
		apiInternalError(c, "api_failed_to_update_metric")
		return
	}
	if lock && metric.Name != name {
		apiBadRequest(c, "api_metric_locked")
		return
	}

	// Update metric in database
	_, err = db.Exec("UPDATE metric SET name = $1, unit = $2 WHERE id = $3", metric.Name, metric.Unit, id)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to update metric")
		apiInternalError(c, "api_failed_to_update_metric")
		return
	}

	//Reload Config
	ConfigStoreFromContext(c).SetMetrics(GetMetrics(db))

	apiOK(c, "api_metric_updated")
}

func UpdateActivityHandler(c *gin.Context) {
	fieldLogger := logger.Log.WithField("func", "UpdateActivityHandler")
	id := c.Param("id")
	activityID, err := strconv.Atoi(id)
	if err != nil || activityID <= 0 {
		apiBadRequest(c, "api_invalid_payload")
		return
	}
	var activity struct {
		Name       string                `json:"activity_name"`
		IsWatering bool                  `json:"is_watering"`
		IsFeeding  bool                  `json:"is_feeding"`
		Icon       string                `json:"icon"`
		Color      string                `json:"color"`
		Metrics    []activityMetricInput `json:"activity_metrics"`
	}
	if err := c.ShouldBindJSON(&activity); err != nil {
		fieldLogger.WithError(err).Error("Failed to update activity")
		apiBadRequest(c, "api_invalid_payload")
		return
	}
	if err := utils.ValidateRequiredString("activity_name", activity.Name, utils.MaxNameLength); err != nil {
		apiBadRequest(c, err.Error())
		return
	}

	// Icon and color are optional on update (empty = keep the current one).
	if (activity.Icon != "" && !validActivityLook(activity.Icon, defaultActivityColor)) ||
		(activity.Color != "" && !validActivityLook(defaultActivityIcon, activity.Color)) {
		apiBadRequest(c, "api_invalid_payload")
		return
	}

	// Update activity in database
	db := DBFromContext(c)
	tx, err := db.Begin()
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to start activity update transaction")
		apiInternalError(c, "api_failed_to_start_tx")
		return
	}
	defer tx.Rollback()

	// A locked (built-in) type keeps its name and watering/feeding flags;
	// its look and measurements can change. Other types can't take a
	// built-in name.
	var cur struct {
		name                  string
		isWatering, isFeeding bool
		lock                  bool
	}
	err = tx.QueryRow("SELECT name, is_watering, is_feeding, COALESCE(lock, FALSE) FROM activity WHERE id = $1", id).
		Scan(&cur.name, &cur.isWatering, &cur.isFeeding, &cur.lock)
	if errors.Is(err, sql.ErrNoRows) {
		apiNotFound(c, "api_activity_not_found")
		return
	}
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to read activity")
		apiInternalError(c, "api_failed_to_update_activity")
		return
	}
	if cur.lock {
		if activity.Name != cur.name || activity.IsWatering != cur.isWatering || activity.IsFeeding != cur.isFeeding {
			apiBadRequest(c, "api_activity_locked")
			return
		}
	} else if reservedActivityName(activity.Name) {
		apiBadRequest(c, "api_activity_name_reserved_rename")
		return
	}

	// Perform the update
	_, err = tx.Exec(`
		UPDATE activity
		SET name = $1, is_watering = $2, is_feeding = $3,
		    icon = COALESCE(NULLIF($5, ''), icon), color = COALESCE(NULLIF($6, ''), color)
		WHERE id = $4`, activity.Name, activity.IsWatering, activity.IsFeeding, id, activity.Icon, activity.Color)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to update activity")
		apiInternalError(c, "api_failed_to_update_activity")
		return
	}

	if err := saveActivityMetricLinks(tx, activityID, activity.Metrics); err != nil {
		fieldLogger.WithError(err).Error("Failed to update activity metrics")
		apiInternalError(c, "api_failed_to_update_activity")
		return
	}

	if err := tx.Commit(); err != nil {
		fieldLogger.WithError(err).Error("Failed to commit activity update transaction")
		apiInternalError(c, "api_failed_to_commit_tx")
		return
	}

	//Reload Config
	ConfigStoreFromContext(c).SetActivities(GetActivities(db))

	apiOK(c, "api_activity_updated")
}
func DeleteZoneHandler(c *gin.Context) {
	fieldLogger := logger.Log.WithField("func", "DeleteZoneHandler")
	id := c.Param("id")

	db := DBFromContext(c)

	// A zone that still holds plants, sensors or cameras can't be deleted:
	// it used to delete them all, with their whole history, behind a single
	// confirm. They can be moved to another zone first.
	var plants, sensors, streams int
	err := db.QueryRow(`SELECT
		(SELECT COUNT(*) FROM plant WHERE zone_id = $1),
		(SELECT COUNT(*) FROM sensors WHERE zone_id = $1),
		(SELECT COUNT(*) FROM streams WHERE zone_id = $1)`, id).Scan(&plants, &sensors, &streams)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to count the zone's plants, sensors and streams")
		apiInternalError(c, "api_failed_to_delete_zone")
		return
	}
	if plants+sensors+streams > 0 {
		msg := strings.NewReplacer(
			"{plants}", strconv.Itoa(plants),
			"{sensors}", strconv.Itoa(sensors),
			"{cameras}", strconv.Itoa(streams),
		).Replace(T(c, "api_zone_in_use"))
		c.JSON(http.StatusConflict, gin.H{
			"error":        msg,
			"plant_count":  plants,
			"sensor_count": sensors,
			"stream_count": streams,
		})
		return
	}

	_, err = db.Exec("DELETE FROM zones WHERE id = $1", id)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to delete zone")
		apiInternalError(c, "api_failed_to_delete_zone")
		return
	}

	//Reload Config
	ConfigStoreFromContext(c).SetZones(GetZones(db))

	apiOK(c, "api_zone_deleted")
}

func DeleteMetricHandler(c *gin.Context) {
	fieldLogger := logger.Log.WithField("func", "DeleteMetricHandler")
	id := c.Param("id")

	// Delete metric from database
	db := DBFromContext(c)
	tx, err := db.Begin()
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to start metric delete transaction")
		apiInternalError(c, "api_failed_to_start_tx")
		return
	}
	defer tx.Rollback()

	// Check if metric exists and lock = TRUE
	var lock bool
	err = tx.QueryRow("SELECT lock FROM metric WHERE id = $1", id).Scan(&lock)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to delete metric")
		apiInternalError(c, "api_failed_to_delete_metric")
		return
	}
	if lock {
		fieldLogger.Error("Unable to delete a locked metric")
		apiBadRequest(c, "api_metric_cannot_delete")
		return
	}

	// Delete any links to activities
	_, err = tx.Exec("DELETE FROM activity_metric WHERE metric_id = $1", id)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to delete activity metric links")
		apiInternalError(c, "api_failed_to_delete_metric")
		return
	}

	// Delete any measurements associated with this metric
	_, err = tx.Exec("DELETE FROM plant_measurements WHERE metric_id = $1", id)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to delete measurements")
		apiInternalError(c, "api_failed_to_delete_measurements")
		return
	}

	// Delete metric from database
	_, err = tx.Exec("DELETE FROM metric WHERE id = $1", id)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to delete metric")
		apiInternalError(c, "api_failed_to_delete_metric")
		return
	}

	if err := tx.Commit(); err != nil {
		fieldLogger.WithError(err).Error("Failed to commit metric delete transaction")
		apiInternalError(c, "api_failed_to_commit_tx")
		return
	}

	//Reload Config
	ConfigStoreFromContext(c).SetMetrics(GetMetrics(db))

	apiOK(c, "api_metric_deleted")
}

func DeleteActivityHandler(c *gin.Context) {
	fieldLogger := logger.Log.WithField("func", "DeleteActivityHandler")
	id := c.Param("id")

	// Delete activity from database
	db := DBFromContext(c)
	tx, err := db.Begin()
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to start activity delete transaction")
		apiInternalError(c, "api_failed_to_start_tx")
		return
	}
	defer tx.Rollback()

	// Built-in types can't be deleted (like locked metrics).
	var lock bool
	err = tx.QueryRow("SELECT COALESCE(lock, FALSE) FROM activity WHERE id = $1", id).Scan(&lock)
	if errors.Is(err, sql.ErrNoRows) {
		apiNotFound(c, "api_activity_not_found")
		return
	}
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to read activity")
		apiInternalError(c, "api_failed_to_delete_activity")
		return
	}
	if lock {
		apiBadRequest(c, "api_activity_cannot_delete")
		return
	}

	// Delete any plant_activities associated with this activity
	_, err = tx.Exec("DELETE FROM plant_activity WHERE activity_id = $1", id)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to delete plant_activities")
		apiInternalError(c, "api_failed_to_delete_plant_activities")
		return
	}

	_, err = tx.Exec("DELETE FROM activity_metric WHERE activity_id = $1", id)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to delete activity metric links")
		apiInternalError(c, "api_failed_to_delete_plant_activities")
		return
	}

	// Delete activity from database
	_, err = tx.Exec("DELETE FROM activity WHERE id = $1", id)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to delete activity")
		apiInternalError(c, "api_failed_to_delete_activity")
		return
	}

	if err := tx.Commit(); err != nil {
		fieldLogger.WithError(err).Error("Failed to commit activity delete transaction")
		apiInternalError(c, "api_failed_to_commit_tx")
		return
	}

	//Reload Config
	ConfigStoreFromContext(c).SetActivities(GetActivities(db))

	apiOK(c, "api_activity_deleted")
}

func GetSetting(db *sql.DB, name string) (string, error) {
	fieldLogger := logger.Log.WithField("func", "GetSetting")

	var value string
	err := db.QueryRow("SELECT value FROM settings WHERE name = $1", name).Scan(&value)
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			fieldLogger.WithField("name", name).Debug("Setting not found")
			return "", nil
		} else {
			fieldLogger.WithError(err).Error("Failed to read setting")
			return "", err
		}
	}

	return value, nil
}
func UploadLogo(c *gin.Context) {
	fieldLogger := logger.Log.WithField("func", "UploadLogo")
	// Parse the multipart form data
	err := c.Request.ParseMultipartForm(MaxMultipartFormSize) // Limit to 10 MB
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to parse form data")
		apiBadRequest(c, "api_failed_to_parse_form")
		return
	}

	// Retrieve the file from the "logo" field
	fileHeader, err := c.FormFile("logo")
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to retrieve file")
		apiBadRequest(c, "api_failed_to_retrieve_file")
		return
	}

	// Open the uploaded file
	file, err := fileHeader.Open()
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to open file")
		apiInternalError(c, "api_failed_to_open_file")
		return
	}
	defer file.Close()

	// Validate MIME type
	sniff := make([]byte, 512)
	n, _ := file.Read(sniff)
	mimeType := http.DetectContentType(sniff[:n])
	allowedMIME := map[string]bool{"image/jpeg": true, "image/png": true, "image/gif": true, "image/webp": true}
	if !allowedMIME[mimeType] {
		fieldLogger.WithField("mimeType", mimeType).Warn("Rejected logo upload with disallowed MIME type")
		apiBadRequest(c, "api_invalid_file_type")
		return
	}
	if _, err = file.Seek(0, io.SeekStart); err != nil {
		fieldLogger.WithError(err).Error("Failed to seek logo file")
		apiInternalError(c, "api_failed_to_process_file")
		return
	}

	// Generate a unique file path under the per-engine upload root.
	timestamp := time.Now().UnixNano()
	fileName := fmt.Sprintf("logo_image_%d%s", timestamp, filepath.Ext(fileHeader.Filename))
	savePath := filepath.Join(UploadDirFromContext(c), "logos", fileName)

	// Create the uploads/logos directory if it doesn't exist
	err = os.MkdirAll(filepath.Dir(savePath), os.ModePerm)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to create directory")
		apiInternalError(c, "api_failed_to_create_directory")
		return
	}

	// Save the logo without its hidden metadata (location, camera, ...).
	body, err := io.ReadAll(file)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to read logo file")
		apiInternalError(c, "api_failed_to_process_file")
		return
	}
	if body, err = utils.StripImageMetadata(body); err != nil {
		fieldLogger.WithError(err).Warn("Rejected logo that isn't a readable image")
		apiBadRequest(c, "api_invalid_file_type")
		return
	}
	if err = os.WriteFile(savePath, body, 0o644); err != nil {
		fieldLogger.WithError(err).Error("Failed to save file")
		apiInternalError(c, "api_failed_to_save_file")
		return
	}

	// Update the database with the new logo path
	db := DBFromContext(c)
	err = UpdateSetting(db, ConfigStoreFromContext(c), "logo_image", fileName)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to update logo setting")
		apiInternalError(c, "api_failed_to_update_logo")
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": T(c, "api_logo_uploaded"), "path": savePath})
}

func LoadEcDevices(db *sql.DB) ([]string, error) {
	fieldLogger := logger.Log.WithField("func", "LoadEcDevices")
	var ecDevices []string

	//Iterate over sensors table, looking for distinct device with type ecowitt
	rows, err := db.Query("SELECT DISTINCT device FROM sensors WHERE source = 'ecowitt'")
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to read sensors")
		return ecDevices, err
	}
	//build a list of devices to scan

	for rows.Next() {
		var device string
		err = rows.Scan(&device)
		if err != nil {
			fieldLogger.WithError(err).Error("Failed to read sensors")
			return ecDevices, err
		}
		ecDevices = append(ecDevices, device)
	}

	return ecDevices, nil
}

// LoadOrCreateSessionSecret returns the key that signs login cookies when
// BUDMINDER_SESSION_SECRET isn't set: made once (32 random bytes, hex) and
// kept in the settings table, so people stay logged in across restarts.
// The database is the one place every setup keeps (SQLite file or
// PostgreSQL), and anyone who can read it can already read everything else.
// Backups and the database download leave it out (secretSettings).
func LoadOrCreateSessionSecret(db *sql.DB) ([]byte, error) {
	saved, err := GetSetting(db, "session_secret")
	if err != nil {
		return nil, err
	}
	if len(saved) >= 32 {
		return []byte(saved), nil
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return nil, err
	}
	secret := hex.EncodeToString(raw)
	if err := UpdateSetting(db, nil, "session_secret", secret); err != nil {
		return nil, err
	}
	return []byte(secret), nil
}

func ExistsSetting(db *sql.DB, s string) (bool, error) {
	fieldLogger := logger.Log.WithField("func", "ExistsSetting")

	var value string
	err := db.QueryRow("SELECT value FROM settings WHERE name = $1", s).Scan(&value)
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			return false, nil
		} else {
			fieldLogger.WithError(err).Error("Failed to read setting")
			return false, err
		}
	}

	return true, nil

}

// directUpdateSetting persists a key-value setting WITHOUT calling LoadSettings.
// Use this inside LoadSettings itself to avoid infinite recursion.
func directUpdateSetting(db *sql.DB, name string, value string) error {
	fieldLogger := logger.Log.WithField("func", "directUpdateSetting")
	existId := 0
	rows, err := db.Query("SELECT id FROM settings WHERE name = $1", name)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to read settings")
		return err
	}
	defer rows.Close()
	for rows.Next() {
		err = rows.Scan(&existId)
		if err != nil {
			fieldLogger.WithError(err).Error("Failed to read settings")
			return err
		}
	}

	if existId == 0 {
		_, err = db.Exec("INSERT INTO settings (name, value) VALUES ($1, $2)", name, value)
		if err != nil {
			fieldLogger.WithError(err).Error("Failed to insert setting")
		}
	} else {
		_, err = db.Exec("UPDATE settings SET value = $1 WHERE id = $2", value, existId)
		if err != nil {
			fieldLogger.WithError(err).Error("Failed to update setting")
		}
	}
	return err
}

// captureTimezoneMetadata records shadow metadata about the timezone state
// of the installation. This data will be used in a future release to inform
// automated data migration when we normalise all timestamps to UTC.
func captureTimezoneMetadata(db *sql.DB, store *config.Store, userTZ string) {
	fieldLogger := logger.Log.WithField("func", "captureTimezoneMetadata")

	// tz_system: the Go process's system timezone (from TZ env or OS)
	sysTZ := time.Now().Location().String()
	if err := UpdateSetting(db, store, "tz_system", sysTZ); err != nil {
		fieldLogger.WithError(err).Error("Failed to save tz_system")
	}

	// tz_database: query the DB engine's idea of current time
	dbTZ := ""
	row := db.QueryRow("SELECT CURRENT_TIMESTAMP")
	var dbTime string
	if err := row.Scan(&dbTime); err == nil {
		dbTZ = dbTime
	} else {
		fieldLogger.WithError(err).Warn("Failed to query DB timestamp")
	}
	if err := UpdateSetting(db, store, "tz_database", dbTZ); err != nil {
		fieldLogger.WithError(err).Error("Failed to save tz_database")
	}

	// tz_user: what the user selected in the UI
	if err := UpdateSetting(db, store, "tz_user", userTZ); err != nil {
		fieldLogger.WithError(err).Error("Failed to save tz_user")
	}

	// tz_snapshot_at: when this snapshot was taken (server wall-clock)
	snapshot := time.Now().Format(time.RFC3339)
	if err := UpdateSetting(db, store, "tz_snapshot_at", snapshot); err != nil {
		fieldLogger.WithError(err).Error("Failed to save tz_snapshot_at")
	}
}

// LoadSettings refreshes the supplied *config.Store from the settings
// table. It takes the *sql.DB and *config.Store explicitly so tests
// (and the in-process harness) construct one Store per engine and the
// production path threads the engine's Store through the same code.
func LoadSettings(db *sql.DB, store *config.Store) {
	fieldLogger := logger.Log.WithField("func", "LoadSettings")

	if db == nil {
		fieldLogger.Error("LoadSettings called with nil DB")
		return
	}
	if store == nil {
		fieldLogger.Error("LoadSettings called with nil Store")
		return
	}

	var err error
	strPollingInterval, err := GetSetting(db, "polling_interval")
	if err == nil {
		if iPollingInterval, err := strconv.Atoi(strPollingInterval); err == nil {
			store.SetPollingInterval(iPollingInterval)
		}
	}

	strACIEnabled, err := GetSetting(db, "aci.enabled")
	if err == nil {
		if iACIEnabled, err := strconv.Atoi(strACIEnabled); err == nil {
			store.SetACIEnabled(iACIEnabled)
		}
	}

	strECEnabled, err := GetSetting(db, "ec.enabled")
	if err == nil {
		if iECEnabled, err := strconv.Atoi(strECEnabled); err == nil {
			store.SetECEnabled(iECEnabled)
		}
	}

	strACIToken, err := GetSetting(db, "aci.token")
	if err == nil {
		store.SetACIToken(strACIToken)
	}

	strECDevices, err := LoadEcDevices(db)
	if err == nil {
		store.SetECDevices(strECDevices)
	}

	strGuestMode, err := GetSetting(db, "guest_mode")
	if err == nil {
		if iGuestMode, err := strconv.Atoi(strGuestMode); err == nil {
			store.SetGuestMode(iGuestMode)
		}
	}

	strStreamGrabEnabled, err := GetSetting(db, "stream_grab_enabled")
	if err == nil {
		if iStreamGrabEnabled, err := strconv.Atoi(strStreamGrabEnabled); err == nil {
			store.SetStreamGrabEnabled(iStreamGrabEnabled)
		}
	}

	strStreamGrabInterval, err := GetSetting(db, "stream_grab_interval")
	if err == nil {
		if iStreamGrabInterval, err := strconv.Atoi(strStreamGrabInterval); err == nil {
			store.SetStreamGrabInterval(iStreamGrabInterval)
		}
	}

	strAPIKey, err := GetSetting(db, "api_key")
	if err == nil {
		fieldLogger.Debug("API key setting loaded")

		store.SetAPIKey(strAPIKey)
	} else {
		// Log out error
		fieldLogger.WithError(err).Error("Failed to get API key setting")
	}

	strSensorRetention, err := GetSetting(db, "sensor_retention_days")
	if err == nil {
		if iSensorRetention, err := strconv.Atoi(strSensorRetention); err == nil {
			store.SetSensorRetention(iSensorRetention)
		}
	}

	strLogLevel, err := GetSetting(db, "log_level")
	if err == nil && strLogLevel != "" {
		store.SetLogLevel(strLogLevel)
		logger.SetLevel(strLogLevel)
	}

	strMaxBackupSize, err := GetSetting(db, "max_backup_size_mb")
	if err == nil {
		if mb, err := strconv.Atoi(strMaxBackupSize); err == nil && mb >= MinBackupSizeMB {
			store.SetMaxBackupSize(int64(mb) * 1024 * 1024)
		}
	}

	strTimezone, err := GetSetting(db, "timezone")
	if err == nil && strTimezone != "" {
		store.SetTimezone(strTimezone)
	}

	if strUnits, err := GetSetting(db, "units"); err == nil && strUnits != "" {
		store.SetUnits(utils.NormalizeUnits(strUnits))
	}

	loadPhotoSettings(db, store)

	strCannadbEnabled, err := GetSetting(db, "cannadb.enabled")
	if err == nil {
		if iCannadbEnabled, err := strconv.Atoi(strCannadbEnabled); err == nil {
			store.SetCannadbEnabled(iCannadbEnabled)
		}
	}

	strCannadbBaseURL, err := GetSetting(db, "cannadb.base_url")
	if err == nil {
		store.SetCannadbBaseURL(strCannadbBaseURL)
	}

	strSCEnabled, err := GetSetting(db, "straincompass.enabled")
	if err == nil {
		if iSCEnabled, err := strconv.Atoi(strSCEnabled); err == nil {
			store.SetStraincompassEnabled(iSCEnabled)
		}
	}

	strSCBaseURL, err := GetSetting(db, "straincompass.base_url")
	if err == nil {
		store.SetStraincompassBaseURL(strSCBaseURL)
	}

	strSCAPIKey, err := GetSetting(db, "straincompass.api_key")
	if err == nil {
		store.SetStraincompassAPIKey(strSCAPIKey)
	}

	strHAEnabled, err := GetSetting(db, "homeassistant.enabled")
	if err == nil {
		if iHAEnabled, err := strconv.Atoi(strHAEnabled); err == nil {
			store.SetHAEnabled(iHAEnabled)
		}
	}
	if strHAURL, err := GetSetting(db, "homeassistant.url"); err == nil {
		store.SetHAURL(strHAURL)
	}
	if strHAToken, err := GetSetting(db, "homeassistant.token"); err == nil {
		store.SetHAToken(strHAToken)
	}

	if v, err := GetSetting(db, "vivosun.enabled"); err == nil {
		if i, err := strconv.Atoi(v); err == nil {
			store.SetVSEnabled(i)
		}
	}
	// Missing rows (never signed in) read as "": not signed in.
	access, _ := GetSetting(db, "vivosun.access_token")
	login, _ := GetSetting(db, "vivosun.login_token")
	store.SetVSTokens(access, login)

	// On first boot after the timezone migration, capture a baseline snapshot
	// of the system timezone state even before the user touches settings.
	// IMPORTANT: use directUpdateSetting here, NOT UpdateSetting, to avoid
	// infinite recursion (UpdateSetting calls LoadSettings).
	strSnapshot, snapshotErr := GetSetting(db, "tz_snapshot_at")
	if snapshotErr == nil && strSnapshot == "" {
		sysTZ := time.Now().Location().String()
		_ = directUpdateSetting(db, "tz_system", sysTZ)
		dbTZ := ""
		row := db.QueryRow("SELECT CURRENT_TIMESTAMP")
		var dbTime string
		if err := row.Scan(&dbTime); err == nil {
			dbTZ = dbTime
		}
		_ = directUpdateSetting(db, "tz_database", dbTZ)
		_ = directUpdateSetting(db, "tz_snapshot_at", time.Now().Format(time.RFC3339))
		fieldLogger.Info("Captured initial timezone metadata snapshot")
	}

	store.SetActivities(GetActivities(db))
	store.SetMetrics(GetMetrics(db))
	if err := EnsureClimateTargets(db); err != nil {
		fieldLogger.WithError(err).Warn("Failed to fill climate targets")
	}
	store.SetStatuses(GetStatuses(db))
	store.SetZones(GetZones(db))
	store.SetStrains(GetStrains(db))
	store.SetBreeders(GetBreeders(db))
	store.SetStreams(GetStreams(db))
}

// Breeder CRUD handlers have been moved to strain.go
// Stream CRUD handlers have been moved to stream.go

func GetLogs(c *gin.Context) {
	fieldLogger := logger.Log.WithField("func", "GetLogs")

	linesParam := c.DefaultQuery("lines", strconv.Itoa(DefaultLogLines))
	n, err := strconv.Atoi(linesParam)
	if err != nil || n < MinLogLines {
		n = DefaultLogLines
	}
	if n > MaxLogLines {
		n = MaxLogLines
	}

	fileParam := c.DefaultQuery("file", "app")
	logsDir := LogsDirFromContext(c)
	var logPath string
	switch fileParam {
	case "access":
		logPath = filepath.Join(logsDir, "access.log")
	default:
		logPath = filepath.Join(logsDir, "app.log")
	}

	data, err := os.ReadFile(logPath)
	if err != nil {
		fieldLogger.WithError(err).Error("Failed to read log file")
		apiInternalError(c, "api_failed_to_read_log_file")
		return
	}

	lines := strings.Split(string(data), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}

	c.JSON(http.StatusOK, gin.H{
		"lines": strings.Join(lines, "\n"),
		"total": len(lines),
	})
}

func DownloadLogs(c *gin.Context) {
	fieldLogger := logger.Log.WithField("func", "DownloadLogs")

	fileParam := c.DefaultQuery("file", "app")
	logsDir := LogsDirFromContext(c)
	var filePath, fileName string
	switch fileParam {
	case "access":
		filePath = filepath.Join(logsDir, "access.log")
		fileName = "access.log"
	default:
		filePath = filepath.Join(logsDir, "app.log")
		fileName = "app.log"
	}

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		fieldLogger.WithError(err).Error("Log file not found")
		apiNotFound(c, "api_log_file_not_found")
		return
	}

	c.Header("Content-Disposition", "attachment; filename="+fileName)
	c.Header("Content-Type", "text/plain")
	c.File(filePath)
}

// DeleteStreamByID has been moved to stream.go
