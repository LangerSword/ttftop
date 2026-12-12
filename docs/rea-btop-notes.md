# REA notes — btop 1.4.8 as a layout reference

Status: behavioural study, not a decompilation. btop is open source (Apache-2.0);
this note records what the shipped binary does and which upstream constants were
consulted. No btop code or assets were copied into ttftop.

## Target

| | |
| --- | --- |
| Artifact | `/usr/sbin/btop` |
| Version | `btop version: 1.4.8` |
| Upstream | `aristocratos/btop`, tag `v1.4.8` |
| Runtime | Linux, local TTY, 160×45 and 120×30 captures |

## Observations (runtime)

OBS-1 — Top bar. One row of framed segments: preset, menu, clock, battery,
update interval. Box titles are embedded in the top border (`╭─┐cpu┌`), not
drawn as a separate heading.

OBS-2 — CPU box. The box title carries the CPU model and clock. The first content
row is an aggregate meter with percentage, a mini braille graph, temperature and
package power. Per-core rows carry a short label, a braille meter and a
percentage. At 120×30 the cores are 4 columns wide; at 160×45 btop switches to
2 columns with more vertical room.

OBS-3 — GPU box. One row per GPU: meter, utilization, VRAM used/total, a mini
graph, temperature and power. Multiple GPUs are stacked, each with its own row.

OBS-4 — Memory box. Used / available / cached / free rows with meters, a tall
braille graph, and a separate swap sub-box. The box is a large share of the left
column, not a small strip.

OBS-5 — Theme. Gradients use `start` / `mid` / `end` colours (green → amber →
red for load/temperature; cool → warm for meters). Outlines are muted; titles are
the brightest text.

OBS-6 — Density. Every cell is used: no blank gutters between boxes; boxes touch
with `╮╭` transitions. A bottom key bar is part of the process box, not a
separate status line.

## Source constants consulted

From `src/btop_draw.cpp`:

- `createBox()` draws titles into the border with `┐ title ┌` on the top edge and
  `┘ title └` on the bottom edge.
- `Meter::operator()` fills `■` cells and uses a dim `meter_bg` for the empty
  track; the gradient is indexed by the filled percentage.
- `Graph::_create()` uses a 5×5 braille lookup (5 possible heights per cell) and
  two samples per braille character.
- Box ratios are percentage-driven (`width_p`, `height_p`), not fixed pixel
  sizes; the process box takes the remaining width/height.

These are layout behaviours. ttftop's renderer is an independent Go
implementation (`internal/tui/box.go`, `graph.go`, `theme.go`).

## Mapping to ttftop

| btop | ttftop |
| --- | --- |
| CPU box (top right) | `cpu` box in the system strip: aggregate + per-core grid + temp/freq/load |
| GPU box | `gpu` box: util, VRAM, temp, power, model, mini graph |
| memory + swap | `memory` box: used, swap, cache, available, mini graph |
| braille CPU/core graphs | `renderGraph` / `renderLineGraph` in `internal/tui/graph.go` |
| `■` meter with dim track | Bubbles `progress` meter with `■`/`■` and a dim `EmptyColor` |
| titles in borders | `boxSpec.render()` in `internal/tui/box.go` |

## Design decisions

- A full-width **system strip** (CPU 40%, GPU 32%, memory 28%) sits above the
  inference grid. It keeps CPU/GPU/RAM visible without stealing a column from
  the token history or slots table.
- System strip height is 24% of the frame, clamped to 7–12 rows. Inference boxes
  scale with the remainder; 80×24 remains supported.
- CPU per-core cells use 4 columns when the inner width is ≥44 and 2 otherwise,
  with a compact `■`/`·` meter rather than a full Bubbles model per core.
- GPUs are read with `nvidia-smi` every 2 s and cached; CPU/RAM/sensors are read
  from `/proc` and `/sys/class/hwmon` on every poll. The poll runs in a Bubble Tea
  command, so a slow `nvidia-smi` cannot block input.
- CPU temperature prefers `k10temp` (AMD) or `coretemp` (Intel), then `acpitz`.
  GPU temperature comes from `nvidia-smi`; the amdgpu hwmon is not used for
  utilisation.

## Unknowns / limits

- btop's exact default `width_p` / `height_p` values were not copied; the strip
  is a deliberate adaptation, not a reproduction.
- AMD GPU utilisation is not sampled (only NVIDIA through `nvidia-smi`);
  amdgpu temperatures are available but the GPU box will show NVIDIA data only.
- Disk, network, battery and per-process panels are out of scope for ttftop.
- btop's runtime capture cannot prove how it computes a value internally; the
  source was used only for layout/formatting behaviour.
