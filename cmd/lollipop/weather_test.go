package main

import (
	"errors"
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/kidkafka9/lollipop/internal/config"
	"github.com/kidkafka9/lollipop/internal/source/weather"
)

func TestDegrees(t *testing.T) {
	tests := map[float64]string{12.4: "12°", -0.4: "0°", -0.6: "-1°", 0: "0°"}
	for in, want := range tests {
		if got := degrees(in); got != want {
			t.Errorf("degrees(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestAgo(t *testing.T) {
	now := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	tests := map[time.Duration]string{
		10 * time.Second: "just now",
		-time.Minute:     "just now", // fetched after the clock last ticked
		12 * time.Minute: "12 min ago",
		3 * time.Hour:    "3h ago",
	}
	for d, want := range tests {
		if got := ago(now.Add(-d), now); got != want {
			t.Errorf("ago(now - %v) = %q, want %q", d, got, want)
		}
	}
}

// testForecast returns a forecast with a day per code in codes, starting
// today, and 24 hours from 0° to 23°.
func testForecast(codes ...int) weather.Forecast {
	start := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	f := weather.Forecast{Temp: 1, Feels: -2, Wind: 7, Humidity: 94, Code: 2}
	for i := range 24 {
		f.Hours = append(f.Hours, weather.Hour{Time: start.Add(time.Duration(i) * time.Hour), Temp: float64(i)})
	}
	for i, c := range codes {
		f.Days = append(f.Days, weather.Day{Date: start.AddDate(0, 0, i), Max: 5, Min: -1, Code: c})
	}
	return f
}

// TestWeatherBodyFits checks that the weather card's chart and tiles never
// get wider than the room they're given, and that a failed fetch keeps the
// old forecast with a warning. Longer text lines are cut by the card.
func TestWeatherBodyFits(t *testing.T) {
	m := newModel(config.Config{Weather: &config.Weather{Place: "Berlin"}})
	m.weather = weatherState{loaded: true, updated: time.Now(), err: errors.New("offline")}

	forecasts := map[string]weather.Forecast{
		"full":    testForecast(0, 3, 45, 61, 73, 95),
		"no days": testForecast(),
		"empty":   {},
	}
	for name, f := range forecasts {
		for _, width := range []int{30, 60, 80, 200} {
			m.weather.forecast = f
			lines := append(hourBars(f.Hours, width), dayTiles(f.Days, width)...)
			for i, line := range lines {
				if w := lipgloss.Width(line); w > width {
					t.Errorf("%s, width %d: line %d is %d wide:\n%s", name, width, i, w, line)
				}
			}
			if body := m.weatherBody(width); !strings.Contains(body, "not updated: offline") {
				t.Errorf("%s, width %d: no warning under the old forecast", name, width)
			}
		}
	}
}

func TestHourBarsWarmestIsTallest(t *testing.T) {
	bars := hourBars(testForecast().Hours, 80)
	if len(bars) != barRows+2 {
		t.Fatalf("got %d lines, want %d (temperatures, %d bar rows, hours)", len(bars), barRows+2, barRows)
	}
	top := []rune(strings.TrimSpace(ansiStrip(bars[1])))
	if len(top) == 0 || top[len(top)-1] != '█' {
		t.Errorf("top bar row = %q, want the warmest (last) hour to reach it", ansiStrip(bars[1]))
	}
}

// ansiStrip returns s without its colour codes.
func ansiStrip(s string) string {
	var b strings.Builder
	in := false
	for _, r := range s {
		switch {
		case r == '\x1b':
			in = true
		case in && r == 'm':
			in = false
		case !in:
			b.WriteRune(r)
		}
	}
	return b.String()
}
