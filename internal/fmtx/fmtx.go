// Package fmt helpers for ttftop display formatting.
package fmtx

import (
	"fmt"
	"strings"
	"time"
)

// TPS renders a tokens-per-second rate, or a dash when unknown.
func TPS(v float64) string {
	if v <= 0 {
		return "—"
	}
	return fmt.Sprintf("%.1f t/s", v)
}

// Dur renders a duration compactly: 312ms, 1.2s, 2m05s.
func Dur(d time.Duration) string {
	if d <= 0 {
		return "—"
	}
	switch {
	case d < time.Second:
		return fmt.Sprintf("%dms", d.Milliseconds())
	case d < time.Minute:
		return fmt.Sprintf("%.2fs", d.Seconds())
	default:
		return fmt.Sprintf("%dm%02ds", int(d.Minutes()), int(d.Seconds())%60)
	}
}

// Int renders thousands-separated integers: 12,480.
func Int(n int) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var out strings.Builder
	rem := len(s) % 3
	if rem > 0 {
		out.WriteString(s[:rem])
	}
	for i := rem; i < len(s); i += 3 {
		if out.Len() > 0 {
			out.WriteByte(',')
		}
		out.WriteString(s[i : i+3])
	}
	return out.String()
}

// Size renders a byte count compactly: 15.9G, 512M, 64K.
func Size(b uint64) string {
	switch {
	case b >= 1<<30:
		return fmt.Sprintf("%.1fG", float64(b)/float64(1<<30))
	case b >= 1<<20:
		return fmt.Sprintf("%.0fM", float64(b)/float64(1<<20))
	case b >= 1<<10:
		return fmt.Sprintf("%.0fK", float64(b)/float64(1<<10))
	default:
		return fmt.Sprintf("%dB", b)
	}
}

// Pct renders a percentage 0-100 with one decimal.
func Pct(v float64) string {
	return fmt.Sprintf("%.1f%%", v)
}

// Bar renders a unicode progress bar of the given width.
func Bar(frac float64, width int) string {
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	filled := int(frac * float64(width))
	if filled > width {
		filled = width
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}
