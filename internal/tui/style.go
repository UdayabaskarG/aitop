package tui

import "github.com/charmbracelet/lipgloss"

const (
	minWidth  = 64
	minHeight = 18
)

var (
	colTeal   = lipgloss.Color("#5eead4")
	colGreen  = lipgloss.Color("#6ee7a8")
	colYellow = lipgloss.Color("#f5d76e")
	colRed    = lipgloss.Color("#ff6b6b")
	colText   = lipgloss.Color("#e8e8ef")
	colMuted  = lipgloss.Color("#9aa0b0")
	colDim    = lipgloss.Color("#5c6370")
	colViolet = lipgloss.Color("#c4b5fd")
	colBlue   = lipgloss.Color("#7dd3fc")
	colBorder = lipgloss.Color("#3c4254")
)

func fg(c lipgloss.Color, s string) string {
	return lipgloss.NewStyle().Foreground(c).Render(s)
}

func boldfg(c lipgloss.Color, s string) string {
	return lipgloss.NewStyle().Foreground(c).Bold(true).Render(s)
}

func meterCol(pct float64) lipgloss.Color {
	switch {
	case pct >= 90:
		return colRed
	case pct >= 70:
		return colYellow
	default:
		return colGreen
	}
}
