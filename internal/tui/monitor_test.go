package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/AmpedWasTaken/Wallux/internal/host"
	"testing"
	"time"
)

func TestConnectionSamplingAndEvents(t *testing.T) {
	m := demoApp(120, 40)
	m.setTab(tabConnections)
	m.s.demo = false
	now := time.Now()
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
	m.s.observe(observation{}, false)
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
