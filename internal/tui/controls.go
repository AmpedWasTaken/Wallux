package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// A control's frame has a single style on all four sides. Bold, reverse
// video and the label background stay inside the frame.
func frameTone(state string) string {
	switch state {
	case "selected", "pressed":
		return "focusBorder"
	case "hover", "rowhover":
		return "hoverBorder"
	default:
		return "border"
	}
}

func (m *app) framed(left, label, right, state string) string {
	edge := frameTone(state)
	tone := state
	switch state {
	case "selected":
		tone = "fieldFocus"
	case "hover":
		tone = "rowhover"
	}
	return m.paint(left, edge) + m.paint(label, tone) + m.paint(right, edge)
}

// Form rows use one leading cell for the keyboard cursor, including in
// compact mode. Paint only the control, leaving the trailing gutter alone.
func (m *app) paintField(text, state string, width int) string {
	runes := []rune(text)
	if len(runes) < 3 || lipgloss.Width(text) > width {
		return m.paint(fit(text, width), "")
	}
	last := len(runes) - 1
	return m.paint(string(runes[0]), "brand") +
		m.framed(string(runes[1]), string(runes[2:last]), string(runes[last]), state) +
		m.paint(strings.Repeat(" ", width-lipgloss.Width(text)), "")
}

// Only rows explicitly built as grids get styled dividers. Raw records
// and free-form text keep their literal contents and formatting.
func (m *app) paintGrid(text, tone string, search bool) string {
	if m.noColor {
		return text
	}
	edge := "border"
	if tone == "rowhover" || tone == "cursorhover" {
		edge = "gridHover"
	}
	paint := m.paint
	if search {
		paint = m.paintSearch
	}
	var out strings.Builder
	for {
		part, rest, found := strings.Cut(text, "│")
		if part != "" {
			out.WriteString(paint(part, tone))
		}
		if !found {
			break
		}
		out.WriteString(m.paint("│", edge))
		text = rest
	}
	return out.String()
}

func gridCell(text, tone string) cell { return cell{text, "grid:" + tone} }

// Action groups are separated by two spaces. Highlight the shortcut
// without changing the displayed text or the mouse coordinates.
func (m *app) shortcutBar(text string) string {
	// Show only whole action groups, reserving the last two cells for a
	// continuation marker. Clickable Rules groups already fit by construction.
	if lipgloss.Width(text) > m.width && strings.Contains(text, "  ") {
		var shown []string
		for _, part := range strings.Split(strings.TrimSpace(text), "  ") {
			if lipgloss.Width(strings.Join(append(shown, part), "  "))+3 > m.width {
				break
			}
			shown = append(shown, part)
		}
		if len(shown) > 0 {
			text = " " + strings.Join(shown, "  ") + "  …"
		}
	}
	line := fit(text, m.width)
	if m.noColor || !strings.Contains(text, "  ") {
		return m.paint(line, "muted")
	}
	var out strings.Builder
	groups := strings.Split(strings.TrimSpace(line), "  ")
	out.WriteString(m.paint(" ", ""))
	for i, group := range groups {
		if i > 0 {
			out.WriteString(m.paint("  ", ""))
		}
		key, action, ok := strings.Cut(group, " ")
		out.WriteString(m.paint(key, "brand"))
		if ok {
			out.WriteString(m.paint(" "+action, "muted"))
		}
	}
	padding := m.width - 1 - lipgloss.Width(strings.TrimSpace(line))
	if padding > 0 {
		out.WriteString(m.paint(strings.Repeat(" ", padding), ""))
	}
	return out.String()
}
