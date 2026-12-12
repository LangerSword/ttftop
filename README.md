```
████████╗████████╗███████╗████████╗ ██████╗ ██████╗
╚══██╔══╝╚══██╔══╝██╔════╝╚══██╔══╝██╔═══██╗██╔══██╗
   ██║      ██║   █████╗     ██║   ██║   ██║██████╔╝
   ██║      ██║   ██╔══╝     ██║   ██║   ██║██╔═══╝
   ██║      ██║   ██║        ██║   ╚██████╔╝██║
   ╚═╝      ╚═╝   ╚═╝        ╚═╝    ╚═════╝ ╚═╝
```

```
ASCII ████████████████████ 80%
prose █████               20%
```

llama.cpp on one side, the box on the other: tok/s, TTFT, KV, slots, cloud
maths, CPU, GPU, memory and temperatures — in one btop-shaped frame.

```
╭─┐ ttftop ┌─────┐ qwen4-35b-a3b-iq3_xxs ┌─────┐ ● online ┌─────┐ 06:02:13 ┌─────┐ - 500ms + ┌─────┐ demo ┌──────╮
╭─┐ cpu ┌────────────────────────── 21% · 59°C · 16t ─╮╭─┐ gpu ┌───────────── 30% · 59°C ─╮╭─┐ memory ┌────────── 67% ─╮
│CPU  ■■■■■■■■■■■■■■  21% 59°C 2.8G ⣀⣀⣀⣀⣀⣀⣀⣀          ││GPU  ■■■■■■■■  30% 59°C 33W       ││MEM  ■■■■■  67%            │
│C0 ⣀⣀⣀⣀⣀ 14% C1 ⣀⣀⣀⣀⣀  4% C2 ⣀⣀⣀⣀⣀ 15% C3 ⣀⣀⣀⣀⣀  4%  ││VRAM ■■■■■■■■ 1.4G/8.0G           ││SWAP ■■■■■ 100%            │
│C4 ⣀⣀⣀⣀⣀ 23% C5 ⣀⣀⣀⣀⣀  4% C6 ⣤⣀⣄⣠⣤ 51% C7 ⣠⣤⣠⣄⣀ 19%  ││NVIDIA GeForce RTX 5060 Laptop GPU││10.0G / 14.9G              │
│C8 ⣀⣀⣀⣀⣀ 20% C9 ⣀⣀⣀⣀⣀  6% C10⣸⣿⣤⣆⣀ 34% C11⣆⣀⣀⣰⣤ 53%  ││⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀││cache 3.2G · avail 4.9G    │
│C12⣀⣠⣄⣀⣄ 27% C13⣀⣀⣀⣀⣀ 12% C14⣀⣀⣠⣀⣀ 29% C15⣀⣀⣆⣀⣀ 27%  ││                                  ││⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶│
╰─┘ load 5.25 5.89 4.96 └─────────────────────────────╯╰─┘ gpu 0 └────────────────────────╯╰─┘ 14.9G total └───────────╯
╭─┐ throughput ┌─────────────── 14.0 t/s ─╮╭─┐ token history ┌────────────────────────────────────────────── 14.0 t/s ─╮
│GEN   ■■■■■■■■■■■■■■■■■■■■■■ 14.0 t/s    ││GEN  14.0 t/s  peak 20.0 t/s                                               │
│PROMPT■■■■■■■■■■■■■■■■■■■■■■ 115.8 t/s   ││                                                                           │
│TTFT  ■■■■■■■■■■■■■■■■■■■■■■ 2.00s       ││       ⣀⣀⣿⣇⣀⣀⣀⣿⣀⣀⣀⣀⣀⣿⣀⣀⣀⣸⣇⣀⣀⣀⣿⡇           ⣀⣀⡀ ⣀ ⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀               │
│TOKENS 1,643 in / 349 out                ││       ⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡇          ⣤⣿⣿⣧⣤⣿⣤⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿               │
│REQS   3 total · 2 done · 1 live         ││       ⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡇          ⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿ ⣶⣶⣶⣾⣿⣶⣶⣶⣾⣷⣶⣿⣶⣿│
╰─┘ session 31.57s └──────────────────────╯│       ⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡇          ⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣤⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿│
╭─┐ context ┌────────────────────── 0.7% ─╮│       ⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡇          ⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿│
│KV    ■■■■■■■■■■■■■■■■■■■■ 0.7%          ││       ⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿│
│USED   746 / 110,592 tok                 ││⣀⣀⣀⣀⣀⣀⣀⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿│
│FREE   109,846 tok                       │╰─┘ window 2m └─────────────────────────────────────────────────────────────╯
╰─┘ ctx 110,592 └─────────────────────────╯╭─┐ slots ┌───────────────────────────────────────────────────────── 3 req ─╮
╭─┐ cloud equivalent ┌────────── $0.0002 ─╮│ slot task  state       prompt         decoded  ttft    gen                │
│SESSION 1,643 in / 349 out               ││▸ 0    3     generating  746/746        89       2.00s   14.0 t/s          │
│GPT-5-nano        ■■■■■■■■■■  $0.0002    ││ 0    2     done        444            72       1.00s   18.0 t/s           │
│Claude Haiku 5.5  ■■■■■■■■■■  $0.0003    ││ 0    1     done        453            188      1.50s   6.0 t/s            │
│GPT-4o-mini       ■■■■■■■■■■  $0.0005    ││                                                                           │
│SAVE   $0.018 vs GPT-5.5                 ││───────────────────────────────────────────────────────────────────────────│
│estimate · list price · no cache/batch   ││selected  task 3 · slot 0 · generating                                     │
│                                         ││prompt 746/746 · decoded 89 · ttft 2.00s · gen 14.0 t/s                    │
╰─┘ list price └──────────────────────────╯╰─┘ ↑↓ select · 1 live · 2 done └───────────────────────────────────────────╯
╰─┘ q quit └───────┘ r refresh └───────┘ p pause └───────┘ +/- rate └──────┘ c clear └──────┘ ↑↓ select └───────╯
```

