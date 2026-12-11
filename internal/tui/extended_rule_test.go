package tui

import (
	"strings"
	"testing"

	"github.com/AmpedWasTaken/Wallux/internal/changes"
	tea "github.com/charmbracelet/bubbletea"
)

func TestExtendedDraft(t *testing.T) {
	m := demoApp(120, 30)
	m.setTab(1)
	m.builder = newBuilder(m.s.inv, "")
	b := m.builder
	b.draft.port = "8000-8100"
	b.draft.peer = "192.0.2.0/24"
	b.draft.local = "198.51.100.10/32"
	b.draft.positionInput = "2"
	if err := b.draft.validate(); err != nil {
		t.Fatal(err)
	}
	op := b.draft.operation()
	if op.Spec.Port != 8000 || op.Spec.PortEnd != 8100 || op.Position != 2 || op.Spec.Local == "" {
		t.Fatal(op)
	}
	b.advanced = true
	b.step = formLocal
	m.smartKey(tea.KeyMsg{Type: tea.KeyTab})
	if b.step != formPosition {
		t.Fatal("position not reachable")
	}
	m.smartKey(tea.KeyMsg{Type: tea.KeyEnter})
	m.queueDraft()
	m.openPlan()
	if m.changePlan == nil || m.changePlan.Chains[0].After[1].Draft.PortEnd != 8100 || !strings.Contains(strings.Join(m.planLines(), " "), "198.51.100.10/32") {
		t.Fatal("missing extended preview")
	}
	for _, v := range []string{"443-80", "080", "1-65536", "1-1", "1-2-3"} {
		if _, _, err := changes.ParsePorts(v); err == nil {
			t.Fatal("invalid port accepted", v)
		}
	}
}
