package main

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/kidkafka9/lollipop/internal/config"
	"github.com/kidkafka9/lollipop/internal/source/weather"
)

// httpClient is shared by every source that calls an API. The timeout covers
// the whole request, so a hanging server can't block a card forever.
var httpClient = &http.Client{Timeout: 10 * time.Second}

// weatherEvery is how often the forecast is fetched again.
const weatherEvery = 30 * time.Minute

// weatherState is what the weather card shows.
type weatherState struct {
	loaded   bool
	forecast weather.Forecast
	updated  time.Time // when forecast was fetched
	err      error
}

// weatherMsg carries a new forecast, or why there isn't one, and when it was
// fetched.
type weatherMsg struct {
	forecast weather.Forecast
	at       time.Time
	err      error
}

// fetchWeather returns the forecast for the place in cfg as a weatherMsg. It
// blocks, so it only runs inside a command.
func fetchWeather(cfg config.Weather) tea.Msg {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	f, err := weather.Fetch(ctx, httpClient, weather.BaseURL, cfg.Latitude, cfg.Longitude)
	return weatherMsg{forecast: f, at: time.Now(), err: err}
}

// loadWeather returns a command that fetches the forecast now, or nil when
// there is no [weather] section. tea.Batch skips nil commands.
func loadWeather(cfg *config.Weather) tea.Cmd {
	if cfg == nil {
		return nil
	}
	return func() tea.Msg { return fetchWeather(*cfg) }
}

// reloadWeather returns a command that fetches the forecast again after
// weatherEvery. tea.Tick runs its function once the time is up, so the fetch
// happens then, in the background.
func reloadWeather(cfg *config.Weather) tea.Cmd {
	if cfg == nil {
		return nil
	}
	return tea.Tick(weatherEvery, func(time.Time) tea.Msg { return fetchWeather(*cfg) })
}

// weatherTitle returns the weather card's title: "weather", and the place
// when the config names one.
func (m model) weatherTitle() string {
	if m.cfg.Weather == nil || m.cfg.Weather.Place == "" {
		return "weather"
	}
	return "weather · " + strings.ToLower(m.cfg.Weather.Place)
}

// weatherNote returns the note at the right of the weather card's title:
// how long ago the forecast was fetched, or nothing before the first one.
func (m model) weatherNote() string {
	if m.weather.updated.IsZero() {
		return ""
	}
	return "updated " + ago(m.weather.updated, m.now)
}

// weatherBody returns the weather card's body, width columns wide: a picture
// of the weather beside the temperature now, the next hours as a bar chart,
// and the next days as tiles.
func (m model) weatherBody(width int) string {
	w := m.weather
	switch {
	case m.cfg.Weather == nil:
		return mutedStyle.Render("not configured: add [weather] to the config")
	case !w.loaded:
		return mutedStyle.Render("loading…")
	case w.err != nil && w.updated.IsZero():
		return warnStyle.Render(w.err.Error())
	}

	f := w.forecast
	info := []string{
		titleStyle.Render(degrees(f.Temp)) + "  " + weatherStyle(f.Code).Render(weather.Describe(f.Code)),
		mutedStyle.Render(fmt.Sprintf("feels %s · %.0f km/h · %d%% humidity", degrees(f.Feels), f.Wind, f.Humidity)),
	}
	if len(f.Days) > 0 {
		today := f.Days[0]
		info = append(info, mutedStyle.Render("today ")+textStyle.Render(degrees(today.Max))+" "+mutedStyle.Render(degrees(today.Min)))
	}

	// The picture only when the text still fits beside it. The text starts
	// one line down, so it sits in the middle of the five-line picture.
	var lines []string
	if width >= iconWidth+2+lipgloss.Width(info[1]) {
		top := lipgloss.JoinHorizontal(lipgloss.Top, weatherIcon(f.Code), "  ", "\n"+strings.Join(info, "\n"))
		lines = append(lines, strings.Split(top, "\n")...)
	} else {
		lines = append(lines, info...)
	}

	if bars := hourBars(f.Hours, width); len(bars) > 0 {
		lines = append(lines, "")
		lines = append(lines, bars...)
	}

	// Days[0] is today, which the top already covers.
	if len(f.Days) > 1 {
		lines = append(lines, "")
		lines = append(lines, dayTiles(f.Days[1:], width)...)
	}

	if w.err != nil {
		lines = append(lines, warnStyle.Render("⚠ not updated: "+w.err.Error()))
	}
	return strings.Join(lines, "\n")
}

// weatherStyle returns the colour for a weather code's word: yellow sun, blue
// rain, and so on.
func weatherStyle(code int) lipgloss.Style {
	switch weather.Describe(code) {
	case "clear":
		return lipgloss.NewStyle().Foreground(colorSun)
	case "drizzle", "rain":
		return lipgloss.NewStyle().Foreground(colorRain)
	case "snow":
		return textStyle
	case "storm":
		return offMainStyle
	default:
		return secondaryStyle
	}
}

