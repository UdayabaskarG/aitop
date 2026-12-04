# AITop

**Monitor Everything. Optimize Intelligence.**

AITop is an open-source, local-first terminal command center for AI infrastructure. It brings GPU, system, process, and LLM inference visibility into one fast CLI/TUI.

## Project direction

AITop complements the existing [InferenceOps](https://github.com/UdayabaskarG/InferenceOps) project:

- **AITop:** lightweight Linux CLI/TUI for live, on-host monitoring and diagnostics.
- **InferenceOps:** web dashboard, multi-server view, user attribution, quotas, analytics, and centralized management.

The projects can integrate through a future AITop exporter/agent API, but should not duplicate each other's primary interfaces.

## Planned capabilities

- NVIDIA GPU discovery and live utilization, VRAM, temperature, power, clocks, and process visibility
- CPU, RAM, load, disk, network, and process monitoring
- SGLang, vLLM, and Ollama inference adapters
- TTFT, TPOT, tokens/sec, request throughput, queue depth, and KV-cache metrics where exposed by the engine
- Diagnostics and health checks
- Session recording and portable diagnostic bundles
- Optional Prometheus/OpenTelemetry export and web dashboard integration

Metric availability depends on GPU, driver, permissions, and collector support. Advanced H100 profiling metrics may require NVIDIA DCGM or profiling permissions.

## Quick start (development)

Requirements: Go 1.23+ and Linux. NVIDIA GPU metrics require a supported NVIDIA driver and NVML.

```bash
git clone https://github.com/UdayabaskarG/aitop.git
cd aitop
go run ./cmd/aitop
```

## CLI roadmap

```bash
aitop                  # interactive terminal dashboard
aitop gpu               # GPU summary
aitop gpu processes     # GPU-consuming processes
aitop system            # CPU, RAM, disk and network
aitop inference         # discover supported inference servers
aitop diagnose          # run health checks
aitop record            # record a diagnostic session
aitop export            # export metrics/report
```

## Architecture

```text
                 AITop CLI / TUI
                        |
              Metrics & Event Model
                        |
       +----------------+----------------+
       |                |                |
   GPU Collector   System Collector  Inference Adapters
   NVML / DCGM     Linux / procfs    SGLang / vLLM / Ollama
       |                |                |
       +----------------+----------------+
                        |
              Recorder / Exporters
               JSON / Prometheus
                        |
             Optional InferenceOps
               integration layer
```

## Repository layout

```text
aitop/
├── cmd/aitop/              # CLI entry point
├── internal/
│   ├── app/                # command orchestration
│   ├── gpu/                # NVML/DCGM collectors
│   ├── system/             # Linux host metrics
│   ├── process/            # process and GPU attribution
│   ├── inference/          # SGLang/vLLM/Ollama adapters
│   ├── diagnostics/        # health checks and recommendations
│   ├── recorder/           # session recording and replay
│   └── exporter/           # JSON/Prometheus exporters
├── docs/
└── scripts/
```

## Development principles

1. Local-first: basic monitoring must work without a server or database.
2. Fast: low overhead and responsive terminal rendering.
3. Honest metrics: report unsupported/unavailable measurements explicitly.
4. Safe: read-only by default; destructive process actions require explicit confirmation.
5. Extensible: collectors and inference engines use small interfaces.
6. Linux-first: start with Ubuntu and NVIDIA H100/DGX systems, then broaden hardware support.

## Roadmap

- [ ] v0.1: GPU discovery, utilization/memory/temperature/power, CPU/RAM, process list
- [ ] v0.2: interactive TUI and per-process GPU attribution
- [ ] v0.3: SGLang and vLLM adapters
- [ ] v0.4: diagnostics, recording, JSON export
- [ ] v0.5: DCGM advanced metrics and InferenceOps integration
- [ ] v1.0: stable plugin/collector interfaces and documentation

## License

Apache-2.0. See [LICENSE](LICENSE).
