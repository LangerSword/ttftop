// Package metrics derives inference performance numbers from successive
// /slots snapshots: tokens per second (prompt processing + generation),
// time-to-first-token, and token totals. llama.cpp servers without
// --metrics expose no counters, so ttftop measures by polling: while a slot
// is processing we watch n_prompt_tokens_processed and n_decoded climb and
// differentiate them between snapshots (instantaneous rates).
package metrics

import (
	"sort"
	"sync"
	"time"

	"github.com/LangerSword/ttftop/internal/client"
)

// Snapshot is one observation of every slot at an instant.
type Snapshot struct {
	At    time.Time
	Slots []client.Slot
}

// Request tracks one inference task from first sight to completion.
type Request struct {
	TaskID       int
	SlotID       int
	StartedAt    time.Time
	FirstTokAt   time.Time // zero until the first decoded token
	EndedAt      time.Time // zero while running
	PromptTokens int
	Decoded      int
	PromptTPS    float64 // last measured prompt-eval rate
	GenTPS       float64 // last measured generation rate
}

// Done reports whether the request has finished.
func (r Request) Done() bool { return !r.EndedAt.IsZero() }

// TTFTOrZero returns the measured time-to-first-token, or zero.
func (r Request) TTFTOrZero() time.Duration {
	if r.FirstTokAt.IsZero() || r.StartedAt.IsZero() {
		return 0
	}
	return r.FirstTokAt.Sub(r.StartedAt)
}

// Duration is total task wall time (live tasks measure up to now).
func (r Request) Duration() time.Duration {
	end := r.EndedAt
	if end.IsZero() {
		end = time.Now()
	}
	return end.Sub(r.StartedAt)
}

// Stats holds session-level aggregates.
type Stats struct {
	Requests        int
	Completed       int
	TotalPrompt     int
	TotalDecoded    int
	AvgTTFT         time.Duration
	AvgPromptTPS    float64
	AvgGenTPS       float64
	LastGenTPS      float64
	LastPromptTPS   float64
	LastTTFT        time.Duration
	LastPromptTok   int
	LastDecoded     int
	LastTaskID      int
	LastSlotID      int
	LastDuration    time.Duration
	SlotsProcessing int
	SlotsTotal      int
	StartedAt       time.Time
}

type liveKey struct{ slot, task int }

type liveReq struct {
	taskID, slotID int
	startedAt      time.Time
	firstTokAt     time.Time
	promptTok      int
	decoded        int
	lastProcessed  int
	lastDecoded    int
	lastAt         time.Time
	promptTPS      float64
	genTPS         float64
}

// Tracker accumulates slot snapshots into per-task and session metrics.
// Safe for concurrent use (poller writes, TUI reads).
type Tracker struct {
	mu         sync.Mutex
	live       map[liveKey]*liveReq
	closed     map[liveKey]bool // finished tasks still reported by an idle slot
	history    []Request
	historyCap int
	startedAt  time.Time
}

// NewTracker creates an empty tracker.
func NewTracker() *Tracker {
	return &Tracker{
		live:       make(map[liveKey]*liveReq),
		closed:     make(map[liveKey]bool),
		historyCap: 500,
	}
}

func newLive(s client.Slot, at time.Time) *liveReq {
	lr := &liveReq{
		taskID:        s.IDTask,
		slotID:        s.ID,
		startedAt:     at,
		promptTok:     s.NPromptTokens,
		decoded:       s.Decoded(),
		lastProcessed: s.NPromptTokensProcessed,
		lastDecoded:   s.Decoded(),
		lastAt:        at,
	}
	if lr.decoded > 0 {
		lr.firstTokAt = at
	}
	return lr
}

