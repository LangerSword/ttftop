// Package tui implements a full-screen btop-shaped dashboard for ttftop.
package tui

import (
	"context"
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/LangerSword/ttftop/internal/client"
	"github.com/LangerSword/ttftop/internal/cost"
	"github.com/LangerSword/ttftop/internal/demo"
	"github.com/LangerSword/ttftop/internal/fmtx"
	"github.com/LangerSword/ttftop/internal/metrics"
	"github.com/LangerSword/ttftop/internal/system"
)

const (
	minWidth  = 80
	minHeight = 24
	histCap   = 240
)

// tickMsg triggers one poll.
type tickMsg time.Time

type pollMsg struct {
	at     time.Time
	health client.Health
	props  client.Props
	slots  []client.Slot
	sys    system.Snapshot
	err    error
}

// Model is the dashboard state.
type Model struct {
	url      string
	interval time.Duration
	demoMode bool

	cl      *client.Client
	src     *demo.Source
	tracker *metrics.Tracker
	prev    *metrics.Snapshot
	sys     *system.Sampler

	health  client.Health
	props   client.Props
	slots   []client.Slot
	stats   metrics.Stats
	eqs     []cost.Equivalence
	sysSnap system.Snapshot

	genHist  []float64
	ttftHist []float64
	cpuHist  []float64
	coreHist [][]float64
	gpuHist  []float64
	memHist  []float64
	peakGen  float64
	peakProm float64
	peakTTFT float64

	paused    bool
	cursor    int
	lastErr   error
	width     int
	height    int
	startedAt time.Time

	genMeter    meter
	promptMeter meter
	ttftMeter   meter
	kvMeter     meter
	cloudMeter  meter
	cpuMeter    meter
	gpuMeter    meter
	vramMeter   meter
	memMeter    meter
	swapMeter   meter
}

// New builds a dashboard for one llama.cpp server, or a demo source.
func New(url string, interval time.Duration, demoMode bool) (Model, error) {
	m := Model{
		url:         url,
		interval:    interval,
		demoMode:    demoMode,
		tracker:     metrics.NewTracker(),
		sys:         system.New(),
		startedAt:   time.Now(),
		genMeter:    newMeter("#565f89", "#9ece6a"),
		promptMeter: newMeter("#7dcfff", "#9ece6a"),
		ttftMeter:   newMeter("#9ece6a", "#f7768e"),
		kvMeter:     newMeter("#7dcfff", "#bb9af7"),
		cloudMeter:  newMeter("#7dcfff", "#e0af68"),
		cpuMeter:    newMeter("#565f89", "#7dcfff"),
		gpuMeter:    newMeter("#565f89", "#bb9af7"),
		vramMeter:   newMeter("#565f89", "#e0af68"),
		memMeter:    newMeter("#565f89", "#9ece6a"),
		swapMeter:   newMeter("#e0af68", "#f7768e"),
	}
	if demoMode {
		m.src = demo.New(time.Now().UnixNano())
		m.props = client.Props{
			ModelPath:  "qwen4-35b-a3b-iq3_xxs.gguf",
			ModelFType: "IQ3_XXS",
			BuildInfo:  "demo",
			TotalSlots: 1,
		}
		m.health = client.Health{Status: "ok"}
	} else {
		c, err := client.New(url)
		if err != nil {
			return Model{}, err
		}
		m.cl = c
	}
	return m, nil
}

// Init starts the poll loop.
func (m Model) Init() tea.Cmd {
	return tea.Batch(m.tick(), m.poll)
}

