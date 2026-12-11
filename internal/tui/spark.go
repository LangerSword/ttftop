// Package tui implements the ttftop Bubble Tea dashboard.
package tui

import (
	"strings"

	"github.com/LangerSword/ttftop/internal/fmtx"
)

// Spark renders a ring of float64 history as a unicode block sparkline of
// the given width. Values are scaled to the window max; empty slots render
// as spaces.
func Spark(vals []float64, width int) string {
	const blocks = "▁▂▃▄▅▆▇█"
	runes := []rune(blocks)
	if width <= 0 || len(vals) == 0 {
		return ""
	}
	// take the last `width` samples
	if len(vals) > width {
		vals = vals[len(vals)-width:]
	}
	maxV := 0.0
	for _, v := range vals {
		if v > maxV {
			maxV = v
		}
	}
	var sb strings.Builder
	if maxV <= 0 {
		sb.WriteString(strings.Repeat(" ", len(vals)))
		return sb.String()
	}
	for _, v := range vals {
		idx := int(v / maxV * float64(len(runes)-1))
		if idx > len(runes)-1 {
			idx = len(runes) - 1
		}
		if idx < 0 {
			idx = 0
		}
		sb.WriteRune(runes[idx])
	}
	return sb.String()
}

// SparkInt is Spark for int series.
func SparkInt(vals []int, width int) string {
	f := make([]float64, len(vals))
	for i, v := range vals {
		f[i] = float64(v)
	}
	return Spark(f, width)
}

// Tile is one big stat card: title, value line, optional sparkline.
type Tile struct {
	Title string
	Value string
	Sub   string // small secondary line (may be empty)
	Spark string
}

// Render lays out a tile of exactly width columns and height rows.
func (t Tile) Render(width, height int) []string {
	if height <= 0 {
		return nil
	}
	lines := []string{t.Title}
	lines = append(lines, t.Value)
	if t.Sub != "" {
		lines = append(lines, t.Sub)
	}
	if t.Spark != "" {
		lines = append(lines, t.Spark)
	}
	// pad/trim to exactly height lines, each exactly width wide
	out := make([]string, height)
	for i := range out {
		s := ""
		if i < len(lines) {
			s = lines[i]
		}
		out[i] = padRight(s, width)
	}
	return out
}

func padRight(s string, width int) string {
	w := displayWidth(s)
	if w >= width {
		return truncate(s, width)
	}
	return s + strings.Repeat(" ", width-w)
}

func displayWidth(s string) int {
	// simple: count runes (our content is ASCII/box chars, all width 1)
	return len([]rune(s))
}

func truncate(s string, width int) string {
	r := []rune(s)
	if len(r) <= width {
		return s
	}
	return string(r[:width])
}

// StatRow is the big header stat strip: label + value pairs.
type StatRow struct {
	Items []Tile
}

// RenderStatRows lays tiles side by side separated by one space column.
func RenderStatRows(tiles []Tile, width int) []string {
	if len(tiles) == 0 {
		return nil
	}
	gap := 1
	n := len(tiles)
	tw := (width - gap*(n-1)) / n
	if tw < 8 {
		tw = 8
	}
	const h = 4
	parts := make([][]string, n)
	for i, t := range tiles {
		parts[i] = t.Render(tw, h)
	}
	out := make([]string, h)
	for row := 0; row < h; row++ {
		var sb strings.Builder
		for i := 0; i < n; i++ {
			if i > 0 {
				sb.WriteByte(' ')
			}
			sb.WriteString(parts[i][row])
		}
		out[row] = sb.String()
	}
	return out
}

// KVBar renders a KV-cache occupancy line.
func KVBar(used, total int, width int) string {
	if total <= 0 {
		return "—"
	}
	frac := float64(used) / float64(total)
	bar := fmtx.Bar(frac, width)
	return bar + " " + fmtx.Pct(frac*100) + "  " + fmtx.Int(used) + "/" + fmtx.Int(total)
}