// Record ingests one snapshot; prev is the previous snapshot (nil on first).
// Returns requests completed by this ingest.
func (tr *Tracker) Record(prev, cur *Snapshot) []Request {
	tr.mu.Lock()
	defer tr.mu.Unlock()

	if cur == nil {
		return nil
	}
	if tr.startedAt.IsZero() {
		if prev != nil && !prev.At.IsZero() {
			tr.startedAt = prev.At
		} else {
			tr.startedAt = cur.At
		}
	}

	// Seed tasks that were already running in prev. In normal polling prev was
	// the last ingested snapshot, so this is a no-op; it matters when a caller
	// hands a tracker its first pair of snapshots.
	if prev != nil {
		for _, s := range prev.Slots {
			if s.IDTask <= 0 || (!s.IsProcessing && s.NPromptTokens == 0) {
				continue
			}
			key := liveKey{slot: s.ID, task: s.IDTask}
			if _, exists := tr.live[key]; !exists && !tr.closed[key] {
				tr.live[key] = newLive(s, prev.At)
			}
		}
	}

	var completed []Request
	finish := func(lr *liveReq, at time.Time) {
		completed = append(completed, tr.finishLocked(lr, at))
	}

	// Slots that disappeared between snapshots end their live requests.
	present := make(map[int]bool, len(cur.Slots))
	for _, s := range cur.Slots {
		present[s.ID] = true
	}
	for k, lr := range tr.live {
		if !present[k.slot] {
			finish(lr, cur.At)
			delete(tr.live, k)
			tr.closed[k] = true
		}
	}

	for _, s := range cur.Slots {
		if s.IDTask <= 0 {
			tr.finishSlotLocked(s.ID, cur.At, finish)
			continue
		}

		key := liveKey{slot: s.ID, task: s.IDTask}
		lr, exists := tr.live[key]

		if !s.IsProcessing {
			if exists {
				// The slot went idle after doing work: the request is complete.
				if lr.decoded > 0 || lr.lastProcessed > 0 || lr.promptTPS > 0 || lr.genTPS > 0 {
					finish(lr, cur.At)
					delete(tr.live, key)
					tr.closed[key] = true
				}
				continue
			}
			// A different task on the slot closes the previous request.
			tr.finishSlotLocked(s.ID, cur.At, finish)
			// Idle slots with an empty prompt are not requests, and a task we
			// already completed stays completed while the slot reports it.
			if s.NPromptTokens == 0 || tr.closed[key] {
				continue
			}
			tr.live[key] = newLive(s, cur.At)
			continue
		}

		if !exists {
			// Processing with a new task: close the old one and start this one.
			tr.finishSlotLocked(s.ID, cur.At, finish)
			delete(tr.closed, key)
			tr.live[key] = newLive(s, cur.At)
			continue
		}

		// Same task: differentiate the counters between samples.
		dt := cur.At.Sub(lr.lastAt).Seconds()
		if dt > 0 {
			proc := s.NPromptTokensProcessed
			dec := s.Decoded()
			if d := proc - lr.lastProcessed; d > 0 {
				lr.promptTPS = float64(d) / dt
			}
			if d := dec - lr.lastDecoded; d > 0 {
				lr.genTPS = float64(d) / dt
				if lr.firstTokAt.IsZero() {
					lr.firstTokAt = cur.At
				}
			}
		}
		lr.promptTok = s.NPromptTokens
		lr.decoded = s.Decoded()
		lr.lastProcessed = s.NPromptTokensProcessed
		lr.lastDecoded = s.Decoded()
		lr.lastAt = cur.At
	}

	for _, r := range completed {
		tr.history = append(tr.history, r)
	}
	if len(tr.history) > tr.historyCap {
		tr.history = tr.history[len(tr.history)-tr.historyCap:]
	}
	return completed
}

// finishSlotLocked closes every live request on a slot.
func (tr *Tracker) finishSlotLocked(slotID int, at time.Time, finish func(*liveReq, time.Time)) {
	keys := make([]liveKey, 0, 1)
	for k := range tr.live {
		if k.slot == slotID {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i].task < keys[j].task })
	for _, k := range keys {
		finish(tr.live[k], at)
		delete(tr.live, k)
		tr.closed[k] = true
	}
}

func (tr *Tracker) finishLocked(lr *liveReq, at time.Time) Request {
	r := Request{
		TaskID:       lr.taskID,
		SlotID:       lr.slotID,
		StartedAt:    lr.startedAt,
		FirstTokAt:   lr.firstTokAt,
		EndedAt:      at,
		PromptTokens: lr.promptTok,
		Decoded:      lr.decoded,
		PromptTPS:    lr.promptTPS,
		GenTPS:       lr.genTPS,
	}
	if r.Decoded > 0 && r.FirstTokAt.IsZero() {
		r.FirstTokAt = at
	}
	if r.PromptTPS == 0 && r.PromptTokens > 0 {
		if ttft := r.TTFTOrZero(); ttft > 0 {
			r.PromptTPS = float64(r.PromptTokens) / ttft.Seconds()
		} else if life := r.Duration(); life > 0 {
			r.PromptTPS = float64(r.PromptTokens) / life.Seconds()
		}
	}
	return r
}

