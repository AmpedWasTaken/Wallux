package tui

import (
	"fmt"
	"github.com/charmbracelet/lipgloss"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// Rows and hit testing share the same model. Each control occupies one terminal row.
const (
	formMode      = 10
	formPreset    = 11
	formInterface = 12
	formCancel    = 13
	formLocal     = 14
	formPosition  = 15
	noHover       = -99
)

type formRow struct {
	id   int
	cell cell
}

func (m *app) syncBuilderInterfaces() {
	b := m.builder
	if b == nil {
		return
	}
	seen := map[string]bool{}
	for _, v := range m.s.host.Interfaces {
		if v.Name != "" {
			seen[v.Name] = true
		}
	}
	b.interfaces = []string{""}
	for v := range seen {
		b.interfaces = append(b.interfaces, v)
	}
	sort.Strings(b.interfaces[1:])
}

func (b *builder) cycleInterface(delta int) {
	if len(b.interfaces) == 0 {
		return
	}
	i := 0
	for j, v := range b.interfaces {
		if v == b.draft.iface {
			i = j
			break
		}
	}
	b.draft.iface = b.interfaces[(i+delta+len(b.interfaces))%len(b.interfaces)]
}

func (b *builder) formRows() []formRow {
	if len(b.chains) == 0 {
		return []formRow{{noHover, cell{" No supported target chain. Refresh inventory.", "warning"}}, {formCancel, cell{" [ Cancel ]", "muted"}}}
	}
	if b.step == -1 {
		out := []formRow{{noHover, cell{" Choose a service preset", "brand"}}}
		for i, p := range presets {
			tone, prefix := "", "  "
			if i == b.preset {
				tone, prefix = "selected", "▸ "
			}
			if b.hover == 100+i && i != b.preset {
				tone, prefix = "hover", "· "
			}
			out = append(out, formRow{100 + i, cell{prefix + p.name + "  " + p.port, tone}})
		}
		return append(out, formRow{formCancel, cell{" [ Cancel ]", "muted"}})
	}
	d := b.draft
	mode := "Basic"
	if b.advanced {
		mode = "Advanced"
	}
	peerLabel := "Source CIDR"
	if direction(d.target) == "output" {
		peerLabel = "Destination CIDR"
	}
	value := func(s string) string {
		if s == "" {
			return "(required)"
		}
		return s
	}
	rows := []formRow{
		{formMode, cell{" Mode       [ " + mode + " ]  ↔", "brand"}},
		{formPreset, cell{" Presets    [ Choose service… ]", "info"}},
		{0, cell{" Target     ‹ " + d.target.Family + " / " + d.target.Name + " ›", ""}},
		{1, cell{" Action     ‹ " + d.action + " ›", ""}},
		{2, cell{" Protocol   ‹ " + strings.ToUpper(d.protocol) + " ›", ""}},
		{3, cell{" Port       " + value(b.inputValue(3, d.port)), ""}},
		{4, cell{" " + peerLabel + "  " + value(b.inputValue(4, d.peer)), ""}},
	}
	if b.advanced {
		iface := d.iface
		if iface == "" {
			iface = "Any"
		}
		rows = append(rows, formRow{formInterface, cell{" Interface  ‹ " + iface + " ›", ""}})
		localLabel := "Local destination CIDR"
		if direction(d.target) == "output" {
			localLabel = "Local source CIDR"
		}
		rows = append(rows, formRow{formLocal, cell{" " + localLabel + "  " + b.inputValue(formLocal, d.local), " "}})
		if d.kind != "replace" {
			rows = append(rows, formRow{formPosition, cell{" Insert position  " + b.inputValue(formPosition, d.positionInput), " "}})
		}
		rows = append(rows, formRow{noHover, cell{" Backend    " + d.target.Backend + " / " + d.target.Table, "muted"}})
	}
	if !b.advanced && (d.local != "" || d.positionInput != "") {
		rows = append(rows, formRow{noHover, cell{" Advanced restrictions retained (F2 to edit)", "info"}})
	}
	if !b.advanced && d.iface != "" {
		rows = append(rows, formRow{noHover, cell{" Interface restriction: " + d.iface + " (F2 to edit)", "info"}})
	}
	review := "Review change"
	if b.step == 5 {
		review = "Queue change"
	}
	rows = append(rows, formRow{5, cell{" " + review, "brand"}}, formRow{formCancel, cell{" Cancel", "muted"}})
	if b.step == 5 {
		rows = append(rows, formRow{noHover, cell{" DRAFT ONLY — NOT APPLIED", "warning"}}, formRow{noHover, cell{" " + d.summary(), "info"}})
	}
	if err := d.validate(); err != nil {
		rows = append(rows, formRow{noHover, cell{" ! " + err.Error(), "warning"}})
	} else {
		rows = append(rows, formRow{noHover, cell{" ✓ Input valid · effect not verified", "info"}})
	}
	if b.err != "" {
		rows = append(rows, formRow{noHover, cell{" ! " + b.err, "warning"}})
	}
	for i := range rows {
		if rows[i].id == noHover {
			continue
		}
		if rows[i].id == b.step {
			rows[i].cell.tone = "selected"
			rows[i].cell.text = "▸" + strings.TrimPrefix(rows[i].cell.text, " ")
		} else if rows[i].id == b.hover {
			rows[i].cell.tone = "hover"
			rows[i].cell.text = "·" + strings.TrimPrefix(rows[i].cell.text, " ")
		}
	}
	return rows
}

func (b *builder) formWindow(g layout) ([]formRow, int) {
	rows := b.controlRows(g)
	focus := 0
	for i, r := range rows {
		if (b.step == -1 && r.id == 100+b.preset) || (b.step >= 0 && r.id == b.step) {
			focus = i
			break
		}
	}
	visible := max(1, g.body-2)
	end := focus
	for end+1 < len(rows) && rows[end+1].id == rows[focus].id {
		end++
	}
	start := scrollStart(end, len(rows), visible)
	if end-focus+1 <= visible {
		start = min(start, focus)
	}
	if b.step == 5 {
		start = max(start, min(len(rows)-visible, focus))
	}
	start = max(0, min(start+b.offset, max(0, len(rows)-visible)))
	return rows, start
}

func (m *app) smartRows(g layout) []cell {
	if m.builder.menu != nil {
		return m.builder.menu.rows(g)
	}
	rows, start := m.builder.formWindow(g)
	out := []cell{}
	for i := start; i < len(rows) && len(out) < g.body-2; i++ {
		out = append(out, rows[i].cell)
	}
	if len(out) < g.body-2 && g.inspector == 0 {
		out = append(out, textCells(m.builder.previewLines(), g.main-4)...)
		out = append(out, textCells(m.builder.contextHelp(), g.main-4)...)
	}
	return out
}

func (b *builder) contextHelp() []string {
	id := b.hover
	if id == noHover {
		id = b.step
	}
	if id >= 100 && id < 100+len(presets) {
		p := presets[id-100]
		return []string{p.name, p.description, "Explicit target and peer review required."}
	}
	switch id {
	case formMode:
		return []string{"Basic / Advanced", "Advanced exposes interface selection and backend metadata. Switching modes retains your draft."}
	case formPreset:
		return []string{"Service presets", "Pre-fill common protocol and port choices; no rule is applied."}
	case formInterface:
		return []string{"Network interface", "Optional local interface restriction. Input matches incoming interface; output matches outgoing interface. Any leaves this unspecified."}
	case formLocal:
		return []string{"Local endpoint", "Optional second address match: destination for INPUT, source for OUTPUT. Leave empty for any. Same family as peer CIDR."}
	case formPosition:
		return []string{"Insertion position", "One-based position in the proposed chain. Empty appends. Backend check currently supports append only."}
	case formCancel:
		return []string{"Cancel", "Discard this editor's changes. Previously queued drafts stay unchanged."}
	case 5:
		return []string{"Review and queue", "Only a session draft is queued. No firewall change, insertion position or reachability is verified."}
	}
	copy := *b
	if id >= -1 && id <= 5 {
		copy.step = id
	}
	return copy.helpLines()
}

func (m *app) builderMouse(v tea.MouseMsg, g layout) {
	b := m.builder
	if b.menu != nil {
		b.menuMouse(v, g)
		return
	}
	if v.Button == tea.MouseButtonWheelUp {
		b.offset--
		return
	}
	if v.Button == tea.MouseButtonWheelDown {
		b.offset++
		return
	}
	rows, start := b.formWindow(g)
	index := start + v.Y - 4
	id := noHover
	if v.X > g.sidebar && v.X < g.sidebar+g.main-1 && v.Y >= 4 && v.Y < 4+g.body-2 && index >= 0 && index < len(rows) && v.X-g.sidebar-1 < lipgloss.Width(rows[index].cell.text) {
		id = rows[index].id
	}
	b.hover = id
	if v.Action != tea.MouseActionPress || v.Button != tea.MouseButtonLeft || id == noHover {
		return
	}
	if id == formCancel {
		m.builder = nil
		return
	}
	if id >= 100 && id < 100+len(presets) {
		b.preset = id - 100
		b.key(tea.KeyMsg{Type: tea.KeyEnter})
		b.offset = 0
		return
	}
	switch id {
	case formMode:
		b.advanced = !b.advanced
		if b.step == formInterface || b.step == formLocal || b.step == formPosition {
			b.step = 4
		}
	case formPreset:
		b.step = -1
	case formInterface:
		if b.step == formInterface {
			b.openSelect()
		}
		b.step = formInterface
	case 5:
		if b.step == 5 {
			m.queueDraft()
			return
		}
		if err := b.draft.validate(); err != nil {
			b.err = err.Error()
			return
		}
		b.step = 5
	default:
		if id == b.step && id <= 2 {
			b.openSelect()
		}
		if id != b.step {
			b.input.active = false
		}
		b.step = id
	}
	b.offset = 0
}

func (m *app) smartKey(v tea.KeyMsg) {
	b := m.builder
	b.hover = noHover
	k := v.String()
	if b.menu != nil {
		b.menuKey(v, m.layout().body)
		return
	}
	if k == " " || k == "f5" {
		if b.openSelect() {
			return
		}
	}
	if b.step == 3 || b.step == 4 || b.step == formLocal || b.step == formPosition {
		field, allowed := &b.draft.port, "0123456789-"
		if b.step == 4 {
			field, allowed = &b.draft.peer, "0123456789abcdefABCDEF.:/"
		}
		if b.step == formLocal {
			field, allowed = &b.draft.local, "0123456789abcdefABCDEF.:/"
		}
		if b.step == formPosition {
			field, allowed = &b.draft.positionInput, "0123456789"
		}
		if b.input.edit(b.step, field, v, allowed) {
			b.err = ""
			return
		}
	}
	if k == "f2" {
		b.advanced = !b.advanced
		if b.step == formInterface || b.step == formLocal || b.step == formPosition {
			b.step = 4
		}
		return
	}
	if k == "f3" {
		b.step = -1
		b.offset = 0
		return
	}
	if k == "pgup" {
		b.offset -= max(1, m.height-8)
		return
	}
	if k == "pgdown" {
		b.offset += max(1, m.height-8)
		return
	}
	if b.step == formLocal || b.step == formPosition {
		switch k {
		case "esc":
			m.builder = nil
		case "shift+tab":
			if b.step == formPosition {
				b.step = formLocal
			} else {
				b.step = formInterface
			}
		case "tab", "enter":
			if b.step == formLocal && b.draft.kind != "replace" {
				b.step = formPosition
			} else {
				if err := b.draft.validate(); err != nil {
					b.err = err.Error()
					return
				}
				b.step = 5
			}
		}
		b.offset = 0
		b.input.active = false
		return
	}
	if b.step == formInterface {
		switch k {
		case "esc":
			m.builder = nil
		case "left", "up":
			b.cycleInterface(-1)
		case "right", "down":
			b.cycleInterface(1)
		case "shift+tab":
			b.step = 4
		case "tab", "enter":
			b.step = formLocal
		}
		b.offset = 0
		return
	}
	if k == "shift+tab" && b.step == 5 && b.advanced {
		b.step = formPosition
		if b.draft.kind == "replace" {
			b.step = formLocal
		}
		b.offset = 0
		return
	}
	if k == "enter" && b.step == 5 {
		m.queueDraft()
		return
	}
	old := b.step
	if !b.key(v) {
		m.builder = nil
		return
	}
	if old == 4 && b.step == 5 && b.advanced {
		b.step = formInterface
	}
	if old != b.step {
		b.input.active = false
		b.offset = 0
	}
}

func (m *app) interfaceAvailable(name string) bool {
	if name == "" {
		return true
	}
	for _, v := range m.s.host.Interfaces {
		if v.Name == name {
			return true
		}
	}
	return false
}

func (m *app) builderTitle() string {
	if m.builder.menu != nil {
		return "SELECT · Enter / Esc"
	}
	if m.builder.step == -1 {
		return "QUICK SETUP"
	}
	if m.builder.step == 5 {
		return "REVIEW · NOT APPLIED"
	}
	title := "NEW RULE"
	if m.builder.draft.kind == "replace" {
		title = fmt.Sprintf("EDIT RULE #%d", m.builder.draft.existing.Position)
	}
	return fmt.Sprintf("%s · %s", title, map[bool]string{true: "ADVANCED", false: "BASIC"}[m.builder.advanced])
}
