package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
)

// box returns one subpanel drawn as a box width columns wide and height lines
// tall, border included, with the subpanel's name as its title and body below
// it. The selected box gets the accent border.
func box(s subpanel, body string, width int, height int, selected bool) string {
	style := boxStyle.Height(height).Width(width)

	if selected {
		style = style.BorderForeground(lipgloss.Color("#FF79D0")) // Cheeky
	}
	return style.Render(titleStyle.Render(s.String()) + "\n" + body)
}

// gitPage returns the Git page: Repos on the left, and the other subpanels
// stacked on the right. Both columns are as tall as the viewport. The active
// subpanel has the accent border. Inside Repos, it fills the whole page.
func (m model) gitPage() string {
	if m.reposExpanded() {
		return m.reposFullPage()
	}

	half := m.width / 2
	full := m.viewport.Height()

	body := m.repoWindow(compactRepoLines(m.allRepos()), half)

	// The right column shares full between its boxes. Integer division drops
	// the remainder, so the last box takes what's left over.
	count := int(subpanelCount - panelPipelines)
	third := full / count

	var boxes []string
	for s := panelPipelines; s < subpanelCount; s++ {
		height := third
		if s == subpanelCount-1 {
			height = full - third*(count-1)
		}
		boxes = append(boxes, box(s, "to be added", half, height, m.subpanel == s))
	}
	right := lipgloss.JoinVertical(lipgloss.Left, boxes...)

	left := box(panelRepos, body, half, full, m.subpanel == panelRepos)

	return lipgloss.JoinHorizontal(lipgloss.Top, left, right)
}

// reposExpanded reports whether the Repos subpanel fills the whole Git page,
// which it does while you're inside it.
func (m model) reposExpanded() bool {
	return m.page == pageGit && m.inPanel && m.subpanel == panelRepos
}

// reposFullPage returns the Repos subpanel as one box over the whole page,
// with a header row and every column.
func (m model) reposFullPage() string {
	header, lines := fullRepoLines(m.allRepos())
	cut := lipgloss.NewStyle().MaxWidth(m.width - boxStyle.GetHorizontalFrameSize())

	body := titleStyle.Render(cut.Render(header)) + "\n" + m.repoWindow(lines, m.width)
	return box(panelRepos, body, m.width, m.viewport.Height(), true)
}

// repoWindow returns the lines that fit in a Repos box width columns wide,
// starting at repoTop. Each line is cut to the box's inner width so it can't
// wrap onto a second line.
func (m model) repoWindow(lines []string, width int) string {
	top := min(m.repoTop, m.maxRepoTop())
	end := min(top+m.visibleRepoRows(), len(lines))
	cut := lipgloss.NewStyle().MaxWidth(width - boxStyle.GetHorizontalFrameSize())

	return cut.Render(strings.Join(lines[top:end], "\n"))
}

// allRepos returns the repo rows of every source in one list, in the order of
// the sources in the config.
func (m model) allRepos() []repoRow {
	var all []repoRow
	for _, st := range m.sources {
		all = append(all, st.repos...)
	}

	return all
}

// visibleRepoRows returns how many repo rows fit in the Repos box: its height
// minus the top and bottom border and the title line, and minus the header row
// when the box fills the page.
func (m model) visibleRepoRows() int {
	rows := m.viewport.Height() - 3
	if m.reposExpanded() {
		rows--
	}
	return max(rows, 0)
}

// maxRepoTop returns the largest repoTop that still fills the Repos box, so
// scrolling stops when the last row is at the bottom.
func (m model) maxRepoTop() int {
	return max(len(m.allRepos())-m.visibleRepoRows(), 0)
}

// scrollRepos returns m with the Repos box scrolled by delta rows, kept
// between the first row and maxRepoTop.
func (m model) scrollRepos(delta int) model {
	m.repoTop = min(max(m.repoTop+delta, 0), m.maxRepoTop())
	return m.syncViewport()
}

// Longest values shown before a column is cut with "…".
const (
	maxCompactName = 32
	maxBranch      = 30
)

// compactRepoLines returns one short line per row for the half-width Repos
// box: the short name, changed files, commits ahead/behind, and the branch.
// When two repos would get the same short name, both show their full name.
func compactRepoLines(rows []repoRow) []string {
	names := make([]string, len(rows))
	seen := make(map[string]int)
	for i, row := range rows {
		names[i] = shortName(row.name)
		seen[names[i]]++
	}

	nameWidth := 0
	for i, row := range rows {
		if seen[names[i]] > 1 {
			names[i] = row.name
		}
		names[i] = truncate(names[i], maxCompactName)
		nameWidth = max(nameWidth, utf8.RuneCountInString(names[i]))
	}

	lines := make([]string, 0, len(rows))
	for i, row := range rows {
		lines = append(lines, fmt.Sprintf("%-*s  %3d  ↑%d↓%d  %s",
			nameWidth, names[i],
			row.repo.Dirty,
			row.repo.Ahead,
			row.repo.Behind,
			row.repo.Branch))
	}

	return lines
}

// fullRepoLines returns a header and one line per row for the full-page Repos
// box: source, full name, changed files, ahead, behind, branch and path.
func fullRepoLines(rows []repoRow) (string, []string) {
	// Each column is at least as wide as its header.
	sourceWidth := len("SOURCE")
	nameWidth := len("NAME")
	branchWidth := len("BRANCH")
	for _, row := range rows {
		sourceWidth = max(sourceWidth, utf8.RuneCountInString(row.source))
		nameWidth = max(nameWidth, utf8.RuneCountInString(row.name))
		branchWidth = max(branchWidth, utf8.RuneCountInString(truncate(row.repo.Branch, maxBranch)))
	}

	const format = "%-*s  %-*s  %7v  %5v  %6v  %-*s  %s"
	header := fmt.Sprintf(format,
		sourceWidth, "SOURCE",
		nameWidth, "NAME",
		"CHANGES", "AHEAD", "BEHIND",
		branchWidth, "BRANCH",
		"PATH")

	lines := make([]string, 0, len(rows))
	for _, row := range rows {
		lines = append(lines, fmt.Sprintf(format,
			sourceWidth, row.source,
			nameWidth, row.name,
			row.repo.Dirty,
			row.repo.Ahead,
			row.repo.Behind,
			branchWidth, truncate(row.repo.Branch, maxBranch),
			row.repo.Path))
	}

	return header, lines
}

// truncate returns s cut to at most n characters, ending in "…" when it was
// cut. n must be at least 1.
func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n-1]) + "…"
}

// shortName returns name with only its first and last folder, such as
// "aws/…/content-collector" for "aws/aws-lambda/content-collector". A name
// with two folders or fewer is returned as it is.
func shortName(name string) string {
	parts := strings.Split(filepath.ToSlash(name), "/")
	if len(parts) <= 2 {
		return name
	}
	return parts[0] + "/…/" + parts[len(parts)-1]
}
