package tui

import (
	"context"
	"strings"
	"testing"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	"github.com/AmpedWasTaken/Wallux/internal/host"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func demoApp(w, h int) *app {
	return &app{ctx: context.Background(), s: state{demo: true, inv: firewall.Demo(), host: host.Demo(), history: trafficHistory{}}, width: w, height: h, noColor: true}
}

func TestResponsiveLayout(t *testing.T) {
	for _, size := range [][2]int{{38, 12}, {60, 18}, {80, 24}, {120, 30}, {160, 40}} {
		for tab := 0; tab < len(tabs); tab++ {
			m := demoApp(size[0], size[1])
			m.setTab(tab)
			v := m.View()
			if lipgloss.Height(v) != size[1] || lipgloss.Width(v) > size[0] {
				t.Fatalf("tab %d at %v: got %dx%d", tab, size, lipgloss.Width(v), lipgloss.Height(v))
			}
			if !strings.Contains(v, "DEMO") {
				t.Fatal("demo not labeled")
			}
		}
	}
}

func TestNavigationSearchAndInspector(t *testing.T) {
	m := demoApp(150, 30)
	m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("2")})
	if !strings.Contains(m.View(), "INSPECTOR") {
		t.Fatal("inspector missing")
	}
	m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/")})
	m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("443")})
	m.key(tea.KeyMsg{Type: tea.KeyEnter})
	if len(m.s.visibleRules()) != 2 {
		t.Fatal("filter mismatch")
	}
	m.key(tea.KeyMsg{Type: tea.KeyEnter})
	if m.s.detail {
		t.Fatal("hidden cursor opened a different rule")
	}
	m.key(tea.KeyMsg{Type: tea.KeyDown})
	m.key(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.s.detail {
		t.Fatal("details did not open")
	}
	m.key(tea.KeyMsg{Type: tea.KeyEsc})
	if m.s.detail || m.s.filter != "443" {
		t.Fatal("back lost filter")
	}
	m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("?")})
	if !strings.Contains(m.View(), "Keyboard shortcuts") {
		t.Fatal("help missing")
	}
}

func TestTerminalCells(t *testing.T) {
	for _, s := range []string{"界界界", "hello", "e\u0301", "\x1b[2J"} {
		v := fit(s, 4)
		if lipgloss.Width(v) > 4 || strings.Contains(v, "\x1b") {
			t.Fatalf("invalid cell: %q", v)
		}
	}
}
