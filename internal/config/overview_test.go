package config

import (
	"errors"
	"testing"
)

// validSource is one good [[source]] block, so the overview tests only see
// the errors of the section they are about.
const validSource = `
[[source]]
type  = "gitrepo"
name  = "team"
paths = ["/work"]
`

func TestOverviewWeather(t *testing.T) {
	cfg, err := Load(writeConfig(t, validSource+`
[weather]
place     = "Berlin"
latitude  = 52.52
longitude = 13.41
`))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	want := Weather{Place: "Berlin", Latitude: 52.52, Longitude: 13.41}
	if cfg.Weather == nil || *cfg.Weather != want {
		t.Errorf("Weather = %+v, want %+v", cfg.Weather, want)
	}
}

func TestOverviewWeatherMissing(t *testing.T) {
	cfg, err := Load(writeConfig(t, validSource))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Weather != nil {
		t.Errorf("Weather = %+v, want nil when there is no [weather]", cfg.Weather)
	}
}

func TestOverviewErrors(t *testing.T) {
	tests := []struct {
		name string
		toml string
		want []error
	}{
		{
			name: "latitude too high",
			toml: "[weather]\nlatitude = 200\nlongitude = 13.41\n",
			want: []error{ErrLatitude},
		},
		{
			name: "longitude too low",
			toml: "[weather]\nlatitude = 52.52\nlongitude = -181\n",
			want: []error{ErrLongitude},
		},
		{
			name: "both wrong",
			toml: "[weather]\nlatitude = -91\nlongitude = 181\n",
			want: []error{ErrLatitude, ErrLongitude},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(writeConfig(t, validSource+tt.toml))
			if err == nil {
				t.Fatal("got no error, want one")
			}
			for _, want := range tt.want {
				if !errors.Is(err, want) {
					t.Errorf("err = %v\nwant it to contain %q", err, want)
				}
			}
		})
	}
}

func TestOverviewActivity(t *testing.T) {
	cfg, err := Load(writeConfig(t, validSource+"[activity]\nauthor = \"jovana\"\n"))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Activity == nil || cfg.Activity.Author != "jovana" {
		t.Errorf("Activity = %+v, want author jovana", cfg.Activity)
	}

	_, err = Load(writeConfig(t, validSource+"[activity]\nauthor = \"  \"\n"))
	if !errors.Is(err, ErrAuthor) {
		t.Errorf("err = %v, want it to contain %q", err, ErrAuthor)
	}
}
