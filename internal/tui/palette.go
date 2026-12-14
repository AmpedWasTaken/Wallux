package tui

import (
	"fmt"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
)

type paletteCommand struct {
	name, key string
	tab       int
}
type commandPalette struct {
	contextual bool
	query      string
	selected   int
}

func (m *app) paletteCommands() []paletteCommand {
	if m.commands != nil && m.commands.contextual {
		if m.s.tab == tabServices {
			return []paletteCommand{{"Inspect service", "enter", -1}, {"Draft inbound rule", "n", -1}, {"Find related rules", "f", -1}}
		}
		return m.availableCommands([]paletteCommand{{"Inspect rule", "enter", -1}, {"Toggle mark", "space", -1}, {"Edit selected rule", "e", -1}, {"Duplicate selected rule", "d", -1}, {"Stage deletion", "x", -1}})
	}
	out := make([]paletteCommand, 0, 20)
	for i, t := range tabs {
		out = append(out, paletteCommand{"Open " + t, tabKey(i), i})
	}
	out = append(out, paletteCommand{"New rule", "n", 1}, paletteCommand{"Service presets", "p", 1}, paletteCommand{"Change queue", "w", 1}, paletteCommand{"Choose chain", "c", 1}, paletteCommand{"Toggle focus mode", "f4", -1}, paletteCommand{"Cycle theme", "t", -1}, paletteCommand{"Cycle graph mode", "g", 3}, paletteCommand{"Switch traffic units", "u", 3}, paletteCommand{"Keyboard shortcuts", "?", -1})
	if m.s.tab == 1 && !m.s.detail && !m.s.chainPicker {
		out = append(out, paletteCommand{"Next marked rule", "]", -1}, paletteCommand{"Previous marked rule", "[", -1}, paletteCommand{"Edit selected rule", "e", -1}, paletteCommand{"Duplicate selected rule", "d", -1}, paletteCommand{"Stage selected rule deletion", "x", -1})
	}
	if m.s.tab == tabServices && !m.s.search && m.s.rowCount() > 0 {
		out = append(out, paletteCommand{"Draft inbound rule for service", "n", -1}, paletteCommand{"Find related rules", "f", -1})
	}
	return m.availableCommands(out)
}
func (m *app) availableCommands(in []paletteCommand) []paletteCommand {
	out := in[:0]
	for _, cmd := range in {
		if m.actionReason(cmd.key) == "" {
			out = append(out, cmd)
		}
	}
	return out
}

// Keep whole words and substrings ahead of loose abbreviations. Ties
// retain menu order, including when the query is empty.
func (m *app) paletteMatches() []paletteCommand {
	var exact, loose []paletteCommand
	tokens := strings.Fields(strings.ToLower(m.commands.query))
commands:
	for _, c := range m.paletteCommands() {
		name := strings.ToLower(c.name + " " + c.key)
		fuzzy := false
		for _, q := range tokens {
			if strings.Contains(name, q) {
				continue
			}
			fuzzy = true
			rest := name
			for _, r := range q {
				_, tail, ok := strings.Cut(rest, string(r))
				if !ok {
					continue commands
				}
				rest = tail
			}
		}
		if fuzzy {
			loose = append(loose, c)
		} else {
			exact = append(exact, c)
		}
	}
	return append(exact, loose...)
}
func (m *app) paletteRows(g layout) []cell {
	p := m.commands
	rows := []cell{{queryLine(" Search: ", p.query, g.main-3), "brand"}, {" " + strings.Repeat("─", max(1, g.main-5)), "border"}}
	matches := m.paletteMatches()
	visible := max(1, g.body-4)
	start := scrollStart(p.selected, len(matches), visible)
	for i := start; i < len(matches) && i < start+visible; i++ {
		c := matches[i]
		tone, prefix := "", "  "
		if i == p.selected {
			tone, prefix = "selected", "▸ "
		}
		rows = append(rows, cell{prefix + fit(c.name, max(1, g.main-11)) + fmt.Sprintf("%5s ", c.key), tone})
	}
	if len(matches) == 0 {
		rows = append(rows, cell{" No matching commands", "muted"})
	}
	return rows
}
func (m *app) runPalette(index int) tea.Cmd {
	matches := m.paletteMatches()
	if index < 0 || index >= len(matches) {
		return nil
	}
	c := matches[index]
	m.commands = nil
	m.paneFocus = paneMain
	if c.tab >= 0 {
		if c.key == tabKey(c.tab) {
			m.setTab(c.tab)
			return nil
		}
		if m.s.tab != c.tab || m.s.chainPicker || m.s.detail {
			m.setTab(c.tab)
		}
	}
	if c.key == "enter" {
		return m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	}
	if c.key == "space" {
		return m.key(tea.KeyPressMsg{Code: tea.KeySpace})
	}
	if c.key == "f4" {
		m.focusMode = !m.focusMode
		return nil
	}
	return m.key(tea.KeyPressMsg{Text: c.key})
}
func (m *app) paletteKey(v tea.KeyPressMsg) tea.Cmd {
	p := m.commands
	switch v.String() {
	case "esc", "ctrl+k":
		m.commands = nil
		return nil
	case "enter":
		return m.runPalette(p.selected)
	case "up":
		p.selected--
	case "down":
		p.selected++
	case "pgup":
		p.selected -= max(1, m.modalHeight()-4)
	case "pgdown":
		p.selected += max(1, m.modalHeight()-4)
	case "ctrl+u":
		p.query = ""
		p.selected = 0
	case "backspace":
		r := []rune(p.query)
		if len(r) > 0 {
			p.query = string(r[:len(r)-1])
		}
		p.selected = 0
	default:
		if v.Text != "" || v.Code == tea.KeySpace {
			for _, r := range v.Text {
				if !unicode.IsControl(r) && !unicode.In(r, unicode.Cf) && len([]rune(p.query)) < 80 {
					p.query += string(r)
				}
			}
			if v.Code == tea.KeySpace && len(v.Text) == 0 && len([]rune(p.query)) < 80 {
				p.query += " "
			}
			p.selected = 0
		}
	}
	p.selected = max(0, min(p.selected, len(m.paletteMatches())-1))
	return nil
}
func (m *app) paletteMouse(v pointerEvent, g layout) {
	p := m.commands
	matches := m.paletteMatches()
	if v.Button == tea.MouseWheelUp {
		p.selected = max(0, p.selected-3)
		return
	}
	if v.Button == tea.MouseWheelDown {
		p.selected = max(0, min(len(matches)-1, p.selected+3))
		return
	}
	row := v.Y - 6
	visible := max(1, g.body-4)
	if v.Action == pointerActionPress && v.Button == tea.MouseLeft && v.X > g.sidebar && v.X < g.sidebar+g.main-1 && row >= 0 && row < visible {
		m.runPalette(scrollStart(p.selected, len(matches), visible) + row)
	}
}
