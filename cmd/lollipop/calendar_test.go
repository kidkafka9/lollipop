package main

import (
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestCalendarGrid(t *testing.T) {
	tests := []struct {
		name      string
		now       time.Time
		firstLine string // the first week, without colours, with 4-wide cells
		weeks     int    // rows of days
	}{
		{"starts on a tuesday", time.Date(2026, time.December, 1, 9, 0, 0, 0, time.UTC), " 49       1   2   3   4   5   6 ", 5},
		{"starts on a monday", time.Date(2027, time.February, 10, 9, 0, 0, 0, time.UTC), "  5   1   2   3   4   5   6   7 ", 4},
		{"starts on a sunday", time.Date(2026, time.November, 30, 9, 0, 0, 0, time.UTC), " 44                           1 ", 6},
		{"week 53 at new year", time.Date(2027, time.January, 1, 9, 0, 0, 0, time.UTC), " 53                   1   2   3 ", 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines := calendarGrid(tt.now, 4, true)
			plain := ansi.Strip(lines[1]) // lines[0] is the weekday names
			if plain != tt.firstLine {
				t.Errorf("first week = %q, want %q", plain, tt.firstLine)
			}
			if weeks := len(lines) - 1; weeks != tt.weeks {
				t.Errorf("weeks = %d, want %d", weeks, tt.weeks)
			}
		})
	}
}

func TestCalendarGridWithoutWeeks(t *testing.T) {
	now := time.Date(2026, time.December, 1, 9, 0, 0, 0, time.UTC)
	lines := calendarGrid(now, 3, false)
	if got, want := ansi.Strip(lines[0]), "mo tu we th fr sa su "; got != want {
		t.Errorf("names = %q, want %q", got, want)
	}
	if got, want := ansi.Strip(lines[1]), "    1  2  3  4  5  6 "; got != want {
		t.Errorf("first week = %q, want %q", got, want)
	}
}

func TestParticlesNeverCoverText(t *testing.T) {
	now := time.Date(2026, time.December, 2, 9, 0, 0, 0, time.UTC)
	plain := strings.Split(ansi.Strip(calendarBody(now, 0, 42, 11)), "\n")

	for _, s := range []season{winter, spring, summer, autumn} {
		for frame := range 100 {
			body := lipgloss.Place(42, 11, lipgloss.Center, lipgloss.Center, strings.Join(plain, "\n"))
			got := strings.Split(ansi.Strip(withParticles(body, s, frame, 42, 11)), "\n")
			for y, line := range plain {
				want := []rune(line)
				have := []rune(got[y])
				for x, r := range want {
					if r != ' ' && (x >= len(have) || have[x] != r) {
						t.Fatalf("season %d frame %d: %q at %d,%d was covered", s, frame, r, x, y)
					}
				}
			}
		}
	}
}
