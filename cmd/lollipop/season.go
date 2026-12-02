package main

import (
	"image/color"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
)

// frameInterval is how often the seasonal particles move.
const frameInterval = 150 * time.Millisecond

// frameMsg asks for the next animation frame.
type frameMsg struct{}

// tickFrame returns a command that sends a frameMsg after frameInterval.
func tickFrame() tea.Cmd {
	return tea.Tick(frameInterval, func(time.Time) tea.Msg {
		return frameMsg{}
	})
}

// season decides how the particles look and move.
type season int

const (
	winter season = iota // snow falling and swaying
	spring               // petals blown to the right
	summer               // fireflies glowing on and off
	autumn               // leaves falling and swinging wide
)

// seasonOf returns the season of month in the northern hemisphere.
func seasonOf(month time.Month) season {
	switch month {
	case time.March, time.April, time.May:
		return spring
	case time.June, time.July, time.August:
		return summer
	case time.September, time.October, time.November:
		return autumn
	default:
		return winter
	}
}

// particle is one flake, petal, firefly or leaf at a position in the card.
type particle struct {
	x, y  int
	char  string
	color color.Color
}

// Swings: how far a particle is pushed left or right, one step per row it
// falls. Repeating the pattern makes it sway.
var (
	snowSway = []int{0, 0, 1, 1, 0, 0, -1, -1}
	leafSway = []int{0, 1, 2, 2, 1, 0, -1, -2, -2, -1}
)

// particles returns where every particle of s is in frame, in an area width
// columns wide and height lines tall. It has no state: each particle's start,
// speed and look come from a hash of its number, and its position from the
// frame. So the same frame always gives the same picture.
func particles(s season, frame, width, height int) []particle {
	if width <= 0 || height <= 0 {
		return nil
	}

	count := width * height / 16
	out := make([]particle, 0, count)
	for i := range count {
		h := hash(uint32(i))
		x0, y0 := int(h%uint32(width)), int(h>>8%uint32(height))
		slow := 2 + int(h>>16%3) // frames per row: 2 (fast) to 4 (slow)
		look := int(h >> 20 % 3)
		phase := int(h >> 24)
		fallen := frame/slow + phase // rows fallen so far, offset per particle

		var p particle
		switch s {
		case winter:
			p = particle{
				x:     x0 + snowSway[fallen%len(snowSway)],
				y:     y0 + frame/slow,
				char:  []string{"·", "•", "*"}[look],
				color: []color.Color{colorMuted, colorSecondary, colorText}[look],
			}
		case spring:
			p = particle{
				x:     x0 + frame/(slow*2), // the wind blows them right
				y:     y0 + frame/slow,
				char:  []string{"·", "•", "°"}[look],
				color: []color.Color{colorAccent, colorOffMain, colorClean}[look],
			}
		case summer:
			// Fireflies barely move and glow for 7 of every 10 steps.
			step := frame/3 + phase
			if step%10 >= 7 {
				continue
			}
			p = particle{
				x:     x0 + snowSway[step/10%len(snowSway)],
				y:     y0,
				char:  []string{"·", "•", "∗", "∗", "∗", "•", "·"}[step%10],
				color: []color.Color{colorChanges, colorText, colorChanges}[look],
			}
		case autumn:
			p = particle{
				x:     x0 + leafSway[fallen%len(leafSway)],
				y:     y0 + frame/slow,
				char:  []string{"•", "·", "◦"}[look],
				color: []color.Color{colorChanges, colorProblem, colorOffMain}[look],
			}
		}

		// Wrap around, so what falls out at the bottom comes back at the top.
		p.x = (p.x%width + width) % width
		p.y = p.y % height
		out = append(out, p)
	}

	return out
}

// withParticles draws the particles of s for frame on top of body, an area
// width columns wide and height lines tall. A particle only lands on a plain
// space with plain spaces on both sides, so it never covers text or a
// coloured background (today's chip) and never touches a number.
func withParticles(body string, s season, frame, width, height int) string {
	canvas := lipgloss.NewCanvas(width, height)
	canvas.Compose(lipgloss.NewLayer(body))

	// blank reports whether x, y is a plain space; outside the area counts.
	blank := func(x, y int) bool {
		cell := canvas.CellAt(x, y)
		return cell == nil || cell.Content == " " && cell.Style.Bg == nil
	}

	var landed []particle
	for _, p := range particles(s, frame, width, height) {
		if blank(p.x-1, p.y) && blank(p.x, p.y) && blank(p.x+1, p.y) {
			landed = append(landed, p)
		}
	}
	// Drawn after checking all of them, so particles don't block each other.
	for _, p := range landed {
		canvas.SetCell(p.x, p.y, &uv.Cell{Content: p.char, Width: 1, Style: uv.Style{Fg: p.color}})
	}

	return canvas.Render()
}

// hash mixes n into a number that looks random, so particles spread out
// without a random generator to keep in the model.
func hash(n uint32) uint32 {
	n ^= n >> 16
	n *= 0x7feb352d
	n ^= n >> 15
	n *= 0x846ca68b
	n ^= n >> 16
	return n
}
