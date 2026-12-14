package tui

import (
	tea "charm.land/bubbletea/v2"
	"testing"
)

func TestDraftUndoRedoDrift(t *testing.T) {
	m := demoApp(120, 40)
	m.setTab(tabChanges)
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !m.draftView {
		t.Fatal("queue not reachable")
	}
	m.appendDraft(ruleDraft{port: "443"})
	m.appendDraft(ruleDraft{port: "80"})
	m.draftKey(tea.KeyPressMsg{Text: "K"})
	m.draftKey(tea.KeyPressMsg{Code: 'z', Mod: tea.ModCtrl})
	if m.drafts[0].port != "443" {
		t.Fatal("undo")
	}
	m.draftKey(tea.KeyPressMsg{Code: 'y', Mod: tea.ModCtrl})
	if m.drafts[0].port != "80" {
		t.Fatal("redo")
	}
	m.draftKey(tea.KeyPressMsg{Text: "x"})
	m.s.inv.Chains[0].Policy = "ACCEPT"
	m.restoreDrafts(false)
	if len(m.drafts) != 1 {
		t.Fatal("unsafe restore across drift")
	}
}
