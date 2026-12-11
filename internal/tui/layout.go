package tui

import (
	"fmt"
	"strings"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	"github.com/charmbracelet/lipgloss"
)

type layout struct {
	valid                          bool
	sidebar, main, inspector, body int
}

func geometry(w, h int) layout {
	g := layout{valid: w >= 38 && h >= 12, main: w, body: h - 5}
	if !g.valid {
		return g
	}
	if w >= 80 {
		g.sidebar = 21
		g.main -= g.sidebar
	}
	if w >= 122 {
		g.inspector = 37
		g.main -= g.inspector
	}
	return g
}

type cell struct {
	text, tone string
}

// fit measures actual terminal cell widths rather than bytes or rune count.
func fit(v string, width int) string {
	if width <= 0 {
		return ""
	}
	v = safe(v)
	if lipgloss.Width(v) <= width {
		return v + strings.Repeat(" ", width-lipgloss.Width(v))
	}
	var b strings.Builder
	used := 0
	for _, r := range v {
		n := lipgloss.Width(string(r))
		if used+n > width-1 {
			break
		}
		b.WriteRune(r)
		used += n
	}
	b.WriteRune('…')
	return b.String() + strings.Repeat(" ", max(0, width-used-1))
}

func wrapPanel(lines []string, width int) []string {
	width = max(1, width)
	var out []string
	for _, line := range lines {
		var b strings.Builder
		used := 0
		for _, r := range safe(line) {
			n := lipgloss.Width(string(r))
			if n > width {
				r, n = '?', 1
			}
			if used+n > width {
				out = append(out, b.String())
				b.Reset()
				used = 0
			}
			b.WriteRune(r)
			used += n
		}
		out = append(out, b.String())
	}
	return out
}

func scrollStart(selected, total, visible int) int {
	return max(0, min(selected-visible+1, max(0, total-visible)))
}

func (m *app) paint(v, tone string) string {
	if m.noColor {
		return v
	}
	style := lipgloss.NewStyle()
	switch tone {
	case "brand":
		style = style.Foreground(lipgloss.AdaptiveColor{Light: "#3F6212", Dark: "#BEF264"}).Bold(true)
	case "selected":
		style = style.Foreground(lipgloss.Color("#ECFCCB")).Background(lipgloss.Color("#34451F")).Bold(true)
	case "hover":
		style = style.Foreground(lipgloss.Color("#E2E8F0")).Background(lipgloss.Color("#253247"))
	case "border":
		style = style.Foreground(lipgloss.AdaptiveColor{Light: "#94A3B8", Dark: "#3B4656"})
	case "warning":
		style = style.Foreground(lipgloss.AdaptiveColor{Light: "#92400E", Dark: "#FBBF24"})
	case "muted":
		style = style.Foreground(lipgloss.AdaptiveColor{Light: "#475569", Dark: "#94A3B8"})
	case "info":
		style = style.Foreground(lipgloss.AdaptiveColor{Light: "#075985", Dark: "#7DD3FC"})
	default:
		style = style.Foreground(lipgloss.AdaptiveColor{Light: "#1E293B", Dark: "#E2E8F0"})
	}
	return style.Render(v)
}

func (m *app) panel(title string, rows []cell, width, height int) []string {
	inner := max(1, width-2)
	border := func(v string) string { return m.paint(v, "border") }
	lines := []string{border("╭") + m.paint(fit(" "+title+" ", inner), "brand") + border("╮")}
	for i := 0; i < height-2; i++ {
		r := cell{}
		if i < len(rows) {
			r = rows[i]
		}
		lines = append(lines, border("│")+m.paint(fit(r.text, inner), r.tone)+border("│"))
	}
	lines = append(lines, border("╰"+strings.Repeat("─", inner)+"╯"))
	return lines
}

func (m *app) nav() []cell {
	out := make([]cell, 0, len(tabs)+5)
	for i, t := range tabs {
		prefix, tone := "  ", "muted"
		if i == m.s.tab {
			prefix, tone = "› ", "selected"
		}
		out = append(out, cell{fmt.Sprintf("%s%d  %s", prefix, i+1, t), tone})
	}
	out = append(out, cell{}, cell{" WORKSPACE", "brand"}, cell{" Local host", "muted"}, cell{" Read-only", "info"})
	return out
}

