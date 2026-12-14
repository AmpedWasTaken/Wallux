package tui

import (
	"fmt"
	"math"
	"strings"

	"github.com/AmpedWasTaken/Wallux/internal/host"
)

// Each Braille cell contains a 2×4 pixel grid. Only consecutive valid samples
// are connected; missing intervals remain empty. RX and TX share a scale.
var dotMask = [2][4]rune{{1, 2, 4, 64}, {8, 16, 32, 128}}

func chartScale(points []trafficPoint, packets bool) float64 {
	peak := 0.0
	for _, p := range points {
		if !p.valid {
			continue
		}
		a, b := p.rx, p.tx
		if packets {
			a, b = p.rxPPS, p.txPPS
		}
		if finiteRate(a) && finiteRate(b) {
			peak = max(peak, a, b)
		}
	}
	if peak <= 0 {
		return 1
	}
	power := math.Pow(10, math.Floor(math.Log10(peak)))
	for _, m := range []float64{1, 2, 5, 10} {
		if m*power >= peak {
			return m * power
		}
	}
	return peak
}

func plot(points []trafficPoint, width, height int, scale float64, tx, packets bool) []string {
	width = max(1, min(240, width))
	height = max(1, min(40, height))
	canvas := make([][]rune, height)
	for y := range canvas {
		canvas[y] = make([]rune, width)
	}
	w, h := width*2, height*4
	put := func(x, y int) {
		if x >= 0 && x < w && y >= 0 && y < h {
			canvas[y/4][x/2] |= dotMask[x%2][y%4]
		}
	}
	line := func(x0, y0, x1, y1 int) {
		dx := x1 - x0
		dy := y1 - y0
		steps := max(dx, int(math.Abs(float64(dy))))
		if steps == 0 {
			put(x0, y0)
			return
		}
		for j := 0; j <= steps; j++ {
			put(x0+int(math.Round(float64(dx*j)/float64(steps))), y0+int(math.Round(float64(dy*j)/float64(steps))))
		}
	}
	// The horizontal domain is a fixed history window, not stretched to
	// suggest a full minute when the application has only just started.
	n := min(historyLimit, w)
	if len(points) > n {
		points = points[len(points)-n:]
	}
	lastX, lastY := 0, 0
	prev := false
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
			prev = false
			continue
		}
		slot := n - len(points) + i
		x := 0
		if n > 1 {
			x = slot * (w - 1) / (n - 1)
		}
		y := h - 1 - int(math.Round(min(1, v/scale)*float64(h-1)))
		put(x, y)
		if prev {
			line(lastX, lastY, x, y)
		}
		lastX, lastY, prev = x, y, true
	}
	out := make([]string, height)
	for y, row := range canvas {
		var b strings.Builder
		for _, v := range row {
			if v == 0 {
				b.WriteRune(' ')
			} else {
				b.WriteRune(0x2800 + v)
			}
		}
		out[y] = b.String()
	}
	return out
}

func chartValue(v float64, packets bool) string {
	if packets {
		return fmt.Sprintf("%.1f pps", v)
	}
	return rateText(v)
}

func chartCells(points []trafficPoint, width, height int, scale float64, tx, packets bool) []cell {
	tone, label := "rx", "RECEIVE  /  RX"
	if tx {
		tone, label = "tx", "TRANSMIT  /  TX"
	}
	axis := 11
	plotWidth := max(1, min(240, width-axis-2))
	lines := plot(points, plotWidth, height, scale, tx, packets)
	out := []cell{{" " + label, "brand"}}
	for i, l := range lines {
		left := ""
		switch {
		case i == 0:
			left = chartValue(scale, packets)
		case i == len(lines)-1:
			left = "0"
		case i == len(lines)/2:
			left = chartValue(scale/2, packets)
		}
		out = append(out, gridCell(" "+fit(left, axis)+"│"+l, tone))
	}
	out = append(out, cell{" " + strings.Repeat(" ", axis) + "└" + strings.Repeat("─", plotWidth), "border"})
	return out
}

func (m *app) trafficInterface() (host.Interface, bool) {
	interfaces := m.s.host.Interfaces
	if len(interfaces) == 0 {
		return host.Interface{}, false
	}
	for _, v := range interfaces {
		if v.Name == m.trafficName {
			return v, true
		}
	}
	for _, v := range interfaces {
		if v.Name != "lo" {
			return v, true
		}
	}
	return interfaces[0], true
}

func (m *app) cycleTraffic(delta int) {
	view := m.displayTraffic()
	interfaces := view.s.host.Interfaces
	current, ok := view.trafficInterface()
	m.windowBack = 0
	if !ok {
		return
	}
	for i, v := range interfaces {
		if v.Name == current.Name {
			m.trafficName = interfaces[(i+delta%len(interfaces)+len(interfaces))%len(interfaces)].Name
			return
		}
	}
}

