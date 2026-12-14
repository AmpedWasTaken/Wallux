package tui

import (
	tea "charm.land/bubbletea/v2"
	"fmt"
	"time"

	"github.com/AmpedWasTaken/Wallux/internal/changes"
)

type recoveryStarted struct{ id, message string }

type recoveryPolled struct {
	id     string
	status changes.RecoveryStatus
	err    error
}
type recoveryDecided struct{ id, message string }

func (m *app) recoveryPollCmd() tea.Cmd {
	if m.recoveryID == "" || m.recoveryStatus.Finished() || m.recoveryPollPending {
		return nil
	}
	m.recoveryPollPending = true
	id := m.recoveryID
	return func() tea.Msg { status, err := changes.RecoveryState(id); return recoveryPolled{id, status, err} }
}
func (m *app) applyRecoveryPoll(v recoveryPolled) {
	m.recoveryPollPending = false
	if v.id != m.recoveryID || m.recoveryStatus.Finished() {
		return
	}
	if v.err != nil {
		m.recoveryNotice = v.err.Error()
		return
	}
	if m.recoveryStatus.Phase != v.status.Phase {
		m.s.observe(observation{time.Now(), "recovery", "STATE", v.status.Phase, v.id + " · " + v.status.Message}, true)
	}
	m.recoveryStatus = v.status
	if v.status.Finished() && v.status.Phase == "kept" {
		m.drafts = nil
		m.undo, m.redo = nil, nil
		m.draftIndex = 0
		m.draftBaseline = ""
	}
}
func (m *app) recoveryDecision(keep bool) tea.Cmd {
	if m.recoveryID == "" || m.recoveryDecisionPending || m.recoveryStatus.Finished() {
		return nil
	}
	id := m.recoveryID
	m.recoveryDecisionPending = true
	m.recoveryNotice = "Submitting decision…"
	return func() tea.Msg {
		err := changes.RequestRecovery(id, keep)
		if err != nil {
			return recoveryDecided{id, err.Error()}
		}
		return recoveryDecided{id, "Decision submitted; awaiting independent service verification."}
	}
}
func (m *app) applyRecoveryDecision(v recoveryDecided) {
	m.recoveryDecisionPending = false
	if v.id == m.recoveryID && !m.recoveryStatus.Finished() {
		m.recoveryNotice = v.message
	}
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
