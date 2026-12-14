package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestChangePreview(t *testing.T) {
	m := demoApp(150, 30)
	m.setTab(1)
	m.builder = newBuilder(m.s.inv, "")
	m.builder.draft.port = "443"
	m.builder.draft.peer = "192.0.2.0/24"
	m.builder.step = 5
	m.queueDraft()
	m.draftKey(tea.KeyPressMsg{Text: "v"})
	if m.changePlan == nil || !strings.Contains(strings.Join(m.planLines(), " "), "AFTER (proposed)") {
		t.Fatal("missing change preview")
	}
	m.s.inv.Chains[0].Policy = "ACCEPT"
	if !strings.Contains(strings.Join(m.planLines(), " "), "STALE") {
		t.Fatal("missing stale warning")
	}
	m.planKey(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.changePlan != nil || len(m.drafts) != 1 {
		t.Fatal("closing preview altered drafts")
	}
}

func TestRefreshRevokesReview(t *testing.T) {
	m := editorFixture(t)
	m.selectedRuleAction("down")
	m.openPlan()
	if m.changePlan == nil {
		t.Fatal("preview unavailable")
	}
	m.managed = true
	m.s.demo = false
	m.planArmed = true
	m.Update(tea.BlurMsg{})
	if m.planArmed {
		t.Fatal("blur kept confirmation")
	}
	m.planArmed = true
	rev := m.planRevision
	m.planKey(tea.KeyPressMsg{Text: "r"})
	m.Update(checkedPlan{m.changePlan, "stale", rev})
	if m.planArmed || m.planCheckResult != "" {
		t.Fatal("stale result")
	}
	m.applyCollection(result{})
	if !m.s.updated.IsZero() {
		t.Fatal("failed collection counted as success")
	}
	m.planKey(tea.KeyPressMsg{Text: "a"})
	if m.planArmed {
		t.Fatal("armed incomplete inventory")
	}
}
