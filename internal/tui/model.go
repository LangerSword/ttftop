// Package tui implements the ttftop Bubble Tea dashboard.
package tui

import (
	"context"
	"fmt"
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
)

var (
	colAccent = lipgloss.Color("45")
	colGood   = lipgloss.Color("42")
	colWarn   = lipgloss.Color("214")
	colDim    = lipgloss.Color("240")
	colText   = lipgloss.Color("252")
	colBorder = lipgloss.Color("238")
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	dimStyle   = lipgloss.NewStyle().Foreground(colDim)
	valueStyle = lipgloss.NewStyle().Bold(true).Foreground(colText)
	labelStyle = lipgloss.NewStyle().Foreground(colDim)
	goodStyle  = lipgloss.NewStyle().Foreground(colGood)
	warnStyle  = lipgloss.NewStyle().Foreground(colWarn)
)

// tickMsg triggers one poll.
type tickMsg time.Time

type pollMsg struct {
	at     time.Time
	health client.Health
	props  client.Props
	slots  []client.Slot
	err    error
}

// Model is the dashboard state.
type Model struct {
	url       string
	interval  time.Duration
	demoMode  bool
	cl        *client.Client
	src       *demo.Source
	tracker   *metrics.Tracker
	prev      *metrics.Snapshot
	health    client.Health
	props     client.Props
	slots     []client.Slot
	stats     metrics.Stats
	eqs       []cost.Equivalence
	genHist   []float64
	ttftHist  []float64
	lastErr   error
	width     int
	height    int
	startedAt time.Time
}

