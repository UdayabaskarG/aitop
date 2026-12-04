package gpu

import (
	"strings"
	"testing"
)

const gpuCSV = `index, uuid, name, utilization.gpu [%], utilization.memory [%], memory.used [MiB], memory.total [MiB], temperature.gpu, power.draw [W], power.limit [W], fan.speed [%], clocks.sm [MHz], clocks.mem [MHz]
0, GPU-abc, NVIDIA H100 80GB HBM3, 64, 12, 38912, 81559, 62, 280.5, 700, [N/A], 1980, 2619
1, GPU-def, NVIDIA H100 80GB HBM3, [N/A], [N/A], 0, 81559, 34, [Not Supported], 700, [N/A], 1800, 2619
`

const appsCSV = `pid, gpu_uuid, used_gpu_memory [MiB], process_name
4321, GPU-abc, 18432, python
9999, GPU-missing, 10, orphan
100, GPU-def, 512, nvidia-smi
`

func TestParseGPUCSV(t *testing.T) {
	gpus, err := ParseGPUCSV(gpuCSV)
	if err != nil {
		t.Fatal(err)
	}
	if len(gpus) != 2 {
		t.Fatalf("gpus: %d", len(gpus))
	}
	g := gpus[0]
	if g.Name != "NVIDIA H100 80GB HBM3" || g.UUID != "GPU-abc" || g.Index != 0 {
		t.Fatalf("identity: %+v", g)
	}
	if !g.UtilKnown || g.Util != 64 {
		t.Fatalf("util: %v %v", g.UtilKnown, g.Util)
	}
	if g.MemUsed != 38912<<20 || g.MemTotal != 81559<<20 {
		t.Fatalf("mem: %d / %d", g.MemUsed, g.MemTotal)
	}
	if !g.PowerKnown || g.PowerW != 280.5 || !g.PowerLimitKnown || g.PowerLimitW != 700 {
		t.Fatalf("power: %+v", g)
	}
	if g.FanKnown {
		t.Fatal("fan should be unsupported")
	}
	if !g.ClockSMKnown || g.ClockSM != 1980 {
		t.Fatalf("clock: %d", g.ClockSM)
	}
	idle := gpus[1]
	if idle.UtilKnown || idle.PowerKnown {
		t.Fatalf("n/a sensors were parsed: %+v", idle)
	}
	if !idle.TempKnown || idle.TempC != 34 {
		t.Fatalf("temp: %+v", idle)
	}
}

func TestParseAppsAndAttach(t *testing.T) {
	gpus, err := ParseGPUCSV(gpuCSV)
	if err != nil {
		t.Fatal(err)
	}
	apps, err := ParseAppsCSV(appsCSV)
	if err != nil {
		t.Fatal(err)
	}
	gpus = AttachApps(gpus, apps)
	if len(gpus[0].Processes) != 1 || gpus[0].Processes[0].PID != 4321 {
		t.Fatalf("gpu0 procs: %+v", gpus[0].Processes)
	}
	if gpus[0].Processes[0].Memory != 18432<<20 {
		t.Fatalf("vram: %d", gpus[0].Processes[0].Memory)
	}
	if len(gpus[1].Processes) != 1 || gpus[1].Processes[0].Name != "nvidia-smi" {
		t.Fatalf("gpu1 procs: %+v", gpus[1].Processes)
	}
}

func TestParseHeaderless(t *testing.T) {
	raw := "0, NVIDIA H100, 45, 1024, 8192, 70\n"
	gpus, err := ParseGPUCSV(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(gpus) != 1 || !gpus[0].UtilKnown || gpus[0].Util != 45 || gpus[0].Name != "NVIDIA H100" {
		t.Fatalf("%+v", gpus)
	}
}

func TestNoDevicesText(t *testing.T) {
	if !noDevices("No devices were found") {
		t.Fatal("expected detection")
	}
	if noDevices(strings.TrimSpace(gpuCSV)) {
		t.Fatal("csv is not an empty inventory")
	}
}
