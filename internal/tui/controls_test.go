package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestButtonFrameStyles(t *testing.T) {
	for i, p := range palettes {
		t.Run(p.name, func(t *testing.T) {
			m := editorFixture(t)
			m.width, m.height = 132, 38
			m.setTab(1)
			m.noColor, m.theme = false, i
			for _, tc := range []struct {
				state        pointerState
				disabled     bool
				frame, label string
			}{
				{pointerState{}, false, "border", "brand"},
				{pointerState{hoverButton: "e"}, false, "hoverBorder", "rowhover"},
				{pointerState{hoverButton: "e", pressedButton: "e"}, false, "focusBorder", "pressed"},
				{pointerState{hoverButton: "e"}, true, "border", "disabled"},
			} {
				m.pointer = tc.state
				edge := m.paint("│", tc.frame)
				want := []string{m.paint("┌──────┐", tc.frame), edge + m.paint(" Edit ", tc.label) + edge, m.paint("└──────┘", tc.frame)}
				for row, part := range want {
					got := m.toolbarLine(m.layout(), row, tc.disabled)
					if !strings.Contains(got, part) || lipgloss.Width(got) != m.layout().main-3 {
						t.Fatalf("incorrect %s frame on row %d", tc.label, row)
					}
				}
			}
		})
	}
}

func TestGridsAndFormBorders(t *testing.T) {
	m := demoApp(132, 38)
	m.noColor = false
	for _, theme := range []string{"minimal", "light"} {
		m.theme = themeIndex(theme)
		m.setTab(0)
		frame := strings.Split(m.renderBase(), "\n")
		if !strings.Contains(frame[8], m.paint("│", "border")+m.paint(fit(" 4", 25), "brand")+m.paint("│", "border")) {
			t.Fatal("metric text leaked onto its frame")
		}
		m.setTab(1)
		m.s.filter = "443"
		grid := m.paintGrid("tcp │ 443", "cursorhover", true)
		if !strings.Contains(grid, m.paint("│", "gridHover")) || !strings.Contains(grid, m.paint("443", "cursorhover+match")) {
			t.Fatal("matches or hover overwrote separators")
		}
		m.builder = newBuilder(m.s.inv, "")
		m.builder.step = 3
		m.builder.draft.port = "443"
		rows := strings.Split(m.renderBase(), "\n")
		found := false
		for i, line := range rows {
			if !strings.Contains(ansi.Strip(line), "Port         443") {
				continue
			}
			found = true
			top := fit(" ┌"+strings.Repeat("─", 52)+"┐", m.layout().main-3)
			bottom := fit(" └"+strings.Repeat("─", 52)+"┘", m.layout().main-3)
			if !strings.Contains(rows[i-1], m.paint(top, "focusBorder")) ||
				strings.Count(line, m.paint("│", "focusBorder")) != 2 ||
				!strings.Contains(rows[i+1], m.paint(bottom, "focusBorder")) {
				t.Fatal("input lost its focus border")
			}
		}
		if !found {
			t.Fatal("port field missing")
		}
		m.builder = nil
	}
}

func TestLongFormInputStaysInView(t *testing.T) {
	const value = "2001:0db8:0000:0000:0000:0000:0000:0000/64"
	for _, size := range [][2]int{{38, 12}, {80, 24}, {100, 30}, {132, 38}} {
		m := demoApp(size[0], size[1])
		m.setTab(1)
		m.noColor = false
		b := newBuilder(m.s.inv, "")
		m.builder = b
		b.draft.peer = value
		b.step = 4
		for pos := 0; pos <= len(value); pos++ {
			b.input = cursorInput{field: 4, pos: pos, active: true}
			rows, start := b.formWindow(m.layout())
			found := false
			for _, r := range rows[start:min(len(rows), start+m.layout().body-2)] {
				if r.id == 4 && strings.Contains(r.cell.text, "▏") {
					found = true
				}
			}
			if !found {
				t.Fatalf("caret hidden at %d in %v", pos, size)
			}
		}
		v := m.View()
		if v.Cursor == nil || v.Cursor.X >= m.layout().sidebar+m.layout().main-2 || b.draft.peer != value || !strings.Contains(ansi.Strip(v.Content), "/64") {
			t.Fatalf("lost caret or input at %v", size)
		}
	}
}

func TestControlGeometryAcrossThemes(t *testing.T) {
	for _, size := range [][2]int{{38, 12}, {64, 17}, {80, 24}, {100, 25}, {132, 38}} {
		m := demoApp(size[0], size[1])
		m.setTab(1)

		g := m.layout()
		for i, p := range palettes {
			m.theme = i
			m.noColor = true
			plain := m.render()
			m.noColor = false
			if ansi.Strip(m.render()) != plain {
				t.Fatalf("%s changed layout at %v", p.name, size)
			}
		}
		m.Update(tea.MouseClickMsg{X: g.sidebar + 4, Y: 4 + m.tableHeaderRows(g) + 1, Button: tea.MouseLeft})
		if m.s.selected != 1 || len(m.marks) != 1 {
			t.Fatal("misaligned checkbox", size)
		}
		m.key(tea.KeyPressMsg{Code: tea.KeyF1})
		hint := m.hintLayer()
		if hint == nil || hint.GetY()+3 > m.height-3 {
			t.Fatal("hint crossed bottom edge")
		}
		m.key(tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl})
		v := m.View()
		if m.dimmed || v.Cursor == nil || lipgloss.Width(v.Content) != m.width {
			t.Fatal("modal leaked dimming or clipped search")
		}
		m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
		m.noColor = true
		if strings.Contains(m.render(), "\x1b") {
			t.Fatal("NO_COLOR emitted escape codes")
		}
	}
}

func TestUnsupportedRuleControls(t *testing.T) {
	m := demoApp(132, 38)
	m.setTab(tabRules)
	if !m.buttonDisabled("e") || !m.buttonDisabled("d") || m.buttonDisabled("w") {
		t.Fatal("opaque rule actions")
	}
	g := m.layout()
	m.mouse(pointerEvent{X: g.sidebar + 10, Y: 5, Button: tea.MouseLeft})
	if m.pointer.pressedButton != "" || !strings.Contains(m.render(), "cannot preserve") {
		t.Fatal("unsupported action offered")
	}
}