func (m Model) tick() tea.Cmd {
	return tea.Tick(m.interval, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// Poll fetches one snapshot. Exported for --once.
func (m Model) Poll() tea.Msg { return m.poll() }

func (m Model) poll() tea.Msg {
	now := time.Now()
	var sys system.Snapshot
	if m.sys != nil {
		sys = m.sys.Sample()
	}
	if m.demoMode {
		if m.src == nil {
			return pollMsg{at: now, sys: sys, err: fmt.Errorf("demo source not initialised")}
		}
		return pollMsg{
			at:     now,
			health: client.Health{Status: "ok"},
			props:  m.props,
			slots:  m.src.Next(now),
			sys:    sys,
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	health, err := m.cl.Health(ctx)
	if err != nil {
		return pollMsg{at: now, sys: sys, err: err}
	}
	props, err := m.cl.Props(ctx)
	if err != nil {
		return pollMsg{at: now, health: health, sys: sys, err: err}
	}
	slots, err := m.cl.Slots(ctx)
	if err != nil {
		return pollMsg{at: now, health: health, props: props, sys: sys, err: err}
	}
	return pollMsg{at: now, health: health, props: props, slots: slots, sys: sys}
}

// Update handles ticks, snapshots and keys.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case tickMsg:
		if m.paused {
			return m, m.tick()
		}
		return m, tea.Batch(m.tick(), m.poll)

	case pollMsg:
		m.ingest(msg)
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "r":
			if m.paused {
				m.paused = false
			}
			return m, m.poll
		case "p", " ":
			m.paused = !m.paused
			if !m.paused {
				return m, m.poll
			}
			return m, nil
		case "+", "=":
			m.interval += 100 * time.Millisecond
			if m.interval > 2*time.Second {
				m.interval = 2 * time.Second
			}
			return m, nil
		case "-", "_":
			m.interval -= 100 * time.Millisecond
			if m.interval < 100*time.Millisecond {
				m.interval = 100 * time.Millisecond
			}
			return m, nil
		case "c":
			m.genHist = nil
			m.ttftHist = nil
			m.peakGen, m.peakProm, m.peakTTFT = 0, 0, 0
			return m, nil
		case "up", "k":
			if n := len(m.slotRows()); n > 0 {
				m.cursor = clampInt(m.cursor-1, 0, n-1)
			}
			return m, nil
		case "down", "j":
			if n := len(m.slotRows()); n > 0 {
				m.cursor = clampInt(m.cursor+1, 0, n-1)
			}
			return m, nil
		}
	}
	return m, nil
}

func (m *Model) ingest(msg pollMsg) {
	m.sysSnap = msg.sys
	m.cpuHist = pushCapped(m.cpuHist, msg.sys.CPU.Usage, histCap)
	if n := len(msg.sys.CPU.PerCore); n > 0 {
		if len(m.coreHist) != n {
			m.coreHist = make([][]float64, n)
		}
		for i, v := range msg.sys.CPU.PerCore {
			m.coreHist[i] = pushCapped(m.coreHist[i], v, 60)
		}
	}
	m.memHist = pushCapped(m.memHist, msg.sys.Mem.UsedFrac, histCap)
	gpuUtil := 0.0
	if len(msg.sys.GPUs) > 0 {
		gpuUtil = msg.sys.GPUs[0].Util
	}
	m.gpuHist = pushCapped(m.gpuHist, gpuUtil, histCap)

	if msg.err != nil {
		m.lastErr = msg.err
		m.health.Status = "offline"
		return
	}
	m.lastErr = nil
	m.health = msg.health
	m.props = msg.props
	m.slots = msg.slots

	snap := &metrics.Snapshot{At: msg.at, Slots: msg.slots}
	m.tracker.Record(m.prev, snap)
	m.prev = snap
	m.stats = m.tracker.Stats(len(msg.slots), ProcessingCount(msg.slots))
	m.eqs = cost.ForTokenVolume(m.stats.TotalPrompt, m.stats.TotalDecoded)

	m.genHist = pushCapped(m.genHist, m.stats.LastGenTPS, histCap)
	ttft := m.stats.LastTTFT.Seconds()
	if ttft == 0 && len(m.ttftHist) > 0 {
		// TTFT is undefined between requests; hold the last measured value so
		// the graph reads as a step line instead of a square wave.
		ttft = m.ttftHist[len(m.ttftHist)-1]
	}
	m.ttftHist = pushCapped(m.ttftHist, ttft, histCap)
	m.peakGen = math.Max(m.peakGen, m.stats.LastGenTPS)
	m.peakProm = math.Max(m.peakProm, m.stats.LastPromptTPS)
	m.peakTTFT = math.Max(m.peakTTFT, m.stats.LastTTFT.Seconds())
}

func pushCapped(vals []float64, v float64, limit int) []float64 {
	vals = append(vals, v)
	if len(vals) > limit {
		vals = vals[len(vals)-limit:]
	}
	return vals
}

// ProcessingCount returns the number of slots currently running a request.
func ProcessingCount(slots []client.Slot) int {
	n := 0
	for _, s := range slots {
		if s.IsProcessing {
			n++
		}
	}
	return n
}

// View renders a frame that fills the terminal exactly.
func (m Model) View() string {
	w, h := m.width, m.height
	if w <= 0 || h <= 0 {
		return ""
	}
	if w < minWidth || h < minHeight {
		msg := stRed.Render(fmt.Sprintf("ttftop needs %dx%d — now %dx%d", minWidth, minHeight, w, h))
		return fitScreen(lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, msg), w, h)
	}

	mainH := h - 2
	sysH := int(math.Round(float64(mainH) * 0.24))
	sysH = clampInt(sysH, 7, 12)
	if sysH > mainH-8 {
		sysH = maxInt(4, mainH-8)
	}
	infH := mainH - sysH

	cpuW := int(math.Round(float64(w) * 0.46))
	gpuW := int(math.Round(float64(w) * 0.30))
	memW := w - cpuW - gpuW

	leftW := int(math.Round(float64(w) * 0.36))
	leftW = clampInt(leftW, 34, w-44)
	rightW := w - leftW

	leftTopH := int(math.Round(float64(infH) * 0.34))
	leftTopH = clampInt(leftTopH, 5, maxInt(5, infH-8))
	leftMidH := int(math.Round(float64(infH) * 0.26))
	leftMidH = clampInt(leftMidH, 3, maxInt(3, infH-leftTopH-5))
	leftBotH := infH - leftTopH - leftMidH

	rightTopH := int(math.Round(float64(infH) * 0.50))
	rightTopH = clampInt(rightTopH, 5, maxInt(5, infH-6))
	rightBotH := infH - rightTopH

	sysRow := lipgloss.JoinHorizontal(lipgloss.Top,
		m.cpuBox(cpuW, sysH).render(),
		m.gpuBox(gpuW, sysH).render(),
		m.memBox(memW, sysH).render(),
	)
	left := strings.Join([]string{
		m.throughputBox(leftW, leftTopH).render(),
		m.contextBox(leftW, leftMidH).render(),
		m.cloudBox(leftW, leftBotH).render(),
	}, "\n")
	right := strings.Join([]string{
		m.graphBox(rightW, rightTopH).render(),
		m.slotsBox(rightW, rightBotH).render(),
	}, "\n")

	frame := strings.Join([]string{
		m.topBar(w),
		sysRow,
		lipgloss.JoinHorizontal(lipgloss.Top, left, right),
		m.bottomBar(w),
	}, "\n")
	return fitScreen(frame, w, h)
}

