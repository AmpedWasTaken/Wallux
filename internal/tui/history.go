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
	slot         int64
}

type trafficHistory map[string][]trafficPoint

// Record keeps bounded history for current interfaces and explicit gaps.
func (h trafficHistory) record(rates []host.Rate) {
	// Sequential fixture records represent one-second sample slots.
	var slot int64 = 1
	for _, p := range h {
		if len(p) > 0 {
			slot = max(slot, p[len(p)-1].slot+1)
		}
	}
	h.recordAt(rates, slot)
}

func (h trafficHistory) recordAt(rates []host.Rate, slot int64) {
	h.recordWindow(rates, slot, historyLimit)
}

const retentionSeconds = 3600

func (h trafficHistory) recordWindow(rates []host.Rate, slot int64, limit int) {
	current := make(map[string]bool, min(len(rates), historyInterfaces))
	for _, r := range rates {
		if len(current) >= historyInterfaces {
			break
		}
		current[r.Name] = true
		points := h[r.Name]
		if len(points) > 0 {
			last := points[len(points)-1].slot
			if slot < last {
				points = nil
			} else if slot == last {
				points = points[:len(points)-1]
			} else {
				if slot-last >= int64(limit) {
					points = nil
				}
				for missing := max(last+1, slot-int64(limit)+1); missing < slot; missing++ {
					points = append(points, trafficPoint{slot: missing})
				}
			}
		}
		valid := r.Valid && finiteRate(r.RxBPS) && finiteRate(r.TxBPS)
		points = append(points, trafficPoint{rx: r.RxBPS, tx: r.TxBPS, rxPPS: r.RxPPS, txPPS: r.TxPPS, valid: valid, slot: slot})
		if len(points) > limit {
			points = points[len(points)-limit:]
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
