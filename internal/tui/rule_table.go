package tui

import (
	"fmt"
	"strings"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Table layout and mouse hit testing use the same dimensions.
type toolButton struct {
	label, key string
}

var ruleButtons = []toolButton{
	{"New", "n"}, {"Edit", "e"}, {"Copy", "d"}, {"Delete", "x"}, {"Up", "K"}, {"Down", "J"}, {"Queue", "w"}, {"Presets", "p"},
}

func (m *app) tableActive() bool {
	return !m.s.detail && !m.s.chainPicker && !m.s.search && !m.help && (m.s.tab == 1 || m.s.tab == 2)
}
func toolbarButtons(width int) []toolButton {
	used := 0
	var out []toolButton
	for _, b := range ruleButtons {
		n := len(b.label) + 4
		if used+n > width {
			break
		}
		out = append(out, b)
		used += n + 1
	}
	return out
}
func (m *app) toolbar(g layout) []cell {
	buttons := toolbarButtons(g.main - 4)
	var top, mid, bottom strings.Builder
	for _, b := range buttons {
		n := len(b.label) + 2
		top.WriteString("┌" + strings.Repeat("─", n) + "┐ ")
		mid.WriteString("│ " + b.label + " │ ")
		bottom.WriteString("└" + strings.Repeat("─", n) + "┘ ")
	}
	return []cell{{" " + strings.TrimRight(top.String(), " "), "muted"}, {" " + strings.TrimRight(mid.String(), " "), "brand"}, {" " + strings.TrimRight(bottom.String(), " "), "muted"}}
}
func (m *app) tableHeaderRows(g layout) int {
	if m.s.tab == 1 && g.body >= 12 {
		return 5
	}
	return 2
}
func (m *app) tableClick(v tea.MouseMsg, g layout) {
	row := v.Y - 4
	if m.s.tab == 1 && m.tableHeaderRows(g) == 5 && row >= 0 && row < 3 {
		x := v.X - g.sidebar - 2
		for _, b := range toolbarButtons(g.main - 4) {
			n := len(b.label) + 4
			if x >= 0 && x < n {
				m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(b.key)})
				return
			}
			x -= n + 1
		}
		return
	}
	if row == m.tableHeaderRows(g)-2 {
		x := v.X - g.sidebar - 3
		if m.s.tab == 1 {
			x -= 4
		}
		for _, c := range m.tableColumns(g) {
			if x >= 0 && x < c.width {
				m.sortBy(c.label)
				return
			}
			x -= c.width + 3
		}
		return
	}
	row -= m.tableHeaderRows(g)
	visible := max(1, g.body-2-m.tableHeaderRows(g))
	total := len(m.s.rows())
	if row >= 0 && row < visible && v.X == g.sidebar+g.main-3 && total > visible {
		m.s.selected = row * (total - 1) / max(1, visible-1)
		return
	}
	if row >= 0 && row < visible {
		idx := scrollStart(m.s.selected, total, visible) + row
		if idx < total {
			m.s.selected = idx
		}
	}
}

type column struct {
	label string
	width int
	right bool
}

func tableLine(cols []column, values []string) string {
	var out []string
	for i, c := range cols {
		v := values[i]
		if c.right && lipgloss.Width(safe(v)) < c.width {
			v = strings.Repeat(" ", c.width-lipgloss.Width(safe(v))) + v
		}
		out = append(out, fit(v, c.width))
	}
	return strings.Join(out, " │ ")
}

