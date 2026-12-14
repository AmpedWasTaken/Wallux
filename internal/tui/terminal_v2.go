package tui

import (
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
)

// The renderer owns the declarative terminal state. Pointer events normalize
// the four v2 event variants once, so existing controls share one hit-test path.
type pointerAction uint8

const (
	pointerActionPress pointerAction = iota
	pointerActionRelease
	pointerActionMotion
	pointerActionWheel
)

type pointerEvent struct {
	X, Y   int
	Button tea.MouseButton
	Action pointerAction
}

func normalizePointer(v tea.MouseMsg) pointerEvent {
	m := v.Mouse()
	p := pointerEvent{X: m.X, Y: m.Y, Button: m.Button}
	switch v.(type) {
	case tea.MouseReleaseMsg:
		p.Action = pointerActionRelease
	case tea.MouseMotionMsg:
		p.Action = pointerActionMotion
	case tea.MouseWheelMsg:
		p.Action = pointerActionWheel
	default:
		p.Action = pointerActionPress
	}
	return p
}
func (m *app) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	if !m.mouseOff {
		v.MouseMode = tea.MouseModeAllMotion
	}
	v.ReportFocus = true
	m.nativeCursor(&v)
	return v
}

// Paste is a data event, never a shortcut or command. Invalid pasted content
// is rejected as a whole; no pasted text can confirm a live transaction.
func (m *app) paste(text string) {
	m.clearPointer()
	if len(text) > 512 {
		return
	}
	for _, r := range text {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf) {
			return
		}
	}
	if m.dialog != nil || m.changePlan != nil || m.help {
		return
	}
	if m.commands != nil {
		if len([]rune(m.commands.query+text)) <= 80 {
			m.commands.query += text
			m.commands.selected = 0
		}
		return
	}
	if b := m.builder; b != nil {
		if b.menu != nil {
			b.menu.filter(b.menu.query + text)
			return
		}
		var field *string
		allowed := "0123456789abcdefABCDEF.:/"
		switch b.step {
		case 3:
			field = &b.draft.port
			allowed = "0123456789-"
		case 4:
			field = &b.draft.peer
		case formLocal:
			field = &b.draft.local
		case formPosition:
			field = &b.draft.positionInput
			allowed = "0123456789"
		default:
			return
		}
		for _, r := range text {
			if !strings.ContainsRune(allowed, r) {
				b.err = "Invalid pasted characters"
				return
			}
		}
		if len(*field)+len(text) > 64 {
			return
		}
		c := &b.input
		if !c.active || c.field != b.step {
			c.field, c.pos, c.active = b.step, len(*field), true
		}
		c.pos = max(0, min(c.pos, len(*field)))
		*field = (*field)[:c.pos] + text + (*field)[c.pos:]
		c.pos += len(text)
		b.err = ""
		return
	}
	if m.s.search && len([]rune(m.s.filter+text)) <= 128 {
		ref, ok := m.cursorRef()
		m.s.filter += text
		if m.s.tab == 1 {
			m.restoreCursor(ref, ok)
		} else {
			m.s.selected = 0
		}
	}
}

// The virtual caret is placed by the same layout as the field. Turn it into
// a terminal cursor only when the expected input line is actually visible.
func (m *app) nativeCursor(v *tea.View) {
	if m.dialog != nil || m.changePlan != nil || m.help {
		return
	}
	lines := strings.Split(v.Content, "\n")
	row := -1
	switch {
	case m.commands != nil:
		if p, ok := m.modal(); ok {
			row = p.y + 1
		}
	case m.builder != nil && m.builder.menu != nil:
		if p, ok := m.modal(); ok {
			row = p.y + 2
		}
	case m.builder != nil && m.builder.menu == nil:
		b := m.builder
		if b.step != 3 && b.step != 4 && b.step != formLocal && b.step != formPosition {
			return
		}
		// Only inspect the main form rows, not text in the inspector.
		g := m.layout()
		for i := 4; i < min(len(lines), 4+g.body-2); i++ {
			if strings.Contains(ansi.Strip(lines[i]), "▏") {
				row = i
				break
			}
		}
	case m.s.search:
		row = 2
	}
	if row < 0 || row >= len(lines) {
		return
	}
	plain := ansi.Strip(lines[row])
	at := strings.LastIndex(plain, "▏")
	if at < 0 {
		return
	}
	x := lipgloss.Width(plain[:at])
	if x >= m.width {
		return
	}
	v.Cursor = tea.NewCursor(x, row)
	v.Cursor.Blink = false
	// Preserve the deterministic virtual caret for documentation captures,
	// but do not draw a second caret in the actual terminal frame.
	index := strings.LastIndex(lines[row], "▏")
	if index >= 0 {
		lines[row] = lines[row][:index] + " " + lines[row][index+len("▏"):]
	}
	v.Content = strings.Join(lines, "\n")
}

// Keep the end of long queries and the caret visible in terminal cells.
func queryLine(prefix, query string, width int) string {
	available := max(1, width-lipgloss.Width(prefix)-1)
	if n := lipgloss.Width(query); n > available {
		for n > available-1 && len(query) > 0 {
			cluster, w := ansi.FirstGraphemeCluster(query, ansi.GraphemeWidth)
			query = query[len(cluster):]
			n -= w
		}
		query = "…" + query
	}
	return prefix + query + "▏"
}
