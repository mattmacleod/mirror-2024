package config

import "testing"

func TestInvalidSettingsUseDefaults(t *testing.T) {
	for _, value := range []string{"nonsense", `[{"title": "No code"}]`, `[{"title":"A","line":"b","stationCode":"c","direction":"up"}]`} {
		t.Setenv("STATIONS", value)
		t.Setenv("LATITUDE", "nonsense")
		LoadConfigsFromEnv()

		if got := Stations(); len(got) != 2 || got[1].Line != "suffragette" {
			t.Errorf("STATIONS=%s: got %+v", value, got)
		}
		if latitude, longitude := Coordinates(); latitude != 51.5508 || longitude != 0.0237 {
			t.Errorf("got %v, %v", latitude, longitude)
		}
	}
}

func TestSettingsFromEnvironment(t *testing.T) {
	t.Setenv("STATIONS", `[{"title":"A","line":"b","stationCode":"c"}]`)
	t.Setenv("LATITUDE", "55.9")
	t.Setenv("LONGITUDE", "-3.2")
	LoadConfigsFromEnv()

	if got := Stations(); len(got) != 1 || got[0] != (Station{Title: "A", Line: "b", StationCode: "c"}) {
		t.Errorf("got %+v", got)
	}
	if latitude, longitude := Coordinates(); latitude != 55.9 || longitude != -3.2 {
		t.Errorf("got %v, %v", latitude, longitude)
	}
}
