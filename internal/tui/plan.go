package tui

import (
	"fmt"
	"strings"

	"github.com/AmpedWasTaken/Wallux/internal/changes"
	tea "github.com/charmbracelet/bubbletea"
)

func (m *app) openPlan() {
	if !m.queueCurrent() {
		return
	}
	for _, d := range m.drafts {
		if d.kind == "delete" || d.kind == "move" {
			continue
		}
		if err := d.validate(); err != nil {
			m.draftNotice = err.Error()
			return
		}
		if !m.interfaceAvailable(d.iface) {
			m.draftNotice = "Draft interface unavailable."
			return
		}
	}
	ops := m.operations()
	p, err := changes.Build(m.s.inv, ops)
	if err != nil {
		m.draftNotice = err.Error()
		return
	}
	m.changePlan = &p
	m.planOffset = 0
	m.planChecking = false
	m.planCheckResult = ""
}

func (m *app) planLines() []string {
	p := m.changePlan
	if p == nil {
		return nil
	}
	out := []string{"PREVIEW ONLY — NOT APPLIED"}
	if m.planChecking {
		out = append(out, "Backend check in progress…")
	}
	if m.planCheckResult != "" {
		out = append(out, m.planCheckResult)
	}
	if err := p.Check(m.s.inv); err != nil {
		out = append(out, "STALE: "+err.Error())
	} else {
		out = append(out, "Observed baseline matches the collected inventory.")
	}
	if m.s.loading {
		out = append(out, "Refreshing inventory…")
	}
	for _, warning := range p.Warnings {
		out = append(out, "! "+warning)
	}
	for _, op := range p.Operations {
		out = append(out, fmt.Sprintf(" %s · %s · original #%d · position %d", strings.ToUpper(op.Kind), op.Target, op.Existing.Position, op.Position))
	}
	for _, c := range p.Chains {
		out = append(out, "", c.Target.String()+" · policy "+c.Policy, "BEFORE")
		for i, r := range c.Before {
			out = append(out, fmt.Sprintf("  %d  %s", i+1, r.Raw))
		}
		out = append(out, "AFTER (proposed)")
		for i, r := range c.After {
			text := r.Raw
			if r.Draft != nil {
				text = "+ DRAFT " + r.Draft.String()
			}
			out = append(out, fmt.Sprintf("  %d  %s", i+1, text))
		}
	}
	return out
}

func (m *app) planKey(v tea.KeyMsg) tea.Cmd {
	switch v.String() {
	case "esc":
		m.changePlan = nil
	case "up", "k":
		m.planOffset = max(0, m.planOffset-1)
	case "down", "j":
		m.planOffset++
	case "pgup":
		m.planOffset = max(0, m.planOffset-max(1, m.height-8))
	case "pgdown":
		m.planOffset += max(1, m.height-8)
	case "home":
		m.planOffset = 0
	case "end":
		m.planOffset = 1 << 30
	case "b":
		if !m.planChecking && !m.s.demo && !m.s.loading {
			m.planChecking = true
			m.planCheckResult = ""
			plan, ctx := m.changePlan, m.ctx
			return func() tea.Msg {
				message := "Native nftables backend check passed (no changes applied)."
				if err := changes.CheckNFT(ctx, *plan); err != nil {
					message = "Backend check unavailable or failed: " + err.Error()
				}
				return checkedPlan{plan, message}
			}
		}
	case "r":
		m.planCheckResult = ""
		if !m.s.loading {
			m.s.loading = true
			return m.collectCmd()
		}
	}
	return nil
}

type checkedPlan struct {
	plan    *changes.Plan
	message string
}