func (m *app) tableColumns(g layout) []column {
	width := max(1, g.main-7)
	if m.s.tab == 1 {
		width = max(1, width-4)
	}
	if m.s.tab == 2 {
		return []column{{"Proto", 6, false}, {"Port", 6, true}, {"Local address", max(5, width-18), false}}
	}
	cols := []column{{"#", 3, true}, {"Action", 7, false}, {"Chain", min(10, max(6, width/6)), false}}
	if width >= 58 {
		cols = append(cols, column{"Family", 6, false}, column{"Packets", 8, true})
	}
	used := 3 * (len(cols) - 1)
	for _, c := range cols {
		used += c.width
	}
	if width-used >= 10 {
		cols = append(cols, column{"Match / details", width - used - 3, false})
	}
	return cols
}
func (m *app) tableRows(g layout) ([]cell, string) {
	s := &m.s
	width := max(1, g.main-7)
	if m.s.tab == 1 {
		width = max(1, width-4)
	}
	cols := m.tableColumns(g)
	var rows [][]string
	title := "Rules"
	if s.tab == 1 {
		for _, r := range s.visibleRules() {
			e := firewall.Explain(r)
			val := []string{fmt.Sprint(r.Position), e.Action, r.Chain}
			if width >= 58 {
				packets := "—"
				if r.Packets != nil {
					packets = fmt.Sprint(*r.Packets)
				}
				val = append(val, r.Family, packets)
			}
			if len(val) < len(cols) {
				val = append(val, compactMatches(e.Details))
			}
			rows = append(rows, val)
		}
	} else {
		title = "Local services"
		for _, v := range s.visibleSockets() {
			if match(fmt.Sprintf("%-6s %-6d %s", v.Protocol, v.Port, v.Address), s.filter) {
				rows = append(rows, []string{v.Protocol, fmt.Sprint(v.Port), v.Address})
			}
		}
	}
	out := []cell{}
	if s.tab == 1 && m.tableHeaderRows(g) == 5 {
		out = append(out, m.toolbar(g)...)
	}
	labels := []string{}
	for _, c := range cols {
		label := c.label
		if m.currentSort().Key == label {
			if m.currentSort().Desc {
				label += "↓"
			} else {
				label += "↑"
			}
		}
		labels = append(labels, label)
	}
	header := tableLine(cols, labels)
	prefix := "  "
	if s.tab == 1 {
		prefix = "      "
	}
	out = append(out, cell{prefix + header, "brand"}, cell{prefix + strings.Repeat("─", min(width, lipgloss.Width(header))), "border"})
	visible := max(1, g.body-2-len(out))
	start := scrollStart(s.selected, len(rows), visible)
	var rules []firewall.Rule
	if s.tab == 1 {
		rules = s.visibleRules()
	}
	for i := start; i < len(rows) && i < start+visible; i++ {
		prefix, tone := "  ", ""
		if i == s.selected {
			prefix, tone = "▸ ", "cursor"
		}
		if s.tab == 1 {
			mark := "[ ] "
			if m.marks[refOf(rules[i])] {
				mark = "[x] "
			}
			prefix += mark
		}
		if m.pointer.rowHover && m.pointer.hoverRow == i {
			if i == s.selected {
				tone = "cursorhover"
			} else {
				tone = "rowhover"
			}
		}
		out = append(out, cell{fit(prefix+tableLine(cols, rows[i]), g.main-4) + scrollbar(i-start, start, len(rows), visible), tone})
	}
	if len(rows) == 0 {
		out = append(out, cell{"  No matching records", "muted"})
	}
	order := "original order"
	if c := m.currentSort(); c.Key != "" {
		order = "view: " + c.Key
		if c.Desc {
			order += " ↓"
		} else {
			order += " ↑"
		}
	}
	if s.tab == 1 {
		title += " · " + m.selectionLabel()
	}
	return out, fmt.Sprintf("%s · %d records · %s", title, len(rows), order)
}

func compactMatches(details []string) string {
	repl := strings.NewReplacer("Protocol: ", "", "Destination port: ", "dport ", "Source port: ", "sport ", "Source: ", "src ", "Destination: ", "dst ", "Incoming interface: ", "iif ", "Outgoing interface: ", "oif ", "Connection state: ", "ct ", "Packet match expression; inspect original JSON for operands.", "match (see raw)", "Counts matching packets and bytes.", "counter")
	return repl.Replace(strings.Join(details, " · "))
}