func (m Model) topBar(w int) string {
	status, style := "online", stGreen
	switch {
	case m.paused:
		status, style = "paused", stAmber
	case m.health.Status == "offline" || m.lastErr != nil:
		status, style = "offline", stRed
	}
	items := []barItem{
		{"ttftop", stAccent.Bold(true)},
		{shortModel(m.props.ModelPath), stDim},
		{"● " + status, style},
		{time.Now().Format("15:04:05"), stValue},
		{fmt.Sprintf("- %s +", m.interval), stDim},
	}
	if m.demoMode {
		items = append(items, barItem{"demo", stAmber.Bold(true)})
	}
	return renderBar(w, items, false)
}

func (m Model) bottomBar(w int) string {
	resume := "pause"
	if m.paused {
		resume = "resume"
	}
	items := []barItem{
		{"q quit", stDim},
		{"r refresh", stDim},
		{"p " + resume, stDim},
		{"+/- rate", stDim},
		{"c clear", stDim},
		{"↑↓ select", stDim},
	}
	if m.lastErr != nil {
		items = append(items, barItem{shortErr(m.lastErr.Error(), 32), stRed})
	}
	return renderBar(w, items, true)
}

func (m Model) cpuBox(w, h int) boxSpec {
	cpu := m.sysSnap.CPU
	innerW, innerH := w-2, h-2
	meterW := clampInt(innerW-24, 6, 14)
	head := stDim.Render("CPU  ") + m.cpuMeter.view(cpu.Usage, meterW) +
		" " + stValue.Render(fmt.Sprintf("%3.0f%%", cpu.Usage*100))
	if cpu.TempC > 0 {
		head += " " + tempStyle(cpu.TempC).Render(fmt.Sprintf("%.0f°C", cpu.TempC))
	}
	if cpu.MHz > 0 && innerW > 34 {
		head += " " + stDim.Render(fmt.Sprintf("%.1fG", cpu.MHz/1000))
	}
	if innerW > 42 && len(m.cpuHist) > 1 {
		head += " " + renderGraph(m.cpuHist, 8, 1, 1)[0]
	}
	rows := []string{head}
	cols := 4
	if innerW < 44 {
		cols = 2
	}
	cellW := innerW / cols
	avail := innerH - 1
	for r := 0; r < avail; r++ {
		var line string
		for c := 0; c < cols; c++ {
			idx := r*cols + c
			if idx >= len(cpu.PerCore) || idx >= cols*avail {
				break
			}
			line += coreCell(idx, cpu.PerCore[idx], m.coreHistAt(idx), cellW)
		}
		if line == "" {
			break
		}
		rows = append(rows, line)
	}
	if len(rows) < innerH && cpu.Model != "" {
		rows = append(rows, stDim.Render(padTo(cpu.Model, innerW)))
	}
	if len(rows) < innerH && len(m.cpuHist) > 1 {
		rows = append(rows, stDim.Render("HIST ")+renderGraph(m.cpuHist, maxInt(1, innerW-5), 1, 1)[0])
	}
	foot := fmt.Sprintf("load %.2f %.2f %.2f", cpu.Load[0], cpu.Load[1], cpu.Load[2])
	if innerW < 30 {
		foot = fmt.Sprintf("load %.2f", cpu.Load[0])
	}
	right := fmt.Sprintf("%.0f%%", cpu.Usage*100)
	if cpu.TempC > 0 {
		right += fmt.Sprintf(" · %.0f°C", cpu.TempC)
	}
	if cpu.Threads > 0 && innerW > 50 {
		right += fmt.Sprintf(" · %dt", cpu.Threads)
	}
	return boxSpec{
		title:  "cpu",
		right:  right,
		foot:   foot,
		accent: cAccent,
		w:      w,
		h:      h,
		lines:  rows,
	}
}

