package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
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
		g.sidebar = 18
		g.main -= g.sidebar
	}
	if w >= 100 {
		g.inspector = 32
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
		if lipgloss.Width(safe(line)) > width && !strings.HasPrefix(line, "Raw rule:") {
			out = append(out, wrapWords(safe(line), width)...)
			continue
		}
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

func (m *app) layout() layout {
	g := geometry(m.width, m.height)
	if m.dialog != nil || m.commands != nil || m.help || (m.s.detail && m.builder == nil && !m.draftView && m.changePlan == nil) {
		g.main += g.sidebar + g.inspector
		g.sidebar, g.inspector = 0, 0
		return g
	}
	if m.focusMode {
		g.main += g.sidebar + g.inspector
		g.sidebar, g.inspector = 0, 0
	}
	if m.builder != nil && g.inspector > 0 && m.width >= 120 {
		extra := min(10, max(0, g.main-60))
		g.inspector += extra
		g.main -= extra
	}
	if m.builder == nil && !m.draftView && m.changePlan == nil && (m.s.tab == 0 || m.s.tab == 3) {
		g.main += g.inspector
		g.inspector = 0
	}
	return g
}

func (m *app) panel(title string, rows []cell, width, height int) []string {
	inner := max(1, width-2)
	focused := strings.HasPrefix(title, "▸ ")
	border := func(v string) string {
		if focused {
			return m.paint(v, "hoverBorder")
		}
		return m.paint(v, "border")
	}
	heading := strings.TrimRight(fit(" "+title+" ", max(1, inner-2)), " ") + " "
	titleText := m.paint(heading, "brand")
	if name, meta, ok := strings.Cut(heading, " · "); ok {
		titleText = m.paint(name, "brand") + m.paint(" · "+meta, "muted")
	}
	lines := []string{border("┌─") + titleText + border(strings.Repeat("─", max(0, inner-1-lipgloss.Width(heading)))+"┐")}
	toolbarDisabled := false
	if len(rows) > 0 && rows[0].tone == "toolbar" {
		toolbarDisabled = m.s.search || m.ruleUnavailable()
	}
	for i := 0; i < height-2; i++ {
		r := cell{}
		if i < len(rows) {
			r = rows[i]
		}
		var content string
		switch {
		case r.tone == "toolbar":
			content = m.toolbarLine(m.layout(), i, toolbarDisabled)
		case strings.HasPrefix(r.tone, "field:"):
			content = m.paintField(r.text, strings.TrimPrefix(r.tone, "field:"), inner-1)
		case strings.HasPrefix(r.tone, "grid:"):
			content = m.paintGrid(fit(r.text, inner-1), strings.TrimPrefix(r.tone, "grid:"), false)
		case strings.HasPrefix(r.tone, "record:"):
			content = m.paintGrid(fit(r.text, inner-1), strings.TrimPrefix(r.tone, "record:"), true)
		default:
			content = m.paint(fit(r.text, inner-1), r.tone)
		}
		lines = append(lines, border("│")+content+m.paint(" ", "")+border("│"))
	}
	lines = append(lines, border("└"+strings.Repeat("─", inner)+"┘"))
	return lines
}

func (m *app) nav() []cell {
	out := make([]cell, 0, len(tabs)+5)
	start := m.navStart()
	for i, t := range tabs {
		if i < start {
			continue
		}
		prefix, tone := "  ", "muted"
		if i == m.s.tab {
			prefix, tone = "▸ ", "activeTab"
		}
		if m.activePane() == paneNav && i == m.navCursor {
			prefix = "› "
			tone = "cursorhover"
		}
		out = append(out, cell{fmt.Sprintf("%s%d %s", prefix, (i+1)%10, t), tone})
	}
	mode := cell{" Read-only", "info"}
	if m.managed {
		mode = cell{" Manage (exp.)", "warning"}
	}
	out = append(out, cell{}, cell{" WORKSPACE", "brand"}, cell{" Local host", "muted"}, mode, cell{}, cell{" THEME", "brand"}, cell{" " + palettes[m.theme].name + "  [t]", "muted"})
	return out
}

func (m *app) inspector(width int) []cell {
	var lines []string
	if m.s.tab == 1 && !m.s.chainPicker {
		lines = m.s.ruleSummary()
	} else {
		lines = m.s.detailLines()
	}
	if m.s.tab == tabChanges {
		lines = []string{"Session drafts", "", "Enter · Open queue", "n · New draft", "v · Preview", "", "Ctrl+Z · Undo", "Ctrl+Y · Redo"}
		if m.s.selected >= 0 && m.s.selected < len(m.drafts) {
			d := m.drafts[m.s.selected]
			lines = append(lines, "", d.summary(), d.target.Family+" / "+d.target.Table+" / "+d.target.Name)
		}
	}
	if m.s.tab == tabSettings {
		lines = m.settingHelp()
	}
	if len(lines) == 0 {
		switch m.s.tab {
		case 0:
			lines = []string{"Collection coverage", m.status(), "", fmt.Sprintf("%d source(s)", len(m.s.inv.Sources)), fmt.Sprintf("%d warning(s)", len(m.s.inv.Warnings)+len(m.s.host.Warnings)+len(m.s.host.SocketWarnings)), "", "No security verdict is inferred from collection success."}
		case 1:
			lines = []string{"Choose a rule", "", "Press c to choose a chain. Use / to filter. Enter opens the complete original rule."}
		case 3:
			lines = []string{"Interface telemetry", "", "RX / TX measured separately. History contains up to one hour per interface.", "", "A traffic spike alone is not evidence of an attack."}
		case tabHistory:
			lines = []string{"Configuration history", "", "Snapshots are local files. Checksums detect corruption, not authenticity."}
		default:
			lines = []string{"No selected record"}
		}
	}
	wrapped := wrapPanel(lines, max(1, width-4))
	out := make([]cell, 0, len(wrapped))
	for i, line := range wrapped {
		tone := ""
		switch {
		case i == 0 || line == "MATCH" || line == "VERDICT" || line == "OWNERSHIP" || line == "COUNTERS":
			tone = "brand"
		case strings.HasPrefix(line, "Enter ·") || (m.s.tab == 1 && i == 1):
			tone = "muted"
		}
		out = append(out, cell{" " + line, tone})
	}
	return out
}

func (m *app) mainRows(g layout) ([]cell, string) {
	s := &m.s
	title := tabs[s.tab]
	if m.dialog != nil {
		return m.dialogRows(g), "Confirm staged deletion"
	}
	if m.commands != nil {
		return m.paletteRows(g), "Command palette"
	}
	if m.changePlan != nil || m.help {
		return m.readerWindow(g)
	}
	if m.builder != nil {
		return m.smartRows(g), m.builderTitle()
	}
	if m.draftView {
		return m.draftRows(g), fmt.Sprintf("DRAFT QUEUE · %d", len(m.drafts))
	}
	if s.detail {
		return m.readerWindow(g)
	}
	if s.tab == 0 {
		return m.dashboardWindow(g), "Overview"
	}
	if s.tab == 3 {
		return m.trafficRows(g), "Network activity"
	}
	if m.tableActive() {
		return m.tableRows(g)
	}
	if s.tab == tabConnections {
		return m.connectionRows(g)
	}
	if s.tab == tabDoctor {
		title = "Firewall Doctor"
		if s.byLevel {
			title += " · by level"
		}
	}
	rows := m.listRows()
	if len(rows) == 0 {
		msg := "No matching records."
		if s.filter == "" {
			switch s.tab {
			case tabChanges:
				msg = "No drafts · n New · Enter Queue"
			case tabHistory:
				msg = "No session history · r Refresh"
				if s.archive.active {
					msg = "No saved snapshots · a Save"
				}
			case tabEvents:
				msg = "No observations this session"
			case tabDoctor:
				msg = "No findings from available data"
			}
		}
		if s.loading {
			msg = "Collecting local inventory…"
		}
		return []cell{{" " + msg, "muted"}}, title
	}
	start := scrollStart(s.selected, len(rows), g.body-2)
	out := make([]cell, 0, g.body-2)
	for i := start; i < len(rows) && len(out) < g.body-2; i++ {
		line := rows[i]
		if s.tab == tabDoctor {
			// Long collector output belongs to the inspector / detail view.
			if cut := strings.Index(line, " — "); cut >= 0 {
				evidence := line[cut+len(" — "):]
				line = line[:cut]
				if source, _, ok := strings.Cut(evidence, ":"); ok && len(source) < 32 {
					line += " · " + source
				}
			}
		}
		tone, prefix := "", "  "
		if strings.HasPrefix(line, "[REVIEW]") || strings.HasPrefix(line, "[UNKNOWN]") || strings.HasPrefix(strings.TrimSpace(line), "!") {
			tone = "warning"
		}
		if i == s.selected {
			tone, prefix = "selected", "▸ "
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

func (m *app) focusLabel() string {
	if m.focusMode {
		return "[F4 Exit focus]"
	}
	return "[F4 Focus]"
}

func (m *app) renderBase() string {
	w := m.width
	g := m.layout()
	if !g.valid {
		return m.paint(fit("Wallux · enlarge terminal (38×12)", w), "brand")
	}
	s := &m.s
	brand := " WALLUX  /  Firewall workbench"
	status := "READ ONLY · " + m.status() + " "
	if m.managed {
		status = "EXPERIMENTAL MANAGE · " + m.status() + " "
	}
	brandWidth := w - lipgloss.Width(status)
	var header string
	if brandWidth < 14 {
		mode := "READ ONLY"
		if m.managed {
			mode = "EXPERIMENTAL MANAGE"
		}
		header = m.paint(fit(" WALLUX · "+mode, w), "brand")
	} else {
		header = m.paint(fit(brand, brandWidth), "brand") + m.paint(status, "muted")
	}
	metrics := fmt.Sprintf(" Observed: %d rules  ·  %d chains  ·  %d local sockets  ·  %d audit observations", len(s.inv.Rules), len(s.inv.Chains), len(s.host.Sockets), len(s.findings()))
	if !s.loading && (len(s.inv.Sources) == 0 || len(s.inv.Warnings) > 0) {
		metrics = fmt.Sprintf(" Partial inventory  ·  %d local sockets  ·  %d audit observations", len(s.host.Sockets), len(s.findings()))
	}
	if s.loading {
		metrics = " Collecting local inventory…"
	}
	if g.sidebar == 0 {
		metrics = fmt.Sprintf(" [%d/%d] %s  ·  %s", s.tab+1, len(tabs), tabs[s.tab], m.status())
		if m.focusMode {
			metrics += " · Focus mode"
		}
	}
	rows, title := m.mainRows(g)
	main := m.panel(m.paneTitle(paneMain, title), rows, g.main, g.body)
	if g.sidebar > 0 {
		side := m.panel(m.paneTitle(paneNav, "WORKBENCH"), m.nav(), g.sidebar, g.body)
		for i := range main {
			main[i] = side[i] + main[i]
		}
	}
	if g.inspector > 0 {
		inspector := m.inspector(g.inspector)
		if m.builder != nil {
			inspector = m.formInspector(g)
		}
		if m.changePlan != nil && (m.planStarting || m.recoveryID != "") {
			lines := []string{"Recovery service", "", "Starting…"}
			if m.recoveryID != "" {
				lines = []string{"Recovery service", "", m.recoverySummary(), "", "Verify the result from a separate session.", "", "wallux recovery status " + m.recoveryID}
			}
			inspector = textCells(lines, g.inspector-4)
		} else if m.draftView && m.builder == nil {
			lines := []string{"Session drafts", "Not applied or persisted."}
			if len(m.drafts) > 0 {
				d := m.drafts[m.draftIndex]
				lines = append(lines, "", d.summary(), d.target.Backend+" / "+d.target.Family+" / "+d.target.Table+" / "+d.target.Name)
			}
			inspector = textCells(lines, g.inspector-4)
		}
		if m.workspaceActive() {
			offset := max(0, min(m.inspectorOffset, max(0, len(inspector)-(g.body-2))))
			inspector = inspector[offset:]
		}
		right := m.panel(m.paneTitle(paneInspector, "INSPECTOR"), inspector, g.inspector, g.body)
		for i := range main {
			main[i] += right[i]
		}
	}
	filter := m.subtitle()
	if s.tab == 1 && s.filter != "" && !s.search && !s.chainPicker {
		filter += " · / " + s.filter
	}
	if s.demo {
		filter = "DEMO · " + filter
	}
	if s.search {
		filter = queryLine(filter, s.filter, w-1)
	}
	footer := " Tab Views  ↑↓ Move  / Search  Enter Details  t Theme  r Refresh  ? Help"
	if s.tab == 0 {
		footer = " Tab Views  ↑↓ Scroll  7 Doctor  t Theme  r Refresh  q Quit"
	}
	if s.tab == 3 {
		footer = " " + compareShortcut + "  ↑↓ Interface  w Window  p Pause  [ ] History  g Graph  u Units  Tab Views"
	}
	if s.tab == 1 {
		footer = m.ruleActionFooter()
		if m.draftNotice != "" && !s.search && !s.chainPicker && !s.detail {
			filter = m.draftNotice
		}
	}
	if s.tab == 2 {
		footer = " s Sort / click headers  ↑↓ Move  / Search  Enter Details  F6 Save"
	}
	if s.tab == tabConnections || s.tab == tabServices {
		footer = " / Search  s Sort  Enter Inspect  Ctrl+E JSON  Ctrl+S CSV"
		if !s.demo {
			footer = " p Pause/resume " + footer
		}
		if s.tab == tabServices {
			footer = " n Draft rule  f Related rules " + footer
		} else {
			footer = " f Same PID " + footer
		}
	}
	if s.tab == tabEvents || s.tab == tabDoctor || s.tab == tabHistory {
		footer = " / Search  Enter Inspect  Ctrl+E JSON  Ctrl+S CSV  r Refresh"
	}
	if s.tab == tabHistory && !s.demo {
		footer = m.archiveFooter()
	}
	if s.tab == tabDoctor {
		footer = " f Affected rules  s Sort  / Filter  Enter Inspect  Ctrl+E JSON  Ctrl+S CSV"
	}
	if s.tab == tabChanges {
		footer = " Enter Queue  n New  v Preview  Ctrl+Z Undo  Ctrl+Y Redo"
	}
	if s.tab == tabSettings {
		footer = " Enter Change  F6 Save  Ctrl+R Reset  ↑↓ Choose"
	}
	if s.chainPicker {
		footer = " ↑↓ Choose  Enter Select  Esc Cancel"
	}
	if s.search {
		footer = " Enter Apply  Esc Clear  Ctrl+U Clear input"
	}
	if s.detail {
		footer = " ↑↓ Scroll  Esc Back  ? Help  q Quit"
		if s.tab == tabTraffic {
			footer = " " + closeCompareShortcut + "  ↑↓ Scroll  PgUp/PgDn  ? Help"
		}
	}
	if s.tab == tabServices && !s.search {
		if s.detail {
			footer = " n Draft rule  f Related rules  ↑↓ Scroll  Esc Back"
		}
		if m.draftNotice != "" {
			filter = m.draftNotice
		}
	}
	if m.help {
		filter = "Scroll with ↑↓ or the mouse wheel · Home / End to jump"
		footer = " ↑↓ Scroll  PgUp/PgDn  Esc Close  q Quit"
	}
	if m.draftView {
		filter = "DRAFT QUEUE · SESSION ONLY · " + m.draftNotice
		footer = " v Preview  n New  e Edit  d Copy  x Remove  J/K Reorder  Ctrl+Z Undo  Ctrl+Y Redo  Esc Back"
	}
	if m.builder != nil {
		filter = "Draft only · Review before queuing"
		footer = " Tab Fields  Space/F5 Select  F2 Mode  F3 Presets  Enter Next/Queue  Esc Cancel"
		if m.builder.menu != nil {
			footer = " ↑↓ Choose  Enter Confirm  Esc Cancel"
		}
	}
	if m.changePlan != nil {
		filter = "CHANGE PREVIEW · NO FIREWALL CHANGES"
		footer = " ↑↓ Scroll  b NFT check  r Refresh  Esc Back"
		if s.demo {
			footer = " ↑↓ Scroll  r Refresh  Esc Back  ·  Demo preview"
		}
		if m.managed {
			footer = " a Review apply  b NFT check  r Refresh  Esc Back"
			filter = "EXPERIMENTAL MANAGE · EXPLICIT CONFIRMATION"
		}
		if !s.demo && m.recoveryID == "" {
			footer = " ↑↓ Scroll  r Refresh  Esc Back"
			if m.checkAvailable() {
				footer = " F3 JSON  b NFT check " + footer
			}
			if m.reviewAvailable() {
				footer = " a Review apply " + footer
			}
			if m.showSyntax {
				footer = " ↑↓ Scroll  F3 / Esc Return to plan"
			}
		}
		if m.planArmed {
			footer = " A Confirm ownership & start  Esc Cancel"
		}
		if m.planStarting {
			footer = " Starting independent service…"
		}
		if m.recoveryID != "" {
			footer = " ↑↓ Scroll  q Quit"
			if m.canDecide(true) {
				footer = " z Rollback  C Keep after access test  q Quit"
			}
			if m.recoveryStatus.Finished() {
				footer = " Esc Back and refresh  ↑↓ Scroll"
			}
		}
	}
	if m.dialog != nil {
		footer = " Tab Choose  Enter Confirm  Esc Cancel"
		filter = "REVIEW REQUIRED"
	}
	if m.commands != nil {
		footer = " Type to filter  ↑↓ Choose  Enter Open  Esc Close"
		filter = "COMMAND PALETTE"
	}
	bottom := " LOCAL ONLY  ·  No automatic firewall changes"
	if m.changePlan != nil && m.managed {
		switch {
		case m.planStarting:
			bottom = " Starting recovery service · verify status independently"
		case m.recoveryID != "":
			bottom = " Recovery · " + m.recoverySummary()
			filter = "TRANSACTION · " + m.recoveryID
		case m.planChecking:
			bottom = " Checking native transaction · no changes applied"
		case m.planPassed:
			bottom = " Backend check passed · no changes applied"
		}
	}
	if m.dialog == nil && m.commands == nil && m.builder == nil && !m.draftView && m.changePlan == nil && !m.help && !s.search && !s.detail {
		bottom = " " + m.focusLabel() + " ·" + m.paneStatus() + " · Ctrl+K Commands · F6 Save settings"
		if m.activePane() == paneNav {
			footer = " ↑↓ Choose view  Enter Open  F7 Next pane  Esc Workspace"
		}
		if m.activePane() == paneInspector {
			footer = " ↑↓ Scroll  PgUp/PgDn  Enter Full details  F7 Next pane  Esc Workspace"
		}
		if s.tab == 1 && !s.chainPicker && m.activePane() == paneMain {
			if len(m.marks) > 0 {
				bottom = " " + m.focusLabel() + " · [ / ] Jump to mark · Ctrl+U Clear marks ·" + m.paneStatus() + " · Ctrl+K Commands"
			}
			if key := m.pointer.hoverButton; key != "" && m.hintsOff {
				if reason := m.actionReason(key); reason != "" {
					bottom = " " + m.focusLabel() + " · " + reason
				}
			}
			if s.selected < 0 && s.rowCount() > 0 {
				filter += " · ↑↓ choose a rule"
			}
		}
		if m.settingsNotice != "" {
			bottom = " " + m.focusLabel() + " · " + m.settingsNotice
		}
	}
	return strings.Join(append([]string{header, m.paint(fit(metrics, w), "info"), m.paint(fit(" "+filter, w), "muted")}, append(main, m.shortcutBar(footer), m.paint(fit(bottom, w), "muted"))...), "\n")
}

func wrapWords(line string, width int) []string {
	var out []string
	current := ""
	for _, word := range strings.Fields(line) {
		if current != "" && lipgloss.Width(current+" "+word) > width {
			out = append(out, current)
			current = ""
		}
		if lipgloss.Width(word) > width {
			if current != "" {
				out = append(out, current)
				current = ""
			}
			for _, r := range word {
				if lipgloss.Width(current+string(r)) > width && current != "" {
					out = append(out, current)
					current = ""
				}
				if lipgloss.Width(string(r)) > width {
					r = '?'
				}
				current += string(r)
			}
		} else if current == "" {
			current = word
		} else {
			current += " " + word
		}
	}
	if current != "" || len(out) == 0 {
		out = append(out, current)
	}
	return out
}
func (s *state) ruleSummary() []string {
	rules := s.visibleRules()
	if s.selected < 0 || s.selected >= len(rules) {
		return nil
	}
	r := rules[s.selected]
	e := firewall.Explain(r)
	lines := []string{fmt.Sprintf("RULE #%d · %s", r.Position, e.Action), r.Family + " / " + r.Table + " / " + r.Chain, "", "MATCH"}
	lines = append(lines, e.Details...)
	if len(e.Details) == 0 {
		lines = append(lines, "No interpreted match")
	}
	lines = append(lines, "", "VERDICT", e.Meaning(), "", "OWNERSHIP", e.Owner)
	if e.Owner != "Unknown" {
		lines = append(lines, e.OwnerEvidence)
	}
	lines = append(lines, s.counterLines(r)...)
	return append(lines, "", "Enter · full rule")
}
