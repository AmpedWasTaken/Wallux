package tui

import (
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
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
	lipgloss.SetColorProfile(termenv.TrueColor)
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
	save := func(name string) {
		t.Helper()
		view := m.View()
		if lipgloss.Height(view) != 38 || lipgloss.Width(view) > 132 {
			t.Fatal("invalid capture dimensions")
		}
		if err := os.WriteFile(filepath.Join(dir, name+".ansi"), []byte(view), 0600); err != nil {
			t.Fatal(err)
		}
	}
	save("overview")
	m.setTab(1)
	m.s.selected = 3
	save("rules")
	m.setTab(3)
	m.focusMode = true
	m.s.sampled = time.Unix(100, 0)
	for i := 1; i <= 60; i++ {
		m.sample(time.Unix(int64(100+i), 0))
	}
	save("traffic")
	m.focusMode = false
	m.setTab(1)
	m.builder = newBuilder(m.s.inv, "")
	m.builder.draft.action = "ACCEPT"
	m.builder.draft.port = "443"
	m.builder.draft.peer = "192.0.2.0/24"
	m.builder.step = 3
	save("builder")
}
