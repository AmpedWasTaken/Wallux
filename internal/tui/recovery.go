package tui

import (
	"fmt"
	"time"

	"github.com/AmpedWasTaken/Wallux/internal/changes"
)

type recoveryStarted struct{ id, message string }

func (m *app) pollRecovery() {
	if m.recoveryID == "" || m.recoveryStatus.Finished() {
		return
	}
	status, err := changes.RecoveryState(m.recoveryID)
	if err != nil {
		m.recoveryNotice = err.Error()
		return
	}
	m.recoveryStatus = status
	if status.Finished() && status.Phase == "kept" {
		m.drafts = nil
		m.draftIndex = 0
		m.draftBaseline = ""
	}
}
func (m *app) recoveryDecision(keep bool) {
	if m.recoveryID == "" {
		return
	}
	if err := changes.RequestRecovery(m.recoveryID, keep); err != nil {
		m.recoveryNotice = err.Error()
		return
	}
	m.recoveryNotice = "Decision submitted; awaiting independent service verification."
}
func (m *app) recoveryLines() []string {
	out := []string{"Experimental apply: operator-owned wallux table, native nft append only."}
	if m.planArmed {
		out = append(out, "! Confirm ownership and review this plan.", "A (uppercase) starts live apply; Esc cancels.", "Recovery window: 90 seconds; verify access from a separate session.")
	}
	if m.planStarting {
		out = append(out, "Preparing independent recovery service…")
	}
	if m.recoveryID != "" {
		s := m.recoveryStatus
		out = append(out, "Transaction: "+m.recoveryID, "State: "+s.Phase, s.Message)
		if !s.Deadline.IsZero() && !s.Finished() {
			out = append(out, fmt.Sprintf("Recovery deadline: %s (%d seconds left)", s.Deadline.Format("15:04:05"), max(0, int(time.Until(s.Deadline).Seconds()))))
		}
		if s.Phase == "awaiting" {
			out = append(out, "C (uppercase) keep only after independent access test; z rollback.")
		}
		if s.Finished() {
			out = append(out, "Esc returns; refresh inventory before preparing new changes.")
		}
	}
	if m.recoveryNotice != "" {
		out = append(out, m.recoveryNotice)
	}
	return out
}
