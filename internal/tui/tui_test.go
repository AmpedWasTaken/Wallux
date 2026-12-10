package tui

import (
	"strings"
	"testing"
)

func TestSafe(t *testing.T) {
	if strings.Contains(safe("a\x1b[2J\n"), "\x1b") {
		t.Fatal("terminal injection")
	}
	if clip("abcdef", 3) != "ab…" {
		t.Fatal("clip")
	}
}