func (m Model) gpuBox(w, h int) boxSpec {
	innerW, innerH := w-2, h-2
	if len(m.sysSnap.GPUs) == 0 {
		rows := []string{stDim.Render("no GPU telemetry")}
		if innerH > 2 {
			rows = append(rows, stDim.Render("nvidia-smi not found"))
		}
		return boxSpec{title: "gpu", right: "—", foot: "gpu", accent: cPurple, w: w, h: h, lines: rows}
	}
	g := m.sysSnap.GPUs[0]
	meterW := clampInt(innerW-26, 6, 12)
	head := stDim.Render("GPU  ") + m.gpuMeter.view(g.Util, meterW) +
		" " + stValue.Render(fmt.Sprintf("%3.0f%%", g.Util*100))
	if g.TempC > 0 {
		head += " " + tempStyle(g.TempC).Render(fmt.Sprintf("%.0f°C", g.TempC))
	}
	if g.PowerW > 0 {
		head += " " + stDim.Render(fmt.Sprintf("%.0fW", g.PowerW))
	}
	vram := 0.0
	if g.MemTotal > 0 {
		vram = float64(g.MemUsed) / float64(g.MemTotal)
	}
	rows := []string{
		head,
		stDim.Render("VRAM ") + m.vramMeter.view(vram, meterW) + " " +
			stValue.Render(fmt.Sprintf("%s/%s", fmtx.Size(g.MemUsed), fmtx.Size(g.MemTotal))),
	}
	if innerH > 3 {
		rows = append(rows, stDim.Render(padTo(g.Name, innerW)))
	}
	if len(rows) < innerH && len(m.gpuHist) > 1 {
		rows = append(rows, renderGraph(m.gpuHist, innerW, 1, 1)[0])
	}
	right := fmt.Sprintf("%.0f%%", g.Util*100)
	if g.TempC > 0 {
		right += fmt.Sprintf(" · %.0f°C", g.TempC)
	}
	return boxSpec{
		title:  "gpu",
		right:  right,
		foot:   "gpu 0",
		accent: cPurple,
		w:      w,
		h:      h,
		lines:  rows,
	}
}

func (m Model) memBox(w, h int) boxSpec {
	mem := m.sysSnap.Mem
	innerW, innerH := w-2, h-2
	meterW := clampInt(innerW-22, 4, 10)
	rows := []string{
		stDim.Render("MEM  ") + m.memMeter.view(mem.UsedFrac, meterW) +
			" " + stValue.Render(fmt.Sprintf("%3.0f%%", mem.UsedFrac*100)),
		stDim.Render("SWAP ") + m.swapMeter.view(mem.SwapFrac, meterW) +
			" " + stValue.Render(fmt.Sprintf("%3.0f%%", mem.SwapFrac*100)),
	}
	if innerH > 2 {
		rows = append(rows, stDim.Render(fmtx.Size(mem.Used)+" / "+fmtx.Size(mem.Total)))
	}
	if innerH > 3 {
		rows = append(rows, stDim.Render("cache "+fmtx.Size(mem.Cached)+" · avail "+fmtx.Size(mem.Available)))
	}
	if len(rows) < innerH && len(m.memHist) > 1 {
		rows = append(rows, renderGraph(m.memHist, innerW, 1, 1)[0])
	}
	return boxSpec{
		title:  "memory",
		right:  fmt.Sprintf("%.0f%%", mem.UsedFrac*100),
		foot:   fmtx.Size(mem.Total) + " total",
		accent: cGreen,
		w:      w,
		h:      h,
		lines:  rows,
	}
}