func (m *app) inspector(width int) []cell {
	lines := m.s.detailLines()
	if len(lines) == 0 {
		switch m.s.tab {
		case 0:
			lines = []string{"Collection coverage", m.status(), "", fmt.Sprintf("%d source(s)", len(m.s.inv.Sources)), fmt.Sprintf("%d warning(s)", len(m.s.inv.Warnings)+len(m.s.host.Warnings)), "", "No security verdict is inferred from collection success."}
		case 1:
			lines = []string{"Choose a rule", "", "Press c to choose a chain. Use / to filter. Enter opens the complete original rule."}
		case 3:
			lines = []string{"Interface telemetry", "", "RX / TX measured separately. History contains up to 60 samples per interface.", "", "A traffic spike alone is not evidence of an attack."}
		case 5:
			lines = []string{"Configuration history", "", "Snapshots are local files. Checksums detect corruption, not authenticity."}
		default:
			lines = []string{"No selected record"}
		}
	}
	wrapped := wrapPanel(lines, max(1, width-4))
	out := make([]cell, 0, len(wrapped))
	for i, line := range wrapped {
		tone := ""
		if i == 0 {
			tone = "info"
		}
		out = append(out, cell{" " + line, tone})
	}
	return out
}

func (m *app) mainRows(g layout) ([]cell, string) {
	s := &m.s
	title := tabs[s.tab]
	if m.changePlan != nil {
		rows := textCells(m.planLines(), g.main-4)
		start := max(0, min(m.planOffset, max(0, len(rows)-(g.body-2))))
		m.planOffset = start
		return rows[start:], "CHANGE PREVIEW"
	}
	if m.builder != nil {
		return m.smartRows(g), m.builderTitle()
	}
	if m.draftView {
		return m.draftRows(g), fmt.Sprintf("DRAFT QUEUE · %d", len(m.drafts))
	}
	if m.help {
		help := []string{"Navigation", "  1–6 / Tab / Shift+Tab  Switch views", "  ↑ ↓ / j k             Move selection", "  PgUp / PgDn           Scroll", "  Home / End            Jump", "  Mouse                 Select / scroll", "", "Actions", "  c    Choose chain (Rules)", "  n    New rule draft (Rules)", "  p    Quick presets", "  w    Draft queue", "  /    Search rules, sockets or audit", "  Enter    Open full details / select chain", "  Esc      Back / clear filter", "  r        Refresh inventory", "  ?        Help", "  q / Ctrl+C    Quit"}
		return textCells(help, g.main-4), "Keyboard shortcuts"
	}
	if s.detail {
		lines := wrapPanel(s.detailLines(), max(1, g.main-4))
		offset := max(0, min(s.detailOffset, max(0, len(lines)-(g.body-2))))
		return textCells(lines[offset:], g.main-4), "Details · Esc back"
	}
	rows := s.rows()
	if len(rows) == 0 {
		msg := "No matching records."
		if s.loading {
			msg = "Collecting local inventory…"
		}
		return []cell{{" " + msg, "muted"}}, title
	}
	start := scrollStart(s.selected, len(rows), g.body-2)
	out := make([]cell, 0, g.body-2)
	for i := start; i < len(rows) && len(out) < g.body-2; i++ {
		line := rows[i]
		tone, prefix := "", "  "
		if strings.HasPrefix(line, "[REVIEW]") || strings.HasPrefix(line, "[UNKNOWN]") || strings.HasPrefix(strings.TrimSpace(line), "!") {
			tone = "warning"
		}
		if i == s.selected {
			tone, prefix = "selected", "› "
		}
		out = append(out, cell{prefix + line, tone})
	}
	if s.chainPicker {
		title = "Choose chain"
	}
	if s.tab == 1 && !s.chainPicker {
		title = "Rules · # / action / family / chain"
	}
	return out, fmt.Sprintf("%s  %d/%d", title, s.selected+1, len(rows))
}

