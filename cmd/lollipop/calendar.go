package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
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

// calendarBody returns the calendar card's body, centred in an area width
// columns wide and height lines tall: today's weekday and the year, the
// month's grid, and a bar showing how much of the year has passed. When there
// is room, an empty line separates the grid from the lines above and below.
// The season's particles drift through the empty space; frame says how far
// they have moved.
func calendarBody(now time.Time, frame, width, height int) string {
	// Eight columns (the week and seven days), each 3 to 6 wide. When even
	// 3-wide columns don't fit, the week column goes.
	columns := 8
	if width < columns*3 {
		columns = 7
	}
	cell := min(max(width/columns, 3), 6)
	grid := calendarGrid(now, cell, columns == 8)

	// The header and the bar line up with the numbers: they start where the
	// first number starts and end one column before the grid does.
	start := max(cell-3, 0)
	inner := columns*cell - start - 1
	today := titleStyle.Render(strings.ToLower(now.Weekday().String()) + " " + strconv.Itoa(now.Day()))
	header := spread(today, mutedStyle.Render(strconv.Itoa(now.Year())), inner)
	indent := strings.Repeat(" ", start)

	lines := []string{indent + header}
	gap := height > len(grid)+3 // room for an empty line above and below the grid
	if gap {
		lines = append(lines, "")
	}
	lines = append(lines, grid...)
	if gap {
		lines = append(lines, "")
	}
	lines = append(lines, indent+yearBar(now, inner))

	body := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, strings.Join(lines, "\n"))
	return withParticles(body, seasonOf(now.Month()), frame, width, height)
}

// calendarGrid returns the month of now as lines of cells, each cell columns
// wide: a row of weekday names, then one row per week starting on Monday.
// With withWeeks, each row starts with its ISO week number, the current one
// in the accent. Today is a chip on the accent; weekends are muted.
func calendarGrid(now time.Time, cell int, withWeeks bool) []string {
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	days := first.AddDate(0, 1, -1).Day() // the day before the 1st of next month

	// Weekday counts from Sunday = 0. Shifting by 6 makes Monday 0, so this
	// is how many empty cells come before the 1st.
	offset := (int(first.Weekday()) + 6) % 7
	weeks := (offset + days + 6) / 7
	_, thisWeek := now.ISOWeek()

	var names string
	if withWeeks {
		names = chip("wk", mutedStyle, cell)
	}
	for _, name := range []string{"mo", "tu", "we", "th", "fr", "sa", "su"} {
		names += chip(name, mutedStyle, cell)
	}
	lines := []string{names}

	for row := range weeks {
		// The Monday of this row; time.Date and AddDate handle days before the 1st.
		_, week := first.AddDate(0, 0, row*7-offset).ISOWeek()
		weekStyle := lipgloss.NewStyle().Foreground(colorBorder)
		if week == thisWeek {
			weekStyle = keyStyle
		}
		var line string
		if withWeeks {
			line = chip(fmt.Sprintf("%2d", week), weekStyle, cell)
		}

		for column := range 7 {
			day := row*7 + column - offset + 1
			switch {
			case day < 1 || day > days:
				line += strings.Repeat(" ", cell)
			case day == now.Day():
				line += chip(fmt.Sprintf("%2d", day), activeTabStyle.Padding(0), cell)
			case column >= 5:
				line += chip(fmt.Sprintf("%2d", day), mutedStyle, cell)
			default:
				line += chip(fmt.Sprintf("%2d", day), textStyle, cell)
			}
		}
		lines = append(lines, line)
	}

	return lines
}

// chip returns text drawn in style in a cell columns wide. From 4 columns up
// the text gets a space on each side inside the style, so on a background
// (today) it looks like a small pill, pushed to the right of the cell. In a
// 3-column cell there is no room for that, so the text comes first and one
// plain space after it.
func chip(text string, style lipgloss.Style, cell int) string {
	if cell < 4 {
		return style.Render(text) + " "
	}
	return strings.Repeat(" ", cell-4) + style.Render(" "+text+" ")
}

// yearBar returns a bar width columns wide showing how much of now's year
// has passed, followed by the percentage.
func yearBar(now time.Time, width int) string {
	total := time.Date(now.Year(), time.December, 31, 0, 0, 0, 0, now.Location()).YearDay()
	label := fmt.Sprintf(" %d%%", now.YearDay()*100/total)
	barWidth := max(width-len(label), 0)
	done := barWidth * now.YearDay() / total

	track := lipgloss.NewStyle().Foreground(colorBorder)
	return keyStyle.Render(strings.Repeat("━", done)) +
		track.Render(strings.Repeat("─", barWidth-done)) +
		mutedStyle.Render(label)
}

// spread returns left and right on one line width columns wide, with spaces
// between them.
func spread(left, right string, width int) string {
	gap := max(width-lipgloss.Width(left)-lipgloss.Width(right), 1)
	return left + strings.Repeat(" ", gap) + right
}
