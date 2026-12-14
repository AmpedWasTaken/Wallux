package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	"github.com/AmpedWasTaken/Wallux/internal/snapshot"
)

func TestHistoryArchiveSelectionAndPin(t *testing.T) {
	m := &app{s: state{tab: tabHistory, inv: firewall.Demo()}, width: 100, height: 30}
	m.s.archive.active = true
	m.applyArchiveResult(archiveResult{listed: true, entries: []snapshot.Entry{
		{ID: "one", Label: "before", Created: time.Now()},
		{ID: "two", Label: "after", Created: time.Now()},
	}})
	if cmd, ok := m.archiveKey("space"); !ok || cmd != nil || m.s.archive.pin != "one" {
		t.Fatal("pin failed")
	}
	m.s.filter = "after"
	if e, ok := m.s.archiveSelected(); !ok || e.ID != "two" {
		t.Fatal(e, ok)
	}
	m.applyArchiveResult(archiveResult{target: "one", lines: []string{"stale"}})
	if m.s.detail {
		t.Fatal("stale result opened")
	}
	m.applyArchiveResult(archiveResult{target: "two", lines: []string{"comparison"}})
	if !m.s.detail || !strings.Contains(strings.Join(m.s.detailLines(), " "), "comparison") {
		t.Fatal("comparison not visible")
	}
}

func TestHistoryArchiveMousePin(t *testing.T) {
	m := &app{s: state{tab: tabHistory}, width: 100, height: 30}
	m.s.archive.active = true
	m.s.archive.entries = []snapshot.Entry{{ID: "one", Label: "before"}}
	x := strings.Index(m.archiveFooter(), "Space Pin")
	if _, ok := m.archiveClick(x); !ok || m.s.archive.pin != "one" {
		t.Fatal("mouse pin failed")
	}
}

func TestHistoryArchiveSaveRequiresCompleteInventory(t *testing.T) {
	m := &app{s: state{tab: tabHistory, loading: true}}
	if cmd, ok := m.archiveKey("a"); !ok || cmd != nil || m.s.archive.pending {
		t.Fatal("incomplete save accepted")
	}
}