// barRows is how many lines tall the hour chart's bars are. Each line holds
// eight steps (▁ to █), so the bars have barRows*8 heights.
const barRows = 3

// hourBars returns every third hour as a bar chart width columns wide: the
// temperature above each bar and the hour below it. The coldest hour gets the
// shortest, most violet bar and the warmest the tallest, most pink one.
func hourBars(hours []weather.Hour, width int) []string {
	var picked []weather.Hour
	for i := 0; i < len(hours); i += 3 {
		picked = append(picked, hours[i])
	}
	// No column narrower than 4: on a narrow card, fewer hours.
	picked = picked[:min(len(picked), width/4)]
	if len(picked) == 0 {
		return nil
	}

	lo, hi := picked[0].Temp, picked[0].Temp
	for _, h := range picked {
		lo, hi = min(lo, h.Temp), max(hi, h.Temp)
	}

	// Each hour's column: spread over the width, but no wider than 10, so on
	// a wide card the chart stays together on the left.
	col := min(max(width/len(picked), 4), 10)
	barWidth := 2
	if col >= 6 {
		barWidth = 3
	}
	colors := lipgloss.Blend1D(10, colorCold, colorAccent)
	blocks := []rune(" ▁▂▃▄▅▆▇█")

	var temps, foot []string
	bars := make([][]string, barRows)
	for _, h := range picked {
		// frac is 0 for the coldest hour and 1 for the warmest. A bar is at
		// least one step tall, so the coldest hour still shows.
		frac := 0.5
		if hi > lo {
			frac = (h.Temp - lo) / (hi - lo)
		}
		steps := 1 + int(math.Round(frac*float64(barRows*8-1)))
		style := lipgloss.NewStyle().Foreground(colors[int(math.Round(frac*float64(len(colors)-1)))])

		temps = append(temps, center(textStyle.Render(degrees(h.Temp)), col))
		for row := range barRows {
			// Row 0 is the top line, so it fills last.
			fill := min(max(steps-(barRows-1-row)*8, 0), 8)
			bars[row] = append(bars[row], center(style.Render(strings.Repeat(string(blocks[fill]), barWidth)), col))
		}
		foot = append(foot, center(mutedStyle.Render(h.Time.Format("15")), col))
	}

	lines := []string{strings.Join(temps, "")}
	for _, row := range bars {
		lines = append(lines, strings.Join(row, ""))
	}
	return append(lines, strings.Join(foot, ""))
}

// dayTiles returns one tile per day side by side, width columns wide in all:
// the weekday, its weather and its highest and lowest temperature.
func dayTiles(days []weather.Day, width int) []string {
	const gap = 1
	if len(days) == 0 {
		return nil
	}
	tileWidth := min(max((width-gap*(len(days)-1))/len(days), 1), 14) // like the chart: no wider than 14

	// Every part gets the tile's background: a part's colour ends with a
	// reset, which would also end a background set only on the tile.
	on := func(s lipgloss.Style) lipgloss.Style { return s.Background(colorSurface) }
	tile := on(lipgloss.NewStyle()).Width(tileWidth).Align(lipgloss.Center)

	tiles := make([]string, 0, 2*len(days))
	for i, d := range days {
		if i > 0 {
			tiles = append(tiles, strings.Repeat(" ", gap))
		}
		day := on(mutedStyle).Render(strings.ToLower(d.Date.Format("Mon")))
		kind := on(weatherStyle(d.Code)).Render(weather.Describe(d.Code))
		temps := on(textStyle).Render(degrees(d.Max)) + on(lipgloss.NewStyle()).Render(" ") + on(mutedStyle).Render(degrees(d.Min))
		tiles = append(tiles, tile.Render(day+"\n"+kind+"\n"+temps))
	}
	return strings.Split(lipgloss.JoinHorizontal(lipgloss.Top, tiles...), "\n")
}

// center returns s in the middle of width columns.
func center(s string, width int) string {
	return lipgloss.PlaceHorizontal(width, lipgloss.Center, s)
}

// ago returns roughly how long before now t was: "just now", "12 min ago" or
// "3h ago".
func ago(t, now time.Time) string {
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%d min ago", int(d.Minutes()))
	default:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	}
}

// degrees returns t rounded to a whole degree, such as "12°". Rounding -0.4
// gives -0, which is shown as 0.
func degrees(t float64) string {
	r := math.Round(t)
	if r == 0 {
		r = 0 // turns -0 into 0
	}
	return fmt.Sprintf("%.0f°", r)
}
