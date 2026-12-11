package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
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
	p := palettes[m.theme%len(palettes)]
	style := lipgloss.NewStyle()
	if p.name == "transparent" {
		// Deliberately never set a background: the terminal owns opacity/blur.
		style = style.Foreground(lipgloss.AdaptiveColor{Light: "#292929", Dark: "#ededed"})
		switch tone {
		case "brand", "rx":
			style = style.Bold(true)
		case "activeTab":
			style = style.Bold(true).Underline(true)
		case "cursor":
			style = style.Bold(true)
		case "cursorhover", "rowhover":
			style = style.Underline(true).Bold(tone == "cursorhover")
		case "disabled":
			style = style.Faint(true)
		case "pressed", "selected":
			style = style.Reverse(true).Bold(true)
		case "hover":
			style = style.Underline(true).Foreground(lipgloss.AdaptiveColor{Light: "#0055aa", Dark: "#83b9ff"})
		case "muted", "border", "tx", "caption":
			style = style.Foreground(lipgloss.AdaptiveColor{Light: "#666666", Dark: "#aaaaaa"})
		case "warning", "error", "success":
			style = style.Bold(true)
		}
		return style.Render(v)
	}
	if p.name == "mono" {
		switch tone {
		case "brand", "warning", "error", "success", "info", "rx":
			style = style.Bold(true)
		case "activeTab":
			style = style.Bold(true).Underline(true)
		case "cursor":
			style = style.Bold(true)
		case "cursorhover", "rowhover":
			style = style.Underline(true).Bold(tone == "cursorhover")
		case "disabled":
			style = style.Faint(true)
		case "pressed", "selected":
			style = style.Reverse(true).Bold(true)
		case "hover":
			style = style.Underline(true)
		case "muted", "border", "tx", "caption":
			style = style.Faint(true)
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
	case "activeTab":
		style = style.Bold(true).Underline(true)
	case "cursor":
		style = style.Bold(true)
	case "cursorhover", "rowhover":
		style = style.Background(lipgloss.Color(p.surface)).Bold(tone == "cursorhover")
	case "disabled":
		style = style.Foreground(lipgloss.Color(p.muted))
	case "pressed", "selected":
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
	return style.Render(v)
}
