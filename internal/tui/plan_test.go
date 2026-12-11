package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestChangePreview(t *testing.T) {
	m := demoApp(150, 30)
	m.setTab(1)
	m.builder = newBuilder(m.s.inv, "")
	m.builder.draft.port = "443"
	m.builder.draft.peer = "192.0.2.0/24"
	m.builder.step = 5
	m.queueDraft()
	m.draftKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("v")})
	if m.changePlan == nil || !strings.Contains(strings.Join(m.planLines(), " "), "AFTER (proposed)") {
		t.Fatal("missing change preview")
	}
	m.s.inv.Chains[0].Policy = "ACCEPT"
	if !strings.Contains(strings.Join(m.planLines(), " "), "STALE") {
		t.Fatal("missing stale warning")
	}
	m.planKey(tea.KeyMsg{Type: tea.KeyEsc})
	if m.changePlan != nil || len(m.drafts) != 1 {
		t.Fatal("closing preview altered drafts")
	}
}
