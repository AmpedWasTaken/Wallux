package tui

import "fmt"

func tabIndex(name string) (int, bool) {
	if name == "" {
		return 0, true
	}
	for i, t := range tabs {
		if name == t {
			return i, true
		}
	}
	return 0, false
}

type setting struct {
	name, value, help string
	change            func()
}

func (m *app) settings() []setting {
	onOff := func(b bool) string {
		if b {
			return "On"
		}
		return "Off"
	}
	units := "Bits/s"
	if m.trafficPackets {
		units = "Packets/s"
	}
	refresh := "Manual"
	if m.refreshSeconds > 0 {
		refresh = fmt.Sprintf("%d s", m.refreshSeconds)
	}
	journalValue := onOff(m.journal.enabled)
	if m.s.demo {
		journalValue += " (demo idle)"
	} else if m.s.eventsOff {
		journalValue += " (paused)"
	}
	return []setting{
		{"Theme", palettes[m.theme].name, "Cycle the workbench palette. NO_COLOR takes priority.", func() { m.theme = (m.theme + 1) % len(palettes) }},
		{"Startup view", tabs[m.startup], "Workspace to open next time Wallux starts.", func() { m.startup = (m.startup + 1) % len(tabs) }},
		{"Mouse", onOff(!m.mouseOff), "Turn off mouse reporting for terminal text selection. Use Enter to turn it back on.", func() { m.mouseOff = !m.mouseOff }},
		{"Focus mode", onOff(m.focusMode), "Hide navigation and inspector panels. F4 toggles this in any workspace.", func() { m.focusMode = !m.focusMode }},
		{"Compact rules", onOff(m.compactColumns), "Hide family and packet columns to leave more room for rule conditions.", func() { m.compactColumns = !m.compactColumns }},
		{"Graph", m.graphMode(), "Area, line or ASCII rendering for traffic samples.", func() { m.trafficGraph = (m.trafficGraph + 1) % 3 }},
		{"Traffic units", units, "Display measured throughput or packet rates.", func() { m.trafficPackets = !m.trafficPackets }},
		{"Hover hints", onOff(!m.hintsOff), "Show toolbar hints on hover. F1 always shows pane help.", func() { m.hintsOff = !m.hintsOff }},
		{"Events", onOff(!m.s.eventsOff), "Record up to 256 session observations. Inventory history is separate.", func() { m.s.eventsOff = !m.s.eventsOff; m.configureJournal(m.journal.enabled) }},
		{"Local journal", journalValue, "Opt in to metadata from sshd, Fail2Ban and kernel packet logs. Starts with live recording only. Coverage depends on permissions.", func() { m.configureJournal(!m.journal.enabled) }},
		{"Session history", fmt.Sprint(m.s.historySize()), "Limit inventory and recovery records in memory. Reducing the limit drops older entries immediately.", func() { m.s.setRetention(map[int]int{0: 128, 128: 16, 16: 0}[m.s.retention]) }},
		{"Inventory", refresh, "Automatic collection pauses during editing, inspection and review. Use r for manual refresh.", func() { m.refreshSeconds = map[int]int{0: 30, 30: 60, 60: 300, 300: 0}[m.refreshSeconds] }},
	}
}
func (m *app) listRows() []string {
	if m.s.tab == tabChanges {
		var rows []string
		for i, d := range m.drafts {
			rows = append(rows, fmt.Sprintf("%d. %s", i+1, d.summary()))
		}
		return rows
	}
	if m.s.tab != tabSettings {
		return m.s.rows()
	}
	var rows []string
	for _, s := range m.settings() {
		rows = append(rows, fmt.Sprintf("%-15s  %s", s.name, s.value))
	}
	return rows
}
func (m *app) changeSetting(i int) {
	options := m.settings()
	if i >= 0 && i < len(options) {
		options[i].change()
		m.clearPointer()
		m.settingsNotice = "Changed locally · F6 to save"
	}
}
func (m *app) settingHelp() []string {
	options := m.settings()
	s := options[max(0, min(m.s.selected, len(options)-1))]
	return []string{s.name, "", s.help, "", "Enter · Change", "F6 · Save preferences", "Ctrl+R · Reset locally", "", "Saving also stores the current table sort order."}
}
