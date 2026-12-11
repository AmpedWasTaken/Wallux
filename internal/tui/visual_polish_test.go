package tui

import (
	"github.com/charmbracelet/lipgloss"
	"strings"
	"testing"
)

func TestVisualPolish(t *testing.T) {
	m := demoApp(132, 38)
	if v := m.View(); !strings.Contains(v, "LOCAL SOCKETS") || !strings.Contains(v, "AUDIT SUMMARY") {
		t.Fatal("dashboard metrics or audit summary absent")
	}
	m.setTab(1)
	if v := m.View(); !strings.Contains(v, "Enter · full rule") || strings.Contains(v, "Identity:") {
		t.Fatal("inspector should show concise summary")
	}
	for _, line := range wrapWords("An accept verdict at this rule; later hooks may still restrict traffic.", 28) {
		if lipgloss.Width(line) > 28 {
			t.Fatal("wrap overflow")
		}
	}
	if compactMatches([]string{"Protocol: tcp", "Destination port: 443"}) != "tcp · dport 443" {
		t.Fatal("compact match")
	}
	if readableBytes(1048576) != "1.00 MiB" {
		t.Fatal("units")
	}
}
