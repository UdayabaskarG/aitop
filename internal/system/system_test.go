package system

import (
	"testing"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
)

func TestBusyPercent(t *testing.T) {
	prev := cpu.TimesStat{User: 0, Idle: 100}
	cur := cpu.TimesStat{User: 50, Idle: 150}
	if got := busyPercent(prev, cur); got != 50 {
		t.Fatalf("got %v", got)
	}

	prev = cpu.TimesStat{Idle: 100}
	cur = cpu.TimesStat{Idle: 100, Iowait: 100}
	if got := busyPercent(prev, cur); got != 100 {
		t.Fatalf("iowait: %v", got)
	}

	if got := busyPercent(cur, prev); got != 0 {
		t.Fatalf("backwards: %v", got)
	}
}

func TestProcessCPU(t *testing.T) {
	now := time.Now()
	prev := procSample{user: 1, system: 1, at: now.Add(-time.Second)}
	got := processCPU(prev, true, 1.5, 1.5, now)
	if got < 99 || got > 101 {
		t.Fatalf("got %v", got)
	}
	if processCPU(prev, false, 2, 2, now) != 0 {
		t.Fatal("first sample should be zero")
	}
}

func TestCoreID(t *testing.T) {
	id, ok := coreID("cpu12")
	if !ok || id != 12 {
		t.Fatalf("%d %v", id, ok)
	}
	if _, ok := coreID("cpu"); ok {
		t.Fatal("aggregate cpu should not parse")
	}
}

func TestCounterRate(t *testing.T) {
	if got := counterRate(1000, 2500, 0.5); got != 3000 {
		t.Fatalf("got %v", got)
	}
	if counterRate(50, 10, 1) != 0 {
		t.Fatal("reset should be zero")
	}
}
