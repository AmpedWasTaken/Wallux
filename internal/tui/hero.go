package tui

import (
	"fmt"
	"strings"

	"github.com/AmpedWasTaken/Wallux/internal/host"
	"github.com/charmbracelet/lipgloss"
)

// Compact six-pixel-high numeric glyphs, packed into three terminal rows.
// These are original bitmaps, not an external font or terminal image protocol.
var meterGlyphs = map[rune][6]string{
	'0': {"111", "101", "101", "101", "101", "111"},
	'1': {"010", "110", "010", "010", "010", "111"},
	'2': {"111", "001", "111", "100", "100", "111"},
	'3': {"111", "001", "111", "001", "001", "111"},
	'4': {"101", "101", "111", "001", "001", "001"},
	'5': {"111", "100", "111", "001", "001", "111"},
	'6': {"111", "100", "111", "101", "101", "111"},
	'7': {"111", "001", "001", "010", "010", "010"},
	'8': {"111", "101", "111", "101", "101", "111"},
	'9': {"111", "101", "111", "001", "001", "111"},
	'.': {"000", "000", "000", "000", "000", "010"},
	'—': {"000", "000", "111", "000", "000", "000"},
}

func meterDigits(value string) ([3]string, bool) {
	var rows [3]string
	if value == "" {
		return rows, false
	}
	for _, r := range value {
		g, ok := meterGlyphs[r]
		if !ok {
			return [3]string{}, false
		}
		for y := 0; y < 3; y++ {
			if rows[y] != "" {
				rows[y] += " "
			}
			for x := 0; x < 3; x++ {
				a, b := g[2*y][x] == '1', g[2*y+1][x] == '1'
				switch {
				case a && b:
					rows[y] += "█"
				case a:
					rows[y] += "▀"
				case b:
					rows[y] += "▄"
				default:
					rows[y] += " "
				}
			}
		}
	}
	return rows, true
}

func centered(v string, w int) string {
	left := max(0, (w-lipgloss.Width(v))/2)
	return fit(strings.Repeat(" ", left)+v, w)
}

func (m *app) meterRows(rate host.Rate, g layout) []cell {
	rx, tx := "—", "—"
	rxLabel, txLabel := "RX · awaiting valid sample", "TX · awaiting valid sample"
	if rate.Valid {
		rx, tx = rateText(rate.RxBPS), rateText(rate.TxBPS)
		rxLabel = fmt.Sprintf("RX  %s  ·  %.0f pps", rx, rate.RxPPS)
		txLabel = fmt.Sprintf("TX  %s  ·  %.0f pps", tx, rate.TxPPS)
		if m.trafficPackets {
			rx, tx = fmt.Sprintf("%.0f", rate.RxPPS), fmt.Sprintf("%.0f", rate.TxPPS)
		} else {
			rx, _, _ = strings.Cut(rx, " ")
			tx, _, _ = strings.Cut(tx, " ")
		}
	}
	// Prefer a compact readout to cutting off digits or reducing plot space.
	width := g.main - 4
	left, right := (width-3)/2, width-3-(width-3)/2
	rxArt, rxOK := meterDigits(rx)
	txArt, txOK := meterDigits(tx)
	if g.main < 76 || g.body < 23 || m.trafficGraph == 2 || !rxOK || !txOK ||
		lipgloss.Width(rxArt[0]) > left || lipgloss.Width(txArt[0]) > right ||
		lipgloss.Width(rxLabel) > left || lipgloss.Width(txLabel) > right {
		tone := "brand"
		if !rate.Valid {
			tone = "muted"
		}
		return []cell{{" " + rxLabel, tone}, {" " + txLabel, tone}}
	}
	rows := []cell{{" " + centered("RECEIVE  ↓", left) + "   " + centered("TRANSMIT  ↑", right), "muted"}}
	for i := range rxArt {
		rows = append(rows, cell{" " + centered(rxArt[i], left) + "   " + centered(txArt[i], right), "brand"})
	}
	return append(rows, cell{" " + centered(rxLabel, left) + "   " + centered(txLabel, right), "muted"})
}
