// Package system samples Linux CPU, memory, temperature and NVIDIA GPU state
// for the dashboard. All reads are local and cheap; nvidia-smi is polled at a
// lower rate because it is a subprocess.
package system

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// CPU is one sample of processor state.
type CPU struct {
	Model   string
	MHz     float64
	Usage   float64
	PerCore []float64
	TempC   float64
	Load    [3]float64
	Threads int
}

// Memory is one sample of RAM and swap state, in bytes.
type Memory struct {
	Total     uint64
	Available uint64
	Used      uint64
	Cached    uint64
	Free      uint64
	SwapTotal uint64
	SwapUsed  uint64
	UsedFrac  float64
	CacheFrac float64
	SwapFrac  float64
}

// GPU is one NVIDIA GPU.
type GPU struct {
	Name     string
	Util     float64
	MemUsed  uint64
	MemTotal uint64
	TempC    float64
	PowerW   float64
}

// Snapshot is one system sample.
type Snapshot struct {
	At     time.Time
	CPU    CPU
	Mem    Memory
	GPUs   []GPU
	Uptime time.Duration
}

type cpuTimes struct {
	idle  uint64
	total uint64
}

type statEntry struct {
	name  string
	times cpuTimes
}

type hwmon struct {
	name  string
	temps []float64
}

// Sampler keeps the deltas and caches needed between polls.
type Sampler struct {
	mu       sync.Mutex
	prev     map[string]cpuTimes
	model    string
	threads  int
	nvidia   string
	gpus     []GPU
	gpuAt    time.Time
	gpuEvery time.Duration
}

// New creates a sampler and resolves static host information.
func New() *Sampler {
	s := &Sampler{
		prev:     make(map[string]cpuTimes),
		model:    readCPUModel(),
		threads:  runtime.NumCPU(),
		gpuEvery: 2 * time.Second,
	}
	if p, err := exec.LookPath("nvidia-smi"); err == nil {
		s.nvidia = p
	}
	return s
}

// Sample reads CPU, memory, sensors and (rate-limited) GPU state.
func (s *Sampler) Sample() Snapshot {
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()

	snap := Snapshot{At: now}
	snap.CPU.Model = s.model
	snap.CPU.Threads = s.threads
	snap.CPU.MHz = readCPUMHz()
	snap.CPU.Load = readLoad()
	snap.Mem = readMemory()

	entries := readCPUStat()
	usage, perCore := s.cpuUsage(entries)
	snap.CPU.Usage = usage
	snap.CPU.PerCore = perCore
	snap.CPU.TempC = cpuTemp(readHwmon())

	snap.Uptime = readUptime()
	s.sampleGPU(now)
	snap.GPUs = append([]GPU(nil), s.gpus...)
	return snap
}

func (s *Sampler) cpuUsage(entries []statEntry) (float64, []float64) {
	cur := make(map[string]cpuTimes, len(entries))
	for _, e := range entries {
		cur[e.name] = e.times
	}
	calc := func(name string) float64 {
		c, ok := cur[name]
		p, had := s.prev[name]
		if !ok || !had {
			return 0
		}
		dt := c.total - p.total
		if dt == 0 {
			return 0
		}
		idle := c.idle - p.idle
		u := 1 - float64(idle)/float64(dt)
		return clamp01(u)
	}
	agg := calc("cpu")
	var perCore []float64
	for _, e := range entries {
		if e.name == "cpu" {
			continue
		}
		perCore = append(perCore, calc(e.name))
	}
	s.prev = cur
	return agg, perCore
}

func (s *Sampler) sampleGPU(now time.Time) {
	if s.nvidia == "" {
		return
	}
	if !s.gpuAt.IsZero() && now.Sub(s.gpuAt) < s.gpuEvery {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	out, err := exec.CommandContext(ctx, s.nvidia,
		"--query-gpu=name,utilization.gpu,memory.used,memory.total,temperature.gpu,power.draw",
		"--format=csv,noheader,nounits").Output()
	if err != nil {
		return
	}
	if gpus, err := parseNvidia(string(out)); err == nil {
		s.gpus = gpus
		s.gpuAt = now
	}
}

func readCPUStat() []statEntry {
	f, err := os.Open("/proc/stat")
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []statEntry
	buf := make([]byte, 0, 4096)
	tmp := make([]byte, 4096)
	for {
		n, err := f.Read(tmp)
		buf = append(buf, tmp[:n]...)
		if err != nil {
			break
		}
	}
	for _, line := range strings.Split(string(buf), "\n") {
		if !strings.HasPrefix(line, "cpu") {
			continue
		}
		name, t, ok := parseStatLine(line)
		if ok {
			out = append(out, statEntry{name: name, times: t})
		}
	}
	return out
}

func parseStatLine(line string) (string, cpuTimes, bool) {
	fields := strings.Fields(line)
	if len(fields) < 5 || !strings.HasPrefix(fields[0], "cpu") {
		return "", cpuTimes{}, false
	}
	var vals []uint64
	for _, f := range fields[1:] {
		v, err := strconv.ParseUint(f, 10, 64)
		if err != nil {
			break
		}
		vals = append(vals, v)
	}
	if len(vals) < 4 {
		return "", cpuTimes{}, false
	}
	var total uint64
	for _, v := range vals {
		total += v
	}
	idle := vals[3]
	if len(vals) > 4 {
		idle += vals[4]
	}
	return fields[0], cpuTimes{idle: idle, total: total}, true
}

func readMemory() Memory {
	return memoryFrom(readMeminfo())
}

func memoryFrom(info map[string]uint64) Memory {
	kb := func(k string) uint64 { return info[k] * 1024 }
	m := Memory{
		Total:     kb("MemTotal"),
		Available: kb("MemAvailable"),
		Free:      kb("MemFree"),
		SwapTotal: kb("SwapTotal"),
	}
	m.Cached = (info["Cached"] + info["Buffers"]) * 1024
	if m.Available > m.Total {
		m.Available = m.Total
	}
	m.Used = m.Total - m.Available
	swapFree := kb("SwapFree")
	if swapFree > m.SwapTotal {
		swapFree = m.SwapTotal
	}
	m.SwapUsed = m.SwapTotal - swapFree
	if m.Total > 0 {
		m.UsedFrac = clamp01(float64(m.Used) / float64(m.Total))
		m.CacheFrac = clamp01(float64(m.Cached) / float64(m.Total))
	}
	if m.SwapTotal > 0 {
		m.SwapFrac = clamp01(float64(m.SwapUsed) / float64(m.SwapTotal))
	}
	return m
}

func readMeminfo() map[string]uint64 {
	out := make(map[string]uint64, 64)
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return out
	}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		key := strings.TrimSuffix(fields[0], ":")
		v, err := strconv.ParseUint(fields[1], 10, 64)
		if err == nil {
			out[key] = v
		}
	}
	return out
}

