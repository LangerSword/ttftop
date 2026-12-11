package tui

import (
	"strings"
	"testing"
)

func litCells(lines []string) int {
	n := 0
	for _, line := range lines {
		for _, r := range line {
			if r != ' ' {
				n++
			}
		}
	}
	return n
}

func TestLineGraphIsThinnerThanFilled(t *testing.T) {
	vals := []float64{0, 1, 1, 0, 1, 1}
	line := renderLineGraph(vals, 12, 6, 1.2)
	filled := renderGraph(vals, 12, 6, 1.2)
	if litCells(line) == 0 {
		t.Fatal("line graph rendered nothing")
	}
	if litCells(line) >= litCells(filled) {
		t.Fatalf("line lit %d cells, filled lit %d; line should be thinner", litCells(line), litCells(filled))
	}
}

func TestGraphStretchesShortSeries(t *testing.T) {
	out := renderGraph([]float64{1}, 8, 3, 1.2)
	for i, line := range out {
		if strings.TrimSpace(line) == "" {
			t.Fatalf("row %d is empty; a single sample should stretch across the width", i)
		}
	}
}
