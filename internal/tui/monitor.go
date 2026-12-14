package tui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/AmpedWasTaken/Wallux/internal/host"
)

type observation struct {
	At                             time.Time
	Source, Level, Title, Evidence string
}

const eventLimit = 256

func (s *state) historySize() int {
	if s.retention == 0 {
		return 64
	}
	return s.retention
}
func (s *state) setRetention(n int) {
	s.retention = n
	s.changes = s.changes[:min(len(s.changes), s.historySize())]
}
func (s *state) observe(o observation, history bool) {
	var anchor observation
	keep := (s.tab == tabEvents || (s.tab == tabHistory && !s.archive.active)) && (s.detail || s.selected > 0)
	if keep {
		rows := s.timeline()
		if s.selected >= 0 && s.selected < len(rows) {
			anchor = rows[s.selected]
		}
	}
	// Copy on write keeps an in-flight export immutable.
	if history {
		s.changes = append([]observation{o}, s.changes[:min(len(s.changes), s.historySize()-1)]...)
	}
	if !s.eventsOff {
		at := sort.Search(len(s.events), func(i int) bool { return !s.events[i].At.After(o.At) })
		if at < eventLimit {
			list := make([]observation, 0, min(eventLimit, len(s.events)+1))
			list = append(list, s.events[:at]...)
			list = append(list, o)
			s.events = append(list, s.events[at:min(len(s.events), eventLimit-1)]...)
		}
	}
	if keep {
		rows := s.timeline()
		for i, v := range rows {
			if v == anchor {
				s.selected = i
				return
			}
		}
		s.detail = false
		s.selected = max(0, min(s.selected, len(rows)-1))
	}
}
func (s *state) timeline() []observation {
	list := s.events
	if s.tab == tabHistory {
		list = s.changes
	}
	if s.filter == "" {
		return list
	}
	var out []observation
	for _, o := range list {
		if match(o.Source+" "+o.Level+" "+o.Title+" "+o.Evidence, s.filter) {
			out = append(out, o)
		}
	}
	return out
}
func (s *state) recordInventory(before result, same bool, now time.Time) {
	ok := len(s.inv.Sources) > 0 && len(s.inv.Warnings) == 0
	prev := len(before.inv.Sources) > 0 && len(before.inv.Warnings) == 0
	o := observation{now, "inventory", "INFO", "Inventory collected", fmt.Sprintf("%d rules, %d chains · %s", len(s.inv.Rules), len(s.inv.Chains), strings.Join(s.inv.Sources, ", "))}
	switch {
	case !ok:
		o.Level = "UNKNOWN"
		o.Title = "Incomplete inventory"
		o.Evidence = "No comparison. " + strings.Join(s.inv.Warnings, " · ")
	case prev && !same:
		o.Level = "REVIEW"
		o.Title = "Inventory baseline changed"
		o.Evidence = fmt.Sprintf("Rules %d → %d, chains %d → %d. Configuration, order or coverage changed. Origin unknown.", len(before.inv.Rules), len(s.inv.Rules), len(before.inv.Chains), len(s.inv.Chains))
	case prev:
		o.Title = "Inventory unchanged"
	}
	s.observe(o, true)
	if len(s.host.SocketWarnings) > 0 {
		s.observe(observation{now, "sockets", "UNKNOWN", "Socket coverage limited", strings.Join(s.host.SocketWarnings, " · ")}, false)
	}
}

func processText(process, pid string) string {
	if pid == "" {
		return "Unknown"
	}
	if process == "" {
		process = "Unknown"
	}
	return process + " (" + pid + ")"
}
func (s *state) connections() []host.Connection {
	if s.filter == "" && s.connSort == 0 {
		return s.host.Connections
	}
	if v := s.connView; v != nil && v.sort == s.connSort && v.filter == s.filter {
		return v.rows
	}
	var rows []host.Connection
	pid, group := strings.CutPrefix(strings.ToLower(strings.TrimSpace(s.filter)), "pid:")
	for _, c := range s.host.Connections {
		if group {
			if pid != "" && c.PID == pid {
				rows = append(rows, c)
			}
			continue
		}
		if s.filter == "" || match(strings.Join([]string{c.Protocol, c.State, c.Local, c.Remote, c.Process, c.PID, c.AddressInterface}, " "), s.filter) {
			rows = append(rows, c)
		}
	}
	if s.connSort != 0 {
		sort.SliceStable(rows, func(i, j int) bool {
			a, b := rows[i], rows[j]
			switch s.connSort {
			case 1:
				return a.State < b.State
			case 2:
				return a.Remote < b.Remote
			case 3:
				if a.Process != b.Process {
					return a.Process < b.Process
				}
				return a.PID < b.PID
			case 4:
				return a.Local < b.Local
			default:
				return a.Protocol < b.Protocol
			}
		})
	}
	s.connView = &connectionView{s.connSort, s.filter, rows}
	return rows
}

