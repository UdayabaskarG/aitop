package tui

import (
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var sparkSteps = []rune("▁▂▃▄▅▆▇█")

// sparkline draws a one-row graph. scale is the value that fills the row;
// zero means the series max.
func sparkline(vals []float64, width int, scale float64, color lipgloss.Color) string {
	if width <= 0 {
		return ""
	}
	if len(vals) > width {
		vals = vals[len(vals)-width:]
	}
	if scale <= 0 {
		for _, v := range vals {
			if v > scale {
				scale = v
			}
		}
	}
	var b strings.Builder
	b.WriteString(strings.Repeat(" ", width-len(vals)))
	for _, v := range vals {
		idx := 0
		if scale > 0 && v > 0 {
			t := v / scale
			if t > 1 {
				t = 1
			}
			idx = int(math.Round(t * float64(len(sparkSteps)-1)))
			if idx < 0 {
				idx = 0
			}
			if idx >= len(sparkSteps) {
				idx = len(sparkSteps) - 1
			}
		}
		b.WriteRune(sparkSteps[idx])
	}
	return fg(color, b.String())
}

// meter draws a threshold-colored bar of exactly width cells.
func meter(pct float64, width int) string {
	if width <= 0 {
		return ""
	}
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	exact := pct / 100 * float64(width)
	full := int(math.Floor(exact))
	if full > width {
		full = width
	}
	frac := exact - float64(full)
	eighths := []rune{' ', '▏', '▎', '▍', '▌', '▋', '▊', '▉'}
	var filled strings.Builder
	filled.WriteString(strings.Repeat("█", full))
	empty := width - full
	if full < width {
		idx := int(frac * 8)
		if idx < 0 {
			idx = 0
		}
		if idx > 7 {
			idx = 7
		}
		if idx > 0 {
			filled.WriteRune(eighths[idx])
			empty--
		}
	}
	return fg(meterCol(pct), filled.String()) + fg(colDim, strings.Repeat("░", empty))
}

// box draws a titled frame of exactly w by h cells.
func box(title string, w, h int, active bool, lines []string) string {
	if w < 2 {
		w = 2
	}
	if h < 2 {
		h = 2
	}
	border := colBorder
	titleCol := colMuted
	if active {
		border = colTeal
		titleCol = colTeal
	}
	innerW := w - 2
	innerH := h - 2
	limit := innerW - 2
	if limit < 1 {
		limit = 1
	}
	if lipgloss.Width(title) > limit {
		title = truncPlain(title, limit)
	}
	titleStyled := boldfg(titleCol, title)
	titleW := lipgloss.Width(titleStyled)
	dashes := w - titleW - 5
	var top string
	if dashes < 0 {
		top = fg(border, "╭") + clip(titleStyled, w-2) + fg(border, "╮")
	} else {
		top = fg(border, "╭─ ") + titleStyled + fg(border, " "+strings.Repeat("─", dashes)) + fg(border, "╮")
	}

	var b strings.Builder
	b.WriteString(top)
	for i := 0; i < innerH; i++ {
		content := ""
		if i < len(lines) {
			content = lines[i]
		}
		b.WriteByte('\n')
		b.WriteString(fg(border, "│"))
		b.WriteString(clip(content, innerW))
		b.WriteString(fg(border, "│"))
	}
	b.WriteByte('\n')
	b.WriteString(fg(border, "╰"+strings.Repeat("─", innerW)+"╯"))
	return b.String()
}

func clip(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= width {
		pad := width - lipgloss.Width(s)
		if pad == 0 {
			return s
		}
		return s + strings.Repeat(" ", pad)
	}
	var b strings.Builder
	vis := 0
	rs := []rune(s)
	for i := 0; i < len(rs); {
		if rs[i] == '\x1b' && i+1 < len(rs) && rs[i+1] == '[' {
			j := i + 2
			for j < len(rs) && !(rs[j] >= 0x40 && rs[j] <= 0x7E) {
				j++
			}
			if j < len(rs) {
				j++
			}
			b.WriteString(string(rs[i:j]))
			i = j
			continue
		}
		rw := runeWidth(rs[i])
		if vis+rw > width-1 {
			break
		}
		b.WriteRune(rs[i])
		vis += rw
		i++
	}
	if vis < width {
		b.WriteRune('…')
		vis++
	}
	b.WriteString("\x1b[0m")
	if vis < width {
		b.WriteString(strings.Repeat(" ", width-vis))
	}
	return b.String()
}

func truncPlain(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= width {
		return s
	}
	if width == 1 {
		return "…"
	}
	var b strings.Builder
	vis := 0
	for _, r := range s {
		rw := runeWidth(r)
		if vis+rw > width-1 {
			break
		}
		b.WriteRune(r)
		vis += rw
	}
	b.WriteRune('…')
	return b.String()
}

func runeWidth(r rune) int {
	w := lipgloss.Width(string(r))
	if w < 1 {
		return 1
	}
	return w
}

func wrapText(s string, width int) []string {
	if width <= 0 {
		return nil
	}
	words := strings.Fields(s)
	if len(words) == 0 {
		return []string{""}
	}
	var lines []string
	cur := ""
	for _, word := range words {
		if lipgloss.Width(word) > width {
			if cur != "" {
				lines = append(lines, cur)
				cur = ""
			}
			lines = append(lines, truncPlain(word, width))
			continue
		}
		if cur == "" {
			cur = word
			continue
		}
		if lipgloss.Width(cur)+1+lipgloss.Width(word) <= width {
			cur += " " + word
			continue
		}
		lines = append(lines, cur)
		cur = word
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

func padCell(s string, width int, right bool) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(s) > width {
		s = truncPlain(s, width)
	}
	gap := width - lipgloss.Width(s)
	if right {
		return strings.Repeat(" ", gap) + s
	}
	return s + strings.Repeat(" ", gap)
}
