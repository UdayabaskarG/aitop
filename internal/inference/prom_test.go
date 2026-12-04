package inference

import "testing"

func TestParsePrometheus(t *testing.T) {
	raw := `
# HELP sglang:gen_throughput The generation throughput (token/s).
# TYPE sglang:gen_throughput gauge
sglang:gen_throughput{engine_type="unified",model_name="qwen/qwen",tp_rank="0"} 12.5
sglang:gen_throughput{engine_type="unified",model_name="qwen/qwen",tp_rank="1"} 12.5
sglang:generation_tokens_total{is_streaming="false",model_name="qwen/qwen"} 100
sglang:generation_tokens_total{is_streaming="true",model_name="qwen/qwen"} 50
sglang:token_usage{model_name="qwen/qwen",tp_rank="0"} 0.25
weird line
sglang:skip{model_name="x"} NaN
`
	text := Parse(raw)
	if !text.HasPrefix("sglang:") {
		t.Fatal("prefix")
	}
	max, ok := text.Max("sglang:gen_throughput")
	if !ok || max != 12.5 {
		t.Fatalf("max %v %v", max, ok)
	}
	sum, ok := text.Sum("sglang:generation_tokens_total")
	if !ok || sum != 150 {
		t.Fatalf("sum %v", sum)
	}
	if got := text.FirstLabel("sglang:token_usage", "model_name"); got != "qwen/qwen" {
		t.Fatalf("label %q", got)
	}
	if _, ok := text.Sum("sglang:skip"); ok {
		t.Fatal("NaN should be dropped")
	}
}

func TestParseEscapedLabel(t *testing.T) {
	text := Parse(`demo_metric{path="a\"b",model_name="m"} 1.5e+01 12345` + "\n")
	sum, ok := text.Sum("demo_metric")
	if !ok || sum != 15 {
		t.Fatalf("value %v %v", sum, ok)
	}
	if got := text.FirstLabel("demo_metric", "path"); got != `a"b` {
		t.Fatalf("path %q", got)
	}
}
