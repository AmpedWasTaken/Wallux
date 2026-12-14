package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/AmpedWasTaken/Wallux/internal/snapshot"
)

type historyArchive struct {
	active, pending bool
	entries         []snapshot.Entry
	pin, reportID   string
	report          []string
}

type archiveResult struct {
	entries []snapshot.Entry
	listed  bool
	target  string
	lines   []string
	message string
}

func archiveLocation(write bool) (snapshot.Archive, error) {
	p, err := preferencesPath()
	if err != nil {
		return snapshot.Archive{}, err
	}
	dir := filepath.Dir(p)
	if write {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return snapshot.Archive{}, err
		}
	}
	if err := privateOwnedDir(dir); err != nil {
		if !write && os.IsNotExist(err) {
			return snapshot.Archive{Dir: filepath.Join(dir, "history")}, nil
		}
		return snapshot.Archive{}, err
	}
	return snapshot.Archive{Dir: filepath.Join(dir, "history")}, nil
}

func (s *state) archiveEntries() []snapshot.Entry {
	var out []snapshot.Entry
	for _, e := range s.archive.entries {
		if s.filter == "" || match(e.ID+" "+e.Label+" "+e.Error+" "+e.Integrity, s.filter) {
			out = append(out, e)
		}
	}
	return out
}

func (s *state) archiveSelected() (snapshot.Entry, bool) {
	entries := s.archiveEntries()
	if s.selected < 0 || s.selected >= len(entries) {
		return snapshot.Entry{}, false
	}
	return entries[s.selected], true
}

func (s *state) archiveRows() []string {
	var rows []string
	for _, e := range s.archiveEntries() {
		mark := " "
		if e.ID == s.archive.pin {
			mark = "*"
		}
		if e.Error != "" {
			rows = append(rows, mark+" ! "+e.ID+" · unreadable")
		} else {
			rows = append(rows, fmt.Sprintf("%s %s  %d rules  %s", mark, e.Created.Local().Format("2006-01-02 15:04:05"), e.Rules, e.Label))
		}
	}
	return rows
}

func (s *state) archiveDetails() []string {
	e, ok := s.archiveSelected()
	if !ok {
		return nil
	}
	if s.detail && s.archive.reportID == e.ID && len(s.archive.report) != 0 {
		return s.archive.report
	}
	if e.Error != "" {
		return []string{"Unreadable snapshot", e.ID, e.Error, "Other saved snapshots remain available."}
	}
	return []string{"Saved inventory", e.Label, e.Created.Format(time.RFC3339), e.Integrity, fmt.Sprintf("%d rules · %d chains", e.Rules, e.Chains), "", "Enter · Recovery observations", "Space · Pin baseline", "d · Compare", "Snapshot is not a recovery backup."}
}

func (m *app) archiveList(save bool) tea.Cmd {
	m.s.archive.active, m.s.archive.pending = true, true
	m.s.selected, m.s.detailOffset = 0, 0
	m.s.detail = false
	m.s.filter = ""
	m.settingsNotice = "Reading saved inventories…"
	inv := m.s.inv
	var records []snapshot.RecoveryObservation
	for _, o := range m.s.changes {
		if o.Source == "recovery" {
			records = append(records, snapshot.RecoveryObservation{At: o.At, Title: o.Title, Evidence: o.Evidence})
		}
	}
	return func() tea.Msg {
		a, err := archiveLocation(save)
		if err != nil {
			return archiveResult{message: err.Error()}
		}
		message := "Saved inventories loaded"
		if save {
			if _, err := a.Save(inv, "Manual snapshot", records); err != nil {
				return archiveResult{message: "Save failed · " + err.Error()}
			}
			message = "Inventory snapshot saved"
		}
		entries, err := a.List()
		if err != nil {
			return archiveResult{message: message + " · List failed: " + err.Error()}
		}
		return archiveResult{entries: entries, listed: true, message: message}
	}
}

func comparisonLines(a, b snapshot.Snapshot) []string {
	c := snapshot.Compare(a, b)
	lines := []string{"Configuration comparison", a.Label + " → " + b.Label, fmt.Sprintf("Comparable coverage: %t", c.CoverageComparable), "", "Rule changes"}
	for _, r := range c.RuleChanges {
		lines = append(lines, fmt.Sprintf("%s ×%d · %s · %s", r.Type, r.Count, r.Context, r.Identity))
	}
	lines = append(lines, "", "Chain changes")
	for _, r := range c.ChainChanges {
		lines = append(lines, fmt.Sprintf("%s · %s · %s → %s", r.Type, r.Context, r.Before, r.After))
	}
	if len(c.RuleChanges)+len(c.ChainChanges) == 0 {
		lines = append(lines, "No differences in compared observations.")
	}
	lines = append(lines, "", "Limitations")
	lines = append(lines, c.Limitations...)
	return lines
}

