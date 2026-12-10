package tui

import "fmt"

func rateText(v float64) string {
	switch {
	case v >= 1e9:
		return fmt.Sprintf("%.2f Gbps", v/1e9)
	case v >= 1e6:
		return fmt.Sprintf("%.2f Mbps", v/1e6)
	case v >= 1e3:
		return fmt.Sprintf("%.1f Kbps", v/1e3)
	default:
		return fmt.Sprintf("%.0f bps", v)
	}
}

func wrapLines(lines []string, width int) []string {
	width = max(1, width)
	var out []string
	for _, line := range lines {
		r := []rune(safe(line))
		for len(r) > width {
			out = append(out, string(r[:width]))
			r = r[width:]
		}
		out = append(out, string(r))
	}
	return out
}
