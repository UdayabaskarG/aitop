package metrics

import (
	"testing"
	"time"
)

func TestFormatBytes(t *testing.T) {
	if got := FormatBytes(512); got != "512 B" {
		t.Fatalf("bytes: %s", got)
	}
	if got := FormatBytes(1536); got != "1.50 KiB" {
		t.Fatalf("kib: %s", got)
	}
	if got := FormatBytes(80 << 30); got != "80.0 GiB" {
		t.Fatalf("gib: %s", got)
	}
}

func TestFormatLatency(t *testing.T) {
	if got := FormatLatency(42 * time.Millisecond); got != "42.0 ms" {
		t.Fatalf("ms: %s", got)
	}
	if got := FormatLatency(1500 * time.Millisecond); got != "1.50 s" {
		t.Fatalf("s: %s", got)
	}
}

func TestFormatUptime(t *testing.T) {
	if got := FormatUptime(90 * time.Minute); got != "1h 30m" {
		t.Fatalf("uptime: %s", got)
	}
	if got := FormatUptime(50 * time.Hour); got != "2d 2h" {
		t.Fatalf("days: %s", got)
	}
}
