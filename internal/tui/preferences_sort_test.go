package tui

import (
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestPreferenceRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wallux", "preferences.json")
	p := preferences{Version: 1, Theme: "minimal", Graph: 2, Focus: true, RuleSort: sortChoice{Key: "Packets", Desc: true}}
	if err := writePreferences(path, p); err != nil {
		t.Fatal(err)
	}
	got, err := readPreferences(path)
	if err != nil || got != p {
		t.Fatalf("%+v %v", got, err)
	}
	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0600 {
		t.Fatal("preferences not private")
	}
	if err = os.WriteFile(path, []byte(`{"version":1,"theme":"wrong"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = readPreferences(path); err == nil {
		t.Fatal("accepted invalid settings")
	}
}
func TestViewSortKeepsOriginalPositions(t *testing.T) {
	m := editorFixture(t)
	m.sortBy("#")
	m.sortBy("#")
	if m.s.visibleRules()[0].Position != 2 || m.s.inv.Rules[0].Position != 1 {
		t.Fatal("inventory reordered")
	}
	if m.s.visibleRules()[m.s.selected].Position != 1 {
		t.Fatal("sort moved cursor to another rule")
	}
	m.s.selected = 0
	m.selectedRuleAction("delete")
	if m.dialog == nil || m.dialog.draft.existing.Position != 2 {
		t.Fatal("wrong original selected")
	}
	m.finishDialog(false)
	m.sortBy("#")
	if m.s.visibleRules()[0].Position != 1 {
		t.Fatal("original sort not restored")
	}
	g := m.layout()
	m.mouse(tea.MouseMsg{X: g.sidebar + 7, Y: 4 + m.tableHeaderRows(g) - 2, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if m.s.ruleSort.Key != "#" {
		t.Fatal("header click failed")
	}
	if scrollbar(0, 0, 100, 10) != "█" || scrollbar(9, 90, 100, 10) != "█" {
		t.Fatal("thumb position")
	}
}
