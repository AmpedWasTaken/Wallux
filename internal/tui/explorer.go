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

func (s *state) visibleRules() []firewall.Rule {
	var out []firewall.Rule
	for _, r := range s.inv.Rules {
		if s.chain != "" && r.Context() != s.chain {
			continue
		}
		if match(r.Context()+" "+r.Raw, s.filter) {
			out = append(out, r)
		}
	}
	s.sortRules(out)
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
