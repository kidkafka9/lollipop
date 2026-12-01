package main

import "strings"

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

// cardID is one card on the overview that you can select and go inside.
type cardID int

// The overview's selectable cards, in the order the arrow keys cycle through
// them. Activity, weather and the calendar only show things, so they're not
// here.
const (
	cardAccess cardID = iota
	cardKubernetes
	cardAlerts
	cardFeed
	cardCount
)

// move returns the card that key leads to. → and ↓ go to the next one, ← and
// ↑ to the previous one, and both wrap around. Any other key returns c.
func (c cardID) move(key string) cardID {
	switch key {
	case "right", "down":
		return (c + 1) % cardCount
	case "left", "up":
		return (c + cardCount - 1) % cardCount
	default:
		return c
	}
}

// open returns m showing page p, scrolled to the top, and not inside any
// card or subpanel.
func (m model) open(p page) model {
	m.page = p
	m.inPanel = false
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
	default:
		return mutedStyle.Render("Not connected yet")
	}
}
