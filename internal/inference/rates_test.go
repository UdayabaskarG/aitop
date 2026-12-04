package inference

import (
	"testing"
	"time"
)

func TestPerSec(t *testing.T) {
	st := newRateState()
	now := time.Now()
	if _, ok := st.PerSec("gen", 1000, true, now); ok {
		t.Fatal("first sample has no rate")
	}
	got, ok := st.PerSec("gen", 3000, true, now.Add(2*time.Second))
	if !ok || got != 1000 {
		t.Fatalf("rate %v %v", got, ok)
	}
	if _, ok := st.PerSec("gen", 10, true, now.Add(3*time.Second)); ok {
		t.Fatal("reset should drop one interval")
	}
}

func TestHistogramMeanUsesInterval(t *testing.T) {
	st := newRateState()
	now := time.Now()
	got, ok := st.Mean("ttft", 10, 2, true, now)
	if !ok || got != 5 {
		t.Fatalf("lifetime %v %v", got, ok)
	}
	got, ok = st.Mean("ttft", 12, 4, true, now.Add(time.Second))
	if !ok || got != 1 {
		t.Fatalf("interval %v %v", got, ok)
	}
	got, ok = st.Mean("ttft", 12, 4, true, now.Add(2*time.Second))
	if !ok || got != 3 {
		t.Fatalf("quiet lifetime %v %v", got, ok)
	}
}

func TestAsPercent(t *testing.T) {
	if asPercent(0.78) != 78 {
		t.Fatalf("fraction")
	}
	if asPercent(1) != 100 {
		t.Fatalf("full")
	}
	if asPercent(78) != 78 {
		t.Fatalf("already percent")
	}
}