func (m *app) archiveInspect(e snapshot.Entry, compare bool) tea.Cmd {
	m.s.archive.pending = true
	m.settingsNotice = "Reading snapshot…"
	pin, inv := m.s.archive.pin, m.s.inv
	return func() tea.Msg {
		a, err := archiveLocation(false)
		if err != nil {
			return archiveResult{message: err.Error()}
		}
		selected, err := a.Open(e.ID)
		if err != nil {
			return archiveResult{message: err.Error()}
		}
		var lines []string
		if compare {
			before := selected
			after := snapshot.Snapshot{Label: "Current inventory (not a saved snapshot)", Inventory: inv}
			if pin != "" && pin != e.ID {
				before, err = a.Open(pin)
				if err != nil {
					return archiveResult{message: "Pinned snapshot unavailable · " + err.Error()}
				}
				after = selected
			}
			lines = comparisonLines(before, after)
		} else {
			lines = []string{"Saved inventory", selected.Label, selected.Created.Format(time.RFC3339), selected.Integrity(), "", "Recovery observations captured at save time"}
			for _, o := range selected.Recovery {
				lines = append(lines, o.At.Format(time.RFC3339)+" · "+o.Title, o.Evidence)
			}
			if len(selected.Recovery) == 0 {
				lines = append(lines, "No recovery observations recorded.")
			}
			lines = append(lines, "", "This is an observation, not a recovery backup.")
		}
		return archiveResult{target: e.ID, lines: lines, message: "Snapshot read"}
	}
}

func (m *app) applyArchiveResult(v archiveResult) {
	s := &m.s
	s.archive.pending = false
	m.settingsNotice = v.message
	if v.listed {
		s.archive.entries = v.entries
		if s.tab == tabHistory && s.archive.active {
			s.selected = max(0, min(s.selected, len(s.archiveEntries())-1))
		}
	}
	if v.target != "" && s.tab == tabHistory && s.archive.active && m.workspaceActive() {
		e, ok := s.archiveSelected()
		if ok && e.ID == v.target {
			s.archive.reportID, s.archive.report = v.target, v.lines
			s.detail, s.detailOffset = true, 0
		}
	}
}

func (m *app) archiveKey(k string) (tea.Cmd, bool) {
	s := &m.s
	if s.archive.pending {
		switch k {
		case "a", "h", "d", "space", "enter", "l":
			return nil, true
		}
	}
	switch k {
	case "a":
		if s.loading || len(s.inv.Sources) == 0 || len(s.inv.Warnings) != 0 {
			m.settingsNotice = "Complete inventory required to save"
			return nil, true
		}
		return m.archiveList(true), true
	case "h":
		if s.archive.active {
			s.archive.active, s.detail = false, false
			s.selected, s.detailOffset = 0, 0
			s.filter = ""
			return nil, true
		}
		return m.archiveList(false), true
	case "l":
		if s.archive.active {
			return m.archiveList(false), true
		}
	case "d", "space", "enter":
		if s.archive.active {
			e, ok := s.archiveSelected()
			if !ok || e.Error != "" {
				m.settingsNotice = "Select a readable snapshot"
				return nil, true
			}
			if k == "space" {
				if s.archive.pin == e.ID {
					s.archive.pin = ""
					m.settingsNotice = "Baseline unpinned"
				} else {
					s.archive.pin = e.ID
					m.settingsNotice = "Baseline pinned"
				}
				return nil, true
			}
			if k == "d" && (s.archive.pin == "" || s.archive.pin == e.ID) && (s.loading || len(s.inv.Sources) == 0) {
				m.settingsNotice = "Current inventory unavailable"
				return nil, true
			}
			return m.archiveInspect(e, k == "d"), true
		}
	case "ctrl+e", "ctrl+s":
		if s.archive.active {
			m.settingsNotice = "Snapshots already stored as private JSON"
			return nil, true
		}
	}
	return nil, false
}

func (m *app) archiveButtons() []toolButton {
	if m.s.archive.active {
		return []toolButton{{"a Save", "a"}, {"h Session", "h"}, {"d Compare", "d"}, {"Space Pin", "space"}, {"Enter Inspect", "enter"}, {"l Reload", "l"}, {"/ Filter", "/"}}
	}
	return []toolButton{{"a Save", "a"}, {"h Saved", "h"}, {"Enter Inspect", "enter"}, {"/ Filter", "/"}, {"r Refresh", "r"}}
}

func (m *app) archiveFooter() string {
	var labels []string
	for _, b := range m.archiveButtons() {
		labels = append(labels, b.label)
	}
	return " " + strings.Join(labels, "  ")
}

func (m *app) archiveClick(x int) (tea.Cmd, bool) {
	pos := 1
	for _, b := range m.archiveButtons() {
		if pos+len(b.label) > m.width {
			break
		}
		if x >= pos && x < pos+len(b.label) {
			m.paneFocus = paneMain
			if cmd, ok := m.archiveKey(b.key); ok {
				return cmd, true
			}
			if b.key == "enter" {
				m.s.detail = len(m.s.detailLines()) > 0
				m.s.detailOffset = 0
			} else if b.key == "/" {
				m.s.search = true
			} else if b.key == "r" && !m.s.loading {
				m.s.loading = true
				return m.collectCmd(), true
			}
			return nil, true
		}
		pos += len(b.label) + 2
	}
	return nil, false
}
