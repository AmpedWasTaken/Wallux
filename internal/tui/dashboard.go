package tui

import (
	"fmt"
	"strings"
)

func permissionWarning(w string) bool {
	w = strings.ToLower(w)
	return strings.Contains(w, "operation not permitted") || strings.Contains(w, "permission denied") || strings.Contains(w, "you must be root")
}

func (m *app) dashboard(g layout) []cell {
	s := &m.s
	width := g.main - 4
	out := []cell{{" FIREWALL INVENTORY", "brand"}, {}}
	rules, chains := fmt.Sprint(len(s.inv.Rules)), fmt.Sprint(len(s.inv.Chains))
	if s.loading || len(s.inv.Sources) == 0 || (len(s.inv.Rules) == 0 && len(s.inv.Warnings) > 0) {
		rules, chains = "—", "—"
	}
	if len(s.inv.Warnings) > 0 && rules != "—" {
		rules += "*"
		chains += "*"
	}
	metrics := []string{rules + " rules", chains + " chains", fmt.Sprintf("%d local sockets", len(s.host.Sockets)), fmt.Sprintf("%d observations", len(s.findings()))}
	if width >= 76 && g.body >= 18 && !s.loading && len(s.inv.Warnings) == 0 && len(s.inv.Sources) > 0 {
		out = append(out, metricCards(width, []string{rules, chains, fmt.Sprint(len(s.host.Sockets)), fmt.Sprint(len(s.findings()))})...)
	} else if width >= 64 {
		out = append(out, gridCell(" "+strings.Join(metrics, "   │   "), "brand"))
	} else {
		out = append(out, cell{" " + metrics[0] + "   ·   " + metrics[1], "brand"}, cell{" " + metrics[2] + "   ·   " + metrics[3], "brand"})
	}
	out = append(out, cell{}, cell{" COLLECTION STATUS", "brand"})
	status := "Collected; not a security verdict."
	if s.loading {
		status = "Collecting firewall inventory…"
	} else if len(s.inv.Warnings) > 0 || len(s.inv.Sources) == 0 {
		status = "Incomplete firewall inventory. Coverage is unknown."
	}
	for _, v := range wrapPanel([]string{status}, width) {
		out = append(out, cell{" " + v, "info"})
	}
	if len(s.inv.Warnings) > 0 || len(s.inv.Sources) == 0 {
		denied := false
		for _, w := range s.inv.Warnings {
			denied = denied || permissionWarning(w)
		}
		if denied {
			out = append(out, textCells([]string{"Permission denied. Run Wallux with sudo in the Linux environment, or use wallux demo without root."}, width)...)
		}
		out = append(out, textCells([]string{"Open Doctor (7) for full collector diagnostics. Observed counts may be partial."}, width)...)
	}
	if s.host.Hostname != "" {
		out = append(out, textCells([]string{s.host.Hostname + " · " + s.host.OS}, width)...)
	}
	if !s.updated.IsZero() {
		out = append(out, cell{" Last complete refresh  " + s.updated.Format("15:04:05"), "muted"})
	}
	socketStatus := fmt.Sprintf("[5] Connections  %d records", len(s.host.Connections))
	if len(s.host.SocketWarnings) > 0 {
		socketStatus += " · partial"
	}
	out = append(out, textCells([]string{socketStatus + fmt.Sprintf("   ·   Pending drafts  %d", len(m.drafts))}, width)...)
	if iface, ok := m.trafficInterface(); ok {
		for _, v := range s.rates {
			if v.Valid && iface.Name == v.Name {
				out = append(out, textCells([]string{"[4] " + v.Name + "  RX " + rateText(v.RxBPS) + "   TX " + rateText(v.TxBPS)}, width)...)
				break
			}
		}
	}
	if len(s.changes) > 0 {
		out = append(out, cell{" Recent  " + s.changes[0].Title, "muted"})
	}
	recovery := "No active recovery tracked"
	if m.recoveryID != "" {
		recovery = "Recovery · " + m.recoverySummary()
	}
	out = append(out, cell{" " + recovery, "muted"})
	for _, warning := range append(append([]string{}, s.host.Warnings...), s.host.SocketWarnings...) {
		out = append(out, textCells([]string{"! " + warning}, width)...)
	}
	out = append(out, cell{}, cell{" DATA SOURCES", "brand"})
	if len(s.inv.Sources) == 0 {
		out = append(out, cell{" No successful firewall source", "muted"})
	}
	for _, source := range s.inv.Sources {
		out = append(out, cell{" · " + source, ""})
	}
	out = append(out, cell{}, cell{" CHAIN POLICIES", "brand"})
	if len(s.inv.Chains) == 0 {
		out = append(out, cell{" No chain policies observed", "muted"})
	}
	if width >= 65 && len(s.inv.Chains) > 0 {
		cols := []column{{"Family", 8, false}, {"Table", 16, false}, {"Chain", 19, false}, {"Policy", 12, false}}
		out = append(out, gridCell(" "+tableLine(cols, []string{"FAMILY", "TABLE", "CHAIN", "POLICY"}), "muted"), cell{" " + tableDivider(cols), "border"})
		for _, c := range s.inv.Chains {
			out = append(out, gridCell(" "+tableLine(cols, []string{c.Family, c.Table, c.Name, c.Policy}), ""))
		}
	} else {
		for _, c := range s.inv.Chains {
			out = append(out, cell{" " + c.Family + " / " + c.Table + " / " + c.Name + "    " + c.Policy, ""})
		}
	}
	findings := s.findings()
	if len(findings) > 0 && g.body >= 18 {
		out = append(out, cell{}, cell{" AUDIT SUMMARY · [7] Doctor", "brand"})
		for _, f := range findings {
			out = append(out, gridCell(" "+fit(f.Level, 8)+" │ "+f.Title, "info"))
		}
	}
	return out
}

func (m *app) dashboardWindow(g layout) []cell {
	rows := m.dashboard(g)
	start := max(0, min(m.s.selected, max(0, len(rows)-(g.body-2))))
	return rows[start:]
}

func metricCards(width int, values []string) []cell {
	labels := []string{"RULES", "CHAINS", "LOCAL SOCKETS", "OBSERVATIONS"}
	available := width - 11
	rows := make([]string, 4)
	for i, label := range labels {
		w := available / 4
		if i < available%4 {
			w++
		}
		if i > 0 {
			for j := range rows {
				rows[j] += " "
			}
		}
		rows[0] += "┌" + strings.Repeat("─", w) + "┐"
		rows[1] += "│" + fit(" "+label, w) + "│"
		rows[2] += "│" + fit(" "+values[i], w) + "│"
		rows[3] += "└" + strings.Repeat("─", w) + "┘"
	}
	return []cell{{" " + rows[0], "border"}, gridCell(" "+rows[1], "muted"), gridCell(" "+rows[2], "brand"), {" " + rows[3], "border"}}
}