// New builds a dashboard for one llama.cpp server, or a demo source.
func New(url string, interval time.Duration, demoMode bool) (Model, error) {
	m := Model{
		url:       url,
		interval:  interval,
		demoMode:  demoMode,
		tracker:   metrics.NewTracker(),
		startedAt: time.Now(),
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

// poll fetches one snapshot. Exported for --once.
func (m Model) Poll() tea.Msg { return m.poll() }

func (m Model) poll() tea.Msg {
	now := time.Now()
	if m.demoMode {
		if m.src == nil {
			return pollMsg{at: now, err: fmt.Errorf("demo source not initialised")}
		}
		return pollMsg{
			at:     now,
			health: client.Health{Status: "ok"},
			props:  m.props,
			slots:  m.src.Next(now),
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	health, err := m.cl.Health(ctx)
	if err != nil {
		return pollMsg{at: now, err: err}
	}
	props, err := m.cl.Props(ctx)
	if err != nil {
		return pollMsg{at: now, health: health, err: err}
	}
	slots, err := m.cl.Slots(ctx)
	if err != nil {
		return pollMsg{at: now, health: health, props: props, err: err}
	}
	return pollMsg{at: now, health: health, props: props, slots: slots}
}

// Update handles ticks, snapshots and keys.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case tickMsg:
		return m, tea.Batch(m.tick(), m.poll)

	case pollMsg:
		m.ingest(msg)
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "r":
			return m, m.poll
		}
	}
	return m, nil
}

func (m *Model) ingest(msg pollMsg) {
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
	m.genHist = pushCapped(m.genHist, m.stats.LastGenTPS, 60)
	m.ttftHist = pushCapped(m.ttftHist, m.stats.LastTTFT.Seconds(), 60)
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

// View renders the dashboard.
func (m Model) View() string {
	w := m.width
	if w <= 0 {
		w = 100
	}
	if w < 64 || (m.height > 0 && m.height < 18) {
		return lipgloss.Place(w, 6, lipgloss.Center, lipgloss.Center,
			warnStyle.Render("terminal too small — ttftop needs 64x18"))
	}

	inner := w - 4
	up := time.Since(m.startedAt)
	if !m.stats.StartedAt.IsZero() {
		up = time.Since(m.stats.StartedAt)
	}

	// Header.
	dot := goodStyle.Render("●")
	status := "online"
	if m.health.Status == "offline" {
		dot = warnStyle.Render("●")
		status = "offline"
	} else if m.health.Status == "ok" && m.lastErr == nil {
		status = "online"
	}
	left := titleStyle.Render("ttftop") + dimStyle.Render("  local inference dashboard")
	right := dot + " " + dimStyle.Render(status+"  "+m.url)
	lines := []string{spread(left, right, w)}

	// Model line.
	model := "unknown model"
	if m.props.ModelPath != "" {
		model = filepath.Base(m.props.ModelPath)
	}
	quant := m.props.ModelFType
	if quant == "" {
		quant = "—"
	}
	ctx := 0
	for _, s := range m.slots {
		if s.NCtx > 0 {
			ctx = s.NCtx
			break
		}
	}
	meta := fmt.Sprintf("%s · %s · ctx %s · %s · up %s",
		model, quant, fmtx.Int(ctx), plural(m.props.TotalSlots, "slot"), fmtx.Dur(up))
	if m.props.IsSleeping {
		meta += " · sleeping"
	}
	lines = append(lines, dimStyle.Render(truncate(meta, w)), "")

	// Stats panel.
	statLines := []string{
		statPair("TTFT", fmtx.Dur(m.stats.LastTTFT), "avg "+fmtx.Dur(m.stats.AvgTTFT), inner),
		statPair("PROMPT", fmtx.TPS(m.stats.LastPromptTPS), "avg "+fmtx.TPS(m.stats.AvgPromptTPS), inner),
		statPair("GEN", genLine(m.stats.LastGenTPS), sparkLine(m.genHist, 18), inner),
		statPair("TOKENS", fmtx.Int(m.stats.TotalPrompt)+" in / "+fmtx.Int(m.stats.TotalDecoded)+" out", fmtx.Int(m.stats.Requests)+" req · "+fmtx.Int(m.stats.Completed)+" done", inner),
		"  " + dimStyle.Render("KV   ") + fmtx.Bar(kvFrac(m.slots), 18) + " " + fmtx.Pct(kvFrac(m.slots)*100) + dimStyle.Render("  "+fmtx.Int(kvUsed(m.slots))+"/"+fmtx.Int(kvTotal(m.slots))),
	}
	lines = append(lines, panel("throughput", statLines, w, colAccent), "")

	// Slots panel.
	slotLines := m.slotLines(inner)
	lines = append(lines, panel("live slots", slotLines, w, colGood), "")

	// Cost panel appears when there is room for it.
	if m.height == 0 || m.height >= 28 {
		lines = append(lines, panel("cloud equivalent · this session", m.costLines(inner), w, colWarn), "")
	}

	// Footer.
	foot := dimStyle.Render("q quit · r refresh · " + m.interval.String() + " poll")
	if m.lastErr != nil {
		foot = warnStyle.Render("offline: " + truncate(m.lastErr.Error(), w-30))
	}
	lines = append(lines, foot)

	out := strings.Join(lines, "\n")
	return out
}

func (m Model) slotLines(inner int) []string {
	active := m.tracker.Active()
	hdr := fmt.Sprintf("  %-4s %-6s %-11s %-16s %-8s %-8s %s",
		"slot", "task", "state", "prompt", "decoded", "ttft", "gen")
	lines := []string{dimStyle.Render(hdr)}
	if len(active) == 0 {
		state := "idle — waiting for traffic"
		if len(m.slots) > 0 {
			state = "idle — " + plural(len(m.slots), "slot") + " attached"
		}
		lines = append(lines, dimStyle.Render("  "+state))
		return lines
	}
	for i, r := range active {
		if i >= 4 {
			lines = append(lines, dimStyle.Render(fmt.Sprintf("  … %d more", len(active)-4)))
			break
		}
		state := "prompting"
		if r.Decoded > 0 {
			state = "generating"
		}
		prompt := fmtx.Int(r.PromptTokens)
		for _, s := range m.slots {
			if s.ID == r.SlotID {
				prompt = fmtx.Int(s.NPromptTokensProcessed) + "/" + fmtx.Int(s.NPromptTokens)
				break
			}
		}
		row := fmt.Sprintf("  %-4d %-6d %-11s %-16s %-8s %-8s %s",
			r.SlotID, r.TaskID, state, prompt, fmtx.Int(r.Decoded),
			fmtx.Dur(r.TTFTOrZero()), fmtx.TPS(r.GenTPS))
		lines = append(lines, valueStyle.Render(truncate(row, inner)))
	}
	return lines
}

func (m Model) costLines(inner int) []string {
	if m.stats.TotalPrompt+m.stats.TotalDecoded == 0 {
		return []string{dimStyle.Render("  no tokens yet — run a request to price it")}
	}
	var lines []string
	for i, e := range m.eqs {
		if i >= 4 {
			break
		}
		name := truncate(e.Provider.Name, 30)
		lines = append(lines, "  "+padRight(name, 28)+"  "+valueStyle.Render(cost.FormatUSD(e.Total)))
	}
	lines = append(lines, dimStyle.Render("  estimate · list price · no cache or batch discounts"))
	return lines
}

func panel(title string, body []string, width int, color lipgloss.Color) string {
	style := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(color).
		Padding(0, 1).
		Width(width - 4)
	head := lipgloss.NewStyle().Bold(true).Foreground(color).Render(title)
	return style.Render(head + "\n" + strings.Join(body, "\n"))
}

func statPair(label, value, sub string, inner int) string {
	l := labelStyle.Render(fmt.Sprintf("%-7s", label))
	v := valueStyle.Render(fmt.Sprintf("%-20s", value))
	s := ""
	if sub != "" {
		s = dimStyle.Render("· " + truncate(sub, atLeast(0, inner-31)))
	}
	return "  " + l + v + s
}

func genLine(v float64) string {
	if v <= 0 {
		return "—"
	}
	return fmt.Sprintf("%.1f t/s", v)
}

func sparkLine(vals []float64, width int) string {
	s := Spark(vals, width)
	if strings.TrimSpace(s) == "" {
		return ""
	}
	return s
}

func spread(left, right string, width int) string {
	gap := width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		return truncate(left, width)
	}
	return left + strings.Repeat(" ", gap) + right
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

func atLeast(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Report is the plain-text one-shot view for --once.
func Report(health client.Health, props client.Props, stats metrics.Stats, slots []client.Slot, eqs []cost.Equivalence, url string, up time.Duration, lastErr error) string {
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
