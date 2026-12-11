// Package cost converts token counts into cloud-provider equivalence costs.
// Prices are per-million-tokens USD, captured 2026-12-11 from official docs:
//   - OpenAI: https://developers.openai.com/api/docs/pricing
//   - Anthropic: https://platform.claude.com/docs/en/about-claude/pricing
//
// Update Prices when providers change rates; the TUI labels every figure as
// an estimate computed at standard (non-batch, non-cached) pricing.
package cost

import "fmt"

// Provider prices in USD per 1M tokens (input, output).
type Provider struct {
	Name        string
	InputPer1M  float64
	OutputPer1M float64
}

// Prices lists mainstream cloud alternatives, cheapest first per token.
// Sources: OpenAI pricing docs and Anthropic pricing docs, 2026-12-11.
var Prices = []Provider{
	{"Claude Haiku 5.5 (<100k ctx)", 0.10, 0.50},
	{"GPT-5-nano", 0.05, 0.40},
	{"GPT-5-mini", 0.25, 2.00},
	{"GPT-4o-mini", 0.15, 0.60},
	{"Claude Haiku 4.5", 1.00, 5.00},
	{"GPT-5", 1.25, 10.00},
	{"Claude Sonnet 5", 2.00, 10.00},
	{"GPT-5.4", 2.50, 15.00},
	{"Claude Opus 5", 5.00, 25.00},
	{"GPT-5.5", 5.00, 30.00},
}

// Equivalence is one provider's cost for a given token volume.
type Equivalence struct {
	Provider Provider
	Total    float64
}

// ForTokenVolume computes what a session's token counts would have cost on
// each provider, sorted cheapest first.
func ForTokenVolume(promptTokens, decodedTokens int) []Equivalence {
	out := make([]Equivalence, 0, len(Prices))
	for _, p := range Prices {
		c := float64(promptTokens)/1e6*p.InputPer1M + float64(decodedTokens)/1e6*p.OutputPer1M
		out = append(out, Equivalence{Provider: p, Total: c})
	}
	// sort by total ascending
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].Total < out[j-1].Total; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// FormatUSD renders an amount like $0.0042 or $1.25.
func FormatUSD(v float64) string {
	if v <= 0 {
		return "$0"
	}
	if v < 0.0001 {
		return "<$0.0001"
	}
	if v < 0.01 {
		return "$" + trimZeros(fmt.Sprintf("%.4f", v))
	}
	if v < 1 {
		return "$" + trimZeros(fmt.Sprintf("%.3f", v))
	}
	return "$" + trimZeros(fmt.Sprintf("%.2f", v))
}

func trimZeros(s string) string {
	for len(s) > 0 && (s[len(s)-1] == '0' || s[len(s)-1] == '.') {
		s = s[:len(s)-1]
	}
	if s == "" || s == "." {
		return "0"
	}
	return s
}
