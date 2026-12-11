package metrics

import (
	"testing"
	"time"

	"github.com/LangerSword/ttftop/internal/client"
)

func slot(id, task int, processing bool, promptProc, decoded, promptTok int) client.Slot {
	return client.Slot{
		ID:                     id,
		NCtx:                   4096,
		IsProcessing:           processing,
		IDTask:                 task,
		NPromptTokens:          promptTok,
		NPromptTokensProcessed: promptProc,
		NextToken: []client.NextToken{{
			HasNextToken: decoded > 0,
			NDecoded:     decoded,
		}},
	}
}

func TestTracksSingleRequestRates(t *testing.T) {
	tr := NewTracker()
	base := time.Now()

	// t=0: idle
	tr.Record(nil, &Snapshot{At: base, Slots: []client.Slot{slot(0, 1, false, 0, 0, 0)}})
	// t=0.2s: prompt processing, 600 tokens done
	tr.Record(&Snapshot{At: base, Slots: []client.Slot{slot(0, 1, false, 0, 0, 0)}},
		&Snapshot{At: base.Add(200 * time.Millisecond), Slots: []client.Slot{slot(0, 1, true, 600, 0, 600)}})
	// t=0.4s: generation, 8 tokens decoded
	tr.Record(&Snapshot{At: base.Add(200 * time.Millisecond), Slots: []client.Slot{slot(0, 1, true, 600, 0, 600)}},
		&Snapshot{At: base.Add(400 * time.Millisecond), Slots: []client.Slot{slot(0, 1, true, 600, 8, 600)}})
	// t=0.6s: request completes (slot idle again)
	completed := tr.Record(
		&Snapshot{At: base.Add(400 * time.Millisecond), Slots: []client.Slot{slot(0, 1, true, 600, 8, 600)}},
		&Snapshot{At: base.Add(600 * time.Millisecond), Slots: []client.Slot{slot(0, 2, false, 0, 0, 0)}})

	if len(completed) != 1 {
		t.Fatalf("completed=%d want 1", len(completed))
	}
	r := completed[0]
	if r.PromptTokens != 600 {
		t.Errorf("prompt=%d want 600", r.PromptTokens)
	}
	if r.Decoded != 8 {
		t.Errorf("decoded=%d want 8", r.Decoded)
	}
	if r.PromptTPS <= 0 {
		t.Errorf("promptTPS=%v want >0", r.PromptTPS)
	}
	if r.GenTPS <= 0 {
		t.Errorf("genTPS=%v want >0", r.GenTPS)
	}
}

func TestTTFTMeasured(t *testing.T) {
	tr := NewTracker()
	base := time.Now()
	// request starts
	tr.Record(nil, &Snapshot{At: base, Slots: []client.Slot{slot(0, 5, false, 0, 0, 100)}})
	// first token appears at +250ms
	tr.Record(
		&Snapshot{At: base, Slots: []client.Slot{slot(0, 5, true, 0, 0, 100)}},
		&Snapshot{At: base.Add(250 * time.Millisecond), Slots: []client.Slot{slot(0, 5, true, 100, 1, 100)}})

	active := tr.Active()
	if len(active) != 1 {
		t.Fatalf("active=%d want 1", len(active))
	}
	ttft := active[0].TTFTOrZero()
	if ttft <= 0 || ttft > 300*time.Millisecond {
		t.Errorf("ttft=%v want ~250ms", ttft)
	}
}

func TestTaskChangeOnSameSlot(t *testing.T) {
	tr := NewTracker()
	base := time.Now()
	s1 := &Snapshot{At: base, Slots: []client.Slot{slot(0, 10, true, 50, 0, 200)}}
	s2 := &Snapshot{At: base.Add(100 * time.Millisecond), Slots: []client.Slot{slot(0, 11, true, 0, 0, 150)}}
	completed := tr.Record(s1, s2)
	if len(completed) != 1 || completed[0].TaskID != 10 {
		t.Fatalf("completed=%+v want task 10 finished", completed)
	}
	if len(tr.Active()) != 1 || tr.Active()[0].TaskID != 11 {
		t.Fatalf("active should be task 11, got %+v", tr.Active())
	}
}

func TestStatsAggregates(t *testing.T) {
	tr := NewTracker()
	base := time.Now()
	tr.Record(nil, &Snapshot{At: base, Slots: []client.Slot{slot(0, 1, true, 300, 20, 300)}})
	tr.Record(
		&Snapshot{At: base, Slots: []client.Slot{slot(0, 1, true, 300, 20, 300)}},
		&Snapshot{At: base.Add(500 * time.Millisecond), Slots: []client.Slot{slot(0, 1, false, 0, 0, 0)}})

	st := tr.Stats(1, 0)
	if st.Requests != 1 || st.Completed != 1 {
		t.Fatalf("requests=%d completed=%d want 1/1", st.Requests, st.Completed)
	}
	if st.TotalPrompt != 300 || st.TotalDecoded != 20 {
		t.Fatalf("tokens prompt=%d decoded=%d want 300/20", st.TotalPrompt, st.TotalDecoded)
	}
	if st.LastPromptTok != 300 || st.LastDecoded != 20 {
		t.Fatalf("last tokens wrong: %+v", st)
	}
}
