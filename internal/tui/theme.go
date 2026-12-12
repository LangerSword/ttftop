package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/lucasb-eyer/go-colorful"
)

// Palette: a btop-shaped UI with its own colours. Boxes share a muted outline,
// each carries a coloured title, and meters/graphs run cool-to-hot with value.
var (
	cFg       = lipgloss.Color("#cfc9c2")
	cTitle    = lipgloss.Color("#e6e1d8")
	cDim      = lipgloss.Color("#565f89")
	cOutline  = lipgloss.Color("#3b4261")
	cSelected = lipgloss.Color("#2f3549")
	cAccent   = lipgloss.Color("#7dcfff")
	cGreen    = lipgloss.Color("#9ece6a")
	cAmber    = lipgloss.Color("#e0af68")
	cRed      = lipgloss.Color("#f7768e")
	cPurple   = lipgloss.Color("#bb9af7")
	cBlue     = lipgloss.Color("#7aa2f7")
)

var (
	stTitle    = lipgloss.NewStyle().Foreground(cTitle).Bold(true)
	stValue    = lipgloss.NewStyle().Foreground(cFg).Bold(true)
	stDim      = lipgloss.NewStyle().Foreground(cDim)
	stOutline  = lipgloss.NewStyle().Foreground(cOutline)
	stAccent   = lipgloss.NewStyle().Foreground(cAccent)
	stGreen    = lipgloss.NewStyle().Foreground(cGreen)
	stAmber    = lipgloss.NewStyle().Foreground(cAmber)
	stRed      = lipgloss.NewStyle().Foreground(cRed)
	stPurple   = lipgloss.NewStyle().Foreground(cPurple)
	stSelected = lipgloss.NewStyle().Background(cSelected).Foreground(cTitle).Bold(true)
)

var heatStops = []colorful.Color{
	mustHex("#7dcfff"),
	mustHex("#9ece6a"),
	mustHex("#e0af68"),
	mustHex("#f7768e"),
}

func mustHex(s string) colorful.Color {
	c, err := colorful.Hex(s)
	if err != nil {
		panic(err)
	}
	return c
}

// heat maps 0..1 to cyan -> green -> amber -> red, btop-style.
func heat(frac float64) lipgloss.Color {
	frac = clamp01(frac)
	pos := frac * float64(len(heatStops)-1)
	i := int(pos)
	if i >= len(heatStops)-1 {
		i = len(heatStops) - 2
	}
	t := pos - float64(i)
	return lipgloss.Color(heatStops[i].BlendRgb(heatStops[i+1], t).Hex())
}

// meter wraps a Bubbles progress bar used as a static btop-style block meter.
type meter struct {
	p progress.Model
}

func newMeter(from, to string) meter {
	p := progress.New(
		progress.WithGradient(from, to),
		progress.WithFillCharacters('■', '■'),
		progress.WithoutPercentage(),
		progress.WithWidth(20),
	)
	p.EmptyColor = "#262b3d"
	return meter{p: p}
}

func (m meter) view(frac float64, width int) string {
	if width < 1 {
		return ""
	}
	if m.p.Full == 0 {
		return miniBar(frac, width)
	}
	p := m.p
	p.Width = width
	return p.ViewAs(clamp01(frac))
}

// miniBar is the compact block meter used in CPU per-core rows.
func miniBar(frac float64, width int) string {
	if width < 1 {
		return ""
	}
	frac = clamp01(frac)
	n := int(float64(width)*frac + 0.5)
	return lipgloss.NewStyle().Foreground(heat(frac)).Render(strings.Repeat("■", n)) +
		stDim.Render(strings.Repeat("·", width-n))
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// padTo renders s padded with spaces to exactly w display columns. Long
// strings are ANSI-safely truncated.
func padTo(s string, w int) string {
	if w <= 0 {
		return ""
	}
	s = ansi.Truncate(s, w, "")
	if gap := w - ansi.StringWidth(s); gap > 0 {
		s += strings.Repeat(" ", gap)
	}
	return s
}

func rightTo(s string, w int) string {
	s = ansi.Truncate(s, w, "")
	if gap := w - ansi.StringWidth(s); gap > 0 {
		s = strings.Repeat(" ", gap) + s
	}
	return s
}

func shortErr(s string, w int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	return ansi.Truncate(s, w, "…")
}
