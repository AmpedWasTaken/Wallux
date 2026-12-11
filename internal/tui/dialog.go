package tui

import (
	"fmt"
	"strings"

	"github.com/AmpedWasTaken/Wallux/internal/changes"
	tea "github.com/charmbracelet/bubbletea"
)

// Confirmation captures the exact staged operation rather than a mutable
// selection. A subsequent inventory refresh invalidates the confirmation.
type confirmation struct {
	draft    ruleDraft
	baseline string
	confirm  bool
}

func (m *app) confirmDeletion(d ruleDraft) {
	m.dialog = &confirmation{draft: d, baseline: changes.Baseline(m.s.inv)}
}
func (m *app) finishDialog(confirm bool) {
	d := m.dialog
	m.dialog = nil
	if d == nil || !confirm {
		return
	}
	if !m.queueCurrent() {
		return
	}
	if d.baseline != changes.Baseline(m.s.inv) {
		m.draftNotice = "Inventory changed; select the rule again."
		return
	}
	if len(m.drafts) >= maxDrafts {
		m.draftNotice = "Change queue is full."
		return
	}
	if _, err := changes.Build(m.s.inv, append(m.operations(), d.draft.operation())); err != nil {
		m.draftNotice = err.Error()
		return
	}
	m.appendDraft(d.draft)
	m.draftNotice = "Deletion staged — no firewall changes."
}

func (m *app) dialogKey(v tea.KeyMsg) {
	switch v.String() {
	case "esc":
		m.finishDialog(false)
	case "left", "right", "tab", "shift+tab":
		m.dialog.confirm = !m.dialog.confirm
	case "enter":
		m.finishDialog(m.dialog.confirm)
	}
}

// Buttons fit even in the supported 38-column compact layout. The same
// row coordinates are used to paint and hit-test their complete borders.
func (m *app) dialogRows(g layout) []cell {
	d := m.dialog
	limit := max(1, g.body-2)
	out := []cell{{" Stage deletion?", "brand"}}
	if limit >= 5 {
		out = append(out, cell{" " + fmt.Sprintf("Rule #%d · %s", d.draft.existing.Position, d.draft.target.Name), "info"})
	}
	if limit >= 8 {
		out = append(out, textCells([]string{d.draft.raw}, g.main-4)...)
	}
	// Always reserve one warning and the three button rows.
	out = out[:min(len(out), max(0, limit-4))]
	out = append(out, cell{" No live changes.", "warning"})
	for len(out) < limit-3 {
		out = append(out, cell{})
	}
	cancel, stage := " Cancel ", " Stage deletion "
	prefix := " "
	if !d.confirm {
		cancel = "▸Cancel "
	} else {
		stage = "▸Stage deletion "
	}
	out = append(out,
		cell{prefix + "┌" + strings.Repeat("─", 8) + "┐ ┌" + strings.Repeat("─", 16) + "┐", "muted"},
		cell{prefix + "│" + cancel + "│ │" + stage + "│", "brand"},
		cell{prefix + "└" + strings.Repeat("─", 8) + "┘ └" + strings.Repeat("─", 16) + "┘", "muted"})
	return out
}
func (m *app) dialogMouse(v tea.MouseMsg, g layout) {
	if v.Action != tea.MouseActionPress || v.Button != tea.MouseButtonLeft {
		return
	}
	row := v.Y - 4
	if row < g.body-5 || row >= g.body-2 {
		return
	}
	x := v.X - g.sidebar - 2
	if x >= 0 && x < 10 {
		m.finishDialog(false)
	}
	if x >= 11 && x < 29 {
		m.finishDialog(true)
	}
}
