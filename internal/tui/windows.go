package tui

import (
	"fmt"
	"time"

	"github.com/AmpedWasTaken/Wallux/internal/host"
)

var windows = [...]int{60, 300, 900, retentionSeconds}

type trafficFrame struct {
	sampled    time.Time
	history    trafficHistory
	interfaces []host.Interface
	links      []host.Link
	rates      []host.Rate
	warnings   []string
}

func (m *app) freezeTraffic() {
	m.windowBack = 0
	if m.frozen != nil {
		m.frozen = nil
		return
	}
	// Freeze the display while continuing to sample. Keep only one frozen frame.
	h := trafficHistory{}
	for name, p := range m.s.history {
		h[name] = append([]trafficPoint(nil), p...)
	}
	m.frozen = &trafficFrame{sampled: m.s.sampled, history: h, interfaces: m.s.host.Interfaces, links: m.s.host.Links, rates: m.s.rates, warnings: m.s.trafficWarnings}
}
func (m *app) displayTraffic() *app {
	if m.frozen == nil {
		return m
	}
	v := *m
	f := v.frozen
	v.s.sampled = f.sampled
	v.s.history, v.s.host.Interfaces, v.s.host.Links, v.s.rates, v.s.trafficWarnings = f.history, f.interfaces, f.links, f.rates, f.warnings
	return &v
}
func (m *app) browseHistory(delta int) {
	if m.frozen == nil {
		if delta < 0 {
			return
		}
		m.freezeTraffic()
	}
	view := m.displayTraffic()
	iface, _ := view.trafficInterface()
	span := windows[m.windowIndex]
	m.windowBack = max(0, min(max(0, len(view.s.history[iface.Name])-span), m.windowBack+delta*span))
}
func (m *app) trafficWindow(name string) []trafficPoint {
	h := m.s.history[name]
	end := max(0, len(h)-m.windowBack)
	return h[max(0, end-windows[m.windowIndex]):end]
}
func (m *app) trafficLabel() string {
	view := m.displayTraffic()
	iface, _ := view.trafficInterface()
	pts := view.trafficWindow(iface.Name)
	label := []string{"1m", "5m", "15m", "1h"}[m.windowIndex]
	if m.frozen != nil {
		label = "Paused · " + label
	}
	if len(pts) > 0 {
		label += " · " + time.Unix(pts[0].slot, 0).Format("15:04:05") + " – " + time.Unix(pts[len(pts)-1].slot, 0).Format("15:04:05")
	}
	return label + " · RX/TX peaks per interval"
}

// Right-align incomplete windows. A missing measurement invalidates the
// whole display bucket. Peak values are independent for each direction.
func reduceTraffic(full []trafficPoint, span, columns int) []trafficPoint {
	columns = min(span, columns)
	if len(full) > span {
		full = full[len(full)-span:]
	}
	missing := span - len(full)
	out := make([]trafficPoint, columns)
	for i := range out {
		start, end := max(0, i*span/columns-missing), (i+1)*span/columns-missing
		if end <= 0 {
			continue
		}
		q := trafficPoint{valid: true}
		for _, p := range full[start:end] {
			if !p.valid {
				q.valid = false
				break
			}
			q.slot = p.slot
			q.rx, q.tx = max(q.rx, p.rx), max(q.tx, p.tx)
			q.rxPPS, q.txPPS = max(q.rxPPS, p.rxPPS), max(q.txPPS, p.txPPS)
		}
		out[i] = q
	}
	return out
}
func trafficAverage(full []trafficPoint, packets bool) string {
	var rx, tx, n float64
	for _, p := range full {
		if p.valid {
			n++
			if packets {
				rx += p.rxPPS
				tx += p.txPPS
			} else {
				rx += p.rx
				tx += p.tx
			}
		}
	}
	if n == 0 {
		return " Waiting for valid measurements"
	}
	return fmt.Sprintf(" Sample mean RX %s / TX %s · %d gaps", chartValue(rx/n, packets), chartValue(tx/n, packets), len(full)-int(n))
}
