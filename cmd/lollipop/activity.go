package main

import (
	"context"
	"fmt"
	"image/color"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/kidkafka9/lollipop/internal/source/gitrepo"
)

// activityMonths is how far back the activity grid counts commits.
const activityMonths = 6

// activityShades are the grid's colours from no commits to the most, blended
// from the cursor row's grey to the accent.
var activityShades = lipgloss.Blend1D(5, colorSurface, colorAccent)

// activityState is what the activity card shows.
type activityState struct {
	loaded   bool
	perDay   map[string]int // commits per day, keyed by "2006-01-02"
	total    int
	touched  int     // repos with at least one commit
	problems []error // repos git log failed in; shown in the status line
}

// activityMsg carries the commits found in every repo.
type activityMsg struct {
	perDay   map[string]int
	total    int
	touched  int
	problems []error
}

// loadActivity returns a command that counts author's commits per day in
// every repo at paths, since activityMonths before now. It reads the repos in
// parallel, at most maxGitReads at a time, the same way loadSource does.
func loadActivity(paths []string, author string, now time.Time) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		since := now.AddDate(0, -activityMonths, 0)
		results := make([][]time.Time, len(paths))
		errs := make([]error, len(paths))
		limit := make(chan struct{}, maxGitReads)

		// Each goroutine writes only its own slot, so they need no lock.
		var wg sync.WaitGroup
		for i, path := range paths {
			wg.Go(func() {
				limit <- struct{}{}
				defer func() { <-limit }()
				results[i], errs[i] = gitrepo.Commits(ctx, path, author, since)
			})
		}
		wg.Wait()

		msg := activityMsg{perDay: make(map[string]int)}
		for i, times := range results {
			if errs[i] != nil {
				msg.problems = append(msg.problems, errs[i])
				continue
			}
			if len(times) > 0 {
				msg.touched++
			}
			for _, t := range times {
				msg.perDay[t.Format(time.DateOnly)]++
				msg.total++
			}
		}
		return msg
	}
}

// repoPaths returns the folder of every repo of every source.
func (m model) repoPaths() []string {
	var paths []string
	for _, row := range m.allRepos() {
		paths = append(paths, row.repo.Path)
	}
	return paths
}

// activityBody returns the activity card's body, width columns wide: the
// totals as three tiles, then a grid with one row per weekday and one column
// per week, ending with this week on the right, and the months below it. A
// wider card shows more weeks.
func (m model) activityBody(width int) string {
	a := m.activity
	switch {
	case m.cfg.Activity == nil:
		return mutedStyle.Render("not configured: add [activity] to the config")
	case !a.loaded:
		return mutedStyle.Render("counting commits…")
	}

	lines := statTiles(width,
		stat{fmt.Sprint(a.total), "commits", textStyle},
		stat{plural(streak(a.perDay, m.now), "day"), "streak", keyStyle},
		stat{fmt.Sprint(a.touched), "repos", offMainStyle},
	)
	lines = append(lines, "")
	lines = append(lines, activityGrid(a.perDay, m.now, width)...)
	return strings.Join(lines, "\n")
}

// stat is one of the activity card's numbers: the value, what it counts and
// the value's colour.
type stat struct {
	value, label string
	style        lipgloss.Style
}

// statTiles returns stats as tiles side by side, width columns wide in all:
// the value on the first line, what it counts below.
func statTiles(width int, stats ...stat) []string {
	const gap = 1
	tileWidth := max((width-gap*(len(stats)-1))/len(stats), 1)

	// Like the weather's day tiles, every part gets the background itself.
	on := func(s lipgloss.Style) lipgloss.Style { return s.Background(colorSurface) }
	tile := on(lipgloss.NewStyle()).Width(tileWidth).Padding(0, 1)

	tiles := make([]string, 0, 2*len(stats))
	for i, s := range stats {
		if i > 0 {
			tiles = append(tiles, strings.Repeat(" ", gap))
		}
		tiles = append(tiles, tile.Render(on(s.style).Bold(true).Render(s.value)+"\n"+on(mutedStyle).Render(s.label)))
	}
	return strings.Split(lipgloss.JoinHorizontal(lipgloss.Top, tiles...), "\n")
}

// activityGrid returns the commit grid width columns wide: seven rows, Monday
// at the top, one "■ " per day, and a line with the months under it. The
// last column is this week, which stops at today.
func activityGrid(perDay map[string]int, now time.Time, width int) []string {
	weeks := max(width/2, 1)

	// The grid starts on the Monday weeks-1 weeks before this week's Monday.
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	monday := today.AddDate(0, 0, -((int(today.Weekday()) + 6) % 7))
	start := monday.AddDate(0, 0, -7*(weeks-1))

	rows := make([]string, 0, 8)
	for day := range 7 {
		var b strings.Builder
		for week := range weeks {
			date := start.AddDate(0, 0, week*7+day)
			if date.After(today) {
				break
			}
			count := perDay[date.Format(time.DateOnly)]
			b.WriteString(lipgloss.NewStyle().Foreground(shade(count)).Render("■") + " ")
		}
		rows = append(rows, b.String())
	}

	return append(rows, monthLine(start, weeks, width))
}

// monthLine returns the line under the grid: each month's name, in lower
// case, under the first week that starts in it, and the shades from none to
// the most at the right end when there is room.
func monthLine(start time.Time, weeks, width int) string {
	var legend strings.Builder
	for _, c := range activityShades {
		legend.WriteString(lipgloss.NewStyle().Foreground(c).Render("■"))
	}
	legendWidth := len(activityShades) + 1 // the squares and a space before them
	room := width
	if width >= 30 {
		room = width - legendWidth
	}

	// Each week is two columns. A name goes where its week starts, if it
	// doesn't run into the name before it or into the legend.
	line := []rune(strings.Repeat(" ", room))
	free := 0 // the first column a name may use
	for week := 1; week < weeks; week++ {
		first := start.AddDate(0, 0, week*7)
		if first.Month() == first.AddDate(0, 0, -7).Month() {
			continue
		}
		name := []rune(strings.ToLower(first.Format("Jan")))
		col := week * 2
		if col < free || col+len(name) > room {
			continue
		}
		copy(line[col:], name)
		free = col + len(name) + 1
	}

	months := mutedStyle.Render(strings.TrimRight(string(line), " "))
	if room == width {
		return months
	}
	return spread(months, legend.String(), width)
}

// shade returns the colour for a day with count commits: the grey for none,
// then brighter for 1–2, 3–5, 6–9 and 10 or more.
func shade(count int) color.Color {
	switch {
	case count == 0:
		return activityShades[0]
	case count <= 2:
		return activityShades[1]
	case count <= 5:
		return activityShades[2]
	case count <= 9:
		return activityShades[3]
	default:
		return activityShades[4]
	}
}

// streak returns how many days in a row, ending today, have at least one
// commit. A day without commits so far doesn't break it until it's over, so
// the streak counts back from yesterday when today has none yet.
func streak(perDay map[string]int, now time.Time) int {
	day := now
	if perDay[day.Format(time.DateOnly)] == 0 {
		day = day.AddDate(0, 0, -1)
	}

	n := 0
	for perDay[day.Format(time.DateOnly)] > 0 {
		n++
		day = day.AddDate(0, 0, -1)
	}
	return n
}

// plural returns n and the word, with an s unless n is 1: "1 day", "9 days".
func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}