func (m Model) coreHistAt(i int) []float64 {
	if i >= 0 && i < len(m.coreHist) {
		return m.coreHist[i]
	}
	return nil
}

func coreCell(i int, frac float64, hist []float64, w int) string {
	if w < 8 {
		return ""
	}
	barW := clampInt(w-8, 3, 8)
	spark := ""
	if len(hist) > 1 {
		if g := renderGraph(hist, barW, 1, 1); len(g) > 0 {
			spark = g[0]
		}
	}
	if spark == "" {
		spark = miniBar(frac, barW)
	}
	cell := stDim.Render(fmt.Sprintf("C%-2d", i)) +
		spark +
		stValue.Render(fmt.Sprintf("%3.0f%%", frac*100))
	if w < 9 {
		return padTo(cell, w)
	}
	return padTo(cell, w-1) + " "
}

func tempStyle(v float64) lipgloss.Style {
	switch {
	case v >= 85:
		return stRed
	case v >= 70:
		return stAmber
	default:
		return stGreen
	}
}

func (m Model) throughputBox(w, h int) boxSpec {
	innerW := w - 2
	meterW := clampInt(innerW-19, 6, 26)
	rows := []string{
		meterRow("GEN", m.genMeter, ratio(m.stats.LastGenTPS, m.peakGen), fmtx.TPS(m.stats.LastGenTPS), meterW),
		meterRow("PROMPT", m.promptMeter, ratio(m.stats.LastPromptTPS, m.peakProm), fmtx.TPS(m.stats.LastPromptTPS), meterW),
		meterRow("TTFT", m.ttftMeter, ratio(m.stats.LastTTFT.Seconds(), m.peakTTFT), fmtx.Dur(m.stats.LastTTFT), meterW),
		statRow("TOKENS", fmtx.Int(m.stats.TotalPrompt)+" in / "+fmtx.Int(m.stats.TotalDecoded)+" out"),
		statRow("REQS", fmt.Sprintf("%d total · %d done · %d live", m.stats.Requests, m.stats.Completed, m.stats.SlotsProcessing)),
	}
	if h-2 > len(rows)+1 {
		peak := fmt.Sprintf("gen %s · ttft %s", fmtx.TPS(m.peakGen), fmtx.Dur(seconds(m.peakTTFT)))
		if innerW > 50 {
			peak = fmt.Sprintf("gen %s · prompt %s · ttft %s",
				fmtx.TPS(m.peakGen), fmtx.TPS(m.peakProm), fmtx.Dur(seconds(m.peakTTFT)))
		}
		rows = append(rows, statRow("PEAK", peak))
	}
	if h-2 > len(rows)+1 {
		last := "—"
		if m.stats.LastTaskID > 0 {
			last = fmt.Sprintf("task %d · %s tok · %s",
				m.stats.LastTaskID, fmtx.Int(m.stats.LastDecoded), fmtx.Dur(m.stats.LastTTFT))
			if innerW > 50 {
				last += " · " + fmtx.TPS(m.stats.LastGenTPS)
			}
		}
		rows = append(rows, statRow("LIVE", last))
	}
	if h-2 > len(rows)+2 && len(m.genHist) > 1 && innerW > 12 {
		rows = append(rows, "")
		rows = append(rows, stDim.Render("HIST  ")+stGreen.Render(Spark(m.genHist, innerW-6)))
	}
	if h-2 > len(rows)+1 && len(m.ttftHist) > 1 && innerW > 12 {
		rows = append(rows, stDim.Render("TTFT  ")+stAmber.Render(Spark(m.ttftHist, innerW-6)))
	}
	return boxSpec{
		title:  "throughput",
		right:  fmtx.TPS(m.stats.LastGenTPS),
		foot:   "session " + fmtx.Dur(time.Since(m.startedAt)),
		accent: cAccent,
		w:      w,
		h:      h,
		lines:  rows,
	}
}

