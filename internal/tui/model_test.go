package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/LangerSword/ttftop/internal/client"
	"github.com/LangerSword/ttftop/internal/metrics"
)

func key(s string) tea.KeyMsg {
	if s == " " {
		return tea.KeyMsg{Type: tea.KeySpace}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func TestPauseToggle(t *testing.T) {
	m := Model{interval: 500 * time.Millisecond, tracker: metrics.NewTracker()}
	next, _ := m.Update(key("p"))
	m = next.(Model)
	if !m.paused {
		t.Fatal("p should pause")
	}
	next, _ = m.Update(key("p"))
	m = next.(Model)
	if m.paused {
		t.Fatal("second p should resume")
	}
}

func TestIntervalKeys(t *testing.T) {
	m := Model{interval: 500 * time.Millisecond}
	next, _ := m.Update(key("+"))
	m = next.(Model)
	if m.interval != 600*time.Millisecond {
		t.Fatalf("interval=%s want 600ms", m.interval)
	}
	next, _ = m.Update(key("-"))
	m = next.(Model)
	if m.interval != 500*time.Millisecond {
		t.Fatalf("interval=%s want 500ms", m.interval)
	}
}

func TestViewFillsScreen(t *testing.T) {
	for _, size := range [][2]int{{120, 30}, {160, 45}, {80, 24}} {
		m := Model{
			width:     size[0],
			height:    size[1],
			tracker:   metrics.NewTracker(),
			interval:  500 * time.Millisecond,
			startedAt: time.Now(),
			health:    client.Health{Status: "ok"},
			props:     client.Props{ModelPath: "qwen.gguf", ModelFType: "IQ3_XXS", TotalSlots: 1},
		}
		out := m.View()
		lines := strings.Split(out, "\n")
		if len(lines) != size[1] {
			t.Fatalf("%dx%d: got %d lines", size[0], size[1], len(lines))
		}
		for i, line := range lines {
			if w := ansi.StringWidth(line); w != size[0] {
				t.Fatalf("%dx%d: line %d width %d", size[0], size[1], i, w)
			}
		}
	}
}

func TestViewTooSmall(t *testing.T) {
	m := Model{width: 79, height: 23, tracker: metrics.NewTracker()}
	lines := strings.Split(m.View(), "\n")
	if len(lines) != 23 {
		t.Fatalf("got %d lines want 23", len(lines))
	}
	if !strings.Contains(m.View(), "needs 80x24") {
		t.Fatal("missing size hint")
	}
}
