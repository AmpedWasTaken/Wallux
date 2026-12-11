package tui

import (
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
