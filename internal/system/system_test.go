package system

import (
	"testing"
)

func TestParseStatLine(t *testing.T) {
	name, ct, ok := parseStatLine("cpu0 100 0 50 850 0 0 0 0")
	if !ok || name != "cpu0" {
		t.Fatalf("name=%q ok=%v", name, ok)
	}
	if ct.idle != 850 || ct.total != 1000 {
		t.Fatalf("idle=%d total=%d", ct.idle, ct.total)
	}
	if _, _, ok := parseStatLine("intr 1 2 3 4"); ok {
		t.Fatal("non-cpu line accepted")
	}
}

func TestCPUUsageDeltas(t *testing.T) {
	s := &Sampler{prev: map[string]cpuTimes{
		"cpu":  {idle: 800, total: 1000},
		"cpu0": {idle: 400, total: 500},
		"cpu1": {idle: 400, total: 500},
	}}
	entries := []statEntry{
		{name: "cpu", times: cpuTimes{idle: 825, total: 1100}},
		{name: "cpu0", times: cpuTimes{idle: 433, total: 600}},
		{name: "cpu1", times: cpuTimes{idle: 400, total: 500}},
	}
	agg, cores := s.cpuUsage(entries)
	if agg < 0.74 || agg > 0.76 {
		t.Fatalf("aggregate=%.3f want 0.75", agg)
	}
	if len(cores) != 2 {
		t.Fatalf("cores=%d want 2", len(cores))
	}
	if cores[0] < 0.66 || cores[0] > 0.67 {
		t.Fatalf("core0=%.3f want 0.667", cores[0])
	}
	if cores[1] != 0 {
		t.Fatalf("core1=%.3f want 0", cores[1])
	}
}

func TestMemoryFrom(t *testing.T) {
	m := memoryFrom(map[string]uint64{
		"MemTotal":     16000000,
		"MemAvailable": 6000000,
		"MemFree":      1000000,
		"Cached":       5000000,
		"Buffers":      1000000,
		"SwapTotal":    8000000,
		"SwapFree":     2000000,
	})
	if m.Total != 16000000*1024 || m.Used != 10000000*1024 {
		t.Fatalf("total=%d used=%d", m.Total, m.Used)
	}
	if m.Cached != 6000000*1024 {
		t.Fatalf("cached=%d", m.Cached)
	}
	if m.SwapUsed != 6000000*1024 {
		t.Fatalf("swap used=%d", m.SwapUsed)
	}
	if m.UsedFrac < 0.62 || m.UsedFrac > 0.63 {
		t.Fatalf("used frac=%.3f", m.UsedFrac)
	}
}

func TestParseNvidia(t *testing.T) {
	out := "NVIDIA GeForce RTX 3050 Laptop GPU, 29, 3629, 4096, 50.34, 9.79\n"
	gpus, err := parseNvidia(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(gpus) != 1 {
		t.Fatalf("gpus=%d want 1", len(gpus))
	}
	g := gpus[0]
	if g.Util < 0.28 || g.Util > 0.30 {
		t.Fatalf("util=%.3f", g.Util)
	}
	if g.MemUsed != 3629*1024*1024 || g.MemTotal != 4096*1024*1024 {
		t.Fatalf("mem=%d/%d", g.MemUsed, g.MemTotal)
	}
	if g.TempC != 50.34 || g.PowerW != 9.79 {
		t.Fatalf("temp=%.2f power=%.2f", g.TempC, g.PowerW)
	}
}

func TestParseNvidiaUnavailable(t *testing.T) {
	out := "NVIDIA GeForce RTX 5060 Laptop GPU, [N/A], 1195, 8151, 58.66, [N/A]\n"
	gpus, err := parseNvidia(out)
	if err != nil || len(gpus) != 1 {
		t.Fatalf("gpus=%d err=%v", len(gpus), err)
	}
	if gpus[0].Util != 0 || gpus[0].PowerW != 0 {
		t.Fatalf("unavailable fields should be zero: %+v", gpus[0])
	}
}
