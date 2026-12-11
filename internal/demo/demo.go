// Package demo synthesizes llama.cpp /slots traffic so the dashboard can be
// exercised without spending any GPU tokens.
package demo

import (
	"math/rand"
	"time"

	"github.com/LangerSword/ttftop/internal/client"
)

// Source simulates one busy slot cycling through request lifecycles.
type Source struct {
	rng *rand.Rand

	phase       int // 0 idle, 1 prompt, 2 generating
	phaseEnd    time.Time
	taskID      int
	promptTok   int
	promptRate  float64 // tokens/sec prompt eval
	genTok      int
	genRate     float64 // tokens/sec generation
	cacheFrac   float64
	idleGap     time.Duration
	ncCtx       int
	startedAt   time.Time
	firstReqAt  time.Time // when current request began (for prompt timing)
	promptStart time.Time
}

const (
	phaseIdle = iota
	phasePrompt
	phaseGen
)

// New creates a demo source; seed makes runs reproducible.
func New(seed int64) *Source {
	return &Source{
		rng:     rand.New(rand.NewSource(seed)),
		ncCtx:   110592,
		idleGap: 1200 * time.Millisecond,
	}
}

// Next advances the simulation to time now and returns the slot snapshot.
func (s *Source) Next(now time.Time) []client.Slot {
	if s.startedAt.IsZero() {
		s.startedAt = now
		s.phaseEnd = now.Add(s.idleGap)
	}
	if now.After(s.phaseEnd) {
		s.advance(now)
	}

	slot := client.Slot{
		ID:            0,
		NCtx:          s.ncCtx,
		IDTask:        s.taskID,
		IsProcessing:  s.phase != phaseIdle,
		NPromptTokens: s.promptTok,
	}
	switch s.phase {
	case phasePrompt:
		elapsed := now.Sub(s.promptStart).Seconds()
		proc := int(elapsed * s.promptRate)
		if proc > s.promptTok {
			proc = s.promptTok
		}
		slot.NPromptTokensProcessed = proc
		slot.NPromptTokensCache = int(float64(s.promptTok) * s.cacheFrac)
		slot.NextToken = []client.NextToken{{NDecoded: 0, NRemain: -1}}
	case phaseGen:
		slot.NPromptTokensProcessed = s.promptTok
		slot.NPromptTokensCache = int(float64(s.promptTok) * s.cacheFrac)
		elapsed := now.Sub(s.promptStart.Add(time.Duration(float64(s.promptTok) / s.promptRate * 1e9))).Seconds()
		dec := int(elapsed * s.genRate)
		if dec > s.genTok {
			dec = s.genTok
		}
		remain := s.genTok - dec
		slot.NextToken = []client.NextToken{{
			NDecoded:     dec,
			NRemain:      remain,
			HasNextToken: remain > 0,
		}}
	}
	return []client.Slot{slot}
}

func (s *Source) advance(now time.Time) {
	switch s.phase {
	case phaseIdle:
		// start a new request
		s.taskID++
		s.promptTok = 150 + s.rng.Intn(750)
		s.promptRate = 400 + s.rng.Float64()*250
		s.genTok = 40 + s.rng.Intn(210)
		s.genRate = 14 + s.rng.Float64()*7
		s.cacheFrac = 0.2 + s.rng.Float64()*0.5
		s.phase = phasePrompt
		s.promptStart = now
		slotDur := time.Duration(float64(s.promptTok)/s.promptRate*1e9) * time.Nanosecond
		s.phaseEnd = now.Add(slotDur + 150*time.Millisecond) // + small TTFT offset
	case phasePrompt:
		s.phase = phaseGen
		s.phaseEnd = now.Add(time.Duration(float64(s.genTok)/s.genRate*1e9) * time.Nanosecond)
	case phaseGen:
		s.phase = phaseIdle
		s.phaseEnd = now.Add(s.idleGap + time.Duration(s.rng.Intn(1500))*time.Millisecond)
	}
}
