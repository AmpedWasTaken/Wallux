package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/AmpedWasTaken/Wallux/internal/host"
	"strings"
	"testing"
	"time"
)

func TestConnectionSamplingAndEvents(t *testing.T) {
	m := demoApp(120, 40)
	m.setTab(tabConnections)
	m.s.demo = false
	now := time.Unix(0, 0)
	if m.socketCmd(now) == nil || m.socketCmd(now) != nil {
		t.Fatal("overlapping refresh")
	}
	m.key(tea.KeyPressMsg{Text: "p"})
	m.applySockets(socketResult{at: now})
	if m.socketPending || len(m.s.connections()) == 0 {
		t.Fatal("pause lost")
	}
	m.key(tea.KeyPressMsg{Text: "p"})
	m.applySockets(socketResult{at: now, host: host.State{SocketWarnings: []string{"denied"}}})
	if len(m.s.connections()) != 0 || len(m.s.events) != 2 {
		t.Fatal(m.s.events)
	}
	for i := range 400 {
		m.s.observe(observation{At: time.Unix(int64(i), 0)}, true)
	}
	if len(m.s.events) != 256 || len(m.s.changes) != 64 || m.s.events[0].At.Unix() != 399 {
		t.Fatal("retention")
	}
	m.s.eventsOff = true
	m.s.observe(observation{At: time.Unix(401, 0)}, false)
	if m.s.events[0].At.Unix() != 399 {
		t.Fatal("events setting ignored")
	}
}

func TestDoctorNavigation(t *testing.T) {
	m := demoApp(132, 38)
	m.setTab(tabDoctor)
	m.s.filter = "repeat"
	rows := m.s.visibleFindings()
	if len(rows) != 1 || rows[0].ID == "" || rows[0].Limit == "" {
		t.Fatal(rows)
	}
	m.key(tea.KeyPressMsg{Text: "f"})
	if m.s.tab != tabRules || m.s.visibleRules()[m.s.selected].Position != rows[0].Position {
		t.Fatal("wrong affected rule")
	}
}

func TestJournalOptInAndMidFlightDisable(t *testing.T) {
	m := demoApp(120, 40)
	now := time.Now().Truncate(time.Second)
	m.configureJournal(true)
	if m.journalCmd(now) != nil {
		t.Fatal("demo touched live journal")
	}
	m.s.demo = false
	if m.journalCmd(now) != nil {
		t.Fatal("lookback before opt in")
	}
	if m.journalCmd(now.Add(16*time.Second)) == nil || m.journalCmd(now.Add(32*time.Second)) != nil {
		t.Fatal("journal cadence")
	}
	v := journalResult{revision: m.journal.revision, at: now, records: []host.JournalEvent{{At: now, Source: "sshd", Title: "fixture"}}}
	m.configureJournal(false)
	m.applyJournal(v)
	if m.journal.pending || len(m.s.events) != 0 {
		t.Fatal("stale journal result")
	}
	m.configureJournal(true)
	v.revision = m.journal.revision
	m.s.observe(observation{At: now.Add(time.Minute), Title: "later"}, false)
	m.applyJournal(v)
	if len(m.s.events) != 2 || m.s.events[0].Title != "later" {
		t.Fatal("journal event time order")
	}
}

func TestEventReaderKeepsItsAnchor(t *testing.T) {
	m := demoApp(100, 30)
	m.setTab(tabEvents)
	m.s.observe(observation{At: time.Unix(1, 0), Title: "first"}, true)
	m.s.detail = true
	m.s.observe(observation{At: time.Unix(2, 0), Title: "second"}, true)
	if !m.s.detail || m.s.detailLines()[0] != "first" {
		t.Fatal("reader changed under cursor")
	}
	for i := range 132 {
		m.s.observe(observation{At: time.Unix(3+int64(i), 0)}, true)
	}
	m.s.setRetention(16)
	if len(m.s.changes) != 16 {
		t.Fatal("history limit")
	}
}

func TestConnectionGroupingAndHeaders(t *testing.T) {
	m := demoApp(180, 48)
	m.setTab(tabConnections)
	m.s.socketAt = time.Unix(120, 0)
	c := host.Connection{Protocol: "tcp6", Local: "[::1]:22", Remote: "[::1]:8000", Process: "app", PID: "45", AddressInterface: "lo", ObservedSince: time.Unix(100, 0)}
	m.s.host.Connections = []host.Connection{c, {Protocol: "tcp", PID: "450"}, {Protocol: "udp", PID: "45"}}
	g := m.layout()
	x := g.sidebar + 3
	for i, col := range connectionColumns(g) {
		m.mouse(pointerEvent{Y: 4, X: x, Action: pointerActionPress, Button: tea.MouseLeft})
		if m.s.connSort != []int{5, 1, 2, 4, 3}[i] || m.s.connections()[m.s.selected] != c {
			t.Fatal(i, m.s.connSort)
		}
		m.mouse(pointerEvent{Y: 4, X: x + col.width, Action: pointerActionPress, Button: tea.MouseLeft})
		if m.s.connSort == 0 {
			t.Fatal("separator sorted")
		}
		x += col.width + 3
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.key(tea.KeyPressMsg{Text: "f"})
	if m.s.filter != "pid:45" || m.s.detail || len(m.s.connections()) != 2 || m.s.connections()[m.s.selected] != c {
		t.Fatal(m.s.filter)
	}
	details := strings.Join(m.s.connectionDetails(), " ")
	if !strings.Contains(details, "Address on lo") || !strings.Contains(details, "Observed over 20s") {
		t.Fatal(details)
	}
	report := m.s.report(nil)
	if len(report.Records) != 2 || len(report.Records[0]) != len(report.Columns) {
		t.Fatal(report)
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	if len(m.s.connections()) != 3 {
		t.Fatal("failed to clear PID group")
	}
}
