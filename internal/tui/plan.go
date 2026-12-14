package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/AmpedWasTaken/Wallux/internal/changes"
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
	m.showSyntax = false
	m.planSyntax, m.syntaxReason = "", ""
	if !m.s.demo {
		doc, err := changes.CheckDocument(m.s.inv, p)
		if err != nil {
			m.syntaxReason = err.Error()
		} else {
			m.planSyntax = doc
		}
	}
	m.planOffset = 0
	m.planChecking = false
	m.planCheckResult = ""
	m.planArmed = false
	m.recoveryID, m.recoveryNotice = "", ""
	m.recoveryStatus = changes.RecoveryStatus{}
}

func (m *app) planLines() []string {
	p := m.changePlan
	if p == nil {
		return nil
	}
	out := []string{"PREVIEW ONLY — NOT APPLIED"}
	if m.showSyntax && m.planSyntax != "" && m.recoveryID == "" && !m.planArmed && !m.planStarting {
		return append([]string{"NFT CHECK DOCUMENT · PREVIEW ONLY", "No worker tags or backend validation. Press F3 to return.", ""}, strings.Split(m.planSyntax, "\n")...)
	}
	if m.syntaxReason != "" {
		out = append(out, "Backend check unavailable · "+m.syntaxReason)
	}
	if m.managed {
		if err := changes.ManagedScope(*p); err != nil {
			out = append(out, "Live review unavailable · "+err.Error())
		}
		out = append(out, m.recoveryLines()...)
	}
	if m.recoveryID != "" {
		out[0] = "EXPERIMENTAL LIVE TRANSACTION"
	}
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

func (m *app) planKey(v tea.KeyPressMsg) tea.Cmd {
	if m.planStarting {
		return nil
	}
	if m.showSyntax && (v.String() == "esc" || v.String() == "f3") {
		m.showSyntax = false
		m.planOffset = 0
		return nil
	}
	if m.scrollReader(v.String()) {
		return nil
	}
	if m.showSyntax {
		return nil
	}
	if m.recoveryID != "" && !m.recoveryStatus.Finished() {
		switch v.String() {
		case "C":
			return m.recoveryDecision(true)
		case "z":
			return m.recoveryDecision(false)
		case "q":
			return tea.Quit
		}
		return nil
	}
	switch v.String() {
	case "f3":
		if m.planSyntax != "" && !m.s.loading && !m.planArmed && m.recoveryID == "" && m.changePlan.Check(m.s.inv) == nil {
			m.showSyntax = true
			m.planOffset = 0
		}
	case "a":
		if m.managed && (m.syntaxReason != "" || changes.ManagedScope(*m.changePlan) != nil) {
			m.planArmed = false
			m.planOffset = 0
			m.planCheckResult = "Review unavailable for this plan."
			return nil
		}
		if m.managed && (len(m.s.inv.Sources) == 0 || len(m.s.inv.Warnings) > 0 || m.changePlan.Check(m.s.inv) != nil) {
			m.planArmed = false
			m.planOffset = 0
			m.planCheckResult = "Review unavailable. Refresh a complete inventory and rebuild the plan."
			return nil
		}
		if m.managed && !m.s.demo && !m.s.loading && !m.planChecking && m.recoveryID == "" {
			m.planArmed = true
			m.planOffset = 0
		}
	case "A":
		if m.planArmed && m.syntaxReason == "" && changes.ManagedScope(*m.changePlan) == nil && len(m.s.inv.Sources) > 0 && len(m.s.inv.Warnings) == 0 && m.changePlan.Check(m.s.inv) == nil && m.managed && !m.s.demo && !m.s.loading && !m.planChecking && m.recoveryID == "" {
			m.planArmed = false
			m.planStarting = true
			plan, ctx := *m.changePlan, m.ctx
			return func() tea.Msg {
				id, err := changes.StartRecovery(ctx, plan)
				msg := "Independent service requested"
				if err != nil {
					msg = err.Error()
				}
				return recoveryStarted{id, msg}
			}
		}
	case "esc":
		if m.planArmed {
			m.planArmed = false
			return nil
		}
		m.changePlan = nil
	case "b":
		m.planArmed = false
		m.planOffset = 0
		if m.s.demo {
			m.planCheckResult = "Backend checks are unavailable in demo mode."
			return nil
		}
		if m.syntaxReason != "" || m.changePlan.Check(m.s.inv) != nil {
			m.planCheckResult = "Backend check unavailable. Review plan compatibility and refresh."
			return nil
		}
		if !m.planChecking && !m.s.demo && !m.s.loading {
			m.planChecking = true
			m.planCheckResult = ""
			plan, ctx, revision := m.changePlan, m.ctx, m.planRevision
			return func() tea.Msg {
				message := "Native nftables backend check passed (no changes applied)."
				if err := changes.CheckNFT(ctx, *plan); err != nil {
					message = "Backend check unavailable or failed: " + err.Error()
				}
				return checkedPlan{plan, message, revision}
			}
		}
	case "r":
		m.planArmed = false
		m.planRevision++
		m.planChecking = false
		m.planCheckResult = ""
		if !m.s.loading {
			m.s.loading = true
			return m.collectCmd()
		}
	}
	return nil
}

type checkedPlan struct {
	plan     *changes.Plan
	message  string
	revision uint64
}
