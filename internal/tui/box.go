package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// boxSpec is one framed panel with btop-style titles embedded in its borders.
type boxSpec struct {
	title  string
	right  string // right-aligned text in the top border
	foot   string // text in the bottom border
	accent lipgloss.Color
	w, h   int
	lines  []string
}

func (b boxSpec) render() string {
	if b.w < 4 || b.h < 2 {
		return ""
	}
	innerW, innerH := b.w-2, b.h-2
	title := ansi.Truncate(b.title, maxInt(0, b.w-10), "")
	right := ansi.Truncate(b.right, maxInt(0, b.w-len(title)-12), "")

	// Top border: ╭─┐ title ┌──── right ─╮
	var top strings.Builder
	top.WriteString(stOutline.Render("╭─┐"))
	top.WriteString(lipgloss.NewStyle().Foreground(b.accent).Bold(true).Render(" " + title + " "))
	top.WriteString(stOutline.Render("┌"))
	used := 6 + ansi.StringWidth(title)
	rightPart := ""
	if right != "" {
		rightPart = stOutline.Render(" ") + stDim.Render(right) + stOutline.Render(" ─")
		used += ansi.StringWidth(right) + 3
	}
	fill := b.w - used - 1
	if fill < 1 {
		fill = 1
	}
	top.WriteString(stOutline.Render(strings.Repeat("─", fill)))
	top.WriteString(rightPart)
	top.WriteString(stOutline.Render("╮"))

	rows := make([]string, 0, b.h)
	rows = append(rows, top.String())
	for i := 0; i < innerH; i++ {
		line := ""
		if i < len(b.lines) {
			line = b.lines[i]
		}
		rows = append(rows, stOutline.Render("│")+padTo(line, innerW)+stOutline.Render("│"))
	}

	// Bottom border, optionally with a foot label: ╰─┘ foot └────╯
	if b.foot != "" {
		foot := ansi.Truncate(b.foot, maxInt(0, b.w-10), "")
		var bot strings.Builder
		bot.WriteString(stOutline.Render("╰─┘"))
		bot.WriteString(stDim.Render(" " + foot + " "))
		bot.WriteString(stOutline.Render("└"))
		left := 6 + ansi.StringWidth(foot)
		fill := b.w - left - 1
		if fill < 1 {
			fill = 1
		}
		bot.WriteString(stOutline.Render(strings.Repeat("─", fill)))
		bot.WriteString(stOutline.Render("╯"))
		rows = append(rows, bot.String())
	} else {
		rows = append(rows, stOutline.Render("╰"+strings.Repeat("─", b.w-2)+"╯"))
	}
	return strings.Join(rows, "\n")
}

// barItem is one segment of the top or bottom bar.
type barItem struct {
	label string
	style lipgloss.Style
}

// renderBar builds btop's signature segmented bar:
//
//	╭─┐ttftop┌────┐model┌────┐● online┌────╮
//
// Segments are dropped from the right if the bar cannot fit.
func renderBar(w int, items []barItem, bottom bool) string {
	if w < 8 {
		return strings.Repeat("─", w)
	}
	for len(items) > 1 {
		base := 4
		for _, it := range items {
			base += ansi.StringWidth(it.label) + 4
		}
		base += len(items) // one fill column per gap
		if base <= w {
			break
		}
		items = items[:len(items)-1]
	}
	if len(items) == 0 {
		return strings.Repeat("─", w)
	}

	base := 4 + len(items) // caps + junctions + one fill per gap
	for _, it := range items {
		base += ansi.StringWidth(it.label) + 4
	}
	extra := w - base
	if extra < 0 {
		extra = 0
	}
	gaps := len(items) // n-1 between segments, plus one before the end cap
	per := extra / gaps
	rem := extra % gaps

	start, joinL, joinR, end := "╭─", "┐", "┌", "─╮"
	if bottom {
		start, joinL, joinR, end = "╰─", "┘", "└", "─╯"
	}

	var b strings.Builder
	b.WriteString(stOutline.Render(start))
	for i, it := range items {
		g := per
		if i < rem {
			g++
		}
		if i > 0 {
			b.WriteString(stOutline.Render(strings.Repeat("─", g)))
		}
		b.WriteString(stOutline.Render(joinL))
		b.WriteString(it.style.Render(" " + it.label + " "))
		b.WriteString(stOutline.Render(joinR))
	}
	// Final gap before the end cap.
	g := per
	if len(items)-1 < rem {
		g++
	}
	if g < 1 {
		g = 1
	}
	b.WriteString(stOutline.Render(strings.Repeat("─", g)))
	b.WriteString(stOutline.Render(end))
	return b.String()
}

// fitScreen clamps a rendered frame to exactly w columns and h rows.
func fitScreen(s string, w, h int) string {
	if w <= 0 || h <= 0 {
		return ""
	}
	lines := strings.Split(s, "\n")
	if len(lines) > h {
		lines = lines[:h]
	}
	for i := range lines {
		lines[i] = padTo(lines[i], w)
	}
	for len(lines) < h {
		lines = append(lines, strings.Repeat(" ", w))
	}
	return strings.Join(lines, "\n")
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
