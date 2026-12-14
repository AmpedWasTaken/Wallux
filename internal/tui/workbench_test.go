package tui

import (
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestWorkbenchResizeMatrix(t *testing.T) {
	for _, size := range [][2]int{{38, 12}, {80, 24}, {100, 30}, {120, 40}, {160, 50}, {300, 66}} {
		m := demoApp(size[0], size[1])
		for i := range tabs {
			m.key(tea.KeyPressMsg{Text: tabKey(i)})
			if m.s.tab != i {
				t.Fatalf("shortcut %s selected %v", tabKey(i), m.s.tab)
			}
			for _, noColor := range []bool{false, true} {
				m.noColor = noColor
				v := m.View().Content
				if lipgloss.Height(v) != size[1] {
					t.Fatal("height", size, i)
				}
				if noColor && strings.Contains(v, "\x1b") {
					t.Fatal("ANSI in NO_COLOR", i)
				}
				for row, line := range strings.Split(v, "\n") {
					if lipgloss.Width(line) != size[0] {
						t.Fatalf("%v tab %d row %d has %d cells", size, i, row, lipgloss.Width(line))
					}
				}
				if m.layout().sidebar > 0 && !strings.Contains(ansi.Strip(v), "5 Connections") {
					t.Fatal("truncated navigation", size)
				}
			}
		}
		m.setTab(tabRules)
		m.noColor = false
		for i := range 160 {
			m.Update(tea.MouseMotionMsg{X: i % size[0], Y: i % size[1]})
		}
		m.key(tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl})
		for _, w := range []int{38, 121, size[0]} {
			m.Update(tea.WindowSizeMsg{Width: w, Height: size[1]})
			if v := m.View(); v.Cursor == nil || v.Cursor.X >= w || lipgloss.Width(v.Content) != w {
				t.Fatal("palette resize", size, w)
			}
		}
	}
}

// Fingerprint actual ANSI frames. Re-record only after reviewing the rendered changes.
func TestGoldenWorkbench(t *testing.T) {
	m := demoApp(132, 38)
	m.noColor = false
	var out strings.Builder
	for i, p := range palettes {
		m.theme = i
		for j, tab := range tabs {
			m.setTab(j)
			fmt.Fprintf(&out, "%s/%s %x\n", p.name, tab, sha256.Sum256([]byte(m.render())))
		}
	}
	const path = "testdata/workbench.sha256"
	if os.Getenv("WALLUX_UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(path, []byte(out.String()), 0600); err != nil {
			t.Fatal(err)
		}
	}
	expected, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(expected) != out.String() {
		t.Fatal("workbench rendering changed. Inspect demo frames before updating golden hashes")
	}
}
