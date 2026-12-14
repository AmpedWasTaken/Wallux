package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/AmpedWasTaken/Wallux/internal/changes"
)

func TestPaneFocusIsolation(t *testing.T) {
	m := demoApp(132, 38)
	m.setTab(1)
	ref, _ := m.cursorRef()
	m.key(tea.KeyPressMsg{Code: tea.KeyF7})
	if m.activePane() != paneNav {
		t.Fatal("navigation focus missing")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyDown})
	m.key(tea.KeyPressMsg{Text: "x"})
	if m.dialog != nil || m.navCursor != 2 || m.s.tab != 1 {
		t.Fatal("navigation shortcut leaked")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyF7})
	if m.activePane() != paneInspector {
		t.Fatal("inspector focus missing")
	}
	m.key(tea.KeyPressMsg{Text: "e"})
	if m.builder != nil {
		t.Fatal("inspector shortcut leaked")
	}
	if got, ok := m.cursorRef(); !ok || got != ref {
		t.Fatal("rule cursor changed")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyF1})
	if v := m.render(); !strings.Contains(v, "Hint") || lipgloss.Width(v) > 132 || lipgloss.Height(v) != 38 {
		t.Fatal("tooltip layout")
	}
	layer := m.hintLayer()
	if layer == nil {
		t.Fatal("missing hint layer")
	}
	m.mouse(pointerEvent{X: layer.GetX() + 2, Y: layer.GetY() + 1, Action: pointerActionPress, Button: tea.MouseLeft})
	if m.paneHint || m.activePane() != paneInspector {
		t.Fatal("hint click leaked")
	}
	m.Update(tea.WindowSizeMsg{Width: 60, Height: 18})
	if m.activePane() != paneMain {
		t.Fatal("hidden pane retained focus")
	}
}
func TestAsyncRecoveryMessages(t *testing.T) {
	m := demoApp(120, 30)
	m.recoveryID = "current"
	m.recoveryPollPending = true
	m.applyRecoveryPoll(recoveryPolled{id: "old", status: changes.RecoveryStatus{Phase: "kept"}})
	if m.recoveryStatus.Phase != "" || m.recoveryPollPending {
		t.Fatal("stale poll accepted")
	}
	m.applyRecoveryPoll(recoveryPolled{id: "current", status: changes.RecoveryStatus{Phase: "awaiting", Deadline: time.Now().Add(time.Minute)}})
	if m.recoveryStatus.Phase != "awaiting" {
		t.Fatal("current poll missing")
	}
	// Creating a command does not touch disk or submit a decision.
	if m.recoveryDecision(false) == nil || m.recoveryDecision(true) != nil {
		t.Fatal("duplicate decision allowed")
	}
	m.applyRecoveryDecision(recoveryDecided{id: "old", message: "stale"})
	if m.recoveryNotice == "stale" || m.recoveryDecisionPending {
		t.Fatal("stale decision accepted")
	}
}
func TestPreferenceSnapshot(t *testing.T) {
	m := demoApp(120, 30)
	p := m.preferenceSnapshot()
	m.theme = themeIndex("light")
	if p.Theme == "light" {
		t.Fatal("snapshot changed")
	}
	if m.savePreferencesCmd() == nil || m.savePreferencesCmd() != nil {
		t.Fatal("duplicate save")
	}
	m.Update(preferencesSaved{"Saved"})
	if m.preferencesPending || m.settingsNotice != "Saved" {
		t.Fatal("save completion")
	}
}
