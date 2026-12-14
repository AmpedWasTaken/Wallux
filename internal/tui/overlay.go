package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

// The same geometry produces the composited layer and translates pointer
// coordinates to the local control. The underlying workbench cannot receive
// pointer events while a modal is open.
type modalSpec struct {
	id, title string
	x, y      int
	g         layout
}

func (m *app) modal() (modalSpec, bool) {
	if m.width < 38 || m.height < 12 {
		return modalSpec{}, false
	}
	p := modalSpec{}
	w, h := min(76, m.width), min(20, m.height-5)
	switch {
	case m.dialog != nil:
		p.id, p.title = "confirmation", "Confirm staged deletion"
		h = min(12, m.height-5)
	case m.commands != nil:
		p.id, p.title = "palette", "Command palette"
		if m.commands.contextual {
			p.title = "Rule actions"
			if m.s.tab == tabServices {
				p.title = "Service actions"
			}
			h = min(h, 9)
		}
		if count := len(m.paletteMatches()); count > 0 {
			p.title += fmt.Sprintf(" · %d/%d", m.commands.selected+1, count)
		}
	case m.builder != nil && m.builder.menu != nil:
		p.id, p.title = "dropdown", "SELECT · Enter / Esc"
		h = min(h, max(7, len(m.builder.menu.all)+4))
	default:
		return p, false
	}
	p.x = (m.width - w) / 2
	p.y = 3 + (m.height-5-h)/2
	p.g = layout{valid: true, main: w, body: h}
	return p, true
}
func (m *app) modalRows(p modalSpec) []cell {
	switch p.id {
	case "confirmation":
		return m.dialogRows(p.g)
	case "palette":
		return m.paletteRows(p.g)
	default:
		return m.builder.menu.rows(p.g)
	}
}
func (m *app) modalLayer(p modalSpec) *lipgloss.Layer {
	content := strings.Join(m.panel(p.title, m.modalRows(p), p.g.main, p.g.body), "\n")
	return lipgloss.NewLayer(content).ID(p.id).X(p.x).Y(p.y).Z(10)
}
func (m *app) render() string {
	p, ok := m.modal()
	if !ok {
		return m.tooltip(m.renderBase())
	}
	// A shallow copy avoids mutating live state while rendering the background.
	base := *m
	base.dimmed = true
	base.dialog, base.commands = nil, nil
	base.pointer = pointerState{}
	if base.builder != nil {
		b := *base.builder
		b.menu = nil
		base.builder = &b
	}
	frame := base.renderBase()
	lines := strings.Split(frame, "\n")
	if len(lines) == m.height {
		footer := " Type to filter  ↑↓ Choose  Enter Select  Esc Cancel"
		if p.id == "confirmation" {
			footer = " Tab Choose  Enter Confirm  Esc Cancel"
		}
		if p.id == "palette" {
			footer = " Type to filter  ↑↓ Choose  Enter Open  Esc Close"
		}
		lines[len(lines)-2] = m.shortcutBar(footer)
		lines[len(lines)-1] = m.paint(fit(" MODAL · Background controls inactive", m.width), "muted")
		frame = strings.Join(lines, "\n")
	}
	return lipgloss.NewCompositor(lipgloss.NewLayer(frame).ID("workbench").Z(0), m.modalLayer(p)).Render()
}
func (m *app) modalHeight() int {
	if p, ok := m.modal(); ok {
		return p.g.body
	}
	return m.layout().body
}
func (m *app) modalPointer(v pointerEvent) bool {
	p, ok := m.modal()
	if !ok {
		return false
	}
	hit := lipgloss.NewCompositor(m.modalLayer(p)).Hit(v.X, v.Y)
	if hit.ID() != p.id {
		return true
	}
	v.X -= p.x
	v.Y += 3 - p.y
	switch p.id {
	case "confirmation":
		m.dialogMouse(v, p.g)
	case "palette":
		m.paletteMouse(v, p.g)
	default:
		m.builder.menuMouse(v, p.g)
	}
	return true
}
