package main

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

func TestCalendarBody(t *testing.T) {
	tests := []struct {
		name      string
		now       time.Time
		firstLine string // the first row of days, without colours
		weeks     int    // rows of days
	}{
		{"starts on a tuesday", time.Date(2026, time.December, 1, 9, 0, 0, 0, time.UTC), "    1  2  3  4  5  6", 5},
		{"starts on a monday", time.Date(2027, time.February, 10, 9, 0, 0, 0, time.UTC), " 1  2  3  4  5  6  7", 4},
		{"starts on a sunday", time.Date(2026, time.November, 30, 9, 0, 0, 0, time.UTC), "                   1", 6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines := strings.Split(calendarBody(tt.now), "\n")
			plain := ansi.Strip(lines[2]) // the colour codes removed
			if plain != tt.firstLine {
				t.Errorf("first week = %q, want %q", plain, tt.firstLine)
			}
			if weeks := len(lines) - 2; weeks != tt.weeks {
				t.Errorf("weeks = %d, want %d", weeks, tt.weeks)
			}
		})
	}
}
