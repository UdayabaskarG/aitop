package metrics

import (
	"fmt"
	"time"
)

// FormatBytes renders a byte count in binary units.
func FormatBytes(n uint64) string {
	return formatUnit(float64(n), []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB"})
}

// FormatRate renders bytes per second in binary units.
func FormatRate(bps float64) string {
	if bps < 0 {
		bps = 0
	}
	return formatUnit(bps, []string{"B/s", "KiB/s", "MiB/s", "GiB/s", "TiB/s"})
}

func formatUnit(v float64, units []string) string {
	if v < 0 {
		v = 0
	}
	i := 0
	for v >= 1024 && i < len(units)-1 {
		v /= 1024
		i++
	}
	switch {
	case i == 0:
		return fmt.Sprintf("%.0f %s", v, units[i])
	case v >= 100:
		return fmt.Sprintf("%.0f %s", v, units[i])
	case v >= 10:
		return fmt.Sprintf("%.1f %s", v, units[i])
	default:
		return fmt.Sprintf("%.2f %s", v, units[i])
	}
}

// FormatBytesPair renders used/total.
func FormatBytesPair(used, total uint64) string {
	return FormatBytes(used) + " / " + FormatBytes(total)
}

// FormatLatency renders a short duration for TTFT and TPOT.
func FormatLatency(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	ms := float64(d) / float64(time.Millisecond)
	if ms < 1000 {
		return fmt.Sprintf("%.1f ms", ms)
	}
	return fmt.Sprintf("%.2f s", ms/1000)
}

// FormatUptime renders a compact uptime.
func FormatUptime(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	mins := int(d.Minutes()) % 60
	if days > 0 {
		return fmt.Sprintf("%dd %dh", days, hours)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, mins)
	}
	return fmt.Sprintf("%dm", mins)
}

// FormatPct renders a percentage with one decimal.
func FormatPct(v float64) string {
	return fmt.Sprintf("%.1f%%", v)
}

// FormatTok renders a token rate.
func FormatTok(v float64) string {
	sign := ""
	if v < 0 {
		sign = "-"
		v = -v
	}
	switch {
	case v >= 100:
		return sign + fmt.Sprintf("%.0f", v)
	case v >= 10:
		return sign + fmt.Sprintf("%.1f", v)
	default:
		return sign + fmt.Sprintf("%.2f", v)
	}
}
