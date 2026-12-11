package tui

import (
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Braille dot bits for the left and right column of a 2x4 cell, top to bottom.
var brailleDots = [2][4]rune{
	{0x01, 0x02, 0x04, 0x40},
	{0x08, 0x10, 0x20, 0x80},
}

// renderGraph draws a filled braille area graph: newer samples sit at the
// right edge, short histories are stretched across the full width. Values
// scale to maxV (0 = window max). Each cell is coloured by its highest dot.
func renderGraph(vals []float64, w, h int, maxV float64) []string {
	return renderSeries(vals, w, h, maxV, true)
}

// renderLineGraph draws the same data as a connected braille line.
func renderLineGraph(vals []float64, w, h int, maxV float64) []string {
	return renderSeries(vals, w, h, maxV, false)
}

func renderSeries(vals []float64, w, h int, maxV float64, filled bool) []string {
	if w <= 0 || h <= 0 || len(vals) == 0 {
		return nil
	}
	dotsW, dotsH := w*2, h*4
	if maxV <= 0 {
		for _, v := range vals {
			if v > maxV {
				maxV = v
			}
		}
	}
	if maxV <= 0 {
		maxV = 1
	}

	top := make([]int, dotsW)    // first dot row (from top) that is lit
	bottom := make([]int, dotsW) // last dot row (from top) that is lit
	prevY := -1
	for x := 0; x < dotsW; x++ {
		idx := sampleIndex(x, dotsW, len(vals))
		if idx < 0 {
			continue
		}
		v := vals[idx]
		if v < 0 {
			v = 0
		}
		if filled {
			dh := int(math.Round(v / maxV * float64(dotsH)))
			if dh < 1 {
				dh = 1
			}
			if dh > dotsH {
				dh = dotsH
			}
			top[x] = dotsH - dh
			bottom[x] = dotsH - 1
			continue
		}
		// Line mode: y measured from the bottom.
		y := int(math.Round(v / maxV * float64(dotsH-1)))
		y = clampInt(y, 0, dotsH-1)
		row := dotsH - 1 - y
		if prevY < 0 {
			prevY = row
		}
		top[x] = minInt(prevY, row)
		bottom[x] = maxInt(prevY, row)
		prevY = row
	}

	out := make([]string, h)
	for row := 0; row < h; row++ {
		var b strings.Builder
		for cell := 0; cell < w; cell++ {
			bits := rune(0)
			topDot := -1
			for col := 0; col < 2; col++ {
				x := cell*2 + col
				if top[x] > bottom[x] {
					continue
				}
				for dr := 0; dr < 4; dr++ {
					dotRow := row*4 + dr
					if dotRow < top[x] || dotRow > bottom[x] {
						continue
					}
					bits |= brailleDots[col][dr]
					if topDot < 0 || dotRow < topDot {
						topDot = dotRow
					}
				}
			}
			if bits == 0 {
				b.WriteByte(' ')
				continue
			}
			frac := 1 - float64(topDot)/float64(dotsH-1)
			b.WriteString(lipgloss.NewStyle().Foreground(heat(frac)).Render(string(rune(0x2800 + bits))))
		}
		out[row] = b.String()
	}
	return out
}

// sampleIndex maps a dot column to a sample. Short histories stretch across
// the full width; longer ones scroll with the latest at the right edge.
func sampleIndex(x, dotsW, n int) int {
	if n <= 0 {
		return -1
	}
	if n <= dotsW {
		if dotsW == 1 {
			return n - 1
		}
		return int(math.Round(float64(x) / float64(dotsW-1) * float64(n-1)))
	}
	return n - dotsW + x
}
