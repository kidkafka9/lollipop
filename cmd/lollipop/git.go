package main

import "charm.land/lipgloss/v2"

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
// subpanel has the accent border.
func (m model) gitPage() string {
	half := m.width / 2
	full := m.viewport.Height()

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

	left := box(panelRepos, "repos go here", half, full, m.subpanel == panelRepos)

	return lipgloss.JoinHorizontal(lipgloss.Top, left, right)
}