type connectionView struct {
	sort   int
	filter string
	rows   []host.Connection
}

func (s *state) connectionDetails() []string {
	list := s.connections()
	if s.selected < 0 || s.selected >= len(list) {
		return nil
	}
	c := list[s.selected]
	ns := s.host.Namespace
	if ns == "" {
		ns = "Unknown"
	}
	lines := []string{c.Protocol + " · " + c.State, "", "LOCAL", c.Local}
	if c.AddressInterface != "" {
		lines = append(lines, "Address on "+c.AddressInterface)
	}
	lines = append(lines, "", "REMOTE", c.Remote, "", "PROCESS", processText(c.Process, c.PID))
	if c.PID != "" {
		lines = append(lines, "f · Filter by this PID", "First observed descriptor holder. Attribution can change.")
	} else {
		lines = append(lines, "Descriptor holder unavailable.")
	}
	lines = append(lines, "", "Namespace: "+ns, s.socketTime())
	if !c.ObservedSince.IsZero() {
		lines = append(lines, "Observed over "+s.socketAt.Sub(c.ObservedSince).Round(time.Second).String()+" of samples.")
	}
	return append(lines, "Age and route unknown.")
}
func (s *state) socketTime() string {
	if s.socketAt.IsZero() {
		return "No refresh timestamp"
	}
	return "Sample " + s.socketAt.Format("15:04:05")
}

type socketResult struct {
	generation uint64
	host       host.State
	at         time.Time
}

func (m *app) socketCmd(now time.Time) tea.Cmd {
	if m.socketPending || m.s.loading || m.s.demo || m.socketPaused || (m.s.tab != tabConnections && m.s.tab != tabServices) || !m.workspaceActive() || now.Sub(m.s.socketAt) < 5*time.Second {
		return nil
	}
	m.socketPending = true
	generation, ctx := m.sampleGeneration, m.ctx
	previous, at := m.s.host, m.s.socketAt
	return func() tea.Msg {
		sample := host.ReadSockets(ctx)
		now := time.Now()
		sample.TrackConnections(previous, at, now)
		return socketResult{generation, sample, now}
	}
}
func (m *app) applySockets(v socketResult) {
	m.socketPending = false
	s := &m.s
	if v.generation != m.sampleGeneration || s.loading || m.socketPaused || !m.workspaceActive() || !v.at.After(s.socketAt) {
		return
	}
	var old host.Connection
	if s.tab == tabConnections && s.selected >= 0 && s.selected < len(s.connections()) {
		old = s.connections()[s.selected]
	}
	var socket host.Socket
	if s.tab == tabServices {
		rows := s.visibleSockets()
		if s.selected >= 0 && s.selected < len(rows) {
			socket = rows[s.selected]
		}
	}
	if len(s.host.Connections) != len(v.host.Connections) {
		s.observe(observation{v.at, "sockets", "INFO", "Connection record count changed", fmt.Sprintf("%d → %d local records. Includes closing connections.", len(s.host.Connections), len(v.host.Connections))}, false)
	}
	if len(v.host.SocketWarnings) > 0 && strings.Join(v.host.SocketWarnings, " ") != strings.Join(s.host.SocketWarnings, " ") {
		s.observe(observation{v.at, "sockets", "UNKNOWN", "Socket coverage limited", strings.Join(v.host.SocketWarnings, " · ")}, false)
	}
	s.host.Connections, s.host.Sockets, s.host.Namespace, s.host.SocketWarnings = v.host.Connections, v.host.Sockets, v.host.Namespace, v.host.SocketWarnings
	s.host.Links = v.host.Links
	s.socketAt = v.at
	s.connView = nil
	s.serviceView = nil
	if s.tab == tabConnections {
		s.selected = max(0, min(s.selected, len(s.connections())-1))
		for i, r := range s.connections() {
			if r.Local == old.Local && r.Remote == old.Remote && r.Protocol == old.Protocol {
				s.selected = i
				break
			}
		}
	} else if s.tab == tabServices {
		rows := s.visibleSockets()
		s.selected = max(0, min(s.selected, len(rows)-1))
		for i, r := range rows {
			if r == socket {
				s.selected = i
				break
			}
		}
	}
}
func (m *app) monitorTitle() string {
	s := &m.s
	if s.tab == tabEvents {
		if s.eventsOff {
			return "Event recording off · Settings"
		}
		if m.journal.enabled && !s.demo {
			if m.journal.status == "" {
				return "Waiting for first journal sample"
			}
			return m.journal.status
		}
		return "Session observations · newest first"
	}
	if s.tab == tabHistory {
		if s.archive.active {
			return "Saved inventories · explicit local snapshots"
		}
		return "Session history · inventory and transactions"
	}
	status := s.socketTime()
	if m.socketPaused {
		status = "Paused · " + status
	}
	if s.demo {
		status = "Static fixture"
	}
	if len(s.host.SocketWarnings) > 0 {
		status = "Partial · " + s.host.SocketWarnings[0] + " · " + status
	}
	if s.tab == tabConnections {
		status += " · " + connectionOrders[s.connSort]
	}
	return status
}