func textCells(lines []string, width int) []cell {
	var out []cell
	for _, line := range wrapPanel(lines, width) {
		out = append(out, cell{" " + line, ""})
	}
	return out
}

func (m *app) View() string {
	w, h := m.width, m.height
	g := geometry(w, h)
	if !g.valid {
		return m.paint(fit("Wallux · enlarge terminal (38×12)", w), "brand")
	}
	s := &m.s
	brand := " WALLUX  /  FIREWALL WORKBENCH"
	status := "READ ONLY · " + m.status() + " "
	brandWidth := w - lipgloss.Width(status)
	var header string
	if brandWidth < 14 {
		header = m.paint(fit(" WALLUX · READ ONLY", w), "brand")
	} else {
		header = m.paint(fit(brand, brandWidth), "brand") + m.paint(status, "muted")
	}
	metrics := fmt.Sprintf(" %d rules  ·  %d chains  ·  %d local sockets  ·  %d audit observations", len(s.inv.Rules), len(s.inv.Chains), len(s.host.Sockets), len(firewall.Audit(s.inv)))
	if s.loading {
		metrics = " Collecting local inventory…"
	}
	if g.sidebar == 0 {
		metrics = fmt.Sprintf(" [%d/%d] %s  ·  %s", s.tab+1, len(tabs), tabs[s.tab], m.status())
	}
	rows, title := m.mainRows(g)
	main := m.panel(title, rows, g.main, g.body)
	if g.sidebar > 0 {
		side := m.panel("WORKBENCH", m.nav(), g.sidebar, g.body)
		for i := range main {
			main[i] = side[i] + main[i]
		}
	}
	if g.inspector > 0 {
		inspector := m.inspector(g.inspector)
		if m.builder != nil {
			inspector = textCells(m.builder.contextHelp(), g.inspector-4)
		}
		if m.draftView && m.builder == nil {
			lines := []string{"Session drafts", "Not applied or persisted."}
			if len(m.drafts) > 0 {
				d := m.drafts[m.draftIndex]
				lines = append(lines, "", d.summary(), d.target.Backend+" / "+d.target.Family+" / "+d.target.Table+" / "+d.target.Name)
			}
			inspector = textCells(lines, g.inspector-4)
		}
		right := m.panel("INSPECTOR", inspector, g.inspector, g.body)
		for i := range main {
			main[i] += right[i]
		}
	}
	filter := m.subtitle()
	if s.tab == 1 && s.filter != "" && !s.search {
		filter += " · / " + s.filter
	}
	if s.demo {
		filter = "DEMO · " + filter
	}
	footer := " Tab Views  ↑↓ Move  / Search  Enter Details  r Refresh  ? Help  q Quit"
	if s.tab == 1 {
		footer = " n New  p Presets  w Drafts  c Chains  / Search  ? Help"
	}
	if s.search {
		footer = " Enter Apply  Esc Clear  Ctrl+U Clear input"
	}
	if m.help {
		footer = " Esc / ? Close help  q Quit"
	}
	if s.detail {
		footer = " ↑↓ Scroll  Esc Back  ? Help  q Quit"
	}
	if m.draftView {
		filter = "DRAFT QUEUE · SESSION ONLY · " + m.draftNotice
		footer = " v Preview  n New  e Edit  d Copy  x Remove  J/K Reorder  Esc Back"
	}
	if m.builder != nil {
		footer = " Click/Tab Fields  ←→ Change  F2 Mode  F3 Presets  Enter Next/Queue  Esc Cancel"
	}
	if m.changePlan != nil {
		filter = "CHANGE PREVIEW · NO FIREWALL CHANGES"
		footer = " ↑↓ Scroll  b NFT check  r Refresh  Esc Back"
	}
	return strings.Join(append([]string{header, m.paint(fit(metrics, w), "info"), m.paint(fit(" "+filter, w), "muted")}, append(main, m.paint(fit(footer, w), "muted"), m.paint(fit(" LOCAL ONLY  ·  No automatic firewall changes", w), "border"))...), "\n")
}
