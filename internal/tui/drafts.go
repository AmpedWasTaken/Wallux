package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

type preset struct {
	name, description, action, protocol, port string
}

var presets = []preset{
	{"Custom rule", "Choose every field yourself.", "DROP", "tcp", ""},
	{"HTTPS", "Prepare a rule for encrypted web traffic.", "ACCEPT", "tcp", "443"},
	{"HTTP", "Prepare a rule for unencrypted web traffic.", "ACCEPT", "tcp", "80"},
	{"SSH management", "Review permitted management networks.", "ACCEPT", "tcp", "22"},
	{"PostgreSQL", "Review private database network access.", "ACCEPT", "tcp", "5432"},
	{"MySQL / MariaDB", "Review private database network access.", "ACCEPT", "tcp", "3306"},
	{"Private service", "Prepare an allow rule for an explicit trusted network.", "ACCEPT", "tcp", ""},
}

const maxDrafts = 128

func (m *app) queueDraft() {
	b := m.builder
	if b == nil || b.step != 5 {
		return
	}
	if err := b.draft.validate(); err != nil {
		b.err = err.Error()
		return
	}
	if !m.interfaceAvailable(b.draft.iface) {
		b.err = "Selected interface is no longer available."
		return
	}
	found := false
	for _, c := range eligibleChains(m.s.inv) {
		if c == b.draft.target {
			found = true
			break
		}
	}
	if !found {
		b.err = "Target changed or is unavailable; reopen the builder."
		return
	}
	if b.editIndex >= 0 && b.editIndex < len(m.drafts) {
		m.drafts[b.editIndex] = b.draft
		m.draftIndex = b.editIndex
	} else {
		if len(m.drafts) >= maxDrafts {
			b.err = "Draft queue is full."
			return
		}
		m.drafts = append(m.drafts, b.draft)
		m.draftIndex = len(m.drafts) - 1
	}
	m.builder = nil
	m.draftView = true
	m.draftNotice = "Draft queued — no firewall changes."
}

func (m *app) editDraft(copyRule bool) {
	if len(m.drafts) == 0 {
		return
	}
	d := m.drafts[m.draftIndex]
	b := newBuilder(m.s.inv, "")
	for i, c := range b.chains {
		if c == d.target {
			b.target = i
			b.draft = d
			b.advanced = d.iface != ""
			if !copyRule {
				b.editIndex = m.draftIndex
			}
			m.builder = b
			return
		}
	}
	m.draftNotice = "Target is no longer available. Draft remains unchanged."
}

func (m *app) draftKey(v tea.KeyMsg) {
	m.draftNotice = ""
	switch v.String() {
	case "v":
		m.openPlan()
	case "esc":
		m.draftView = false
	case "up", "k":
		m.draftIndex = max(0, m.draftIndex-1)
	case "down", "j":
		m.draftIndex = max(0, min(len(m.drafts)-1, m.draftIndex+1))
	case "n":
		m.builder = newBuilder(m.s.inv, m.s.chain)
		m.builder.step = -1
	case "e", "enter":
		m.editDraft(false)
	case "d":
		m.editDraft(true)
	case "x":
		if len(m.drafts) > 0 {
			m.drafts = append(m.drafts[:m.draftIndex], m.drafts[m.draftIndex+1:]...)
			m.draftIndex = max(0, min(len(m.drafts)-1, m.draftIndex))
			m.draftNotice = "Local draft removed."
		}
	case "K":
		if m.draftIndex > 0 {
			i := m.draftIndex
			m.drafts[i], m.drafts[i-1] = m.drafts[i-1], m.drafts[i]
			m.draftIndex--
		}
	case "J":
		if m.draftIndex+1 < len(m.drafts) {
			i := m.draftIndex
			m.drafts[i], m.drafts[i+1] = m.drafts[i+1], m.drafts[i]
			m.draftIndex++
		}
	}
}

func (m *app) draftRows(g layout) []cell {
	if len(m.drafts) == 0 {
		return []cell{{" No drafts. Press n to prepare one.", "muted"}}
	}
	visible := max(1, g.body-3)
	start := scrollStart(m.draftIndex, len(m.drafts), visible)
	out := []cell{{" Prepared rules · not applied", "warning"}}
	for i := start; i < len(m.drafts) && i < start+visible; i++ {
		prefix, tone := "  ", ""
		if i == m.draftIndex {
			prefix, tone = "› ", "selected"
		}
		out = append(out, cell{fmt.Sprintf("%s%d. %s", prefix, i+1, m.drafts[i].summary()), tone})
	}
	return out
}