func (m Model) contextBox(w, h int) boxSpec {
	innerW := w - 2
	frac := kvFrac(m.slots)
	meterW := clampInt(innerW-17, 6, 20)
	ctx := 0
	cache := 0
	prompt := 0
	for _, s := range m.slots {
		if s.NCtx > ctx {
			ctx = s.NCtx
		}
		cache += s.NPromptTokensCache
		prompt += s.NPromptTokens
	}
	rows := []string{
		meterRow("KV", m.kvMeter, frac, fmtx.Pct(frac*100), meterW),
		statRow("USED", fmtx.Int(kvUsed(m.slots))+" / "+fmtx.Int(kvTotal(m.slots))+" tok"),
		statRow("FREE", fmtx.Int(maxInt(0, kvTotal(m.slots)-kvUsed(m.slots)))+" tok"),
		statRow("CACHE", fmtx.Int(cache)+" tok"),
		statRow("CTX", fmtx.Int(ctx)+" tok · "+plural(len(m.slots), "slot")),
	}
	if h-2 > len(rows) && prompt > 0 {
		rows = append(rows, statRow("REUSE", fmtx.Pct(float64(cache)/float64(prompt)*100)))
	}
	return boxSpec{
		title:  "context",
		right:  fmtx.Pct(frac * 100),
		foot:   "ctx " + fmtx.Int(ctx),
		accent: cGreen,
		w:      w,
		h:      h,
		lines:  rows,
	}
}

func (m Model) cloudBox(w, h int) boxSpec {
	innerW, innerH := w-2, h-2
	rows := []string{statRow("SESSION", fmtx.Int(m.stats.TotalPrompt)+" in / "+fmtx.Int(m.stats.TotalDecoded)+" out")}
	tokens := m.stats.TotalPrompt + m.stats.TotalDecoded
	if tokens == 0 {
		rows = append(rows, stDim.Render("  no tokens yet — run a request"))
	} else {
		maxCost := 0.0
		if len(m.eqs) > 0 {
			maxCost = m.eqs[len(m.eqs)-1].Total
		}
		labelW := clampInt(innerW-24, 10, 22)
		meterW := clampInt(innerW-labelW-12, 4, 10)
		for _, e := range m.eqs {
			if len(rows)+3 >= innerH {
				break
			}
			frac := 0.0
			if maxCost > 0 {
				frac = e.Total / maxCost
			}
			row := stDim.Render(padTo(shortProvider(e.Provider.Name), labelW)) +
				" " + m.cloudMeter.view(frac, meterW) +
				" " + stValue.Render(rightTo(cost.FormatUSD(e.Total), 8))
			rows = append(rows, row)
		}
		if len(rows)+2 <= innerH && len(m.eqs) > 1 {
			saving := m.eqs[len(m.eqs)-1].Total - m.eqs[0].Total
			rows = append(rows, statRow("SAVE", cost.FormatUSD(saving)+" vs "+shortProvider(m.eqs[len(m.eqs)-1].Provider.Name)))
		}
	}
	rows = append(rows, stDim.Render("estimate · list price · no cache/batch"))
	right := ""
	if tokens > 0 && len(m.eqs) > 0 {
		right = cost.FormatUSD(m.eqs[0].Total)
	}
	return boxSpec{
		title:  "cloud equivalent",
		right:  right,
		foot:   "list price",
		accent: cAmber,
		w:      w,
		h:      h,
		lines:  rows,
	}
}

func (m Model) graphBox(w, h int) boxSpec {
	innerW, innerH := w-2, h-2
	var lines []string
	haveGen := len(m.genHist) > 0
	haveTTFT := len(m.ttftHist) > 0

	switch {
	case !haveGen:
		lines = []string{stDim.Render("  collecting samples…")}
	case innerH >= 10 && haveTTFT:
		genH := (innerH - 2) * 6 / 10
		genH = clampInt(genH, 3, innerH-4)
		ttftH := innerH - 2 - genH
		lines = append(lines, graphHeader("GEN", fmtx.TPS(m.stats.LastGenTPS), fmtx.TPS(m.peakGen), cGreen))
		lines = append(lines, renderGraph(m.genHist, innerW, genH, m.peakGen*1.15)...)
		lines = append(lines, graphHeader("TTFT", fmtx.Dur(m.stats.LastTTFT), fmtx.Dur(seconds(m.peakTTFT)), cAmber))
		lines = append(lines, renderLineGraph(m.ttftHist, innerW, ttftH, m.peakTTFT*1.15)...)
	default:
		gh := maxInt(1, innerH-1)
		lines = append(lines, graphHeader("GEN", fmtx.TPS(m.stats.LastGenTPS), fmtx.TPS(m.peakGen), cGreen))
		lines = append(lines, renderGraph(m.genHist, innerW, gh, m.peakGen*1.15)...)
	}
	return boxSpec{
		title:  "token history",
		right:  fmtx.TPS(m.stats.LastGenTPS),
		foot:   "window 2m",
		accent: cPurple,
		w:      w,
		h:      h,
		lines:  lines,
	}
}

