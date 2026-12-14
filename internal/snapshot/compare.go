package snapshot

import (
	"fmt"
	"slices"
	"sort"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

type ChainChange struct {
	Type, Context, Before, After string
}

type Comparison struct {
	OldLabel, NewLabel         string
	RuleChanges                []Change
	ChainChanges               []ChainChange
	OldIntegrity, NewIntegrity string
	CoverageComparable         bool
	OldWarnings, NewWarnings   []string
	Limitations                []string
}

func chainKey(c firewall.Chain) string {
	return fmt.Sprintf("%s/%s/%s/%s", c.Backend, c.Family, c.Table, c.Name)
}

func chainMap(i firewall.Inventory) map[string]string {
	out := map[string]string{}
	for _, c := range i.Chains {
		out[chainKey(c)] = c.Policy
	}
	return out
}

func sequences(i firewall.Inventory) map[string][]string {
	groups := map[string][]firewall.Rule{}
	for _, r := range i.Rules {
		groups[r.Context()] = append(groups[r.Context()], r)
	}
	out := map[string][]string{}
	for context, rules := range groups {
		sort.SliceStable(rules, func(a, b int) bool {
			return rules[a].Position < rules[b].Position
		})
		for _, r := range rules {
			out[context] = append(out[context], r.Identity)
		}
	}
	return out
}

func sameSources(a, b []string) bool {
	x, y := slices.Clone(a), slices.Clone(b)
	slices.Sort(x)
	slices.Sort(y)
	return len(x) > 0 && slices.Equal(x, y)
}

// Compare describes local configuration observations, never a reachability verdict.
func Compare(a, b Snapshot) Comparison {
	out := Comparison{OldLabel: a.Label, NewLabel: b.Label,
		RuleChanges:        Diff(a, b),
		ChainChanges:       []ChainChange{},
		OldIntegrity:       a.Integrity(),
		NewIntegrity:       b.Integrity(),
		CoverageComparable: sameSources(a.Inventory.Sources, b.Inventory.Sources) && len(a.Inventory.Warnings) == 0 && len(b.Inventory.Warnings) == 0,
		OldWarnings:        a.Inventory.Warnings,
		NewWarnings:        b.Inventory.Warnings,
		Limitations:        []string{"Observed rules and chain policies only; named sets, namespaces and full rule semantics are outside comparison scope.", "Checksums detect corruption, not authenticity or host identity."},
	}
	if !out.CoverageComparable {
		out.Limitations = append(out.Limitations, "Collection sources differ or coverage is incomplete; apparent removals may reflect unavailable data.")
	}
	if out.OldIntegrity != "checksum-verified" || out.NewIntegrity != "checksum-verified" {
		out.Limitations = append(out.Limitations, "At least one snapshot has no verified checksum.")
	}
	ac, bc := chainMap(a.Inventory), chainMap(b.Inventory)
	for k, policy := range ac {
		if next, ok := bc[k]; !ok {
			out.ChainChanges = append(out.ChainChanges, ChainChange{"chain-removed", k, policy, ""})
		} else if next != policy {
			out.ChainChanges = append(out.ChainChanges, ChainChange{"policy-changed", k, policy, next})
		}
	}
	for k, policy := range bc {
		if _, ok := ac[k]; !ok {
			out.ChainChanges = append(out.ChainChanges, ChainChange{"chain-added", k, "", policy})
		}
	}
	attrs := map[string]string{}
	signature := func(c firewall.Chain) string {
		return fmt.Sprintf("type=%s hook=%s priority=%s", c.Type, c.Hook, c.Priority)
	}
	for _, c := range a.Inventory.Chains {
		attrs[chainKey(c)] = signature(c)
	}
	for _, c := range b.Inventory.Chains {
		k := chainKey(c)
		if old, ok := attrs[k]; ok && old != signature(c) {
			out.ChainChanges = append(out.ChainChanges, ChainChange{"chain-attributes-changed", k, old, signature(c)})
		}
	}
	as, bs := sequences(a.Inventory), sequences(b.Inventory)
	for k, old := range as {
		next, ok := bs[k]
		if !ok || slices.Equal(old, next) || len(old) != len(next) {
			continue
		}
		x, y := slices.Clone(old), slices.Clone(next)
		slices.Sort(x)
		slices.Sort(y)
		if slices.Equal(x, y) {
			out.ChainChanges = append(out.ChainChanges, ChainChange{"rule-order-changed", k, "", ""})
		}
	}
	sort.Slice(out.ChainChanges, func(i, j int) bool {
		x, y := out.ChainChanges[i], out.ChainChanges[j]
		if x.Context != y.Context {
			return x.Context < y.Context
		}
		return x.Type < y.Type
	})
	return out
}
