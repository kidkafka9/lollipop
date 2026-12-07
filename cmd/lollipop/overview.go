package main

import (
	"charm.land/lipgloss/v2"
)

// The cards' widths in the design (1440×900 at 13 px JetBrains Mono, about
// 8 px a column). A wider terminal doesn't make these cards wider: the last
// card of each row (weather, feed) takes the extra space instead.
const (
	activityCols = 60  // 470 px
	sideCols     = 42  // 330 px, the calendar and access column
	clusterCols  = 105 // 820 px, kubernetes and alerts together
)

// Shares of the width for a terminal narrower than the design, in percent.
// Each card gets the smaller of its share and its design width.
const (
	activityPercent = 33 // the activity card's width
	sideColPercent  = 23 // the calendar and access column's width
	clusterPercent  = 57 // kubernetes and alerts together
)

// Fixed card heights, border and title included. The top row is exactly as
// tall as the calendar and access need; the bottom row's lists get the rest.
const (
	accessHeight   = 6  // at least: aws prd, aws stg and the vpn
	calendarHeight = 14 // the day, the weekday names, up to six weeks, the year bar and two empty lines
	minBottom      = 6  // the bottom row never gets shorter; the page scrolls instead
)

// overview returns the overview page: activity, weather, and calendar above
// access on the top row; kubernetes, alerts and feed on the bottom row. The
// selected card has the accent border.
func (m model) overview() string {
	full := m.viewport.Height()
	topHeight := calendarHeight + accessHeight
	bottomHeight := max(full-topHeight, minBottom)

	activityWidth := min(activityCols, m.width*activityPercent/100)
	sideWidth := min(sideCols, m.width*sideColPercent/100)
	weatherWidth := m.width - activityWidth - sideWidth

	clusterWidth := min(clusterCols, m.width*clusterPercent/100)
	kubeWidth := clusterWidth * 5 / 9
	alertsWidth := clusterWidth - kubeWidth
	feedWidth := m.width - clusterWidth

	soon := mutedStyle.Render("soon")

	// The calendar card fits its content; access gets the rest of the side
	// column. Inside the calendar card: no border, padding or title.
	calendarCardHeight := calendarHeight
	calendarWidth := max(sideWidth-boxStyle.GetHorizontalFrameSize(), 0)
	calendarRows := max(calendarCardHeight-boxStyle.GetVerticalFrameSize()-1, 0)

	side := lipgloss.JoinVertical(lipgloss.Left,
		card(calendarTitle(m.now), calendarBody(m.now, m.frame, calendarWidth, calendarRows), sideWidth, calendarCardHeight, false),
		card("access", soon, sideWidth, topHeight-calendarCardHeight, m.selectedCard == cardAccess),
	)
	top := lipgloss.JoinHorizontal(lipgloss.Top,
		card("activity", m.activityBody(activityWidth-boxStyle.GetHorizontalFrameSize()), activityWidth, topHeight, false),
		noteCard(m.weatherTitle(), m.weatherNote(), m.weatherBody(weatherWidth-boxStyle.GetHorizontalFrameSize()), weatherWidth, topHeight, false),
		side,
	)
	bottom := lipgloss.JoinHorizontal(lipgloss.Top,
		card("kubernetes", soon, kubeWidth, bottomHeight, m.selectedCard == cardKubernetes),
		card("alerts", soon, alertsWidth, bottomHeight, m.selectedCard == cardAlerts),
		card("feed", soon, feedWidth, bottomHeight, m.selectedCard == cardFeed),
	)

	return lipgloss.JoinVertical(lipgloss.Left, top, bottom)
}
