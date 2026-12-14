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
type recoveryDecided struct {
	id, message string
	sent        bool
}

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
		m.recoveryReadError = v.err.Error()
		m.planOffset = 0
		return
	}
	m.recoveryReadError = ""
	if m.recoveryStatus.Phase != v.status.Phase {
		m.planOffset = 0
		m.recoveryNotice = ""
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
func (m *app) recoverySummary() string {
	if m.recoveryReadError != "" {
		return "Unknown · " + m.recoveryReadError
	}
	if m.recoveryStatus.Phase == "" {
		return "Waiting for worker status"
	}
	if m.recoveryDecisionPending || m.decisionSent && !m.recoveryStatus.Finished() {
		return m.recoveryNotice
	}
	return m.recoveryStatus.Phase + " · " + m.recoveryStatus.Message
}

func (m *app) canDecide(keep bool) bool {
	s := m.recoveryStatus
	if m.recoveryID == "" || s.Phase != "awaiting" || m.recoveryDecisionPending || m.decisionSent || m.recoveryReadError != "" {
		return false
	}
	return time.Now().Before(s.Deadline)
}

func (m *app) recoveryDecision(keep bool) tea.Cmd {
	if !m.canDecide(keep) {
		return nil
	}
	id := m.recoveryID
	m.recoveryDecisionPending = true
	m.recoveryNotice = "Submitting decision…"
	return func() tea.Msg {
		err := changes.RequestRecovery(id, keep)
		if err != nil {
			return recoveryDecided{id, err.Error(), false}
		}
		return recoveryDecided{id, "Decision submitted. Waiting for verification.", true}
	}
}
func (m *app) applyRecoveryDecision(v recoveryDecided) {
	m.recoveryDecisionPending = false
	if v.id == m.recoveryID && !m.recoveryStatus.Finished() {
		m.recoveryNotice = v.message
		m.decisionSent = v.sent
		m.planOffset = 0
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
		if m.recoveryReadError != "" {
			out = append(out, "Status unknown · "+m.recoveryReadError, "Check from an independent console.", "wallux recovery status "+m.recoveryID)
			return out
		}
		if s.Phase != "" {
			out = append(out, "State: "+s.Phase, s.Message)
		}
		out = append(out, "Transaction: "+m.recoveryID)
		if !s.Deadline.IsZero() && s.Phase == "awaiting" {
			out = append(out, fmt.Sprintf("Recovery deadline: %s (%d seconds left)", s.Deadline.Format("15:04:05"), max(0, int(time.Until(s.Deadline).Seconds()))))
		}
		if m.canDecide(true) {
			out = append(out, "C (uppercase) keep only after independent access test. z requests rollback.")
		}
		if s.Phase == "rollback-failed" {
			out = append(out, "Inspect the independent service now. Recovery has not been verified.", "wallux recovery status "+m.recoveryID)
		}
		if s.Phase == "awaiting" && !s.Deadline.IsZero() && !time.Now().Before(s.Deadline) {
			out = append(out, "Deadline passed. Waiting for the worker result.")
		}
		if s.Finished() {
			out = append(out, "Esc returns and refreshes the inventory.")
		}
	}
	if m.recoveryNotice != "" {
		out = append(out, m.recoveryNotice)
	}
	return out
}
