package tui

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/AmpedWasTaken/Wallux/internal/changes"
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	"github.com/charmbracelet/x/ansi"
)

// Construct in-memory views and inspect commands without executing any of them.
func managedPreview(t *testing.T) *app {
	t.Helper()
	m := demoApp(132, 38)
	m.s.demo = false
	m.managed = true
	target := firewall.Chain{Backend: "nftables", Family: "inet", Table: "wallux", Name: "input", Type: "filter", Hook: "input", Policy: "accept"}
	m.s.inv = firewall.Inventory{Sources: []string{"fixture"}, Chains: []firewall.Chain{target}}
	m.appendDraft(ruleDraft{target: target, action: "ACCEPT", protocol: "tcp", port: "443", peer: "192.0.2.0/24"})
	m.openPlan()
	if m.changePlan == nil || m.planSyntax == "" {
		t.Fatal(m.draftNotice, m.syntaxReason)
	}
	return m
}

func TestReviewRequiresCurrentBackendCheck(t *testing.T) {
	m := managedPreview(t)
	key := func(k string) tea.Cmd { return m.key(tea.KeyPressMsg{Text: k}) }
	review := func() bool { return strings.Contains(ansi.Strip(m.render()), "a Review apply") }
	if review() || key("a") != nil || m.planArmed || key("A") != nil {
		t.Fatal("armed before check")
	}
	if key("b") == nil || review() {
		t.Fatal("check was not scheduled")
	}
	m.Update(checkedPlan{m.changePlan, "failed", m.planRevision, false})
	key("a")
	if review() || m.planArmed {
		t.Fatal("review after failed check")
	}
	key("b")
	completed := checkedPlan{m.changePlan, "passed", m.planRevision, true}
	m.Update(tea.BlurMsg{})
	m.Update(completed)
	if review() || m.planPassed {
		t.Fatal("late check accepted")
	}
	key("b")
	m.Update(checkedPlan{m.changePlan, "passed", m.planRevision, true})
	if !review() {
		t.Fatal("no review after successful check")
	}
	key("a")
	if !m.planArmed {
		t.Fatal("not armed")
	}
	m.Update(tea.BlurMsg{})
	if review() || key("A") != nil {
		t.Fatal("authorization survived loss of focus")
	}
	key("b")
	m.Update(checkedPlan{m.changePlan, "passed", m.planRevision, true})
	key("a")
	if key("A") == nil || !m.planStarting {
		t.Fatal("valid start was not scheduled")
	}
}

func TestRecoveryControlsReflectWorkerState(t *testing.T) {
	m := managedPreview(t)
	m.recoveryID = "fixture"
	keep := func() tea.Cmd { return m.key(tea.KeyPressMsg{Text: "C"}) }
	view := func() string { return ansi.Strip(m.render()) }
	for _, phase := range []string{"pending", "armed", "rolling-back", "rollback-failed"} {
		m.applyRecoveryPoll(recoveryPolled{id: "fixture", status: changes.RecoveryStatus{Phase: phase}})
		if keep() != nil || strings.Contains(view(), "C Keep") || strings.Contains(view(), "NO FIREWALL CHANGES") || strings.Contains(view(), "PREVIEW ONLY") || strings.Contains(view(), "Not applied or persisted") || strings.Contains(view(), "CHANGE PREVIEW") {
			t.Fatal("misleading status", phase)
		}
	}
	m.applyRecoveryPoll(recoveryPolled{id: "fixture", status: changes.RecoveryStatus{Phase: "awaiting"}})
	if keep() != nil || m.recoveryDecision(false) != nil {
		t.Fatal("missing deadline allowed decision")
	}
	status := changes.RecoveryStatus{Phase: "awaiting", Deadline: time.Now().Add(-time.Minute)}
	m.applyRecoveryPoll(recoveryPolled{id: "fixture", status: status})
	if keep() != nil || !strings.Contains(view(), "Deadline passed") {
		t.Fatal("expired decision")
	}
	status.Deadline = time.Now().Add(time.Minute)
	m.applyRecoveryPoll(recoveryPolled{id: "fixture", status: status})
	m.applyRecoveryPoll(recoveryPolled{id: "fixture", err: errors.New("read error")})
	if keep() != nil || !strings.Contains(view(), "Status unknown") {
		t.Fatal("stale phase used")
	}
	m.applyRecoveryPoll(recoveryPolled{id: "fixture", status: status})
	if keep() == nil || keep() != nil {
		t.Fatal("expected a single decision")
	}
	m.applyRecoveryDecision(recoveryDecided{id: "fixture", sent: true, message: "Waiting"})
	if keep() != nil || strings.Contains(view(), "C Keep") {
		t.Fatal("decision sent again")
	}
	for _, size := range [][2]int{{38, 12}, {80, 24}, {120, 40}, {160, 50}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		if lipgloss.Width(m.render()) != size[0] || lipgloss.Height(m.render()) != size[1] {
			t.Fatal(size)
		}
	}
	m.applyRecoveryPoll(recoveryPolled{id: "fixture", status: changes.RecoveryStatus{Phase: "kept"}})
	if m.key(tea.KeyPressMsg{Code: tea.KeyEsc}) == nil || m.changePlan != nil || !m.s.loading || len(m.drafts) > 0 {
		t.Fatal("terminal transaction did not refresh")
	}
}
