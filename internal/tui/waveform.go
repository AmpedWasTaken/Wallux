package tui

import (
	"fmt"
	"math"
	"strings"
)

// areaPlot renders measured samples as a filled, optionally inverted Braille
// waveform. Linear interpolation is confined to adjacent valid observations.
// It never fills missing intervals or smooths peaks out of the data.
func areaPlot(points []trafficPoint, width, height int, scale float64, tx, packets, ascii bool) []string {
	width = max(1, min(240, width))
	height = max(1, min(40, height))
	w, h := 2*width, 4*height
	columns := make([]int, w)
	n := min(historyLimit, w)
	if len(points) > n {
		points = points[len(points)-n:]
	}
	depth := func(v float64) int {
		if !finiteRate(v) || !finiteRate(scale) || scale == 0 {
			return 0
		}
		return int(math.Round(min(1, v/scale) * float64(h)))
	}
	lastX, lastV := 0, 0.0
	previous := false
	for i, p := range points {
		v := p.rx
		if tx {
			v = p.tx
		}
		if packets {
			v = p.rxPPS
			if tx {
				v = p.txPPS
			}
		}
		if !p.valid || !finiteRate(v) {
			previous = false
			continue
		}
		x := (n - len(points) + i) * (w - 1) / (n - 1)
		columns[x] = depth(v)
		if previous && x > lastX {
			for j := lastX + 1; j < x; j++ {
				fraction := float64(j-lastX) / float64(x-lastX)
				columns[j] = depth(lastV + (v-lastV)*fraction)
			}
		}
		lastX, lastV, previous = x, v, true
	}

	rows := make([]string, height)
	for cy := range rows {
		var row strings.Builder
		for cx := 0; cx < width; cx++ {
			var mask rune
			dots := 0
			for dx := 0; dx < 2; dx++ {
				for dy := 0; dy < 4; dy++ {
					y := cy*4 + dy
					distance := h - 1 - y
					if tx {
						distance = y
					}
					if distance < columns[cx*2+dx] {
						mask |= dotMask[dx][dy]
						dots++
					}
				}
			}
			switch {
			case dots == 0:
				row.WriteByte(' ')
			case ascii:
				row.WriteByte(" .:-=+*#@"[dots])
			default:
				row.WriteRune(0x2800 + mask)
			}
		}
		rows[cy] = row.String()
	}
	return rows
}

func (m *app) graphMode() string {
	switch m.trafficGraph {
	case 1:
		return "Line"
	case 2:
		return "ASCII"
	default:
		return "Area"
	}
}

func mirroredCells(points []trafficPoint, width, halfHeight int, scale float64, packets, ascii bool) []cell {
	axis := 11
	w := max(1, min(240, width-axis-2))
	rx := areaPlot(points, w, halfHeight, scale, false, packets, ascii)
	tx := areaPlot(points, w, halfHeight, scale, true, packets, ascii)
	out := []cell{{" RECEIVE / RX", "brand"}}
	appendWave := func(lines []string, inverted bool, tone string) {
		for i, line := range lines {
			label := ""
			switch {
			case !inverted && i == 0, inverted && i == len(lines)-1:
				label = chartValue(scale, packets)
			case len(lines) >= 4 && i == len(lines)/2:
				label = chartValue(scale/2, packets)
			}
			out = append(out, cell{" " + fit(label, axis) + "│" + line, tone})
		}
	}
	appendWave(rx, false, "rx")
	out = append(out, cell{" " + fit("0", axis) + "┼" + strings.Repeat("─", w), "muted"})
	appendWave(tx, true, "tx")
	out = append(out, cell{" TRANSMIT / TX", "brand"})
	label := fmt.Sprintf(" %d/%d samples · newest at right · shared scale", len(points), historyLimit)
	out = append(out, cell{label, "muted"})
	return out
}
