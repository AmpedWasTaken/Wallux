package tui

import (
	"fmt"
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

// Only show differences between complete, structurally identical inventories.
// Use the chain position too, as duplicate rules have the same content ID.
func (s *state) counterLines(r firewall.Rule) []string {
	if r.Packets == nil && r.Bytes == nil {
		return nil
	}
	lines := []string{"", "COUNTERS"}
	var prev firewall.Rule
	if r.Identity != "" {
		for _, v := range s.previousRules {
			if r.Identity == v.Identity && r.Position == v.Position && v.Context() == r.Context() {
				prev = v
				break
			}
		}
	}
	format := func(label string, n, old *uint64) {
		if n == nil {
			return
		}
		text := fmt.Sprintf("%-9s%d", label, *n)
		if old != nil {
			if *n < *old {
				text += " (reset)"
			} else {
				text += fmt.Sprintf(" (+%d)", *n-*old)
			}
		}
		lines = append(lines, text)
	}
	format("Packets", r.Packets, prev.Packets)
	format("Bytes", r.Bytes, prev.Bytes)
	return lines
}
