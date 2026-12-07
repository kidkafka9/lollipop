package main

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/kidkafka9/lollipop/internal/source/weather"
)

// iconWidth is how many columns wide every weather picture is. Each is five
// lines tall.
const iconWidth = 15

// part is a piece of one line of a weather picture, in its own colour, so a
// sun can peek out from behind a cloud.
type part struct {
	text  string
	color lipgloss.Style
}

// weatherIcon returns a five-line picture of the weather for a WMO code,
// iconWidth columns wide.
func weatherIcon(code int) string {
	sun := lipgloss.NewStyle().Foreground(colorSun)
	rain := lipgloss.NewStyle().Foreground(colorRain)
	cloud := secondaryStyle

	// A cloud, used under rain, snow and storms.
	clouds := [][]part{
		{{"     .--.", cloud}},
		{{"  .-(    ).", cloud}},
		{{" (___.__)__)", cloud}},
	}
	under := func(a, b []part) [][]part { return append(clouds, a, b) }

	var art [][]part
	switch weather.Describe(code) {
	case "clear":
		art = [][]part{
			{{"    \\   /", sun}},
			{{"     .-.", sun}},
			{{"  - (   ) -", sun}},
			{{"     `-'", sun}},
			{{"    /   \\", sun}},
		}
	case "cloud":
		art = [][]part{
			{{"   \\  |  /", sun}},
			{{"    .---.", sun}},
			{{" --(     ", sun}, {".--.", cloud}},
			{{"    '-.", sun}, {"(    ).", cloud}},
			{{"      (___.___)", cloud}},
		}
	case "fog":
		art = [][]part{
			nil,
			{{" _ - _ - _ - _", cloud}},
			{{"  _ - _ - _ -", cloud}},
			{{" _ - _ - _ - _", cloud}},
			nil,
		}
	case "drizzle":
		art = under([]part{{"   '  '  '  '", rain}}, []part{{"  '  '  '  '", rain}})
	case "rain":
		art = under([]part{{"   / / / / /", rain}}, []part{{"  / / / / /", rain}})
	case "snow":
		art = under([]part{{"   *  *  *  *", textStyle}}, []part{{"  *  *  *  *", textStyle}})
	case "storm":
		art = under([]part{{"   / ", rain}, {"_/", sun}, {" / ", rain}, {"_/", sun}}, []part{{"  / ", rain}, {"/", sun}, {" / ", rain}, {"/", sun}})
	default:
		art = append([][]part{nil}, append(clouds, nil)...)
	}

	lines := make([]string, len(art))
	for i, line := range art {
		var b strings.Builder
		for _, p := range line {
			b.WriteString(p.color.Render(p.text))
		}
		// Every line iconWidth wide, so the text beside the picture lines up.
		lines[i] = b.String() + strings.Repeat(" ", max(iconWidth-lipgloss.Width(b.String()), 0))
	}
	return strings.Join(lines, "\n")
}
