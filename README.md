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
╭─┐ ttftop ┌─────┐ qwen4-35b-a3b-iq3_xxs ┌─────┐ ● online ┌─────┐ 05:38:46 ┌─────┐ - 500ms + ┌─────┐ demo ┌──────╮
╭─┐ cpu ┌───────────────────────── 22% · 59°C ─╮╭─┐ gpu ┌─────────────── 33% · 60°C ─╮╭─┐ memory ┌─────────────── 72% ─╮
│CPU  ■■■■■■■■■■■■■■  22% 59°C 3.1G            ││GPU  ■■■■■■■■■■  33% 60°C 34W       ││MEM  ■■■■■■■■■■  72%            │
│C0 ■·· 19% C1 ···  6% C2 ■·· 22% C3 ···  2%   ││VRAM ■■■■■■■■■■ 1.9G/8.0G           ││SWAP ■■■■■■■■■■ 100%            │
│C4 ■·· 21% C5 ···  6% C6 ···  2% C7 ■■■100%   ││NVIDIA GeForce RTX 5060 Laptop GPU  ││10.7G / 14.9G                   │
│C8 ··· 13% C9 ···  8% C10■·· 27% C11■·· 49%   ││⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀││cache 3.6G · avail 4.2G         │
│C12··· 11% C13··· 15% C14■·· 21% C15■·· 21%   ││                                    ││⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶⣶│
╰─┘ load 5.89 4.45 4.03 └──────────────────────╯╰─┘ gpu 0 └──────────────────────────╯╰─┘ 14.9G total └────────────────╯
╭─┐ throughput ┌─────────────── 16.0 t/s ─╮╭─┐ token history ┌────────────────────────────────────────────── 16.0 t/s ─╮
│GEN   ■■■■■■■■■■■■■■■■■■■■■■ 16.0 t/s    ││GEN  16.0 t/s  peak 16.1 t/s                                               │
│PROMPT■■■■■■■■■■■■■■■■■■■■■■ 340.6 t/s   ││                                                                           │
│TTFT  ■■■■■■■■■■■■■■■■■■■■■■ 1.50s       ││                    ⣿⣿⣿⣿⣿⡇  ⣿⣿⣿  ⢸⣿⣿   ⣿⣿⣷⣶⣶   ⣿⣿⡇  ⣿⣿⣿  ⢸⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿│
│TOKENS 849 in / 127 out                  ││               ⣀⣀⣸⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿│
│REQS   2 total · 1 done · 1 live         ││               ⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿│
╰─┘ session 14.05s └──────────────────────╯│               ⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿│
╭─┐ context ┌────────────────────── 0.2% ─╮│               ⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿│
│KV    ■■■■■■■■■■■■■■■■■■■■ 0.2%          ││               ⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿│
│USED   170 / 110,592 tok                 ││⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿│
│FREE   110,422 tok                       │╰─┘ window 2m └─────────────────────────────────────────────────────────────╯
╰─┘ ctx 110,592 └─────────────────────────╯╭─┐ slots ┌───────────────────────────────────────────────────────── 2 req ─╮
╭─┐ cloud equivalent ┌───────── <$0.0001 ─╮│ slot task  state       prompt         decoded  ttft    gen                │
│SESSION 849 in / 127 out                 ││▸ 0    2     prompting   170/170        0        —       —                 │
│GPT-5-nano        ■■■■■■■■■■ <$0.0001    ││ 0    1     done        679            127      1.50s   16.0 t/s           │
│Claude Haiku 5.5  ■■■■■■■■■■  $0.0001    ││                                                                           │
│GPT-4o-mini       ■■■■■■■■■■  $0.0002    ││                                                                           │
│SAVE   $0.008 vs GPT-5.5                 ││───────────────────────────────────────────────────────────────────────────│
│estimate · list price · no cache/batch   ││selected  task 2 · slot 0 · prompting                                      │
│                                         ││prompt 170/170 · decoded 0 · ttft — · gen —                                │
╰─┘ list price └──────────────────────────╯╰─┘ ↑↓ select · 1 live · 1 done └───────────────────────────────────────────╯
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
│  cpu  40%        │  gpu  32%          │  memory  28%           │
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

```fish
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
