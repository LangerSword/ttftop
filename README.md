# ttftop

A read-only terminal dashboard for [llama.cpp](https://github.com/ggml-org/llama.cpp) servers. It polls `/health`, `/props` and `/slots`, derives time-to-first-token and token rates, and prices the same token volume against cloud APIs.

```
 ttftop  local inference dashboard                    ● online  http://127.0.0.1:18095
 qwen4-35b-a3b-iq3_xxs.gguf · IQ3_XXS · ctx 110,592 · 1 slot · up 7m12s

 ╭─ throughput ───────────────────────────────────────────────────────────────╮
 │   TTFT   1.00s               · avg 1.25s                                   │
 │   PROMPT 463.2 t/s           · avg 233.0 t/s                               │
 │   GEN    18.0 t/s            · ▁▁▁▁▁▇▇▇▇▇▇▇▇█▇                              │
 │   TOKENS 2,424 in / 343 out  · 5 req · 4 done                              │
 │   KV   ░░░░░░░░░░░░░░░░░░ 0.3%  312/110,592                                │
 ╰────────────────────────────────────────────────────────────────────────────╯

 ╭─ live slots ───────────────────────────────────────────────────────────────╮
 │   slot task   state       prompt           decoded  ttft     gen          │
 │   0    7      generating  841/841          88       1.00s    18.0 t/s     │
 ╰────────────────────────────────────────────────────────────────────────────╯

 ╭─ cloud equivalent · this session ──────────────────────────────────────────╮
 │   GPT-5-nano                    $0.0003                                    │
 │   Claude Haiku 5.5 (<100k ctx)  $0.0007                                    │
 │   GPT-4o-mini                   $0.0011                                    │
 │   GPT-5-mini                    $0.0025                                    │
 │   estimate · list price · no cache or batch discounts                      │
 ╰────────────────────────────────────────────────────────────────────────────╯

 q quit · r refresh · 500ms poll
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

Every rate is a polling estimate. At the default 500 ms interval, TTFT and the rates are accurate to roughly one interval. Use `--interval 200ms` for tighter numbers at more HTTP requests per second.

## Requirements

- Go 1.27+ (see `go.mod`).
- A llama.cpp server with the `/slots` endpoint enabled. It is on by default; `--no-slots` turns it off.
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

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--url` | `http://127.0.0.1:18095` | llama.cpp server base URL |
| `--interval` | `500ms` | Poll interval (minimum 100ms) |
| `--demo` | off | Simulate one busy slot locally |
| `--once` | off | Print a plain-text report and exit |
| `--version` | off | Print the version |

Keys: `q` / `esc` quit, `r` refresh immediately.

## Layout

```
cmd/ttftop        flag parsing, one-shot report, Bubble Tea entrypoint
internal/client   read-only llama.cpp HTTP client
internal/metrics  per-slot task tracker and session aggregates
internal/cost     provider price table and USD formatting
internal/demo     deterministic synthetic slot traffic
internal/fmtx     durations, rates, comma groups, bars
internal/tui      Bubble Tea model, views, sparkline
```

## Limits

- It watches slots, not the completion endpoint. A task is identified by `id_task` on a slot; if your server reuses task ids while a slot is busy, a request can be missed.
- Rates are between polls, not continuous counters. Very short requests can complete inside one interval and will not get a rate.
- The cloud table is a snapshot of list prices (captured 2026-12-11), excluding cache and batch discounts. Edit `internal/cost/cost.go` when prices move.
- Only `/slots`-capable servers are supported. vLLM, TGI and Ollama expose different telemetry.
