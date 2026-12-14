package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

// Form controls share their rendered row IDs with mouse hit testing.
// Short terminals keep the compact single-row controls.
func (b *builder) controlRows(g layout) []formRow {
	base := b.formRows()
	width := min(52, max(8, g.main-6))
	tall := g.body >= 27 && g.main >= 45 && !b.advanced
	out := make([]formRow, 0, len(base)*3)
	for _, r := range base {
		if r.id == noHover {
			out = append(out, r)
			continue
		}
		label := strings.TrimSpace(r.cell.text)
		label = strings.TrimPrefix(strings.TrimPrefix(label, "▸"), "·")
		label = strings.TrimSpace(label)
		prefix := " "
		if r.cell.tone == "selected" {
			prefix = "▸"
		}
		// Form labels and values remain visible in compact mode. Every
		// actionable row has an explicit border and a stable hit target.
		tone := r.cell.tone
		borderTone := frameTone(tone)
		n := min(width, max(8, lipgloss.Width(safe(label))+2))
		if r.id >= 0 && r.id <= 4 || r.id == formInterface || r.id == formLocal || r.id == formPosition {
			n = width
		}
		switch r.id {
		case formMode, formPreset:
			n = min(width, 34)
		case formCancel, 5:
			n = min(width, 15)
		}
		boxed := tall && r.id != formMode && r.id != formPreset
		if boxed {
			out = append(out, formRow{r.id, cell{" ┌" + strings.Repeat("─", n) + "┐", borderTone}})
		}
		left, right := "[", "]"
		if boxed {
			left, right = "│", "│"
		}
		if tone == "selected" && (r.id == 3 || r.id == 4 || r.id == formLocal || r.id == formPosition) {
			label = inputWindow(label, n-2)
		}
		out = append(out, formRow{r.id, cell{prefix + left + fit(" "+label, n) + right, "field:" + tone}})
		if boxed {
			out = append(out, formRow{r.id, cell{" └" + strings.Repeat("─", n) + "┘", borderTone}})
		}
	}
	return out
}

func (b *builder) previewLines() []string {
	d := b.draft
	lines := []string{"LIVE PREVIEW", "Not applied", ""}
	if d.kind == "replace" {
		lines = append(lines, fmt.Sprintf("Replace rule #%d", d.existing.Position), "Original:", d.raw, "", "Proposed:")
	} else {
		if d.positionInput != "" {
			lines = append(lines, "Insert rule #"+d.positionInput)
		} else {
			lines = append(lines, "Add rule (append)")
		}
	}
	peerLabel, localLabel := "Source CIDR: ", "Destination CIDR: "
	if direction(d.target) == "output" {
		peerLabel, localLabel = localLabel, peerLabel
	}
	peerValue := d.peer
	if peerValue == "" {
		peerValue = "(required)"
	}
	lines = append(lines, "Verdict: "+d.action, "Protocol: "+strings.ToUpper(d.protocol), "Destination port: "+d.port, peerLabel+peerValue)
	if d.local != "" {
		lines = append(lines, localLabel+d.local)
	}
	if d.iface != "" {
		lines = append(lines, "Interface: "+d.iface)
	}
	lines = append(lines, "Target: "+d.target.Backend+" / "+d.target.Family+" / "+d.target.Table+" / "+d.target.Name)
	if err := d.validate(); err != nil {
		lines = append(lines, "", "! "+err.Error())
	} else {
		lines = append(lines, "", "✓ Form input valid", "Effect and reachability not verified.")
	}
	return lines
}

func (m *app) formInspector(g layout) []cell {
	b := m.builder
	lines := append([]string{"FIELD HELP"}, b.contextHelp()...)
	help := textCells(lines, g.inspector-4)
	preview := textCells(b.previewLines(), g.inspector-4)
	preview[0].tone, help[0].tone = "brand", "brand"
	if len(preview) > 1 {
		preview[1].tone = "muted"
	}
	// Preserve the preview even on medium-sized windows; long originals
	// are still available in the existing rule inspector and change preview.
	limit := max(1, g.body-2)
	if len(help)+len(preview)+1 > limit {
		help = help[:min(len(help), max(1, limit/3))]
	}
	return append(append(preview, cell{" " + strings.Repeat("─", max(1, g.inspector-5)), "border"}), help...)
}
