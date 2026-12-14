package tui

import (
	"context"
	"fmt"
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	"github.com/AmpedWasTaken/Wallux/internal/host"
	"strings"
	"time"
	"unicode"
)

type state struct {
	archive                 historyArchive
	retention               int
	serviceView             *serviceView
	baseline                string
	previousRules           []firewall.Rule
	byLevel                 bool
	events, changes         []observation
	eventsOff               bool
	socketAt                time.Time
	connSort                int
	connView                *connectionView
	view                    *ruleView
	audit                   []firewall.Finding
	inv                     firewall.Inventory
	host                    host.State
	demo                    bool
	tab, selected           int
	filter                  string
	search, detail, loading bool
	updated                 time.Time
	rates                   []host.Rate
	trafficWarnings         []string
	sampled                 time.Time
	detailOffset            int
	chain                   string
	chainPicker             bool
	history                 trafficHistory
	ruleSort, socketSort    sortChoice
}

const (
	tabOverview = iota
	tabRules
	tabServices
	tabTraffic
	tabConnections
	tabEvents
	tabDoctor
	tabChanges
	tabHistory
	tabSettings
)

var tabs = []string{"Overview", "Rules", "Services", "Traffic", "Connections", "Events", "Doctor", "Changes", "History", "Settings"}

func tabKey(i int) string { return fmt.Sprint((i + 1) % 10) }

type result struct {
	inv  firewall.Inventory
	host host.State
}

