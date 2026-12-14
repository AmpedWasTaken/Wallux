package tui

import (
	"charm.land/lipgloss/v2/compat"
	"strings"

	"charm.land/lipgloss/v2"
)

type palette struct {
	name, background, text, primary, secondary, muted, border, surface, accent, success, warning, error string
}

var palettes = []palette{
	{name: "minimal", background: "#0a0a0a", text: "#ededed", primary: "#ffffff", secondary: "#a3a3a3", muted: "#555555", border: "#595959", surface: "#1a1a1a", accent: "#0070f3", success: "#00c853", warning: "#f5a623", error: "#ee0000"},
	{name: "dracula", background: "#282A36", text: "#F8F8F2", primary: "#FFFFFF", secondary: "#A5ACCA", muted: "#7782A6", border: "#6272A4", surface: "#44475A", accent: "#BD93F9", success: "#50FA7B", warning: "#FFB86C", error: "#FF5555"},
	{name: "catppuccin", background: "#1E1E2E", text: "#CDD6F4", primary: "#FFFFFF", secondary: "#A6ADC8", muted: "#7F849C", border: "#585B70", surface: "#313244", accent: "#89B4FA", success: "#A6E3A1", warning: "#FAB387", error: "#F38BA8"},
	{name: "mono"},
	{name: "transparent"},
	{name: "light", background: "#fafafa", text: "#242424", primary: "#101010", secondary: "#555555", muted: "#737373", border: "#959595", surface: "#e5e5e5", accent: "#0055aa", success: "#08752e", warning: "#925000", error: "#b00020"},
}

func themeIndex(name string) int {
	for i, p := range palettes {
		if strings.EqualFold(name, p.name) {
			return i
		}
	}
	return 0
}

func (m *app) paint(v, tone string) string {
	if m.noColor {
		return v
	}
	match := strings.HasSuffix(tone, "+match")
	tone = strings.TrimSuffix(tone, "+match")
	p := palettes[m.theme%len(palettes)]
	style := lipgloss.NewStyle()
	if m.dimmed {
		if p.name == "mono" || p.name == "transparent" {
			return style.Faint(true).Render(v)
		}
		return style.Foreground(lipgloss.Color(p.muted)).Background(lipgloss.Color(p.background)).Render(v)
	}
	if p.name == "transparent" {
		// Deliberately never set a background: the terminal owns opacity/blur.
		style = style.Foreground(compat.AdaptiveColor{Light: lipgloss.Color("#292929"), Dark: lipgloss.Color("#ededed")})
		switch tone {
		case "brand", "rx":
			style = style.Bold(true)
		case "activeTab":
			style = style.Bold(true).Underline(true)
		case "cursor", "fieldFocus":
			style = style.Bold(true)
		case "cursorhover", "rowhover":
			style = style.Underline(true).Bold(tone == "cursorhover")
		case "disabled":
			style = style.Faint(true)
		case "pressed", "selected":
			style = style.Reverse(true).Bold(true)
		case "hover":
			style = style.Underline(true).Foreground(compat.AdaptiveColor{Light: lipgloss.Color("#0055aa"), Dark: lipgloss.Color("#83b9ff")})
		case "muted", "border", "gridHover", "tx", "caption":
			style = style.Foreground(compat.AdaptiveColor{Light: lipgloss.Color("#666666"), Dark: lipgloss.Color("#aaaaaa")})
		case "warning", "error", "success":
			style = style.Bold(true)
		}
		if match {
			style = style.Bold(true).Underline(true)
		}
		return style.Render(v)
	}
	if p.name == "mono" {
		switch tone {
		case "brand", "warning", "error", "success", "info", "rx":
			style = style.Bold(true)
		case "activeTab":
			style = style.Bold(true).Underline(true)
		case "cursor", "fieldFocus":
			style = style.Bold(true)
		case "cursorhover", "rowhover":
			style = style.Underline(true).Bold(tone == "cursorhover")
		case "disabled":
			style = style.Faint(true)
		case "pressed", "selected":
			style = style.Reverse(true).Bold(true)
		case "hover":
			style = style.Underline(true)
		case "muted", "border", "gridHover", "tx", "caption":
			style = style.Faint(true)
		}
		if match {
			style = style.Bold(true).Underline(true)
		}
		return style.Render(v)
	}
	style = style.Foreground(lipgloss.Color(p.text)).Background(lipgloss.Color(p.background))
	switch tone {
	case "brand", "rx":
		style = style.Foreground(lipgloss.Color(p.primary)).Bold(true)
	case "info":
		style = style.Foreground(lipgloss.Color(p.text))
	case "warning":
		style = style.Foreground(lipgloss.Color(p.warning))
	case "error":
		style = style.Foreground(lipgloss.Color(p.error)).Bold(true)
	case "success":
		style = style.Foreground(lipgloss.Color(p.success))
	case "activeTab", "fieldFocus", "selected":
		style = style.Background(lipgloss.Color(p.surface)).Foreground(lipgloss.Color(p.primary)).Bold(true)
	case "focusBorder":
		style = style.Foreground(lipgloss.Color(p.primary))
	case "hoverBorder":
		style = style.Foreground(lipgloss.Color(p.secondary))
	case "gridHover":
		style = style.Foreground(lipgloss.Color(p.border)).Background(lipgloss.Color(p.surface))
	case "cursor":
		style = style.Bold(true)
	case "cursorhover", "rowhover":
		style = style.Background(lipgloss.Color(p.surface)).Bold(tone == "cursorhover")
	case "disabled":
		style = style.Foreground(lipgloss.Color(p.muted))
	case "pressed":
		style = style.Foreground(lipgloss.Color(p.primary)).Reverse(true).Bold(true)
	case "hover":
		style = style.Background(lipgloss.Color(p.surface)).Underline(true)
	case "border":
		style = style.Foreground(lipgloss.Color(p.border))
	case "muted", "tx":
		style = style.Foreground(lipgloss.Color(p.secondary))
	case "caption":
		style = style.Foreground(lipgloss.Color(p.muted))
	case "surface":
		style = style.Background(lipgloss.Color(p.surface))
	}
	if match {
		style = style.Bold(true).Underline(true)
	}
	return style.Render(v)
}

func (m *app) paintSearch(value, tone string) string {
	q := []rune(m.s.filter)
	if len(q) == 0 || m.noColor {
		return m.paint(value, tone)
	}
	r := []rune(value)
	var out strings.Builder
	start := 0
	for i := 0; i+len(q) <= len(r); {
		if strings.EqualFold(string(r[i:i+len(q)]), string(q)) {
			out.WriteString(m.paint(string(r[start:i]), tone))
			out.WriteString(m.paint(string(r[i:i+len(q)]), tone+"+match"))
			i += len(q)
			start = i
		} else {
			i++
		}
	}
	out.WriteString(m.paint(string(r[start:]), tone))
	return out.String()
}