func readCPUMHz() float64 {
	files, _ := filepath.Glob("/sys/devices/system/cpu/cpu*/cpufreq/scaling_cur_freq")
	var sum float64
	var n int
	for _, f := range files {
		v, err := readUint(f)
		if err == nil && v > 0 {
			sum += float64(v) / 1000
			n++
		}
	}
	if n > 0 {
		return sum / float64(n)
	}
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, "cpu MHz") {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
		if err == nil {
			sum += v
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return sum / float64(n)
}

func readCPUModel() string {
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "model name") || strings.HasPrefix(line, "Hardware") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				return strings.TrimSpace(parts[1])
			}
		}
	}
	return ""
}

func readLoad() [3]float64 {
	data, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return [3]float64{}
	}
	fields := strings.Fields(string(data))
	var out [3]float64
	for i := 0; i < 3 && i < len(fields); i++ {
		out[i], _ = strconv.ParseFloat(fields[i], 64)
	}
	return out
}

func readUptime() time.Duration {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return 0
	}
	secs, _ := strconv.ParseFloat(fields[0], 64)
	return time.Duration(secs * float64(time.Second))
}

func readHwmon() []hwmon {
	dirs, _ := filepath.Glob("/sys/class/hwmon/hwmon*")
	out := make([]hwmon, 0, len(dirs))
	for _, dir := range dirs {
		name := strings.TrimSpace(readString(filepath.Join(dir, "name")))
		temps, _ := filepath.Glob(filepath.Join(dir, "temp*_input"))
		if len(temps) == 0 {
			continue
		}
		h := hwmon{name: name}
		for _, f := range temps {
			if v, err := readUint(f); err == nil {
				c := float64(v) / 1000
				if c > 0 && c < 150 {
					h.temps = append(h.temps, c)
				}
			}
		}
		if len(h.temps) > 0 {
			out = append(out, h)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out
}

func cpuTemp(sensors []hwmon) float64 {
	preferred := map[string]bool{
		"k10temp": true, "coretemp": true, "zenpower": true, "cpu_thermal": true,
	}
	best := 0.0
	for _, h := range sensors {
		if !preferred[h.name] {
			continue
		}
		for _, t := range h.temps {
			if t > best {
				best = t
			}
		}
	}
	if best > 0 {
		return best
	}
	for _, h := range sensors {
		if h.name == "acpitz" {
			for _, t := range h.temps {
				if t > best {
					best = t
				}
			}
		}
	}
	return best
}

func parseNvidia(out string) ([]GPU, error) {
	var gpus []GPU
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, ",")
		if len(parts) < 6 {
			continue
		}
		g := GPU{Name: strings.TrimSpace(parts[0])}
		if v, err := parseFloat(parts[1]); err == nil {
			g.Util = clamp01(v / 100)
		}
		if v, err := parseFloat(parts[2]); err == nil {
			g.MemUsed = uint64(v * 1024 * 1024)
		}
		if v, err := parseFloat(parts[3]); err == nil {
			g.MemTotal = uint64(v * 1024 * 1024)
		}
		g.TempC, _ = parseFloat(parts[4])
		g.PowerW, _ = parseFloat(parts[5])
		gpus = append(gpus, g)
	}
	return gpus, nil
}

func parseFloat(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if s == "" || strings.Contains(strings.ToLower(s), "n/a") {
		return 0, strconv.ErrSyntax
	}
	return strconv.ParseFloat(s, 64)
}

func readUint(path string) (uint64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return strconv.ParseUint(strings.TrimSpace(string(data)), 10, 64)
}

func readString(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
