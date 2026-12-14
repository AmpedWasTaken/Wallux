package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/AmpedWasTaken/Wallux/internal/changes"
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	"github.com/AmpedWasTaken/Wallux/internal/host"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
)

// Capture real View output, with synthetic and deterministic demo inventory.
// Normal tests never write files unless a capture directory is explicitly set.
func TestCaptureReadme(t *testing.T) {
	dir := os.Getenv("WALLUX_CAPTURE_DIR")
	if dir == "" {
		t.Skip("documentation capture only")
	}
	if !filepath.IsAbs(dir) {
		t.Fatal("capture directory must be absolute")
	}
	m := demoApp(132, 38)
	m.noColor = false
	m.theme = themeIndex("minimal")
	// Richer, deterministic synthetic documentation fixture; never read host rules.
	inv, err := firewall.ParseIPTables([]byte("*filter\n:INPUT DROP [0:0]\n:OUTPUT ACCEPT [0:0]\n:FORWARD DROP [0:0]\n[12042:812800] -A INPUT -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT\n[512:38400] -A INPUT -i lo -j ACCEPT\n[210:16420] -A INPUT -s 192.0.2.0/24 -p tcp --dport 22 -j ACCEPT\n[8612:612000] -A INPUT -p tcp --dport 443 -j ACCEPT\n[1508:91200] -A INPUT -p tcp --dport 80 -j ACCEPT\n[81:6200] -A INPUT -p udp --dport 53 -j ACCEPT\n[18:900] -A INPUT -s 198.51.100.0/24 -p tcp --dport 5432 -j ACCEPT\n[105:7400] -A INPUT -p tcp --dport 23 -j DROP\n[0:0] -A INPUT -p tcp --dport 443 -j ACCEPT\n[392:21500] -A INPUT -j DROP\n[31:1800] -A OUTPUT -o lo -j ACCEPT\n[912:50000] -A OUTPUT -p udp --dport 53 -j ACCEPT\n[827:12000] -A OUTPUT -p tcp --dport 443 -j ACCEPT\nCOMMIT\n"), "ipv4", "demo")
	if err != nil {
		t.Fatal(err)
	}
	inv.Sources = []string{"SYNTHETIC DEMO"}
	m.s.inv = inv
	now := time.Date(2026, 1, 1, 12, 30, 0, 0, time.UTC)
	m.s.updated, m.s.socketAt = now, now
	m.s.recordInventory(result{}, false, now.Add(-time.Minute))
	m.s.recordInventory(result{inv, host.Demo()}, true, now)
	m.s.observe(observation{now, "sockets", "INFO", "Connection record count changed", "2 → 3 local records. Includes closing connections."}, false)
	save := func(name string) {
		t.Helper()
		view := m.render()
		if lipgloss.Height(view) != 38 || lipgloss.Width(view) > 132 {
			t.Fatal("invalid capture dimensions")
		}
		if err := os.WriteFile(filepath.Join(dir, name+".ansi"), []byte(view), 0600); err != nil {
			t.Fatal(err)
		}
	}
	save("overview")
	for _, tab := range []int{tabServices, tabConnections, tabEvents, tabDoctor, tabHistory, tabSettings} {
		m.setTab(tab)
		save(strings.ToLower(tabs[tab]))
	}
	m.setTab(tabServices)
	m.s.selected = 1
	m.draftService()
	save("service-draft")
	m.builder = nil
	m.setTab(1)
	m.s.selected = 2
	m.toggleMark()
	m.s.selected = 3
	m.toggleMark()
	m.pointer.rowHover = true
	m.pointer.hoverRow = 4
	save("rules")
	m.s.selected = 2
	m.pointer = pointerState{hoverButton: "e", pressedButton: "e"}
	save("pressed")
	m.s.selected = 3
	m.clearPointer()
	m.key(tea.KeyPressMsg{Text: "?"})
	save("shortcuts")
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	m.paneFocus = paneInspector
	m.paneHint = true
	save("focus")
	m.paneFocus = paneMain
	m.paneHint = false
	m.theme = themeIndex("light")
	save("light")
	for _, theme := range []string{"mono", "dracula", "catppuccin", "transparent"} {
		m.theme = themeIndex(theme)
		save(theme)
	}
	m.theme = themeIndex("minimal")
	m.setTab(3)
	m.focusMode = true
	// Explicit synthetic measurements with idle periods and bursts, captured
	// through the same bounded history and graph renderer as live traffic.
	m.s.sampled = time.Unix(100, 0)
	for i := 1; i <= 60; i++ {
		rx := float64(90000 + (i*137919)%360000)
		tx := float64(60000 + (i*72391)%220000)
		if i%13 == 0 || i%13 == 1 {
			rx += 2200000
		}
		if i%19 == 0 || i%19 == 1 {
			tx += 1300000
		}
		if i >= 44 && i <= 47 {
			rx += 900000
		}
		m.s.rates = []host.Rate{{Name: "demo0", RxBPS: rx, TxBPS: tx, RxPPS: rx / 12000, TxPPS: tx / 12000, Valid: true}}
		m.s.history.recordAt(m.s.rates, now.Unix()-60+int64(i))
		for j := range m.s.host.Interfaces {
			if m.s.host.Interfaces[j].Name == "demo0" {
				m.s.host.Interfaces[j].RxBytes += uint64(rx / 8)
				m.s.host.Interfaces[j].TxBytes += uint64(tx / 8)
			}
		}
	}
	save("traffic")
	m.s.sampled = now
	m.s.host.Interfaces = append(m.s.host.Interfaces, host.Interface{Name: "demo1", RxBytes: 350120, TxBytes: 198454, RxPackets: 1198, TxPackets: 492, RxDrops: 2})
	m.s.rates = append(m.s.rates, host.Rate{Name: "demo1", RxBPS: 84500, TxBPS: 32210, RxPPS: 88, TxPPS: 42, Valid: true})
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	save("interfaces")
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	m.s.host.Interfaces = m.s.host.Interfaces[:1]
	m.s.rates = m.s.rates[:1]
	m.focusMode = false
	m.setTab(1)
	m.builder = newBuilder(m.s.inv, "")
	m.builder.draft.action = "ACCEPT"
	m.builder.draft.port = "443"
	m.builder.draft.peer = "192.0.2.0/24"
	m.builder.step = 3
	save("builder")
	m.builder.step = 1
	m.builder.openSelect()
	save("dropdown")
	m.builder = nil
	m.Update(tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl})
	save("palette")
	m.commands = &commandPalette{contextual: true}
	save("context")
	m.commands = nil
	m.s.selected = 3
	m.selectedRuleAction("delete")
	if m.dialog == nil {
		t.Fatal("missing confirmation")
	}
	save("confirm")
	m.finishDialog(false)
	m.builder = newBuilder(m.s.inv, "")
	m.builder.draft.port = "443"
	m.builder.draft.peer = "192.0.2.0/24"
	m.builder.step = 5
	m.queueDraft()
	if len(m.drafts) == 0 {
		t.Fatal(m.draftNotice)
	}
	m.draftView = false
	m.setTab(tabChanges)
	save("changes")
	m.draftView = true
	m.openPlan()
	if m.changePlan == nil {
		t.Fatal("no preview")
	}
	save("preview")
	// Render an in-memory worker failure with a synthetic status label.
	// No command is executed and the normal demo cannot enter manage mode.
	m = managedPreview(t)
	m.s.demo = true
	m.noColor = false
	m.setTab(tabChanges)
	m.recoveryID = "00000000000000000000000000000000"
	m.recoveryStatus = changes.RecoveryStatus{ID: m.recoveryID, Phase: "rollback-failed", Message: "nft unavailable"}
	save("recovery")
}
