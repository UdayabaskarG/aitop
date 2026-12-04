# Graph Report - aitop  (2026-12-04)

## Corpus Check
- 38 files · ~17,360 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 330 nodes · 825 edges · 14 communities (13 shown, 1 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 127 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `3acdee92`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- fg
- time.Time
- GPU
- testing.T
- Model
- History
- context.Context
- system.go
- PrintSummary
- Run
- AITop
- AITop roadmap
- github.com/UdayabaskarG/aitop

## God Nodes (most connected - your core abstractions)
1. `fg()` - 30 edges
2. `Model` - 22 edges
3. `GPU` - 19 edges
4. `Engine` - 17 edges
5. `Model` - 16 edges
6. `History` - 15 edges
7. `Process` - 15 edges
8. `box()` - 13 edges
9. `Collector` - 12 edges
10. `Text` - 12 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `Run()`  [EXTRACTED]
  cmd/aitop/main.go → internal/app/app.go
- `TestCollectSmoke()` --calls--> `New()`  [INFERRED]
  internal/engine/engine_test.go → internal/engine/engine.go
- `PrintSummary()` --calls--> `New()`  [INFERRED]
  internal/inference/print.go → internal/inference/collect.go
- `TestClipTruncatesANSI()` --calls--> `clip()`  [INFERRED]
  internal/tui/draw_test.go → internal/tui/draw.go
- `TestClipTruncatesANSI()` --calls--> `fg()`  [INFERRED]
  internal/tui/draw_test.go → internal/tui/style.go

## Import Cycles
- None detected.

## Communities (14 total, 1 thin omitted)

### Community 0 - "fg"
Cohesion: 0.08
Nodes (47): github.com/charmbracelet/lipgloss.Color, FormatBytesPair(), FormatPct(), Core, Engine, box(), clip(), meter() (+39 more)

### Community 1 - "time.Time"
Cohesion: 0.10
Nodes (26): time.Time, counterPoint, histPoint, rateState, sample, Text, TestSGLangPrefersThroughputGauge(), TestVLLMLegacyAndCurrentNames() (+18 more)

### Community 2 - "GPU"
Cohesion: 0.12
Nodes (31): sync.Mutex, App, cloneGPUs(), firstLine(), Collector, New(), noDevices(), pctOrNA() (+23 more)

### Community 3 - "testing.T"
Cohesion: 0.13
Nodes (25): github.com/charmbracelet/bubbletea.KeyMsg, testing.T, Process, Attach(), BaseCommand(), before(), Filter(), Key (+17 more)

### Community 4 - "Model"
Cohesion: 0.13
Nodes (19): Engine, github.com/charmbracelet/bubbletea.Cmd, github.com/charmbracelet/bubbletea.Model, github.com/charmbracelet/bubbletea.Msg, time.Duration, Config, Engine, New() (+11 more)

### Community 5 - "History"
Cohesion: 0.19
Nodes (10): engineSeries, gpuSeries, appendCap(), copyOf(), History, last(), NewHistory(), nilSafe() (+2 more)

### Community 6 - "context.Context"
Cohesion: 0.19
Nodes (13): context.Context, net/http.Client, net/http.ResponseWriter, modelCache, scrapeFunc, fetchModel(), Collector, New() (+5 more)

### Community 7 - "system.go"
Cohesion: 0.21
Nodes (16): github.com/shirou/gopsutil/v4/cpu.TimesStat, busyPercent(), busyTotal(), coreID(), counterRate(), Collector, New(), PrintSummary() (+8 more)

### Community 8 - "PrintSummary"
Cohesion: 0.15
Nodes (16): knownCount(), knownLatency(), knownPct(), knownTok(), PrintSummary(), statusWord(), FormatBytes(), FormatLatency() (+8 more)

### Community 9 - "Run"
Cohesion: 0.18
Nodes (11): options, main(), parseArgs(), printHelp(), Run(), TestParseArgs(), TestParseArgsRejectsFastInterval(), TestParseArgsUnknownFlag() (+3 more)

### Community 10 - "AITop"
Cohesion: 0.18
Nodes (10): AITop, Architecture, CLI roadmap, Development principles, License, Planned capabilities, Project direction, Quick start (development) (+2 more)

### Community 11 - "AITop roadmap"
Cohesion: 0.29
Nodes (6): AITop roadmap, v0.1 — Host and GPU visibility, v0.2 — TUI, v0.3 — Inference visibility, v0.4 — Diagnostics, v0.5 — Integrations

## Knowledge Gaps
- **16 isolated node(s):** `github.com/UdayabaskarG/aitop`, `tickMsg`, `Project direction`, `Planned capabilities`, `Quick start (development)` (+11 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **1 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `GPU` connect `GPU` to `fg`, `testing.T`, `Model`?**
  _High betweenness centrality (0.109) - this node is a cross-community bridge._
- **Why does `Engine` connect `fg` to `PrintSummary`, `time.Time`, `Model`, `context.Context`?**
  _High betweenness centrality (0.099) - this node is a cross-community bridge._
- **Why does `Snapshot` connect `Model` to `time.Time`, `GPU`, `testing.T`, `History`?**
  _High betweenness centrality (0.096) - this node is a cross-community bridge._
- **Are the 28 inferred relationships involving `fg()` (e.g. with `box()` and `meter()`) actually correct?**
  _`fg()` has 28 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/UdayabaskarG/aitop`, `tickMsg`, `Project direction` to the rest of the system?**
  _16 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `fg` be split into smaller, more focused modules?**
  _Cohesion score 0.0848982785602504 - nodes in this community are weakly interconnected._
- **Should `time.Time` be split into smaller, more focused modules?**
  _Cohesion score 0.1039136302294197 - nodes in this community are weakly interconnected._