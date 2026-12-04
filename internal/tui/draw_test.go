package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestMeterAndSparklineWidth(t *testing.T) {
	for _, pct := range []float64{0, 0.4, 12, 50, 73, 99.2, 100} {
		for _, width := range []int{1, 8, 20, 37} {
			if got := lipgloss.Width(meter(pct, width)); got != width {
				t.Fatalf("meter %.1f/%d width %d", pct, width, got)
			}
		}
	}
	vals := []float64{0, 10, 40, 100, 70}
	if got := lipgloss.Width(sparkline(vals, 24, 100, colTeal)); got != 24 {
		t.Fatalf("spark %d", got)
	}
	if got := lipgloss.Width(sparkline(nil, 10, 100, colTeal)); got != 10 {
		t.Fatalf("empty spark %d", got)
	}
}

func TestBoxDimensions(t *testing.T) {
	body := []string{"hello", meter(62, 18), sparkline([]float64{1, 2, 3, 4}, 12, 4, colGreen)}
	for _, size := range [][2]int{{20, 6}, {64, 10}, {100, 12}} {
		out := box("GPU 0", size[0], size[1], true, body)
		assertFrame(t, out, size[0], size[1])
	}
}

func TestClipTruncatesANSI(t *testing.T) {
	s := fg(colRed, "abcdefghij")
	got := clip(s, 4)
	if lipgloss.Width(got) != 4 {
		t.Fatalf("width %d", lipgloss.Width(got))
	}
	if !strings.Contains(stripANSI(got), "…") {
		t.Fatalf("plain %q", stripANSI(got))
	}
}

func assertFrame(t *testing.T, out string, w, h int) {
	t.Helper()
	lines := strings.Split(out, "\n")
	if len(lines) != h {
		t.Fatalf("height %d want %d", len(lines), h)
	}
	for i, ln := range lines {
		if got := lipgloss.Width(ln); got != w {
			t.Fatalf("line %d width %d want %d (%q)", i, got, w, stripANSI(ln))
		}
	}
}

func stripANSI(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '[' {
			i += 2
			for i < len(s) && !(s[i] >= 0x40 && s[i] <= 0x7E) {
				i++
			}
			if i < len(s) {
				i++
			}
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}