func (m *app) trafficRows(g layout) []cell {
	m = m.displayTraffic()
	iface, ok := m.trafficInterface()
	if !ok {
		return []cell{{" No interface counters available.", "warning"}, {" Check local /proc/net/dev access.", "muted"}}
	}
	packets := m.trafficPackets
	unit := "Throughput · bits/s"
	if packets {
		unit = "Packet rate · packets/s"
	}
	rows := []cell{
		gridCell(" ‹ "+iface.Name+" ›   │   "+unit+"   │   "+m.graphMode(), "brand"),
		{"", ""},
	}
	var rate host.Rate
	for _, r := range m.s.rates {
		if r.Name == iface.Name {
			rate = r
			break
		}
	}
	full := m.trafficWindow(iface.Name)
	if m.windowBack > 0 && len(full) > 0 {
		p := full[len(full)-1]
		rate = host.Rate{Name: iface.Name, Valid: p.valid, RxBPS: p.rx, TxBPS: p.tx, RxPPS: p.rxPPS, TxPPS: p.txPPS}
	}
	rows = append(rows, m.meterRows(rate, g)...)

	cols := min(historyLimit, max(1, (g.main-16)*2))
	pts := reduceTraffic(full, windows[m.windowIndex], cols)
	// Compact screens prioritize current metrics over a clipped graph.
	available := g.body - 2 - len(rows)
	if available >= 9 {
		rows = append(rows, cell{})
		scale := chartScale(full, packets)
		if m.trafficGraph == 1 {
			h := min(20, max(1, (available-9)/2))
			rows = append(rows, chartCells(pts, g.main-3, h, scale, false, packets)...)
			rows = append(rows, chartCells(pts, g.main-3, h, scale, true, packets)...)
			rows = append(rows, cell{historyLabel(full, len(full), packets), "muted"})
		} else {
			h := min(20, max(1, (available-8)/2))
			rows = append(rows, mirroredCells(pts, g.main-3, h, scale, packets, m.trafficGraph == 2)...)
		}
		if len(rows) > 0 {
			rows[len(rows)-1] = cell{historyLabel(full, len(full), packets), "muted"}
		}
		if available >= 10 {
			rows = append(rows, cell{trafficAverage(full, packets), "muted"})
		}
	} else if available >= 2 {
		pts = reduceTraffic(full, windows[m.windowIndex], max(1, min(32, g.main-8)))
		rx, tx, _ := graph(pts, max(1, min(32, g.main-8)))
		if packets {
			copyPoints := append([]trafficPoint(nil), pts...)
			for i := range copyPoints {
				copyPoints[i].rx, copyPoints[i].tx = copyPoints[i].rxPPS, copyPoints[i].txPPS
			}
			rx, tx, _ = graph(copyPoints, max(1, min(32, g.main-8)))
		}
		rows = append(rows, cell{" RX " + rx, "rx"}, cell{" TX " + tx, "tx"})
	}
	for _, l := range m.s.host.Links {
		if l.Name == iface.Name {
			rows = append(rows, cell{fmt.Sprintf(" MTU %d · %s · %s", l.MTU, l.Flags, strings.Join(l.Addresses, " ")), "muted"})
		}
	}
	if m.windowBack == 0 {
		rows = append(rows, cell{fmt.Sprintf(" Total RX %s  ·  TX %s", readableBytes(iface.RxBytes), readableBytes(iface.TxBytes)), "muted"})
	}
	for _, w := range m.s.trafficWarnings {
		rows = append(rows, textCells([]string{"! " + w}, g.main-4)...)
	}
	return rows
}

func readableBytes(n uint64) string {
	v := float64(n)
	for _, unit := range []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB"} {
		if v < 1024 || unit == "PiB" {
			if unit == "B" {
				return fmt.Sprintf("%d B", n)
			}
			return fmt.Sprintf("%.2f %s", v, unit)
		}
		v /= 1024
	}
	return fmt.Sprint(n)
}

func historyLabel(points []trafficPoint, span int, packets bool) string {
	var rx, tx float64
	valid := 0
	for _, p := range points {
		if !p.valid {
			continue
		}
		a, b := p.rx, p.tx
		if packets {
			a, b = p.rxPPS, p.txPPS
		}
		if !finiteRate(a) || !finiteRate(b) {
			continue
		}
		valid++
		rx = max(rx, a)
		tx = max(tx, b)
	}
	peaks := "peaks —"
	if valid > 0 {
		peaks = "peak RX " + chartValue(rx, packets) + " / TX " + chartValue(tx, packets)
	}
	return fmt.Sprintf(" Last %ds · %d valid · %s · shared scale", span, valid, peaks)
}