func collect(ctx context.Context, demo bool) result {
	if demo {
		return result{firewall.Demo(), host.Demo()}
	}
	return result{firewall.Collect(ctx), host.ReadContext(ctx)}
}
func safe(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf) {
			return ' '
		}
		return r
	}, s)
}
func clip(s string, w int) string {
	s = safe(s)
	r := []rune(s)
	if w <= 0 {
		return ""
	}
	if len(r) > w {
		if w < 2 {
			return string(r[:w])
		}
		return string(r[:w-1]) + "…"
	}
	return s
}
func pad(s string, w int) string {
	s = clip(s, w)
	return s + strings.Repeat(" ", max(0, w-len([]rune(s))))
}
func match(s, f string) bool { return strings.Contains(strings.ToLower(s), strings.ToLower(f)) }
func (s *state) rows() []string {
	var rows []string
	switch s.tab {
	case 0:
		rows = append(rows, fmt.Sprintf("  %d rules     %d chains     %d audit observations", len(s.inv.Rules), len(s.inv.Chains), len(s.findings())), "", "  COLLECTION SOURCES")
		for _, v := range s.inv.Sources {
			rows = append(rows, "  • "+v)
		}
		if len(s.inv.Sources) == 0 {
			rows = append(rows, "  No firewall data available")
		}
		rows = append(rows, "", "  COVERAGE / WARNINGS")
		for _, v := range s.inv.Warnings {
			rows = append(rows, "  ! "+v)
		}
		for _, v := range s.host.Warnings {
			rows = append(rows, "  ! "+v)
		}
		if len(s.inv.Warnings)+len(s.host.Warnings) == 0 {
			rows = append(rows, "  No collection warnings; this is not a security verdict.")
		}
		rows = append(rows, "", "  CHAIN POLICIES")
		for _, c := range s.inv.Chains {
			rows = append(rows, fmt.Sprintf("  %s/%s/%s  policy: %s", c.Family, c.Table, c.Name, c.Policy))
		}
	case 1:
		if s.chainPicker {
			return s.chainRows()
		}
		for _, r := range s.visibleRules() {
			counter := "—"
			if r.Packets != nil {
				counter = fmt.Sprintf("%d", *r.Packets)
			}
			e := firewall.Explain(r)
			rows = append(rows, fmt.Sprintf("%3d %-7s %-8s %-12s %8s  %s", r.Position, e.Action, r.Family, r.Chain, counter, strings.Join(e.Details, " · ")))
		}
	case 2:
		for _, v := range s.visibleSockets() {
			line := fmt.Sprintf("%-6s %-6d %s", v.Protocol, v.Port, v.Address)
			rows = append(rows, line+"  "+v.Binding()+"  "+processText(v.Process, v.PID))
		}
	case 3:
		rows = append(rows, "  Live rates per interface (not a sum)", "  Recent samples: RX/TX share a scale; · = missing", "")
		for _, v := range s.rates {
			if !v.Valid {
				rows = append(rows, fmt.Sprintf("  %-12s waiting for a valid sample", v.Name))
				continue
			}
			rows = append(rows, fmt.Sprintf("  %-12s ↓ %s / %.0f pps", v.Name, rateText(v.RxBPS), v.RxPPS), fmt.Sprintf("  %-12s ↑ %s / %.0f pps", "", rateText(v.TxBPS), v.TxPPS))
			if points := s.history[v.Name]; len(points) > 0 {
				rx, tx, peak := graph(points, 32)
				rows = append(rows, "  RX "+rx, "  TX "+tx+"  max "+rateText(peak), "")
			}
		}
		for _, warning := range s.trafficWarnings {
			rows = append(rows, "  ! "+warning)
		}
		rows = append(rows, "", "  Cumulative counters")
		for _, v := range s.host.Interfaces {
			rows = append(rows, fmt.Sprintf("  %-12s RX %d B / %d pkts", v.Name, v.RxBytes, v.RxPackets), fmt.Sprintf("  %-12s TX %d B / %d pkts", "", v.TxBytes, v.TxPackets))
		}
	case tabDoctor:
		for _, f := range s.visibleFindings() {
			rows = append(rows, f.Summary())
		}
	case tabHistory, tabEvents:
		if s.tab == tabHistory && s.archive.active {
			return s.archiveRows()
		}
		for _, o := range s.timeline() {
			rows = append(rows, fmt.Sprintf("%s  %-7s  %-10s %s", o.At.Format("15:04:05"), o.Level, o.Source, o.Title))
		}
	}
	return rows
}
func (s *state) detailLines() []string {
	if s.tab == tabConnections {
		return s.connectionDetails()
	}
	if s.tab == tabHistory && s.archive.active {
		return s.archiveDetails()
	}
	if s.tab == tabHistory || s.tab == tabEvents {
		list := s.timeline()
		if s.selected >= 0 && s.selected < len(list) {
			o := list[s.selected]
			return []string{o.Title, o.At.Format(time.RFC3339), o.Source + " · " + o.Level, "", o.Evidence, "", "Local observation only."}
		}
		return nil
	}
	if s.tab == 1 && !s.chainPicker {
		for j, r := range s.visibleRules() {
			if j == s.selected {
				e := firewall.Explain(r)
				lines := []string{"Rule details", r.Context(), "Action: " + e.Action, e.Meaning(), ""}
				lines = append(lines, e.Details...)
				lines = append(lines, s.counterLines(r)...)
				return append(lines, "", "Owner: "+e.Owner, e.OwnerEvidence, fmt.Sprintf("Position: %d", r.Position), "Identity: "+r.Identity, "Raw rule: "+r.Raw, "Identity compares content, not semantic equivalence.")
			}
		}
	}
	if s.tab == 2 {
		j := 0
		for _, v := range s.visibleSockets() {

			if j == s.selected {
				return []string{"Local socket", "Protocol: " + v.Protocol, fmt.Sprintf("Port: %d", v.Port), "Address: " + v.Address, "Binding: " + v.Binding(), "Process: " + processText(v.Process, v.PID), s.socketTime(), "f · Related rule syntax", "", "Listening/bound locally does not prove external reachability."}
			}
			j++
		}
	}
	if s.tab == tabDoctor {
		list := s.visibleFindings()
		if s.selected >= 0 && s.selected < len(list) {
			return findingDetails(list[s.selected])
		}
	}
	return nil
}
