package tui

import (
	"testing"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	tea "github.com/charmbracelet/bubbletea"
)

func TestNFTDraftTargets(t *testing.T) {
	i, err := firewall.ParseNFT([]byte(`{"nftables":[{"chain":{"family":"inet","table":"host","name":"in","hook":"input","type":"filter","policy":"drop"}},{"chain":{"family":"inet","table":"host","name":"INPUT"}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	b := newBuilder(i, "")
	if len(b.chains) != 1 {
		t.Fatalf("unexpected chains: %+v", b.chains)
	}
	b.draft.port = "443"
	for _, peer := range []string{"192.0.2.0/24", "2001:db8::/32"} {
		b.draft.peer = peer
		if err := b.draft.validate(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDraftQueue(t *testing.T) {
	m := demoApp(100, 25)
	m.setTab(1)
	m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("p")})
	m.key(tea.KeyMsg{Type: tea.KeyDown})
	m.key(tea.KeyMsg{Type: tea.KeyEnter})
	if m.builder.draft.port != "443" {
		t.Fatal("preset not selected")
	}
	m.builder.draft.peer = "192.0.2.0/24"
	m.builder.step = 5
	m.key(tea.KeyMsg{Type: tea.KeyEnter})
	if len(m.drafts) != 1 || !m.draftView || m.builder != nil {
		t.Fatal("queue failed")
	}
	m.draftKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")})
	m.builder.step = 5
	m.queueDraft()
	if len(m.drafts) != 2 {
		t.Fatal("copy failed")
	}
	m.draftKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("e")})
	m.builder.draft.port = "80"
	m.builder.step = 5
	m.queueDraft()
	if len(m.drafts) != 2 || m.drafts[1].port != "80" {
		t.Fatal("edit failed")
	}
	m.draftKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("K")})
	if m.drafts[0].port != "80" {
		t.Fatal("reorder failed")
	}
	m.draftKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")})
	if len(m.drafts) != 1 || m.drafts[0].port != "443" {
		t.Fatal("delete failed")
	}
}
