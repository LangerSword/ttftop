package fmtx

import (
	"testing"
	"time"
)

func TestTPS(t *testing.T) {
	if TPS(0) != "—" {
		t.Error("zero should be dash")
	}
	if TPS(17.25) != "17.2 t/s" {
		t.Errorf("got %q", TPS(17.25))
	}
}

func TestDur(t *testing.T) {
	cases := []struct {
		in   time.Duration
		want string
	}{
		{0, "—"},
		{312 * 1e6, "312ms"},
		{1200 * 1e6, "1.20s"},
		{125 * 1e9, "2m05s"},
	}
	for _, c := range cases {
		if got := Dur(time.Duration(c.in)); got != c.want {
			t.Errorf("Dur(%v)=%q want %q", c.in, got, c.want)
		}
	}
}

func TestInt(t *testing.T) {
	cases := []struct {
		in   int
		want string
	}{
		{0, "0"},
		{999, "999"},
		{1000, "1,000"},
		{12480, "12,480"},
		{1234567, "1,234,567"},
	}
	for _, c := range cases {
		if got := Int(c.in); got != c.want {
			t.Errorf("Int(%d)=%q want %q", c.in, got, c.want)
		}
	}
}

func TestBar(t *testing.T) {
	if got := Bar(0.5, 10); got != "█████░░░░░" {
		t.Errorf("got %q", got)
	}
	if got := Bar(1.5, 4); got != "████" {
		t.Errorf("clamp high: %q", got)
	}
	if got := Bar(-1, 4); got != "░░░░" {
		t.Errorf("clamp low: %q", got)
	}
}
