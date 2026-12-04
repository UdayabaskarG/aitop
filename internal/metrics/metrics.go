// Package metrics holds the snapshot types shared by collectors and the TUI.
// Collectors fill these structs. The terminal UI only reads them.
package metrics

import "time"

// Snapshot is one consistent read of host, GPU, process, and inference state.
type Snapshot struct {
	Time      time.Time
	Host      Host
	HostError string
	GPUs      []GPU
	GPUError  string
	Processes []Process
	Engines   []Engine
}

// Core is one logical CPU.
type Core struct {
	ID      int
	Percent float64
}

// Host is the machine the collectors are running on.
type Host struct {
	Hostname     string
	OS           string
	Arch         string
	CPUModel     string
	CPUPercent   float64
	Cores        []Core
	MemUsed      uint64
	MemTotal     uint64
	MemPercent   float64
	SwapUsed     uint64
	SwapTotal    uint64
	Load1        float64
	Load5        float64
	Load15       float64
	NetRxBps     float64
	NetTxBps     float64
	NetKnown     bool
	DiskReadBps  float64
	DiskWriteBps float64
	DiskKnown    bool
	Uptime       time.Duration
}

// GPUProc is a compute process reported by the NVIDIA driver.
type GPUProc struct {
	PID    int
	Name   string
	Memory uint64
}

// GPU is one NVIDIA device. Unknown sensors stay at zero and Known is false.
type GPU struct {
	Index              int
	UUID               string
	Name               string
	Util               float64
	UtilKnown          bool
	MemController      float64
	MemControllerKnown bool
	MemUsed            uint64
	MemTotal           uint64
	TempC              float64
	TempKnown          bool
	PowerW             float64
	PowerKnown         bool
	PowerLimitW        float64
	PowerLimitKnown    bool
	FanPercent         float64
	FanKnown           bool
	ClockSM            int
	ClockSMKnown       bool
	ClockMem           int
	ClockMemKnown      bool
	Processes          []GPUProc
}

// MemPercent is used VRAM over total VRAM.
func (g GPU) MemPercent() float64 {
	if g.MemTotal == 0 {
		return 0
	}
	return float64(g.MemUsed) / float64(g.MemTotal) * 100
}

// GPUUse is VRAM attributed to one process on one device.
type GPUUse struct {
	Index  int
	Memory uint64
}

// Process is an OS process, with GPU memory attached when the driver reports it.
type Process struct {
	PID        int
	User       string
	CPU        float64
	MemPercent float64
	RSS        uint64
	Command    string
	GPUs       []GPUUse
}

// GPUMem is the sum of VRAM this process holds.
func (p Process) GPUMem() uint64 {
	var n uint64
	for _, g := range p.GPUs {
		n += g.Memory
	}
	return n
}

// Engine is one inference server (SGLang or vLLM) at a single scrape.
type Engine struct {
	Kind     string
	Name     string
	Endpoint string
	Model    string
	Up       bool
	Status   string

	TokensPerSec float64
	TokensKnown  bool
	PromptPerSec float64
	PromptKnown  bool

	TTFT      time.Duration
	TTFTKnown bool
	TPOT      time.Duration
	TPOTKnown bool

	// KVPercent is KV cache pool utilization from 0 to 100.
	KVPercent float64
	KVKnown   bool

	Running      int
	RunningKnown bool
	Waiting      int
	WaitingKnown bool
}
