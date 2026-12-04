package inference

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCollectorScrape(t *testing.T) {
	var sglangHits int
	sglang := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/metrics":
			sglangHits++
			fmtMetrics(w, `
sglang:gen_throughput{model_name="from-label",tp_rank="0"} 10
sglang:token_usage{model_name="from-label",tp_rank="0"} 0.4
sglang:num_running_reqs{tp_rank="0"} 2
sglang:num_queue_reqs{tp_rank="0"} 0
`)
		case "/v1/models":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":[{"id":"qwen/qwen2.5-0.5b-instruct"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer sglang.Close()

	vllm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/metrics" {
			http.NotFound(w, r)
			return
		}
		fmtMetrics(w, `
vllm:num_requests_running{model_name="meta-llama/Llama-3.1-8B"} 4
vllm:num_requests_waiting{model_name="meta-llama/Llama-3.1-8B"} 1
vllm:kv_cache_usage_perc{model_name="meta-llama/Llama-3.1-8B"} 0.33
vllm:generation_tokens_total{model_name="meta-llama/Llama-3.1-8B"} 10
`)
	}))
	defer vllm.Close()

	c := New(sglang.URL, vllm.URL)
	ctx := context.Background()
	first := c.Collect(ctx)
	if len(first) != 2 {
		t.Fatalf("engines %d", len(first))
	}
	if !first[0].Up || first[0].Model != "qwen/qwen2.5-0.5b-instruct" || first[0].KVPercent != 40 {
		t.Fatalf("sglang %+v", first[0])
	}
	if !first[1].Up || first[1].Model != "meta-llama/Llama-3.1-8B" || first[1].Running != 4 {
		t.Fatalf("vllm %+v", first[1])
	}

	// Second scrape advances the vLLM token counter by 50 over a forced gap.
	time.Sleep(20 * time.Millisecond)
	vllm.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmtMetrics(w, `
vllm:generation_tokens_total{model_name="meta-llama/Llama-3.1-8B"} 10
vllm:kv_cache_usage_perc{model_name="meta-llama/Llama-3.1-8B"} 0.33
`)
	})
	// The first sample stored the counter. Replace the handler before the
	// second scrape so the counter moves.
	vllm.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmtMetrics(w, `
vllm:num_requests_running{model_name="meta-llama/Llama-3.1-8B"} 4
vllm:kv_cache_usage_perc{model_name="meta-llama/Llama-3.1-8B"} 0.33
vllm:generation_tokens_total{model_name="meta-llama/Llama-3.1-8B"} 110
`)
	})
	second := c.Collect(ctx)
	if !second[1].TokensKnown || second[1].TokensPerSec <= 0 {
		t.Fatalf("expected a token rate, got %+v", second[1])
	}
	if sglangHits < 1 {
		t.Fatal("sglang was not scraped")
	}
}

func TestCollectorDown(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer up.Close()
	c := New(up.URL, "http://127.0.0.1:1")
	got := c.Collect(context.Background())
	if got[0].Up || got[0].Status != "metrics not enabled" {
		t.Fatalf("sglang %+v", got[0])
	}
	if got[1].Up || got[1].Status != "not reachable" {
		t.Fatalf("vllm %+v", got[1])
	}
}

func fmtMetrics(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	_, _ = w.Write([]byte(body))
}
