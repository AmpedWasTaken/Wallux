package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type palette struct {
	name, text, muted, border, accent, warning, selected, hover string
}

var palettes = []palette{
	{name:"mono"},
	{name:"dracula",text:"#F8F8F2",muted:"#A5ACCA",border:"#6272A4",accent:"#BD93F9",warning:"#FFB86C",selected:"#44475A",hover:"#343746"},
	{name:"catppuccin",text:"#CDD6F4",muted:"#A6ADC8",border:"#585B70",accent:"#CBA6F7",warning:"#FAB387",selected:"#45475A",hover:"#313244"},
}

func themeIndex(name string) int {
	for i,p:=range palettes {if strings.EqualFold(name,p.name){return i}}
	return 0
}

func (m *app) paint(v,tone string) string {
	if m.noColor {return v}
	p:=palettes[m.theme%len(palettes)]
	style:=lipgloss.NewStyle()
	if p.name=="mono" {
		switch tone {
		case "brand","warning","info":style=style.Bold(true)
		case "selected":style=style.Reverse(true).Bold(true)
		case "hover":style=style.Underline(true)
		case "muted","border","tx":style=style.Faint(true)
		}
		return style.Render(v)
	}
	style=style.Foreground(lipgloss.Color(p.text))
	switch tone {
	case "brand","info","rx":style=style.Foreground(lipgloss.Color(p.accent)).Bold(true)
	case "warning":style=style.Foreground(lipgloss.Color(p.warning)).Bold(true)
	case "selected":style=style.Background(lipgloss.Color(p.selected)).Bold(true)
	case "hover":style=style.Background(lipgloss.Color(p.hover))
	case "border":style=style.Foreground(lipgloss.Color(p.border))
	case "muted","tx":style=style.Foreground(lipgloss.Color(p.muted))
	}
	return style.Render(v)
}
