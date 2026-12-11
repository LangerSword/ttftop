package cost

import "testing"

func TestEquivalenceSortedAndCorrect(t *testing.T) {
	eqs := ForTokenVolume(1_000_000, 1_000_000)
	if len(eqs) != len(Prices) {
		t.Fatalf("len=%d want %d", len(eqs), len(Prices))
	}
	for i := 1; i < len(eqs); i++ {
		if eqs[i].Total < eqs[i-1].Total {
			t.Fatalf("not sorted: %v then %v", eqs[i-1], eqs[i])
		}
	}
	// GPT-5-nano: 1M in @0.05 + 1M out @0.40 = $0.45
	found := false
	for _, e := range eqs {
		if e.Provider.Name == "GPT-5-nano" {
			found = true
			if e.Total < 0.44 || e.Total > 0.46 {
				t.Errorf("gpt-5-nano total=%v want ~0.45", e.Total)
			}
		}
	}
	if !found {
		t.Fatal("GPT-5-nano missing from table")
	}
}

func TestFormatUSD(t *testing.T) {
	cases := []struct {
		in   float64
		want string
	}{
		{0.0042, "$0.0042"},
		{0.5, "$0.5"},
		{1.25, "$1.25"},
		{12.00, "$12"},
		{0.0, "$0"},
	}
	for _, c := range cases {
		if got := FormatUSD(c.in); got != c.want {
			t.Errorf("FormatUSD(%v)=%q want %q", c.in, got, c.want)
		}
	}
}
