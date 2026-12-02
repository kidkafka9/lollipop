package main

import (
	"charm.land/lipgloss/v2"
)

// Shares of the overview, in percent of the viewport's height or width.
const (
	topRowPercent   = 40 // the top row's height
	activityPercent = 33 // the activity card's width
	sideColPercent  = 23 // the calendar and access column's width
	clusterPercent  = 57 // kubernetes and alerts together
)

// Fixed card heights, border and title included.
const (
	accessHeight   = 6  // aws prd, aws stg and the vpn
	calendarHeight = 11 // the week, the weekday names and up to six weeks
)

// overview returns the overview page: activity, weather, and calendar above
// access on the top row; kubernetes, alerts and feed on the bottom row. The
// selected card has the accent border.
func (m model) overview() string {
	full := m.viewport.Height()
	// The top row never gets shorter than the calendar and access need.
	topHeight := max(full*topRowPercent/100, calendarHeight+accessHeight)
	bottomHeight := full - topHeight

	activityWidth := m.width * activityPercent / 100
	sideWidth := m.width * sideColPercent / 100
	weatherWidth := m.width - activityWidth - sideWidth

	clusterWidth := m.width * clusterPercent / 100
	kubeWidth := clusterWidth * 5 / 9
	alertsWidth := clusterWidth - kubeWidth
	feedWidth := m.width - clusterWidth

	soon := mutedStyle.Render("soon")

	side := lipgloss.JoinVertical(lipgloss.Left,
		card(calendarTitle(m.now), calendarBody(m.now), sideWidth, topHeight-accessHeight, false),
		card("access", soon, sideWidth, accessHeight, m.selectedCard == cardAccess),
	)
	top := lipgloss.JoinHorizontal(lipgloss.Top,
		card("activity", soon, activityWidth, topHeight, false),
		card("weather", soon, weatherWidth, topHeight, false),
		side,
	)
	bottom := lipgloss.JoinHorizontal(lipgloss.Top,
		card("kubernetes", soon, kubeWidth, bottomHeight, m.selectedCard == cardKubernetes),
		card("alerts", soon, alertsWidth, bottomHeight, m.selectedCard == cardAlerts),
		card("feed", soon, feedWidth, bottomHeight, m.selectedCard == cardFeed),
	)

	return lipgloss.JoinVertical(lipgloss.Left, top, bottom)
}
