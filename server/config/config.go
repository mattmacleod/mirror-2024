package config

import (
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

var defaultConfig = map[string]interface{}{
	"PORT": "8888",
	"ENV":  "debug",

	// These can be changed for each mirror
	"LATITUDE":  "51.5508",
	"LONGITUDE": "0.0237",
	"STATIONS": `[
		{"title": "Forest Gate via Stratford", "line": "elizabeth", "stationCode": "910GFRSTGT", "direction": "outbound"},
		{"title": "Wanstead Park", "line": "suffragette", "stationCode": "910GWNSTDPK"}
	]`,
}

// Station is a station to show train times for.
type Station struct {
	Title       string `json:"title"`
	Line        string `json:"line"`
	StationCode string `json:"stationCode"`

	// Direction is "inbound", "outbound", or empty for both.
	Direction string `json:"direction,omitempty"`
}

// LoadConfigsFromDefault function sets the default configuration in Viper.
func LoadConfigsFromDefault() {
	for key, value := range defaultConfig {
		viper.SetDefault(key, value)
	}
}

// LoadConfigsFromEnv function first loads the default configuration and then
// overrides it with values from the environment. It also logs the final
// configuration to the log.
func LoadConfigsFromEnv() {
	// Load the default configuration.
	LoadConfigsFromDefault()

	// Load the environment variables.
	viper.AutomaticEnv()

	// Dump the application configuration to the log.
	slog.Info("loaded application configuration")
	keys := viper.AllKeys()
	sort.Strings(keys)
	for _, key := range keys {
		slog.Info("configuration", "key", strings.ToUpper(key), "value", viper.GetString(key))
	}

	// Set the Gin release mode. This is a global setting that affects the
	// behavior of the Gin framework. We set it here because we want to
	// avoid raising warnings about it in the log.
	gin.SetMode(Env())
}

// LogLevel returns level of logging. We explicitly use an environment
// variable, because we want to configure the logging system before
// we handle the rest of our configuration using Viper.
func LogLevel() slog.Level {
	switch os.Getenv("LOG_LEVEL") {
	case "debug":
		return slog.LevelDebug
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// Port returns the port that the application should listen on for incoming
// HTTP requests.
func Port() string {
	return viper.GetString("PORT")
}

// Env returns the execution environment of the application. Can be "debug",
// "release", or "test".
func Env() string {
	return viper.GetString("ENV")
}

// Stations returns the stations to show. Mistakes in the configuration are
// logged and the defaults used, so that the mirror still works.
func Stations() []Station {
	stations, err := parseStations(viper.GetString("STATIONS"))
	if err != nil {
		slog.Error("ignoring invalid STATIONS", "error", err)
		stations, _ = parseStations(defaultConfig["STATIONS"].(string))
	}
	return stations
}

func parseStations(value string) ([]Station, error) {
	stations := []Station{}
	if err := json.Unmarshal([]byte(value), &stations); err != nil {
		return nil, err
	}
	for _, s := range stations {
		if s.Title == "" || s.Line == "" || s.StationCode == "" {
			return nil, errors.New("each station needs a title, line and stationCode")
		}
		if s.Direction != "" && s.Direction != "inbound" && s.Direction != "outbound" {
			return nil, errors.New("direction must be inbound or outbound")
		}
	}
	return stations, nil
}

// Coordinates returns the latitude and longitude to show the weather for.
func Coordinates() (latitude, longitude float64) {
	latitude, latErr := strconv.ParseFloat(viper.GetString("LATITUDE"), 64)
	longitude, lonErr := strconv.ParseFloat(viper.GetString("LONGITUDE"), 64)
	if err := errors.Join(latErr, lonErr); err != nil {
		slog.Error("ignoring invalid LATITUDE or LONGITUDE", "error", err)
		latitude, _ = strconv.ParseFloat(defaultConfig["LATITUDE"].(string), 64)
		longitude, _ = strconv.ParseFloat(defaultConfig["LONGITUDE"].(string), 64)
	}
	return latitude, longitude
}

// CalendarURL returns the URL of a published iCalendar feed to show on the
// mirror. The calendar is disabled if this is empty.
//
// Anyone with the URL can read the calendar, so it is deliberately not in
// defaultConfig, because everything there is logged at startup.
func CalendarURL() string {
	return strings.TrimSpace(viper.GetString("CALENDAR_URL"))
}
