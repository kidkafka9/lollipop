package main

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

// page is one screen of the dashboard.
type page int

// The pages, in the order of the tabs. pageCount is not a page: it equals the
// number of pages above it.
const (
	pageOverview page = iota
	pageGit
	pageGrafana
	pageCount
)

// tileCount is how many tiles the overview has: one per page after it.
const tileCount = int(pageCount) - 1

// String returns the page's name, as the tabs show it.
func (p page) String() string {
	switch p {
	case pageOverview:
		return "Overview"
	case pageGit:
		return "Git"
	case pageGrafana:
		return "Grafana"
	default:
		return "Unknown"
	}
}

// subpanel is one panel on a page.
type subpanel int

// The Git page's subpanels, in the order the arrow keys cycle through them.
const (
	panelRepos subpanel = iota
	panelPipelines
	panelVulnerabilities
	panelDependencies
	subpanelCount
)

// String returns the subpanel's name, as its panel title shows it.
func (s subpanel) String() string {
	switch s {
	case panelRepos:
		return "Repos"
	case panelPipelines:
		return "Pipelines"
	case panelVulnerabilities:
		return "Vulnerabilities"
	case panelDependencies:
		return "Dependencies"
	default:
		return "Unknown"
	}
}

// move returns the subpanel that key leads to. → and ↓ go to the next one, ←
// and ↑ to the previous one, and both wrap around. Any other key returns s.
func (s subpanel) move(key string) subpanel {
	switch key {
	case "right", "down":
		return (s + 1) % subpanelCount
	case "left", "up":
		return (s + subpanelCount - 1) % subpanelCount
	default:
		return s
	}
}

// open returns m showing page p, scrolled to the top.
func (m model) open(p page) model {
	m.page = p
	m = m.syncViewport()
	m.viewport.GotoTop()
	return m
}

// tabs returns the row of page names, with the current page highlighted.
func (m model) tabs() string {
	names := make([]string, 0, pageCount)

	for p := range pageCount {
		if p == m.page {
			names = append(names, activeTabStyle.Render(p.String()))
		} else {
			names = append(names, tabStyle.Render(p.String()))
		}
	}

	return strings.Join(names, " ")
}

// pageBody returns what the current page shows inside the viewport.
func (m model) pageBody() string {
	switch m.page {
	case pageOverview:
		return m.overview()
	case pageGit:
		return m.gitPage()
		//panels, _ := m.content()
		//return panels
	default:
		return mutedStyle.Render("Not connected yet")
	}
}

// overview returns one tile per section. The selected tile has the accent
// border, and enter opens it.
func (m model) overview() string {
	total, attention := m.gitSummary()

	return lipgloss.JoinHorizontal(lipgloss.Top,
		tile("git", gitTileBody(total, attention), m.tile == 0),
		tile("grafana", mutedStyle.Render("not connected")+"\n ", m.tile == 1))
}

// gitTileBody returns the Git tile's two lines: how many repos there are, and
// how many need attention, in the changes colour, or "all clean" in green.
func gitTileBody(total, attention int) string {
	repos := textStyle.Render(fmt.Sprintf("%d repos", total))
	if attention == 0 {
		return repos + "\n" + cleanStyle.Render("✓ all clean")
	}
	return repos + "\n" + changesStyle.Render(fmt.Sprintf("%d need attention", attention))
}

// tile returns one overview box. The selected tile has the accent border and
// title.
func tile(title, body string, selected bool) string {
	style := tileStyle
	heading := titleStyle
	if selected {
		style = style.BorderForeground(colorAccent)
		heading = heading.Foreground(colorAccent)
	}
	return style.Render(heading.Render(title) + "\n" + body)
}

// gitSummary returns how many repos there are, and how many have changes or
// commits to push or pull.
func (m model) gitSummary() (total, attention int) {
	for _, st := range m.sources {
		for _, row := range st.repos {
			total++
			if row.repo.Dirty > 0 || row.repo.Ahead > 0 || row.repo.Behind > 0 {
				attention++
			}
		}
	}
	return total, attention
}
