package tui

import (
	"bytes"
	tea "charm.land/bubbletea/v2"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"syscall"
)

type preferences struct {
	Journal   bool   `json:"journal,omitempty"`
	Retention int    `json:"session_retention,omitempty"`
	HintsOff  bool   `json:"hints_off,omitempty"`
	EventsOff bool   `json:"events_off,omitempty"`
	MouseOff  bool   `json:"mouse_off,omitempty"`
	Compact   bool   `json:"compact_columns,omitempty"`
	Startup   string `json:"startup,omitempty"`
	Refresh   int    `json:"inventory_seconds,omitempty"`

	Version    int        `json:"version"`
	Theme      string     `json:"theme"`
	Graph      int        `json:"graph"`
	Packets    bool       `json:"packets"`
	Focus      bool       `json:"focus"`
	RuleSort   sortChoice `json:"rule_sort"`
	SocketSort sortChoice `json:"socket_sort"`
}

func preferencesPath() (string, error) {
	var dir string
	if os.Geteuid() == 0 {
		// Never trust a sudo caller's HOME or XDG_CONFIG_HOME for root writes.
		u, err := user.LookupId("0")
		if err != nil {
			return "", err
		}
		if err = privateOwnedDir(u.HomeDir); err != nil {
			return "", err
		}
		dir = filepath.Join(u.HomeDir, ".wallux")
	} else {
		base, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(base, "wallux")
	}
	return filepath.Join(dir, "preferences.json"), nil
}
func privateOwnedDir(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !info.IsDir() || !ok || stat.Uid != uint32(os.Geteuid()) || info.Mode().Perm()&0022 != 0 {
		return fmt.Errorf("unsafe preferences directory")
	}
	return nil
}
func validSort(c sortChoice, keys ...string) bool {
	if c.Key == "" {
		return !c.Desc
	}
	for _, k := range keys {
		if c.Key == k {
			return true
		}
	}
	return false
}
func (p preferences) validate() error {
	if _, ok := tabIndex(p.Startup); !ok || (p.Refresh != 0 && p.Refresh != 30 && p.Refresh != 60 && p.Refresh != 300) {
		return fmt.Errorf("invalid startup or refresh settings")
	}
	if p.Retention != 0 && p.Retention != 16 && p.Retention != 128 {
		return fmt.Errorf("invalid history retention")
	}
	if p.Version != 1 || p.Graph < 0 || p.Graph > 2 || palettes[themeIndex(p.Theme)].name != p.Theme ||
		!validSort(p.RuleSort, "#", "Action", "Chain", "Family", "Packets") || !validSort(p.SocketSort, "Proto", "Port", "Local address", "Process", "Binding") {
		return fmt.Errorf("invalid preferences")
	}
	return nil
}
func readPreferences(path string) (preferences, error) {
	var p preferences
	if err := privateOwnedDir(filepath.Dir(path)); err != nil {
		return p, err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return p, err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !info.Mode().IsRegular() || !ok || stat.Uid != uint32(os.Geteuid()) || info.Mode().Perm()&0077 != 0 || info.Size() > 16384 {
		return p, fmt.Errorf("unsafe preferences file")
	}
	f, err := os.Open(path)
	if err != nil {
		return p, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 16385))
	if err != nil {
		return p, err
	}
	if len(data) > 16384 {
		return p, fmt.Errorf("preferences too large")
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err = d.Decode(&p); err != nil {
		return p, err
	}
	if d.Decode(new(any)) != io.EOF {
		return p, fmt.Errorf("trailing preferences data")
	}
	return p, p.validate()
}
func writePreferences(path string, p preferences) error {
	if err := p.validate(); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	if err := privateOwnedDir(dir); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".preferences-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = json.NewEncoder(f).Encode(p); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
func (m *app) loadPreferences() error {
	path, err := preferencesPath()
	if err != nil {
		return err
	}
	p, err := readPreferences(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("preferences ignored: %w", err)
	}
	m.applyPreferences(p)
	m.setTab(m.startup)
	return nil
}
func (m *app) applyPreferences(p preferences) {
	m.configureJournal(p.Journal)
	m.s.setRetention(p.Retention)
	m.s.eventsOff = p.EventsOff
	m.hintsOff = p.HintsOff
	m.startup, _ = tabIndex(p.Startup)
	m.mouseOff, m.compactColumns, m.refreshSeconds = p.MouseOff, p.Compact, p.Refresh
	m.theme = themeIndex(p.Theme)
	m.trafficGraph, m.trafficPackets, m.focusMode = p.Graph, p.Packets, p.Focus
	m.s.ruleSort, m.s.socketSort = p.RuleSort, p.SocketSort
}
func (m *app) savePreferences() error {
	path, err := preferencesPath()
	if err != nil {
		return err
	}
	return writePreferences(path, m.preferenceSnapshot())
}

type preferencesSaved struct{ message string }

func (m *app) preferenceSnapshot() preferences {
	return preferences{Version: 1, Retention: m.s.retention, Journal: m.journal.enabled, HintsOff: m.hintsOff, EventsOff: m.s.eventsOff, Startup: tabs[m.startup], MouseOff: m.mouseOff, Compact: m.compactColumns, Refresh: m.refreshSeconds, Theme: palettes[m.theme].name, Graph: m.trafficGraph, Packets: m.trafficPackets, Focus: m.focusMode, RuleSort: m.s.ruleSort, SocketSort: m.s.socketSort}
}
func (m *app) savePreferencesCmd() tea.Cmd {
	if m.preferencesPending {
		return nil
	}
	m.preferencesPending = true
	m.settingsNotice = "Saving preferences…"
	p := m.preferenceSnapshot()
	return func() tea.Msg {
		path, err := preferencesPath()
		if err == nil {
			err = writePreferences(path, p)
		}
		if err != nil {
			return preferencesSaved{err.Error()}
		}
		return preferencesSaved{"Preferences saved"}
	}
}