## data flow

```
/proc/stat ─────────────┐
/proc/meminfo ──────────┤
/sys/class/hwmon/* ─────┼──> internal/system.Sampler ──┐
nvidia-smi (every 2s) ──┘                              │
                                                       ├──> tui.Model ──> frame
/health  /props  /slots ──> internal/client ──┐        │
                                               ├─> metrics.Tracker ──┘
                                        cost.Prices ──┘
```

## panel map

```
┌─ system strip ────────────────────────────────────────────────┐
│  cpu  46%        │  gpu  30%          │  memory  24%           │
│  aggregate       │  util / VRAM       │  used / swap           │
│  per-core grid   │  temp / power      │  cache / available     │
│  temp / freq     │  mini history      │  mini history          │
│  load average    │                    │                        │
├─ inference ───────────────────────────────────────────────────┤
│  throughput      │  token history                            │
│  gen/prompt/ttft │  filled gen graph + TTFT line              │
│  context         │                                           │
│  KV / cache      │                                           │
│  cloud equivalent│  slots                                    │
│  ten providers   │  live + completed, selectable             │
└───────────────────────────────────────────────────────────────┘
```

## build

```sh
# sh, bash, zsh — fish works too
go build -o ttftop ./cmd/ttftop

./ttftop                                  # 127.0.0.1:18095
./ttftop --url http://HOST:8095           # a llama.cpp server
./ttftop --interval 250ms
./ttftop --demo                           # fake traffic, real machine stats
./ttftop --once                           # text report, exit
```

## keys

```
q / esc / ctrl+c   quit
r                  refresh now
p / space          pause / resume
+ / -              poll interval ±100ms (100ms–2s)
c                  clear graphs + peaks
↑ / ↓ / j / k      select a slot row
```

## flags

```
--url       http://127.0.0.1:18095   llama.cpp base URL
--interval  500ms                     poll interval
--demo      off                       synthetic traffic, no server
--once      off                       print one text report
--version   off                       print version
```

## tests

```
go test ./...                        # all packages
go test ./internal/tui -run View     # frame size regression
go test ./internal/system            # /proc + nvidia-smi parsers
```

```
internal/client   read-only /health /props /slots
internal/metrics  per-task TTFT, prompt/gen rates, KV
internal/system   CPU, memory, hwmon, NVIDIA
internal/cost     ten-provider price table
internal/demo     deterministic slot traffic
internal/fmtx     duration, rate, bytes, bars
internal/tui      boxes, meters, braille graphs, model
```

## limits

```
no /slots?          no ttftop.
no nvidia-smi?      GPU box says so; CPU/RAM still work.
AMD dGPU?           util is not sampled (temp may be).
very short request? can finish inside one poll — no rate.
cloud prices?       list price snapshot, no cache/batch maths.
mouse?              no. keyboard only, like btop.
```

## reference

btop 1.4.8 was studied as a shipped binary and as upstream source; the
observations, layout ratios and explicit non-goals are in
[`docs/rea-btop-notes.md`](docs/rea-btop-notes.md). No btop code or assets were
copied. ttftop's renderers are original Go on Bubble Tea, Bubbles and Lip Gloss.