func (m Model) slotsBox(w, h int) boxSpec {
	innerW, innerH := w-2, h-2
	rows := m.slotRows()
	cur := m.cursor
	if cur >= len(rows) {
		cur = len(rows) - 1
	}
	if cur < 0 {
		cur = 0
	}

	lines := []string{slotHeader(innerW)}
	maxRows := maxInt(1, innerH-1)
	if len(rows) == 0 {
		lines = append(lines, stDim.Render("  no requests yet — traffic fills this box"))
	}
	for i, r := range rows {
		if i >= maxRows {
			break
		}
		lines = append(lines, slotLine(r, innerW, i == cur))
	}
	if len(rows) > 0 && innerH >= 6 {
		r := rows[cur]
		detail := []string{
			stOutline.Render(strings.Repeat("─", innerW)),
			stDim.Render(fmt.Sprintf("selected  task %d · slot %d · %s", r.task, r.slot, r.state)),
			stDim.Render(fmt.Sprintf("prompt %s · decoded %s · ttft %s · gen %s",
				r.prompt, fmtx.Int(r.decoded), fmtx.Dur(r.ttft), fmtx.TPS(r.gen))),
		}
		if pad := innerH - len(lines) - len(detail); pad >= 0 {
			for i := 0; i < pad; i++ {
				lines = append(lines, "")
			}
			lines = append(lines, detail...)
		}
	}
	live := 0
	for _, r := range rows {
		if r.live {
			live++
		}
	}
	return boxSpec{
		title:  "slots",
		right:  fmt.Sprintf("%d req", m.stats.Requests),
		foot:   fmt.Sprintf("↑↓ select · %d live · %d done", live, len(rows)-live),
		accent: cBlue,
		w:      w,
		h:      h,
		lines:  lines,
	}
}

type slotRow struct {
	slot, task int
	state      string
	prompt     string
	decoded    int
	ttft       time.Duration
	gen        float64
	live       bool
}

func (m Model) slotRows() []slotRow {
	var rows []slotRow
	for _, r := range m.tracker.Active() {
		prompt := fmtx.Int(r.PromptTokens)
		for _, s := range m.slots {
			if s.ID == r.SlotID {
				prompt = fmtx.Int(s.NPromptTokensProcessed) + "/" + fmtx.Int(s.NPromptTokens)
				break
			}
		}
		state := "prompting"
		if r.Decoded > 0 {
			state = "generating"
		}
		rows = append(rows, slotRow{
			slot: r.SlotID, task: r.TaskID, state: state, prompt: prompt,
			decoded: r.Decoded, ttft: r.TTFTOrZero(), gen: r.GenTPS, live: true,
		})
	}
	hist := m.tracker.History()
	for i := len(hist) - 1; i >= 0 && len(rows) < 60; i-- {
		r := hist[i]
		rows = append(rows, slotRow{
			slot: r.SlotID, task: r.TaskID, state: "done", prompt: fmtx.Int(r.PromptTokens),
			decoded: r.Decoded, ttft: r.TTFTOrZero(), gen: r.GenTPS,
		})
	}
	return rows
}

func slotHeader(innerW int) string {
	if innerW >= 64 {
		return stDim.Render(fmt.Sprintf(" %-4s %-5s %-11s %-14s %-8s %-7s %s",
			"slot", "task", "state", "prompt", "decoded", "ttft", "gen"))
	}
	return stDim.Render(fmt.Sprintf(" %-3s %-4s %-9s %-11s %s",
		"slot", "task", "state", "prompt", "ttft"))
}

func slotLine(r slotRow, innerW int, selected bool) string {
	state := r.state
	if innerW < 64 {
		switch state {
		case "generating":
			state = "gen"
		case "prompting":
			state = "prompt"
		}
	}
	var line string
	if innerW >= 64 {
		line = fmt.Sprintf(" %-4d %-5d %-11s %-14s %-8d %-7s %s",
			r.slot, r.task, state, r.prompt, r.decoded, fmtx.Dur(r.ttft), fmtx.TPS(r.gen))
	} else {
		line = fmt.Sprintf(" %-3d %-4d %-9s %-11s %s",
			r.slot, r.task, state, r.prompt, fmtx.Dur(r.ttft))
	}
	line = padTo(line, innerW)
	if selected && len(line) > 1 {
		line = "▸ " + line[1:len(line)-1]
	}
	switch {
	case selected:
		return stSelected.Render(line)
	case r.live:
		return stValue.Render(line)
	default:
		return stDim.Render(line)
	}
}

func meterRow(label string, m meter, frac float64, value string, meterW int) string {
	return stDim.Render(fmt.Sprintf("%-6s", label)) +
		m.view(frac, meterW) +
		" " + stValue.Render(fmt.Sprintf("%-10s", value))
}

func statRow(label, value string) string {
	return stDim.Render(fmt.Sprintf("%-6s", label)) + " " + stValue.Render(value)
}

