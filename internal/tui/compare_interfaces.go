package tui

import (
	"fmt"
	"strings"

	"github.com/AmpedWasTaken/Wallux/internal/host"
)

const compareShortcut = "Enter Compare"
const closeCompareShortcut = "Esc Back"

// Samples replace these slices wholesale. Hold the original references while
// reading, without pausing collection or retaining a second history buffer.
type interfaceReport struct {
	caption    string
	interfaces []host.Interface
	rates      map[string]host.Rate
	links      map[string]host.Link
	warnings   []string
	cached     []cell
	width      int
}

func (m *app) toggleComparison() {
	s := &m.s
	s.detailOffset = 0
	if s.detail {
		s.detail = false
		m.comparison = nil
		return
	}
	v := m.displayTraffic()
	r := &interfaceReport{
		caption: "Latest sample", interfaces: v.s.host.Interfaces, warnings: v.s.trafficWarnings,
		rates: make(map[string]host.Rate), links: make(map[string]host.Link),
	}
	if m.frozen != nil {
		r.caption = "Paused sample"
	}
	if !v.s.sampled.IsZero() {
		r.caption += " · " + v.s.sampled.Format("15:04:05")
	}
	r.caption += " · Fixed comparison"
	for _, rate := range v.s.rates {
		r.rates[rate.Name] = rate
	}
	for _, l := range v.s.host.Links {
		r.links[l.Name] = l
	}
	m.comparison = r
	s.detail = true
}

func (r *interfaceReport) rows(width int) []cell {
	if r.width == width && r.cached != nil {
		return r.cached
	}
	var rows []cell
	add := func(line string) { rows = append(rows, textCells([]string{line}, width)...) }
	for _, w := range r.warnings {
		add("! " + w)
	}
	if len(r.interfaces) == 0 {
		add("No interface counters available. Check /proc/net/dev access.")
	}
	if len(r.interfaces) > historyInterfaces {
		add(fmt.Sprintf("Showing the first %d of %d interfaces.", historyInterfaces, len(r.interfaces)))
	}
	interfaces := r.interfaces[:min(len(r.interfaces), historyInterfaces)]
	cols := []column{{"Interface", 15, false}, {"RX", 14, true}, {"TX", 14, true}, {"RX packets/s", 14, true}, {"TX packets/s", 14, true}}
	wide := width >= 83
	if wide && len(interfaces) > 0 {
		rows = append(rows, gridCell(" "+tableLine(cols, []string{"Interface", "RX", "TX", "RX packets/s", "TX packets/s"}), "brand"), cell{" " + tableDivider(cols), "border"})
	}
	for _, v := range interfaces {
		rate := r.rates[v.Name]
		rx, tx, rp, tp := "—", "—", "—", "—"
		if rate.Valid {
			rx, tx = chartValue(rate.RxBPS, false), chartValue(rate.TxBPS, false)
			rp, tp = fmt.Sprintf("%.1f", rate.RxPPS), fmt.Sprintf("%.1f", rate.TxPPS)
		}
		if wide {
			rows = append(rows, gridCell(" "+tableLine(cols, []string{v.Name, rx, tx, rp, tp}), ""))
		} else {
			rows = append(rows, cell{" " + v.Name, "brand"})
			add("RX " + rx + " · " + rp + " packets/s")
			add("TX " + tx + " · " + tp + " packets/s")
		}
	}
	if len(interfaces) > 0 {
		rows = append(rows, cell{})
		add("Rates share one sample. A dash means no valid interval. Virtual interfaces can count the same traffic.")
		rows = append(rows, cell{}, cell{" CUMULATIVE COUNTERS", "brand"})
		for _, v := range interfaces {
			rows = append(rows, cell{})
			header := v.Name
			if link, ok := r.links[v.Name]; ok {
				header += fmt.Sprintf(" · MTU %d · %s", link.MTU, link.Flags)
				add(header)
				if len(link.Addresses) > 0 {
					add(strings.Join(link.Addresses, "  "))
				}
			} else {
				rows = append(rows, cell{" " + header, "brand"})
			}
			add(fmt.Sprintf("RX %s · %d packets · %d errors · %d drops", readableBytes(v.RxBytes), v.RxPackets, v.RxErrors, v.RxDrops))
			add(fmt.Sprintf("TX %s · %d packets · %d errors · %d drops", readableBytes(v.TxBytes), v.TxPackets, v.TxErrors, v.TxDrops))
		}
		rows = append(rows, cell{})
		add("Counters can reset. Link details reflect the last inventory refresh.")
	}
	r.cached, r.width = rows, width
	return rows
}
