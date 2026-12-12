// Command ttftop watches a llama.cpp server and prices its token traffic.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/LangerSword/ttftop/internal/client"
	"github.com/LangerSword/ttftop/internal/cost"
	"github.com/LangerSword/ttftop/internal/demo"
	"github.com/LangerSword/ttftop/internal/metrics"
	"github.com/LangerSword/ttftop/internal/system"
	"github.com/LangerSword/ttftop/internal/tui"
)

const version = "0.3.1"

func main() {
	url := flag.String("url", client.DefaultURL, "llama.cpp server base URL")
	interval := flag.Duration("interval", 500*time.Millisecond, "poll interval")
	demoMode := flag.Bool("demo", false, "simulate a busy server (no network, no tokens)")
	once := flag.Bool("once", false, "poll, print a text report, exit")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("ttftop %s\n", version)
		return
	}
	if *interval < 100*time.Millisecond {
		fmt.Fprintln(os.Stderr, "ttftop: interval must be at least 100ms")
		os.Exit(2)
	}

	if *once {
		if err := runOnce(*url, *interval, *demoMode); err != nil {
			fmt.Fprintln(os.Stderr, "ttftop:", err)
			os.Exit(1)
		}
		return
	}

	m, err := tui.New(*url, *interval, *demoMode)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ttftop:", err)
		os.Exit(1)
	}
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "ttftop:", err)
		os.Exit(1)
	}
}

func runOnce(url string, interval time.Duration, demoMode bool) error {
	if demoMode {
		return runDemoOnce()
	}

	c, err := client.New(url)
	if err != nil {
		return err
	}
	tr := metrics.NewTracker()
	var prev *metrics.Snapshot
	var health client.Health
	var props client.Props
	var slots []client.Slot
	sampler := system.New()
	sampler.Sample()
	for i := 0; i < 2; i++ {
		if i == 1 {
			time.Sleep(interval)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		h, err := c.Health(ctx)
		if err != nil {
			cancel()
			return err
		}
		p, err := c.Props(ctx)
		if err != nil {
			cancel()
			return err
		}
		s, err := c.Slots(ctx)
		cancel()
		if err != nil {
			return err
		}
		health, props, slots = h, p, s
		snap := &metrics.Snapshot{At: time.Now(), Slots: s}
		tr.Record(prev, snap)
		prev = snap
	}
	st := tr.Stats(len(slots), tui.ProcessingCount(slots))
	eqs := cost.ForTokenVolume(st.TotalPrompt, st.TotalDecoded)
	up := time.Duration(0)
	if !st.StartedAt.IsZero() {
		up = time.Since(st.StartedAt)
	}
	sys := sampler.Sample()
	fmt.Println(tui.Report(health, props, st, slots, eqs, url, up, sys, nil))
	return nil
}

// runDemoOnce advances a deterministic simulation and prints the report.
// It feeds virtual 500ms steps, so no sleeping and no network are involved.
func runDemoOnce() error {
	src := demo.New(1)
	tr := metrics.NewTracker()
	props := client.Props{
		ModelPath:  "qwen4-35b-a3b-iq3_xxs.gguf",
		ModelFType: "IQ3_XXS",
		BuildInfo:  "demo",
		TotalSlots: 1,
	}
	base := time.Now()
	var prev *metrics.Snapshot
	var slots []client.Slot
	for i := 0; i < 60; i++ {
		at := base.Add(time.Duration(i) * 500 * time.Millisecond)
		slots = src.Next(at)
		snap := &metrics.Snapshot{At: at, Slots: slots}
		tr.Record(prev, snap)
		prev = snap
	}
	st := tr.Stats(len(slots), tui.ProcessingCount(slots))
	eqs := cost.ForTokenVolume(st.TotalPrompt, st.TotalDecoded)
	sampler := system.New()
	sampler.Sample()
	time.Sleep(200 * time.Millisecond)
	sys := sampler.Sample()
	fmt.Println(tui.Report(client.Health{Status: "ok"}, props, st, slots, eqs, "demo", 30*time.Second, sys, nil))
	return nil
}
