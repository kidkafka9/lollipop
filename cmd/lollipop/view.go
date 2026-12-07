package main

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
)

// The palette, from Charm's CharmTone colours. Each colour is named by what it
// means, not how it looks, so views never use a hex value directly.
var (
	colorAccent    = lipgloss.Color("#FF79D0") // Cheeky: selection, active tab, keys
	colorOnAccent  = lipgloss.Color("#201F26") // Pepper: text on an accent background
	colorText      = lipgloss.Color("#F7F6FB") // Salt: main text
	colorSecondary = lipgloss.Color("#BFBCC8") // Smoke: details
	colorMuted     = lipgloss.Color("#A2A0AD") // Steam: headers, hints
	colorBorder    = lipgloss.Color("#4D4C57") // Iron: unselected borders
	colorSurface   = lipgloss.Color("#2D2C36") // BBQ: the cursor row
	colorClean     = lipgloss.Color("#12C78F") // Guac: no changes
	colorChanges   = lipgloss.Color("#FF985A") // Tang: uncommitted changes
	colorSync      = lipgloss.Color("#00A4FF") // Malibu: commits to push or pull
	colorProblem   = lipgloss.Color("#FF577D") // Coral: errors
	colorOffMain   = lipgloss.Color("#F379FF") // Lilac: a branch other than main
	colorSun       = lipgloss.Color("#F5EF34") // the sun and lightning in the weather card
	colorRain      = lipgloss.Color("#00A4FF") // rain and drizzle
	colorCold      = lipgloss.Color("#8B75FF") // the coldest hour's bar; the warmest is colorAccent
)

// Styles for the whole screen, built from the palette.
var (
	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorAccent).
			Padding(0, 1)
	titleStyle     = lipgloss.NewStyle().Bold(true).Foreground(colorText)
	warnStyle      = lipgloss.NewStyle().Foreground(colorProblem)
	mutedStyle     = lipgloss.NewStyle().Foreground(colorMuted)
	textStyle      = lipgloss.NewStyle().Foreground(colorText)
	secondaryStyle = lipgloss.NewStyle().Foreground(colorSecondary)
	cleanStyle     = lipgloss.NewStyle().Foreground(colorClean)
	changesStyle   = lipgloss.NewStyle().Foreground(colorChanges)
	syncStyle      = lipgloss.NewStyle().Foreground(colorSync)
	offMainStyle   = lipgloss.NewStyle().Foreground(colorOffMain)
	keyStyle       = lipgloss.NewStyle().Foreground(colorAccent)
	activeTabStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorOnAccent).
			Background(colorAccent).
			Padding(0, 1)
	tabStyle = lipgloss.NewStyle().Foreground(colorSecondary).Padding(0, 1)
	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorBorder).
			Padding(0, 1).
			Width(28).
			Height(4)
)

// card returns a bordered card width columns wide and height lines tall,
// border included, with title on the first line and body below it. The
// selected card gets the accent border and title. Lines that don't fit are
// cut, so a card never grows past its size or wraps.
func card(title, body string, width, height int, selected bool) string {
	return noteCard(title, "", body, width, height, selected)
}

// noteCard returns a card like card does, with note in the muted colour at
// the right end of the title line, such as "updated 5 min ago".
func noteCard(title, note, body string, width, height int, selected bool) string {
	style := boxStyle.Height(height).Width(width)
	heading := titleStyle
	if selected {
		style = style.BorderForeground(colorAccent)
		heading = heading.Foreground(colorAccent)
	}
	inner := max(width-style.GetHorizontalFrameSize(), 0)

	head := heading.Render(title)
	if note != "" {
		head = spread(head, mutedStyle.Render(note), inner)
	}

	// Inside the border: one line for the title, the rest for the body.
	rows := max(height-style.GetVerticalFrameSize()-1, 0)
	lines := strings.Split(body, "\n")
	lines = lines[:min(len(lines), rows)]
	cut := lipgloss.NewStyle().MaxWidth(inner)

	return style.Render(cut.Render(head + "\n" + strings.Join(lines, "\n")))
}

// content returns every source's panel stacked, and the problems of every
// source as "name: error". A source with no repos but with problems gets no
// panel; its problems show in the status line instead.
func (m model) content() (string, []string) {
	var problems []string
	panels := make([]string, 0, len(m.cfg.Sources))

	for i, src := range m.cfg.Sources {
		st := m.sources[i]

		for _, err := range st.problems {
			problems = append(problems, fmt.Sprintf("%s: %v", src.Name, err))
		}

		if len(st.repos) == 0 && len(st.problems) > 0 {
			continue
		}

		style := panelStyle
		if m.width > 0 {
			style = style.Width(m.width)
		}

		panels = append(panels, style.Render(titleStyle.Render(src.Name)+"\n"+sourceBody(st)))
	}

	return lipgloss.JoinVertical(lipgloss.Left, panels...), problems
}

// problems returns everything the status line warns about: every source's
// problems, then the repos the activity card couldn't read.
func (m model) problems() []string {
	_, problems := m.content()
	for _, err := range m.activity.problems {
		problems = append(problems, fmt.Sprintf("activity: %v", err))
	}
	return problems
}

// sourceBody returns the lines inside one source's panel: one row per repo
// with its name, branch, changed files and commits ahead/behind, in aligned
// columns.
func sourceBody(st sourceState) string {
	var lines []string

	switch {
	case st.loading && len(st.repos) == 0:
		lines = append(lines, "Loading...")
	case len(st.repos) == 0:
		lines = append(lines, "No repos found.")
	default:
		nameWidth := 0
		branchWidth := 0
		for _, row := range st.repos {
			nameWidth = max(nameWidth, utf8.RuneCountInString(row.name))
			branchWidth = max(branchWidth, utf8.RuneCountInString(row.repo.Branch))
		}

		for _, row := range st.repos {
			lines = append(lines, fmt.Sprintf("%-*s  %-*s  %d  ↑%d↓%d",
				nameWidth, row.name,
				branchWidth, row.repo.Branch,
				row.repo.Dirty,
				row.repo.Ahead,
				row.repo.Behind))
		}
	}

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

// statusLine returns the bottom of the screen: a summary of the problems, if
// there are any, and the keys. A long problem is cut at width; 0 means no
// limit.
func statusLine(problems []string, width int, loading bool) string {
	help := keyHelp(
		"tab", "pages",
		"enter", "open",
		"esc", "back",
		"↑↓", "move",
		"r", "refresh",
		"q", "quit",
	)
	if loading {
		help = syncStyle.Render("● loading…") + "   " + help
	}

	var text string
	switch {
	case len(problems) == 0:
		return help
	case len(problems) == 1:
		text = fmt.Sprintf("⚠ 1 problem: %s", problems[0])
	default:
		text = fmt.Sprintf("⚠ %d problems: %s (and %d more)",
			len(problems), problems[0], len(problems)-1)
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		warnStyle.MaxWidth(width).Render(text),
		help,
	)
}

// keyHelp returns the key hints for pairs of key and action, such as
// keyHelp("q", "quit"): each key in the accent colour and its action muted.
func keyHelp(pairs ...string) string {
	hints := make([]string, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		hints = append(hints, keyStyle.Render(pairs[i])+" "+mutedStyle.Render(pairs[i+1]))
	}
	return strings.Join(hints, "   ")
}
