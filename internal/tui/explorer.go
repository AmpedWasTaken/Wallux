package tui

import (
	"fmt"
	"sort"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

// chainContexts includes empty chains and separates backends and families.
func chainContexts(inv firewall.Inventory) []string {
	seen := map[string]bool{}
	for _, c := range inv.Chains {
		seen[fmt.Sprintf("%s/%s/%s/%s", c.Backend, c.Family, c.Table, c.Name)] = true
	}
	for _, r := range inv.Rules {
		seen[r.Context()] = true
	}
	out := make([]string, 0, len(seen))
	for c := range seen {
		out = append(out, c)
	}
	sort.Strings(out)
	return out
}

func (s *state) matchesRule(r firewall.Rule) bool {
	return (s.chain == "" || r.Context() == s.chain) && (s.filter == "" || firewall.Filter(r, s.filter))
}

// Counting must not sort or explain the whole inventory on every mouse move.
func (s *state) rowCount() int {
	switch {
	case s.tab == 1 && !s.chainPicker:
		return len(s.visibleRules())
	case s.tab == tabConnections:
		return len(s.connections())
	case s.tab == 2:
		if s.filter == "" {
			return len(s.host.Sockets)
		}
		n := 0
		for _, v := range s.host.Sockets {
			if s.matchesSocket(v) {
				n++
			}
		}
		return n
	default:
		return len(s.rows())
	}
}

// Collections replace immutable inventory slices. Keep only the current
// filtered/sorted projection and invalidate it on every refresh.
type ruleView struct {
	query, chain string
	sort         sortChoice
	rows         []firewall.Rule
}

func (s *state) findings() []firewall.Finding {
	if s.audit == nil {
		s.audit = firewall.Doctor(s.inv)
	}
	return s.audit
}
func (s *state) visibleRules() []firewall.Rule {
	if s.filter == "" && s.chain == "" && s.ruleSort.Key == "" {
		return s.inv.Rules
	}
	if v := s.view; v != nil && v.query == s.filter && v.chain == s.chain && v.sort == s.ruleSort {
		return v.rows
	}
	var out []firewall.Rule
	for _, r := range s.inv.Rules {
		if s.matchesRule(r) {
			out = append(out, r)
		}
	}
	s.sortRules(out)
	s.view = &ruleView{s.filter, s.chain, s.ruleSort, out}
	return out
}

func (s *state) chainRows() []string {
	out := []string{"All chains"}
	counts := map[string]int{}
	for _, r := range s.inv.Rules {
		counts[r.Context()]++
	}
	for _, c := range chainContexts(s.inv) {
		out = append(out, fmt.Sprintf("%s  (%d rules)", c, counts[c]))
	}
	return out
}

func (s *state) selectChain() {
	options := chainContexts(s.inv)
	if s.selected <= 0 || s.selected > len(options) {
		s.chain = ""
	} else {
		s.chain = options[s.selected-1]
	}
	s.chainPicker = false
	s.selected = 0
	s.detail = false
	s.filter = ""
}

func (m *app) openChainPicker() {
	m.chainReturn, m.chainReturnValid = m.cursorRef()
	s := &m.s
	s.chainPicker, s.detail = true, false
	s.selected, s.detailOffset = 0, 0
	for i, context := range chainContexts(s.inv) {
		if context == s.chain {
			s.selected = i + 1
			break
		}
	}
}
func (m *app) cancelChainPicker() {
	m.s.chainPicker = false
	m.restoreCursor(m.chainReturn, m.chainReturnValid)
	m.chainReturnValid = false
}
