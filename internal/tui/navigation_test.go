package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestReaderBoundsAndReturn(t *testing.T) {
	m := editorFixture(t)
	m.Update(tea.WindowSizeMsg{Width: 38, Height: 12})
	m.s.selected = 1
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.key(tea.KeyPressMsg{Code: tea.KeyEnd})
	end := m.s.detailOffset
	if end < 2 || !strings.Contains(m.render(), "equivalence.") {
		t.Fatal("end of wrapped detail missing")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyDown})
	m.key(tea.KeyPressMsg{Code: tea.KeyUp})
	if m.s.detailOffset != end-1 {
		t.Fatal("detail stuck at bottom")
	}
	m.key(tea.KeyPressMsg{Text: "?"})
	if !strings.Contains(m.render(), "NAVIGATION") {
		t.Fatal("help not at top")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEnd})
	if !strings.Contains(m.render(), "Clear and exit") {
		t.Fatal("last shortcut missing")
	}
	bottom := m.helpOffset
	m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelUp})
	if m.helpOffset != bottom-3 {
		t.Fatal("wheel ignored")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyHome})
	m.key(tea.KeyPressMsg{Code: tea.KeyPgDown})
	if m.helpOffset != 5 {
		t.Fatal("wrong help page size")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	if !m.s.detail || m.s.detailOffset != end-1 {
		t.Fatal("help lost place in details")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyHome})
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.s.selected != 1 || m.s.detailOffset != 0 {
		t.Fatal("Home moved the underlying rule cursor")
	}
	m.selectedRuleAction("up")
	m.openPlan()
	if m.changePlan == nil {
		t.Fatal("preview not opened")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEnd})
	before := m.render()
	m.key(tea.KeyPressMsg{Code: tea.KeyUp})
	if m.render() == before {
		t.Fatal("preview stuck after End")
	}
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 14})
	m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelUp})
	rows, _, _ := m.readerRows(m.layout())
	if m.planOffset != max(0, len(rows)-7-3) {
		t.Fatalf("incorrect offset after resize: %d", m.planOffset)
	}
}

func TestMarkedRuleNavigation(t *testing.T) {
	m := demoApp(132, 38)
	m.setTab(1)
	g := m.layout()
	for _, i := range []int{0, 2, 3} {
		m.Update(tea.MouseClickMsg{X: g.sidebar + 4, Y: 4 + m.tableHeaderRows(g) + i, Button: tea.MouseLeft})
	}
	if len(m.marks) != 3 || m.s.selected != 3 {
		t.Fatal("checkbox targets are misaligned")
	}
	m.key(tea.KeyPressMsg{Text: "]"})
	if m.s.selected != 0 {
		t.Fatal("next did not wrap")
	}
	m.key(tea.KeyPressMsg{Text: "["})
	if m.s.selected != 3 {
		t.Fatal("previous did not wrap")
	}
	m.sortBy("#")
	m.sortBy("#")
	m.key(tea.KeyPressMsg{Text: "/"})
	m.paste("443")
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.key(tea.KeyPressMsg{Text: "]"})
	if ref, ok := m.cursorRef(); !ok || ref.Position != 3 {
		t.Fatal("sort/filter changed marked occurrence")
	}
	m.key(tea.KeyPressMsg{Text: "/"})
	m.paste("no-match")
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.key(tea.KeyPressMsg{Text: "["})
	if m.s.selected != -1 || len(m.marks) != 3 || len(m.drafts) != 0 {
		t.Fatal("hidden marks changed selection or drafts")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	m.key(tea.KeyPressMsg{Text: "["})
	if ref, ok := m.cursorRef(); !ok || ref.Position != 1 {
		t.Fatal("previous from hidden cursor did not choose last mark")
	}
	m.key(tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
	if len(m.marks) != 0 {
		t.Fatal("marks not cleared")
	}
}

func TestLongQueriesAndCompactStatus(t *testing.T) {
	for _, width := range []int{38, 60, 80, 100, 132} {
		m := demoApp(width, 16)
		m.setTab(1)
		m.noColor = false
		m.draftNotice = "old message"
		m.key(tea.KeyPressMsg{Text: "/"})
		query := strings.Repeat("界", 68) + "tail"
		m.paste(query)
		check := func(row int) {
			t.Helper()
			v := m.View()
			if v.Cursor == nil || v.Cursor.Y != row || v.Cursor.X >= width || lipgloss.Width(v.Content) > width || !strings.Contains(ansi.Strip(strings.Split(v.Content, "\n")[row]), "tail") {
				t.Fatalf("cursor or query clipped at %d columns: %v", width, v.Cursor)
			}
		}
		check(2)
		if m.s.filter != query {
			t.Fatal("display truncation changed query")
		}
		m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
		m.key(tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl})
		m.paste(query)
		p, _ := m.modal()
		check(p.y + 1)
		m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
		m.managed = true
		m.Update(preferencesSaved{"Preferences saved"})
		frame := ansi.Strip(m.render())
		if !strings.Contains(frame, "Preferences saved") || strings.Contains(strings.ToLower(frame), "read-only") || !strings.Contains(frame, "EXPERIMENTAL MANAGE") {
			t.Fatalf("misleading status at %d columns", width)
		}
	}
}

func TestTablePageAndFocusedToolbar(t *testing.T) {
	m := demoApp(80, 12)
	m.setTab(1)
	m.key(tea.KeyPressMsg{Code: tea.KeyPgDown})
	if m.s.selected != 3 {
		t.Fatal("wrong visible page size")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyPgUp})
	if m.s.selected != 0 {
		t.Fatal("page up missed first rule")
	}
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	m.noColor = false
	m.Update(tea.MouseMotionMsg{X: m.layout().sidebar + 4, Y: 5})
	if !strings.Contains(strings.Split(m.renderBase(), "\n")[5], m.paint("│", "hoverBorder")+m.paint(" New ", "rowhover")+m.paint("│", "hoverBorder")) {
		t.Fatal("focused toolbar lost hover")
	}
	for _, tab := range []int{1, 2} {
		m.setTab(tab)
		for _, filter := range []string{"", "tcp", "443", "nothing"} {
			m.s.filter = filter
			if m.s.rowCount() != len(m.s.rows()) {
				t.Fatal("pointer count differs from rendered rows")
			}
		}
	}
}

func TestCancelChainPickerAndCompactFooter(t *testing.T) {
	m := demoApp(38, 12)
	m.setTab(1)
	m.s.chain = chainContexts(m.s.inv)[0]
	m.s.filter = "443"
	m.s.selected = 1
	before, _ := m.cursorRef()
	m.key(tea.KeyPressMsg{Text: "c"})
	if !m.s.chainPicker || m.s.selected != 1 {
		t.Fatal("active chain not focused")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyHome})
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	if after, ok := m.cursorRef(); !ok || before != after || m.s.filter != "443" {
		t.Fatal("cancel lost filtered selection")
	}
	footer := strings.Split(m.render(), "\n")[m.height-2]
	x := strings.Index(footer, "/ Search")
	if x < 0 || !strings.Contains(footer, "? Help") || strings.Contains(footer, "…") {
		t.Fatal(footer)
	}
	m.Update(tea.MouseClickMsg{X: x, Y: m.height - 2, Button: tea.MouseLeft})
	if !m.s.search || m.dialog != nil || m.builder != nil {
		t.Fatal("compact footer action mismatch")
	}
}
