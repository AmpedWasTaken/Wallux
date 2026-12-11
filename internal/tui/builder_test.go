package tui

import (
	"strings"
	"testing"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func TestDraftValidation(t *testing.T) {
	b := newBuilder(firewall.Demo(), "")
	b.draft.port = "443"
	b.draft.peer = "192.0.2.0/24"
	if err := b.draft.validate(); err != nil {
		t.Fatal(err)
	}
	for _, peer := range []string{"", "::/0", "192.0.2.1/24", "192.0.2.0/24;echo"} {
		b.draft.peer = peer
		if b.draft.validate() == nil {
			t.Fatalf("accepted %q", peer)
		}
	}
}

func TestBuilderFlow(t *testing.T) {
	m := demoApp(80, 24)
	m.setTab(1)
	m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")})
	if m.builder == nil {
		t.Fatal("builder missing")
	}
	for i := 0; i < 3; i++ {
		m.key(tea.KeyMsg{Type: tea.KeyEnter})
	}
	m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("443")})
	m.key(tea.KeyMsg{Type: tea.KeyEnter})
	m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("192.0.2.0/24")})
	m.key(tea.KeyMsg{Type: tea.KeyEnter})
	if m.builder.step != 5 || !strings.Contains(m.View(), "NOT APPLIED") {
		t.Fatal("preview missing")
	}
	for _, size := range [][2]int{{38, 12}, {80, 24}, {160, 40}} {
		m.width, m.height = size[0], size[1]
		if lipgloss.Width(m.View()) > size[0] || lipgloss.Height(m.View()) != size[1] {
			t.Fatal("builder overflow")
		}
	}
	m.key(tea.KeyMsg{Type: tea.KeyEsc})
	if m.builder != nil {
		t.Fatal("escape did not close builder")
	}
}