func graphHeader(label, value, peak string, col lipgloss.Color) string {
	return lipgloss.NewStyle().Foreground(col).Bold(true).Render(fmt.Sprintf("%-5s", label)) +
		stValue.Render(fmt.Sprintf("%-10s", value)) +
		stDim.Render("peak "+peak)
}

func ratio(v, peak float64) float64 {
	if peak <= 0 {
		return 0
	}
	return clamp01(v / peak)
}

func seconds(v float64) time.Duration {
	return time.Duration(v * float64(time.Second))
}

func shortModel(p string) string {
	if p == "" {
		return "no model"
	}
	s := filepath.Base(p)
	s = strings.TrimSuffix(s, ".gguf")
	if len(s) > 26 {
		s = s[:25] + "…"
	}
	return s
}

// shortProvider drops parenthetical qualifiers so cost rows stay legible.
func shortProvider(s string) string {
	if i := strings.Index(s, " ("); i > 0 {
		return s[:i]
	}
	return s
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}

func kvUsed(slots []client.Slot) int {
	total := 0
	for _, s := range slots {
		total += s.KVUsed()
	}
	return total
}

func kvTotal(slots []client.Slot) int {
	total := 0
	for _, s := range slots {
		total += s.NCtx
	}
	return total
}

func kvFrac(slots []client.Slot) float64 {
	t := kvTotal(slots)
	if t <= 0 {
		return 0
	}
	return float64(kvUsed(slots)) / float64(t)
}

// Report is the plain-text one-shot view for --once.
func Report(health client.Health, props client.Props, stats metrics.Stats, slots []client.Slot, eqs []cost.Equivalence, url string, up time.Duration, sys system.Snapshot, lastErr error) string {
	model := "unknown model"
	if props.ModelPath != "" {
		model = filepath.Base(props.ModelPath)
	}
	quant := props.ModelFType
	if quant == "" {
		quant = "—"
	}
	ctx := 0
	for _, s := range slots {
		if s.NCtx > 0 {
			ctx = s.NCtx
			break
		}
	}
	status := health.Status
	if status == "" {
		status = "unknown"
	}
	if lastErr != nil {
		status = "offline: " + lastErr.Error()
	}
	var b strings.Builder
	fmt.Fprintf(&b, "ttftop · %s · %s\n", url, status)
	fmt.Fprintf(&b, "model: %s (%s) · ctx %s · %s · up %s\n",
		model, quant, fmtx.Int(ctx), plural(props.TotalSlots, "slot"), fmtx.Dur(up))
	fmt.Fprintf(&b, "ttft: last %s · avg %s\n", fmtx.Dur(stats.LastTTFT), fmtx.Dur(stats.AvgTTFT))
	fmt.Fprintf(&b, "prompt: %s · avg %s\n", fmtx.TPS(stats.LastPromptTPS), fmtx.TPS(stats.AvgPromptTPS))
	fmt.Fprintf(&b, "gen: %s · avg %s\n", fmtx.TPS(stats.LastGenTPS), fmtx.TPS(stats.AvgGenTPS))
	fmt.Fprintf(&b, "tokens: %s in / %s out · %d req · %d done\n",
		fmtx.Int(stats.TotalPrompt), fmtx.Int(stats.TotalDecoded), stats.Requests, stats.Completed)
	fmt.Fprintf(&b, "kv: %s %s  %s/%s\n", fmtx.Bar(kvFrac(slots), 18),
		fmtx.Pct(kvFrac(slots)*100), fmtx.Int(kvUsed(slots)), fmtx.Int(kvTotal(slots)))
	gpu := "—"
	if len(sys.GPUs) > 0 {
		g := sys.GPUs[0]
		gpu = fmt.Sprintf("%.0f%% %.0f°C %s/%s", g.Util*100, g.TempC, fmtx.Size(g.MemUsed), fmtx.Size(g.MemTotal))
	}
	fmt.Fprintf(&b, "system: cpu %.0f%% %.0f°C %.1fGHz · mem %s/%s · gpu %s\n",
		sys.CPU.Usage*100, sys.CPU.TempC, sys.CPU.MHz/1000,
		fmtx.Size(sys.Mem.Used), fmtx.Size(sys.Mem.Total), gpu)
	if len(eqs) > 0 && stats.TotalPrompt+stats.TotalDecoded > 0 {
		b.WriteString("cloud equivalent:")
		for i, e := range eqs {
			if i >= 4 {
				break
			}
			fmt.Fprintf(&b, "  %s %s", e.Provider.Name, cost.FormatUSD(e.Total))
		}
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n")
}
