package tui

import (
	"github.com/AmpedWasTaken/Wallux/internal/changes"
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	"slices"
)

func sameChain(a, b firewall.Chain) bool {
	a.Raw, b.Raw = "", ""
	return a == b
}

type draftState struct {
	entries  []ruleDraft
	cursor   int
	baseline string
}

func (m *app) pushDrafts(stack *[]draftState) {
	if len(*stack) >= 32 {
		*stack = (*stack)[1:]
	}
	*stack = append(*stack, draftState{slices.Clone(m.drafts), m.draftIndex, m.draftBaseline})
}
func (m *app) rememberDrafts() {
	m.pushDrafts(&m.undo)
	m.redo = nil
}
func (m *app) restoreDrafts(redo bool) {
	from, to := &m.undo, &m.redo
	if redo {
		from, to = to, from
	}
	if len(*from) == 0 {
		m.draftNotice = "No further draft history."
		return
	}
	last := len(*from) - 1
	prev := (*from)[last]
	if prev.baseline != "" && prev.baseline != changes.Baseline(m.s.inv) {
		m.draftNotice = "Cannot restore drafts from an earlier inventory."
		return
	}
	m.pushDrafts(to)
	*from = (*from)[:last]
	m.drafts, m.draftIndex, m.draftBaseline = prev.entries, prev.cursor, prev.baseline
	m.draftNotice = "Local queue restored."
}