func (m *app) connectionRows(g layout) ([]cell, string) {
	rows := m.s.connections()
	title := fmt.Sprintf("Connections · %d", len(rows))
	if m.s.filter != "" {
		title += " · " + connectionOrders[m.s.connSort]
	}
	if m.s.filter != "" && len(m.s.host.SocketWarnings) > 0 {
		title += " · partial"
	}
	if len(rows) == 0 {
		msg := "No local connection records"
		if m.s.filter != "" {
			msg = "No matches · Esc clears filter"
		} else if len(m.s.host.SocketWarnings) > 0 {
			msg = "Limited data · " + m.s.host.SocketWarnings[0]
		}
		return textCells([]string{msg}, g.main-4), title
	}
	columns := connectionColumns(g)
	out := []cell{gridCell("  "+tableLine(columns, []string{"Proto", "State", "Remote", "Local", "Process"}), "brand")}
	n := max(1, g.body-3)
	start := scrollStart(m.s.selected, len(rows), n)
	for i := start; i < min(start+n, len(rows)); i++ {
		c := rows[i]
		prefix, tone := "  ", ""
		if i == m.s.selected {
			prefix, tone = "▸ ", "cursor"
		}
		out = append(out, cell{prefix + tableLine(columns, []string{c.Protocol, c.State, c.Remote, c.Local, processText(c.Process, c.PID)}) + scrollbar(i-start, start, len(rows), n), "record:" + tone})
	}
	return out, title
}

var connectionOrders = []string{"source order", "by state", "by remote", "by process", "by local", "by protocol"}

func connectionColumns(g layout) []column {
	width := g.main - 6
	columns := []column{{"Proto", 5, false}, {"State", 11, false}, {"Remote", width - 22, false}}
	if width >= 68 {
		columns[2].width = (width - 25) / 2
		columns = append(columns, column{"Local", width - 25 - columns[2].width, false})
	}
	if width >= 94 {
		columns[2].width -= 10
		columns[3].width -= 11
		columns = append(columns, column{"Process", 18, false})
	}

	return columns
}

func (s *state) changeConnections(order int, filter string) {
	rows := s.connections()
	var keep host.Connection
	if s.selected >= 0 && s.selected < len(rows) {
		keep = rows[s.selected]
	}
	s.connSort, s.filter, s.selected = order, filter, 0
	for i, c := range s.connections() {
		if c == keep {
			s.selected = i
			break
		}
	}
}

func (s *state) connectionHeader(g layout, x int) {
	x -= g.sidebar + 3
	for i, col := range connectionColumns(g) {
		if x >= 0 && x < col.width {
			order := [...]int{5, 1, 2, 4, 3}[i]
			if order == s.connSort {
				order = 0
			}
			s.changeConnections(order, s.filter)
			return
		}
		x -= col.width + 3
	}
}
