package main

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

// clockMsg is sent at the start of every minute with the current time.
type clockMsg time.Time

// tickClock returns a command that sends a clockMsg at the start of the next
// minute. tea.Every lines up with the wall clock, so the date changes right
// at midnight.
func tickClock() tea.Cmd {
	return tea.Every(time.Minute, func(t time.Time) tea.Msg {
		return clockMsg(t)
	})
}

// calendarTitle returns the calendar card's title: the month, in lower case.
func calendarTitle(now time.Time) string {
	return strings.ToLower(now.Month().String())
}

// calendarBody returns the month of now as a grid with weeks starting on
// Monday: the ISO week and year, a row of weekday names, and one row per
// week. Today is drawn on the accent, weekends are muted.
func calendarBody(now time.Time) string {
	year, week := now.ISOWeek()
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	days := first.AddDate(0, 1, -1).Day() // the day before the 1st of next month

	// Weekday counts from Sunday = 0. Shifting by 6 makes Monday 0, so this
	// is how many empty cells come before the 1st.
	offset := (int(first.Weekday()) + 6) % 7

	var b strings.Builder
	b.WriteString(mutedStyle.Render(fmt.Sprintf("week %d · %d", week, year)) + "\n")
	b.WriteString(mutedStyle.Render("mo tu we th fr sa su") + "\n")
	b.WriteString(strings.Repeat("   ", offset))

	for day := 1; day <= days; day++ {
		column := (offset + day - 1) % 7
		cell := fmt.Sprintf("%2d", day)

		switch {
		case day == now.Day():
			cell = activeTabStyle.Padding(0).Render(cell)
		case column >= 5:
			cell = mutedStyle.Render(cell)
		default:
			cell = textStyle.Render(cell)
		}
		b.WriteString(cell)

		switch {
		case day == days: // nothing after the last day, or the card gets an empty line
		case column == 6:
			b.WriteString("\n")
		default:
			b.WriteString(" ")
		}
	}

	return b.String()
}