// Active returns the currently running requests.
func (tr *Tracker) Active() []Request {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	out := make([]Request, 0, len(tr.live))
	for _, lr := range tr.live {
		out = append(out, Request{
			TaskID:       lr.taskID,
			SlotID:       lr.slotID,
			StartedAt:    lr.startedAt,
			FirstTokAt:   lr.firstTokAt,
			PromptTokens: lr.promptTok,
			Decoded:      lr.decoded,
			PromptTPS:    lr.promptTPS,
			GenTPS:       lr.genTPS,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].SlotID < out[j].SlotID })
	return out
}

// History returns completed requests, oldest first.
func (tr *Tracker) History() []Request {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	out := make([]Request, len(tr.history))
	copy(out, tr.history)
	return out
}

// Latest returns the most recent completed request, if any.
func (tr *Tracker) Latest() (Request, bool) {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	if len(tr.history) == 0 {
		return Request{}, false
	}
	return tr.history[len(tr.history)-1], true
}

// Stats computes session aggregates. slotsTotal and processing describe the
// current server state; every other number is derived from completed tasks
// plus the live task with the lowest slot id.
func (tr *Tracker) Stats(slotsTotal, processing int) Stats {
	tr.mu.Lock()
	defer tr.mu.Unlock()

	st := Stats{StartedAt: tr.startedAt, SlotsTotal: slotsTotal, SlotsProcessing: processing}
	var ttftSum time.Duration
	var promptSum, genSum float64
	var ttftN, promptN, genN int
	for _, r := range tr.history {
		st.Requests++
		if r.Done() {
			st.Completed++
		}
		st.TotalPrompt += r.PromptTokens
		st.TotalDecoded += r.Decoded
		if t := r.TTFTOrZero(); t > 0 {
			ttftSum += t
			ttftN++
		}
		if r.PromptTPS > 0 {
			promptSum += r.PromptTPS
			promptN++
		}
		if r.GenTPS > 0 {
			genSum += r.GenTPS
			genN++
		}
	}
	if ttftN > 0 {
		st.AvgTTFT = ttftSum / time.Duration(ttftN)
	}
	if promptN > 0 {
		st.AvgPromptTPS = promptSum / float64(promptN)
	}
	if genN > 0 {
		st.AvgGenTPS = genSum / float64(genN)
	}
	// Include work in flight so the session counters move immediately.
	for _, lr := range tr.live {
		st.Requests++
		st.TotalPrompt += lr.promptTok
		st.TotalDecoded += lr.decoded
	}
	if len(tr.history) > 0 {
		l := tr.history[len(tr.history)-1]
		st.LastTTFT = l.TTFTOrZero()
		st.LastPromptTPS = l.PromptTPS
		st.LastGenTPS = l.GenTPS
		st.LastPromptTok = l.PromptTokens
		st.LastDecoded = l.Decoded
		st.LastTaskID = l.TaskID
		st.LastSlotID = l.SlotID
		st.LastDuration = l.Duration()
	}
	// Prefer the live task's instantaneous rates while one is running.
	keys := make([]liveKey, 0, len(tr.live))
	for k := range tr.live {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].slot != keys[j].slot {
			return keys[i].slot < keys[j].slot
		}
		return keys[i].task < keys[j].task
	})
	if len(keys) > 0 {
		lr := tr.live[keys[0]]
		st.LastTaskID = lr.taskID
		st.LastSlotID = lr.slotID
		st.LastPromptTok = lr.promptTok
		st.LastDecoded = lr.decoded
		if lr.promptTPS > 0 {
			st.LastPromptTPS = lr.promptTPS
		}
		if lr.genTPS > 0 {
			st.LastGenTPS = lr.genTPS
		}
		if !lr.firstTokAt.IsZero() {
			st.LastTTFT = lr.firstTokAt.Sub(lr.startedAt)
		}
		st.LastDuration = time.Since(lr.startedAt)
	}
	return st
}
