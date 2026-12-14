package tui

import (
	"fmt"
	"strings"
)

// Text views share one scroll range, calculated after wrapping. Always clamp
// before moving as well as after: a resize can shrink the current document.
func (m *app) readerRows(g layout) ([]cell, string, *int) {
	switch {
	case m.changePlan != nil:
		title := "CHANGE PREVIEW"
		if m.planStarting || m.recoveryID != "" {
			title = "TRANSACTION"
		}
		return textCells(m.planLines(), g.main-4), title, &m.planOffset
	case m.help:
		return shortcutRows(g.main - 4), "Keyboard shortcuts", &m.helpOffset
	case m.s.tab == tabTraffic && m.comparison != nil:
		return m.comparison.rows(g.main - 4), "Interface comparison", &m.s.detailOffset
	default:
		return textCells(m.s.detailLines(), g.main-4), "Details · Esc back", &m.s.detailOffset
	}
}

func (m *app) readerWindow(g layout) ([]cell, string) {
	rows, title, offset := m.readerRows(g)
	visible := max(1, g.body-2)
	if len(rows) <= visible {
		return rows, title
	}
	start := max(0, min(*offset, len(rows)-visible))
	end := start + visible
	return rows[start:end], fmt.Sprintf("%s · %d–%d/%d", title, start+1, end, len(rows))
}

func (m *app) scrollReader(key string) bool {
	g := m.layout()
	page := max(1, g.body-2)
	var delta int
	switch key {
	case "up", "k":
		delta = -1
	case "down", "j":
		delta = 1
	case "wheelup":
		delta = -3
	case "wheeldown":
		delta = 3
	case "pgup":
		delta = -page
	case "pgdown":
		delta = page
	case "home", "end":
	default:
		return false
	}
	rows, _, offset := m.readerRows(g)
	last := max(0, len(rows)-page)
	switch key {
	case "home":
		*offset = 0
	case "end":
		*offset = last
	default:
		*offset = max(0, min(last, min(*offset, last)+delta))
	}
	return true
}

func shortcutRows(width int) []cell {
	groups := [][]string{
		{
			"NAVIGATION",
			"1–9,0 / Tab    Switch views",
			"Shift+Tab    Previous view",
			"↑↓ / j k     Move or scroll",
			"PgUp/PgDn    Move one page",
			"Home / End   First or last",
			"Enter        Open details",
			"Esc          Back / clear filter",
			"Ctrl+K       Find a command",
		},
		{
			"RULES & SERVICES",
			"/            Filter records",
			"Try proto:tcp port:443",
			"chain:INPUT action:ACCEPT",
			"src: dst: owner: comment:",
			"backend: family: interface:",
			"s            Cycle sorting",
			"c            Choose chain",
			"Space        Mark a rule",
			"[ / ]        Prev / next mark",
			"Ctrl+U       Clear marks",
			"y            Copy raw rule",
			"Ctrl+E / S   JSON / CSV export",
			"Right click  Rule actions",
		},
		{
			"WORKSPACE",
			"F1           Show hint",
			"F4           Toggle focus mode",
			"F7           Next pane",
			"Shift+F7     Previous pane",
			"t            Change theme",
			"F6           Save settings",
			"r            Refresh inventory",
			"?            Keyboard shortcuts",
			"q / Ctrl+C   Quit",
		},
		{
			"RULE DRAFTS",
			"n / p        New rule / presets",
			"e / d        Edit / duplicate",
			"x            Review deletion",
			"K / J        Stage move up/down",
			"w            Open change queue",
			"v in queue   Preview changes",
			"Ctrl+Z / Y   Undo / redo drafts",
		},
		{
			"TRAFFIC",
			"↑↓           Change interface",
			"Enter        Compare interfaces",
			"g            Change graph",
			"u            Bits / packets",
			"w            Time window",
			"p            Pause display",
			"[ / ]        Browse history",
		},
		{
			"FILTER INPUT",
			"Enter        Apply filter",
			"Ctrl+U       Clear input",
			"Esc          Clear and exit",
		},
	}
	columns := min(2, max(1, width/36))
	columnWidth := width / columns
	var rows []cell
	for i := 0; i < len(groups); i += columns {
		groupRow := groups[i:min(i+columns, len(groups))]
		height := 0
		for _, group := range groupRow {
			height = max(height, len(group))
		}
		if i > 0 {
			rows = append(rows, cell{})
		}
		for line := 0; line < height; line++ {
			var text strings.Builder
			tone := ""
			if line == 0 {
				tone = "brand"
			}
			for _, group := range groupRow {
				label := ""
				if line < len(group) {
					label = group[line]
				}
				text.WriteString(fit(" "+label, columnWidth))
			}
			rows = append(rows, cell{strings.TrimRight(text.String(), " "), tone})
		}
	}
	return rows
}
