package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	"github.com/kidkafka9/lollipop/internal/source/gitrepo"
)

// box returns one subpanel drawn as a box width columns wide and height lines
// tall, border included, with the subpanel's name as its title and body below
// it. The selected box gets the accent border and title.
func box(s subpanel, body string, width int, height int, selected bool) string {
	style := boxStyle.Height(height).Width(width)
	heading := titleStyle

	if selected {
		style = style.BorderForeground(colorAccent)
		heading = heading.Foreground(colorAccent)
	}
	return style.Render(heading.Render(s.String()) + "\n" + body)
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
	header, lines := fullRepoLines(m.allRepos(), m.repoCursor)
	cut := lipgloss.NewStyle().MaxWidth(m.width - boxStyle.GetHorizontalFrameSize())

	body := cut.Render(header) + "\n" + m.repoWindow(lines, m.width)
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

// scrollRepos returns m with the cursor moved by delta rows, kept between the
// first and the last row, and the Repos box scrolled so the cursor is visible.
func (m model) scrollRepos(delta int) model {
	last := max(len(m.allRepos())-1, 0)
	m.repoCursor = min(max(m.repoCursor+delta, 0), last)

	// Scroll only when the cursor leaves the box: above it, the cursor becomes
	// the top row; below it, the cursor becomes the bottom row.
	visible := max(m.visibleRepoRows(), 1)
	switch {
	case m.repoCursor < m.repoTop:
		m.repoTop = m.repoCursor
	case m.repoCursor >= m.repoTop+visible:
		m.repoTop = m.repoCursor - visible + 1
	}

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

	nameWidth, changesWidth, syncWidth := 0, 0, 0
	for i, row := range rows {
		if seen[names[i]] > 1 {
			names[i] = row.name
		}
		names[i] = truncate(names[i], maxCompactName)
		changes, _ := changesCell(row.repo.Dirty)

		nameWidth = max(nameWidth, utf8.RuneCountInString(names[i]))
		changesWidth = max(changesWidth, utf8.RuneCountInString(changes))
		syncWidth = max(syncWidth, utf8.RuneCountInString(syncText(row.repo)))
	}

	lines := make([]string, 0, len(rows))
	for i, row := range rows {
		changes, changesColor := changesCell(row.repo.Dirty)
		lines = append(lines, strings.Join([]string{
			textStyle.Render(pad(names[i], nameWidth)),
			changesColor.Render(pad(changes, changesWidth)),
			syncStyle.Render(pad(syncText(row.repo), syncWidth)),
			branchStyle(row.repo.Branch).Render(row.repo.Branch),
		}, "  "))
	}

	return lines
}

// fullRepoLines returns a header and one line per row for the full-page Repos
// box: source, full name, changes, ahead/behind, branch and path. The row at
// cursor is marked with ▌, in bold, on a highlighted background.
func fullRepoLines(rows []repoRow, cursor int) (string, []string) {
	// Each column is at least as wide as its header.
	sourceWidth := len("SOURCE")
	nameWidth := len("NAME")
	changesWidth := len("CHANGES")
	syncWidth := len("SYNC")
	branchWidth := len("BRANCH")
	for _, row := range rows {
		changes, _ := changesCell(row.repo.Dirty)
		sourceWidth = max(sourceWidth, utf8.RuneCountInString(row.source))
		nameWidth = max(nameWidth, utf8.RuneCountInString(row.name))
		changesWidth = max(changesWidth, utf8.RuneCountInString(changes))
		syncWidth = max(syncWidth, utf8.RuneCountInString(syncText(row.repo)))
		branchWidth = max(branchWidth, utf8.RuneCountInString(truncate(row.repo.Branch, maxBranch)))
	}

	header := "  " + mutedStyle.Render(strings.Join([]string{
		pad("SOURCE", sourceWidth),
		pad("NAME", nameWidth),
		pad("CHANGES", changesWidth),
		pad("SYNC", syncWidth),
		pad("BRANCH", branchWidth),
		"PATH",
	}, "  "))

	lines := make([]string, 0, len(rows))
	for i, row := range rows {
		selected := i == cursor

		// paint colours one cell; on the cursor row every cell, the gaps
		// included, also gets the highlight background.
		paint := func(style lipgloss.Style, text string) string {
			if selected {
				style = style.Background(colorSurface)
			}
			return style.Render(text)
		}

		marker, name := "  ", textStyle
		if selected {
			marker = paint(keyStyle, "▌ ")
			name = name.Bold(true)
		}

		changes, changesColor := changesCell(row.repo.Dirty)
		branch := truncate(row.repo.Branch, maxBranch)
		gap := paint(lipgloss.NewStyle(), "  ")

		lines = append(lines, marker+strings.Join([]string{
			paint(mutedStyle, pad(row.source, sourceWidth)),
			paint(name, pad(row.name, nameWidth)),
			paint(changesColor, pad(changes, changesWidth)),
			paint(syncStyle, pad(syncText(row.repo), syncWidth)),
			paint(branchStyle(row.repo.Branch), pad(branch, branchWidth)),
			paint(mutedStyle, row.repo.Path),
		}, gap))
	}

	return header, lines
}

// changesCell returns the text for a repo's changed files and the style to
// draw it with: "✓ clean" in green, or "3 changed" in the changes colour.
func changesCell(dirty int) (string, lipgloss.Style) {
	if dirty == 0 {
		return "✓ clean", cleanStyle
	}
	return fmt.Sprintf("%d changed", dirty), changesStyle
}

// syncText returns a repo's commits to push and pull, such as "↑2 ↓1", or ""
// when it's in sync with its upstream.
func syncText(repo gitrepo.Repo) string {
	var parts []string
	if repo.Ahead > 0 {
		parts = append(parts, fmt.Sprintf("↑%d", repo.Ahead))
	}
	if repo.Behind > 0 {
		parts = append(parts, fmt.Sprintf("↓%d", repo.Behind))
	}
	return strings.Join(parts, " ")
}

// branchStyle returns the style for a branch name: the secondary colour for
// main or master, and the off-main colour for anything else.
func branchStyle(branch string) lipgloss.Style {
	if branch == "main" || branch == "master" {
		return secondaryStyle
	}
	return offMainStyle
}

// pad returns s followed by spaces up to width characters. Pad text before
// colouring it: the colour codes would otherwise count as characters.
func pad(s string, width int) string {
	return fmt.Sprintf("%-*s", width, s)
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
