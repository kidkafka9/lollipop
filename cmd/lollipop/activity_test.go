package main

import (
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
)

func TestStreak(t *testing.T) {
	now := time.Date(2026, time.December, 10, 15, 0, 0, 0, time.UTC)
	tests := []struct {
		name   string
		perDay map[string]int
		want   int
	}{
		{"no commits", map[string]int{}, 0},
		{"today and the two days before", map[string]int{"2026-12-10": 1, "2026-12-09": 4, "2026-12-08": 2, "2026-12-06": 1}, 3},
		{"none yet today", map[string]int{"2026-12-09": 1, "2026-12-08": 1}, 2},
		{"gap yesterday", map[string]int{"2026-12-10": 1, "2026-12-08": 1}, 1},
		{"across a month", map[string]int{"2026-12-01": 1, "2026-11-30": 1, "2026-12-10": 1, "2026-12-09": 1}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := streak(tt.perDay, now); got != tt.want {
				t.Errorf("streak() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestShade(t *testing.T) {
	tests := map[int]int{0: 0, 1: 1, 2: 1, 3: 2, 5: 2, 6: 3, 9: 3, 10: 4, 40: 4}
	for count, want := range tests {
		if got := shade(count); got != activityShades[want] {
			t.Errorf("shade(%d) = shade %v, want activityShades[%d]", count, got, want)
		}
	}
}

// TestActivityGrid checks the grid's shape: seven day rows and the month
// line, no line wider than the card, and this week stopping at today.
func TestActivityGrid(t *testing.T) {
	// A Wednesday: this week's column has Monday to Wednesday only.
	now := time.Date(2026, time.December, 9, 15, 0, 0, 0, time.UTC)
	perDay := map[string]int{"2026-12-09": 3, "2026-12-01": 12}

	for _, width := range []int{10, 40, 56, 120} {
		lines := activityGrid(perDay, now, width)
		if len(lines) != 8 {
			t.Fatalf("width %d: got %d lines, want 7 days and the months", width, len(lines))
		}
		for i, line := range lines {
			if w := lipgloss.Width(line); w > width {
				t.Errorf("width %d: line %d is %d wide", width, i, w)
			}
		}

		weeks := width / 2
		monday := strings.Count(lines[0], "■")
		thursday := strings.Count(lines[3], "■")
		if monday != weeks || thursday != weeks-1 {
			t.Errorf("width %d: Monday has %d squares and Thursday %d, want %d and %d", width, monday, thursday, weeks, weeks-1)
		}
	}
}

func TestPlural(t *testing.T) {
	if got := plural(1, "day"); got != "1 day" {
		t.Errorf("plural(1) = %q", got)
	}
	if got := plural(9, "day"); got != "9 days" {
		t.Errorf("plural(9) = %q", got)
	}
}
