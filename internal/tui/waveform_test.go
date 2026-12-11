package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func TestMirroredArea(t *testing.T) {
	points := []trafficPoint{{rx: 10, tx: 10, valid: true}}
	rx := areaPlot(points, 8, 3, 10, false, false, false)
	tx := areaPlot(points, 8, 3, 10, true, false, false)
	for i, row := range rx {
		if lipgloss.Width(row) != 8 || lipgloss.Width(tx[i]) != 8 {
			t.Fatal("invalid waveform size")
		}
		if strings.TrimSpace(row) == "" || strings.TrimSpace(tx[i]) == "" {
			t.Fatal("full scale not filled")
		}
	}
	points[0].rx, points[0].tx = 2, 2
	rx = areaPlot(points, 8, 3, 10, false, false, false)
	tx = areaPlot(points, 8, 3, 10, true, false, false)
	if strings.TrimSpace(rx[0]) != "" || strings.TrimSpace(rx[2]) == "" || strings.TrimSpace(tx[0]) == "" || strings.TrimSpace(tx[2]) != "" {
		t.Fatal("wrong fill orientation")
	}
}

func TestAreaGapsAndASCII(t *testing.T) {
	points := []trafficPoint{{rx: 10, valid: true}, {valid: false}, {valid: false}, {valid: false}, {rx: 10, valid: true}}
	rows := areaPlot(points, 5, 2, 10, false, false, true)
	for _, row := range rows {
		if len(row) != 5 || row[3] != ' ' || row[4] == ' ' {
			t.Fatalf("gap or ASCII output incorrect: %q", row)
		}
	}
	for _, row := range areaPlot([]trafficPoint{{valid: true}}, 5, 2, 10, false, false, false) {
		if strings.TrimSpace(row) != "" {
			t.Fatal("zero falsely rendered as traffic")
		}
	}
}

func TestGraphModeSwitch(t *testing.T) {
	m := demoApp(115, 32)
	m.setTab(3)
	for _, mode := range []string{"Line", "ASCII", "Area"} {
		m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("g")})
		if m.graphMode() != mode || !strings.Contains(m.View(), mode) {
			t.Fatalf("missing mode %s", mode)
		}
	}
}
