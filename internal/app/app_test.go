package app

import (
	"strings"
	"testing"
	"time"
)

func TestParseArgs(t *testing.T) {
	opts, rest, err := parseArgs([]string{"--interval", "2s", "--vllm", "10.0.0.8:8000", "--sglang", "http://gpu:30000/metrics", "inference"})
	if err != nil {
		t.Fatal(err)
	}
	if opts.Interval != 2*time.Second {
		t.Fatalf("interval %s", opts.Interval)
	}
	if opts.VLLMURL != "http://10.0.0.8:8000" {
		t.Fatalf("vllm %s", opts.VLLMURL)
	}
	if opts.SGLangURL != "http://gpu:30000/metrics" {
		t.Fatalf("sglang %s", opts.SGLangURL)
	}
	if len(rest) != 1 || rest[0] != "inference" {
		t.Fatalf("rest %v", rest)
	}
}

func TestParseArgsRejectsFastInterval(t *testing.T) {
	_, _, err := parseArgs([]string{"--interval", "50ms"})
	if err == nil || !strings.Contains(err.Error(), "250ms") {
		t.Fatalf("err %v", err)
	}
}

func TestParseArgsUnknownFlag(t *testing.T) {
	_, _, err := parseArgs([]string{"--nope"})
	if err == nil {
		t.Fatal("expected an error")
	}
}
