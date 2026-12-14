package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/AmpedWasTaken/Wallux/internal/host"
)

type journalResult struct {
	revision uint64
	at       time.Time
	records  []host.JournalEvent
	err      error
}
type journalMonitor struct {
	enabled, pending bool
	revision         uint64
	through          time.Time
	status           string
}

func (m *app) configureJournal(enabled bool) {
	j := &m.journal
	j.revision++
	j.enabled = enabled
	j.through = time.Time{}
	j.status = ""
}
func (m *app) journalCmd(now time.Time) tea.Cmd {
	j := &m.journal
	if !j.enabled || j.pending || m.s.demo || m.s.eventsOff {
		return nil
	}
	end := now.Truncate(time.Second)
	if j.through.IsZero() || end.Before(j.through) {
		j.through = end
		return nil
	}
	if end.Sub(j.through) < 15*time.Second {
		return nil
	}
	start := j.through
	if end.Sub(start) > time.Minute {
		start = end.Add(-time.Minute)
		m.s.observe(observation{start, "journal", "UNKNOWN", "Journal sampling gap", "Collection resumed with a one-minute lookback."}, false)
	}
	j.through = end
	j.pending = true
	revision, ctx := j.revision, m.ctx
	return func() tea.Msg {
		entries, err := host.ReadJournal(ctx, start, end)
		return journalResult{revision, end, entries, err}
	}
}
func (m *app) applyJournal(v journalResult) {
	j := &m.journal
	j.pending = false
	if !j.enabled || m.s.demo || m.s.eventsOff || v.revision != j.revision {
		return
	}
	for _, e := range v.records {
		m.s.observe(observation{e.At, e.Source, "INFO", e.Title, "Pattern matched in visible local journal entries. Source content and current state are unverified."}, false)
	}
	if v.err != nil {
		if j.status != v.err.Error() {
			m.s.observe(observation{v.at, "journal", "UNKNOWN", "Journal coverage limited", v.err.Error()}, false)
		}
		j.status = v.err.Error()
	} else {
		j.status = "Visible journal sample " + v.at.Format("15:04:05") + " · access may be partial"
	}
}
