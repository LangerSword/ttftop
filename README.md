# ttftop

A full-screen terminal dashboard for [llama.cpp](https://github.com/ggml-org/llama.cpp) servers, laid out like btop: a segmented status bar, framed meters, braille history graphs, and a live request table. It polls `/health`, `/props` and `/slots`, derives time-to-first-token and token rates, and prices the same token volume against cloud APIs.

```
┌ ttftop ───────────────────────────── ● online ─ 15:04:05 ─ 500ms ─ demo ┐
│ throughput                    │ token history                           │
│  GEN/PROMPT/TTFT meters       │  filled braille graph for generation    │
│  tokens · requests · peak     │  line graph for TTFT                    │
├ context ──────────────────────┼ slots ──────────────────────────────────┤
│  KV meter · cache · ctx       │  live + completed requests, selectable  │
├ cloud equivalent ─────────────┴─────────────────────────────────────────┤
│  ten providers, cheapest first · saving vs the priciest                 │
└ q quit · r refresh · p pause · +/- rate · c clear · ↑↓ select ──────────┘
```

## Why

llama.cpp serves an OpenAI-compatible API but does not report per-request latency in the completion response, and its Prometheus `/metrics` endpoint is optional and often disabled. `ttftop` reconstructs the numbers from slot state instead. It only sends GETs to `/health`, `/props` and `/slots`, so watching a server with it costs no GPU time and never queues a request behind yours.

## What it measures

| Metric | How it is computed |
| --- | --- |
| TTFT | First time a task appears on a slot → the first poll where `n_decoded > 0` |
| Prompt t/s | Δ `n_prompt_tokens_processed` / Δ wall time between polls |
| Gen t/s | Δ `n_decoded` / Δ wall time between polls |
| KV | `n_prompt_tokens` / `n_ctx`, summed across slots |
| Tokens | Prompt and decoded tokens, including the request in flight |
| Cloud equivalent | Session token counts × the per-1M list prices in `internal/cost` |

Every rate is a polling estimate. At the default 500 ms interval, TTFT and the rates are accurate to roughly one interval. Use `+` / `-` to change it live, or `--interval` on the command line.

## Screen

- **Top bar** — app, model, health, clock, poll interval, demo badge.
- **throughput** — live gen/prompt/TTFT meters scaled to session peaks, token totals, live task, miniature histories.
- **context** — KV occupancy, cache reuse, context size.
- **cloud equivalent** — this session's token volume priced against ten providers, cheapest first, with the saving against the most expensive option.
- **token history** — a filled braille graph for generation t/s and a line graph for TTFT.
- **slots** — live and recently completed tasks, with a detail line for the selected row.

The layout is responsive down to 80×24 and fills wider terminals completely.

## Requirements

- Go 1.27+ (see `go.mod`).
- A llama.cpp server with the `/slots` endpoint enabled. It is on by default; `--no-slots` turns it off.
- A terminal at least 80 columns × 24 rows.
- HTTP or HTTPS. The server can be local or behind a proxy.

## Build and run

```fish
go build -o ttftop ./cmd/ttftop

./ttftop                                  # http://127.0.0.1:18095
./ttftop --url http://127.0.0.1:8080
./ttftop --interval 250ms
./ttftop --demo                           # synthetic traffic, no server or GPU
./ttftop --demo --once                    # one text report, then exit
```

## Keys

| Key | Action |
| --- | --- |
| `q`, `esc`, `ctrl+c` | Quit |
| `r` | Refresh immediately (also resumes) |
| `p`, `space` | Pause / resume polling |
| `+`, `-` | Change the poll interval by 100 ms (100 ms – 2 s) |
| `c` | Clear graph history and peaks |
| `↑`, `↓`, `j`, `k` | Select a slot row |

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--url` | `http://127.0.0.1:18095` | llama.cpp server base URL |
| `--interval` | `500ms` | Poll interval (minimum 100 ms) |
| `--demo` | off | Simulate one busy slot locally |
| `--once` | off | Print a plain-text report and exit |
| `--version` | off | Print the version |

## Code layout

```
cmd/ttftop        flag parsing, one-shot report, Bubble Tea entrypoint
internal/client   read-only llama.cpp HTTP client
internal/metrics  per-slot task tracker and session aggregates
internal/cost     provider price table and USD formatting
internal/demo     deterministic synthetic slot traffic
internal/fmtx     durations, rates, comma groups, bars
internal/tui      btop-shaped model, boxes, meters, braille graphs
```

The graph, box and meter renderers are original Go built on Bubble Tea, Bubbles and Lip Gloss. btop was used as a behavioural and layout reference, not as a source of code or assets.

## Limits

- It watches slots, not the completion endpoint. A task is identified by `id_task` on a slot; if your server reuses task ids while a slot is busy, a request can be missed.
- Rates are between polls, not continuous counters. Very short requests can complete inside one interval and will not get a rate.
- The cloud table is a snapshot of list prices (captured 2026-12-11), excluding cache and batch discounts. Edit `internal/cost/cost.go` when prices move.
- Only `/slots`-capable servers are supported. vLLM, TGI and Ollama expose different telemetry.
- No mouse support; keyboard only, like btop.
