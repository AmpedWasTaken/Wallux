package tui

import (
	"math"
	"strings"

	"github.com/AmpedWasTaken/Wallux/internal/host"
)

const historyLimit = 60
const historyInterfaces = 128

type trafficPoint struct {
	rx, tx       float64
	rxPPS, txPPS float64
	valid        bool
}

type trafficHistory map[string][]trafficPoint

// Record keeps bounded history for current interfaces and explicit gaps.
func (h trafficHistory) record(rates []host.Rate) {
	current := make(map[string]bool, min(len(rates), historyInterfaces))
	for _, r := range rates {
		if len(current) >= historyInterfaces {
			break
		}
		current[r.Name] = true
		points := h[r.Name]
		valid := r.Valid && finiteRate(r.RxBPS) && finiteRate(r.TxBPS)
		points = append(points, trafficPoint{rx: r.RxBPS, tx: r.TxBPS, rxPPS: r.RxPPS, txPPS: r.TxPPS, valid: valid})
		if len(points) > historyLimit {
			points = points[len(points)-historyLimit:]
		}
		h[r.Name] = points
	}
	for name := range h {
		if !current[name] {
			delete(h, name)
		}
	}
}

func finiteRate(v float64) bool {
	return v >= 0 && !math.IsNaN(v) && !math.IsInf(v, 0)
}

// graph uses a shared RX/TX scale so the two series are comparable.
func graph(points []trafficPoint, width int) (rx, tx string, peak float64) {
	width = max(1, min(width, historyLimit))
	if len(points) > width {
		points = points[len(points)-width:]
	}
	for _, p := range points {
		if p.valid && finiteRate(p.rx) && finiteRate(p.tx) {
			peak = max(peak, p.rx, p.tx)
		}
	}
	bars := []rune("▁▂▃▄▅▆▇█")
	var a, b strings.Builder
	put := func(dst *strings.Builder, value float64, valid bool) {
		if !valid || !finiteRate(value) {
			dst.WriteRune('·')
			return
		}
		if peak == 0 {
			dst.WriteRune(bars[0])
			return
		}
		dst.WriteRune(bars[min(7, int(value/peak*7))])
	}
	for _, p := range points {
		put(&a, p.rx, p.valid)
		put(&b, p.tx, p.valid)
	}
	return a.String(), b.String(), peak
}
