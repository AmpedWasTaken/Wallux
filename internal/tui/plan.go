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
	m.planChecking, m.planPassed = false, false
	m.planRevision++
	m.recoveryReadError = ""
	m.decisionSent = false
	m.planCheckResult = ""
	m.planArmed = false
	m.recoveryID, m.recoveryNotice = "", ""
	m.recoveryStatus = changes.RecoveryStatus{}
}

// Use the immutable collection's precomputed baseline during rendering.
// Manually constructed models have no collection result yet.
func (m *app) planCurrent() bool {
	if m.changePlan == nil {
		return false
	}
	if m.s.baseline != "" {
		return m.s.baseline == m.changePlan.Baseline
	}
	return m.changePlan.Check(m.s.inv) == nil
}
func (m *app) checkAvailable() bool {
	return !m.s.demo && !m.s.loading && !m.planChecking && !m.planStarting &&
		m.recoveryID == "" && m.planSyntax != "" && m.syntaxReason == "" && m.planCurrent()
}
func (m *app) reviewAvailable() bool {
	return m.managed && m.planPassed && m.checkAvailable() && len(m.s.inv.Sources) > 0 &&
		len(m.s.inv.Warnings) == 0 && changes.ManagedScope(*m.changePlan) == nil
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
		if m.recoveryID == "" && !m.planStarting {
			switch {
			case len(m.s.inv.Sources) == 0 || len(m.s.inv.Warnings) > 0:
				out = append(out, "Live review blocked by incomplete inventory.")
			case !m.planPassed && !m.planChecking && m.checkAvailable() && changes.ManagedScope(*p) == nil:
				out = append(out, "Press b to check this plan before live review.")
			}
		}
		out = append(out, m.recoveryLines()...)
	}
	if m.planStarting {
		out[0] = "REQUESTING INDEPENDENT RECOVERY"
	} else if m.recoveryID != "" {
		out[0] = "EXPERIMENTAL LIVE TRANSACTION"
	}
	if m.planChecking {
		out = append(out, "Backend check in progress…")
	}
	if m.planCheckResult != "" {
		out = append(out, m.planCheckResult)
	}
	if !m.planCurrent() {
		out = append(out, "STALE: observed configuration changed. Rebuild and review the plan.")
	} else if m.recoveryID == "" && !m.planStarting {
		out = append(out, "Observed baseline matches the collected inventory.")
	}
	if m.s.loading {
		out = append(out, "Refreshing inventory…")
	}
	if m.recoveryID == "" && !m.planStarting {
		for _, warning := range p.Warnings {
			out = append(out, "! "+warning)
		}
	}
	for _, op := range p.Operations {
		label := strings.ToUpper(op.Kind) + " · " + op.Target.String()
		if op.Existing.Position > 0 {
			label += fmt.Sprintf(" · original #%d", op.Existing.Position)
		}
		if op.Position > 0 {
			label += fmt.Sprintf(" · position %d", op.Position)
		} else if op.Kind == "add" {
			label += " · append"
		}
		out = append(out, label)
	}
	for _, c := range p.Chains {
		out = append(out, "", c.Target.String()+" · policy "+c.Policy, "BEFORE")
		for i, r := range c.Before {
			out = append(out, fmt.Sprintf("  %d  %s", i+1, r.Raw))
		}
		if len(c.Before) == 0 {
			out = append(out, "  No rules in this chain")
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
	if m.recoveryID != "" && m.recoveryStatus.Finished() {
		if v.String() == "esc" {
			m.changePlan = nil
			m.s.loading = true
			return m.collectCmd()
		}
		return nil
	}
	if m.recoveryID != "" {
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
		if m.checkAvailable() && !m.planArmed {
			m.showSyntax = true
			m.planOffset = 0
		}
	case "a":
		m.planArmed = m.reviewAvailable()
		m.planOffset = 0
		if m.managed && !m.planArmed && m.planCheckResult == "" && !m.planChecking {
			m.planCheckResult = "Review requires a complete inventory and a successful check of a supported plan."
		}
	case "A":
		if m.planArmed && m.reviewAvailable() {
			m.planArmed = false
			m.planStarting = true
			m.planPassed = false
			m.planOffset = 0
			m.recoveryNotice = ""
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
		m.planArmed, m.planPassed = false, false
		m.planOffset = 0
		if m.s.demo {
			m.planCheckResult = "Backend checks are unavailable in demo mode."
			return nil
		}
		if m.planChecking {
			return nil
		}
		if !m.checkAvailable() {
			m.planCheckResult = "Backend check unavailable. Review plan compatibility and refresh."
			return nil
		}
		if !m.planChecking && !m.s.demo && !m.s.loading {
			m.planChecking = true
			m.planCheckResult = ""
			plan, ctx, revision := m.changePlan, m.ctx, m.planRevision
			return func() tea.Msg {
				message := "Native nftables backend check passed (no changes applied)."
				err := changes.CheckNFT(ctx, *plan)
				if err != nil {
					message = "Backend check unavailable or failed: " + err.Error()
				}
				return checkedPlan{plan, message, revision, err == nil}
			}
		}
	case "r":
		m.planArmed, m.planPassed = false, false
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
	passed   bool
}
