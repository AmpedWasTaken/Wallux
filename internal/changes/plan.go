// Package changes builds local, non-executable firewall change previews.
package changes

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/netip"
	"sort"
	"strconv"
	"strings"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

type Target struct {
	Backend, Family, Table, Chain string
}

func (t Target) String() string {
	return fmt.Sprintf("%s/%s/%s/%s", t.Backend, t.Family, t.Table, t.Chain)
}

func ChainTarget(c firewall.Chain) Target {
	return Target{c.Backend, c.Family, c.Table, c.Name}
}

func ruleTarget(r firewall.Rule) Target {
	return Target{r.Backend, r.Family, r.Table, r.Chain}
}

type Spec struct {
	Action, Protocol, Peer, Interface string
	Port, PortEnd                     int
	Local                             string
}

func (s Spec) String() string {
	port := strconv.Itoa(s.Port)
	if s.PortEnd != 0 {
		port += fmt.Sprintf("-%d", s.PortEnd)
	}
	text := fmt.Sprintf("%s %s/%s peer %s", s.Action, s.Protocol, port, s.Peer)
	if s.Local != "" {
		text += " local " + s.Local
	}
	if s.Interface != "" {
		text += " interface " + s.Interface
	}
	return text
}

type Reference struct {
	Position int
	Identity string
}

type Operation struct {
	Kind     string
	Target   Target
	Existing Reference
	// Position is a one-based destination in the staged chain. Zero appends an add.
	Position int
	Spec     Spec
}

type Row struct {
	Original Reference
	Raw      string
	Draft    *Spec
}

type ChainPreview struct {
	Target        Target
	Policy        string
	Before, After []Row
}

type Plan struct {
	Baseline   string
	Chains     []ChainPreview
	Warnings   []string
	Operations []Operation
}

func direction(c firewall.Chain) string {
	switch c.Backend {
	case "nftables":
		if c.Type == "filter" && (c.Family == "ip" || c.Family == "ip6" || c.Family == "inet") {
			if c.Hook == "input" || c.Hook == "output" {
				return c.Hook
			}
		}
	case "iptables-legacy", "iptables-nft", "demo":
		if c.Table == "filter" && (c.Family == "ipv4" || c.Family == "ipv6") {
			switch c.Name {
			case "INPUT":
				return "input"
			case "OUTPUT":
				return "output"
			}
		}
	}
	return ""
}

// ParsePorts accepts one canonical decimal port or an inclusive range.
func ParsePorts(value string) (int, int, error) {
	start, end, hasRange := strings.Cut(value, "-")
	parse := func(v string) (int, error) {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 65535 || strconv.Itoa(n) != v {
			return 0, fmt.Errorf("enter port 1–65535 or a range like 8000-8100")
		}
		return n, nil
	}
	lo, err := parse(start)
	if err != nil {
		return 0, 0, err
	}
	if !hasRange {
		return lo, 0, nil
	}
	hi, err := parse(end)
	if err != nil || hi <= lo {
		return 0, 0, fmt.Errorf("range end must exceed start, at most 65535")
	}
	return lo, hi, nil
}
func ValidateSpec(c firewall.Chain, s Spec) error {
	if direction(c) == "" {
		return fmt.Errorf("unsupported filter chain")
	}
	switch s.Action {
	case "ACCEPT", "DROP", "REJECT":
	default:
		return fmt.Errorf("unsupported action")
	}
	if s.Protocol != "tcp" && s.Protocol != "udp" {
		return fmt.Errorf("unsupported protocol")
	}
	if s.Port < 1 || s.Port > 65535 || (s.PortEnd != 0 && (s.PortEnd <= s.Port || s.PortEnd > 65535)) {
		return fmt.Errorf("port outside 1–65535")
	}
	p, e := netip.ParsePrefix(s.Peer)
	if e != nil || p != p.Masked() || p.Addr().Is4In6() {
		return fmt.Errorf("invalid canonical peer CIDR")
	}
	if c.Family != "inet" && p.Addr().Is4() != (c.Family == "ip" || c.Family == "ipv4") {
		return fmt.Errorf("peer family mismatch")
	}
	if s.Local != "" {
		local, err := netip.ParsePrefix(s.Local)
		if err != nil || local != local.Masked() || local.Addr().Is4In6() || local.Addr().Is4() != p.Addr().Is4() {
			return fmt.Errorf("local CIDR must be canonical and match peer family")
		}
	}
	if len(s.Interface) > 15 || strings.ContainsAny(s.Interface, " \t\r\n/\\\x00") {
		return fmt.Errorf("invalid interface name")
	}
	return nil
}

// Baseline describes the observed inventory only. It is not a complete ruleset
// digest: uncollected objects, hook priorities and other namespaces may differ.
func Baseline(i firewall.Inventory) string {
	type record struct {
		Target   Target
		Position int
		Identity string
	}
	rules := make([]record, 0, len(i.Rules))
	for _, r := range i.Rules {
		rules = append(rules, record{ruleTarget(r), r.Position, r.Identity})
	}
	sort.Slice(rules, func(a, b int) bool {
		x, y := rules[a], rules[b]
		if x.Target.String() != y.Target.String() {
			return x.Target.String() < y.Target.String()
		}
		if x.Position != y.Position {
			return x.Position < y.Position
		}
		return x.Identity < y.Identity
	})
	chains := append([]firewall.Chain(nil), i.Chains...)
	// Source spelling, handles and chain packet counts are volatile.
	for j := range chains {
		chains[j].Raw = ""
	}
	sort.Slice(chains, func(a, b int) bool { return ChainTarget(chains[a]).String() < ChainTarget(chains[b]).String() })
	sources := append([]string(nil), i.Sources...)
	warnings := append([]string(nil), i.Warnings...)
	sort.Strings(sources)
	sort.Strings(warnings)
	data, _ := json.Marshal(struct {
		Rules             []record
		Chains            []firewall.Chain
		Sources, Warnings []string
		Objects           []firewall.Object `json:",omitempty"`
	}{rules, chains, sources, warnings, i.Objects})
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func (p Plan) Check(i firewall.Inventory) error {
	if p.Baseline == "" || p.Baseline != Baseline(i) {
		return fmt.Errorf("observed configuration changed; rebuild and review the plan")
	}
	return nil
}

func Build(i firewall.Inventory, ops []Operation) (Plan, error) {
	p := Plan{Baseline: Baseline(i), Operations: append([]Operation(nil), ops...), Warnings: []string{
		"Preview only: no kernel validation or live firewall changes.",
		"Rule order and observed chain metadata only; effective reachability and complete rollback are not established.",
	}}
	if len(i.Sources) == 0 {
		return p, fmt.Errorf("no collected firewall sources")
	}
	if len(ops) == 0 || len(ops) > 128 {
		return p, fmt.Errorf("plan must contain 1–128 operations")
	}
	if len(i.Warnings) > 0 {
		p.Warnings = append(p.Warnings, "Collection is incomplete. Do not apply this plan.")
	}
	p.Warnings = append(p.Warnings, "Review management access and firewall-manager ownership before any future application.")
	chains := map[Target]firewall.Chain{}
	for _, c := range i.Chains {
		t := ChainTarget(c)
		if _, ok := chains[t]; ok {
			return p, fmt.Errorf("ambiguous chain %s", t)
		}
		chains[t] = c
	}
	index := map[Target]int{}
	for _, op := range ops {
		c, ok := chains[op.Target]
		if !ok || direction(c) == "" {
			return p, fmt.Errorf("unsupported or missing target %s", op.Target)
		}
		at, ok := index[op.Target]
		if !ok {
			at = len(p.Chains)
			index[op.Target] = at
			cp := ChainPreview{Target: op.Target, Policy: c.Policy, Before: []Row{}}
			for _, r := range i.Rules {
				if ruleTarget(r) == op.Target {
					cp.Before = append(cp.Before, Row{Original: Reference{r.Position, r.Identity}, Raw: r.Raw})
				}
			}
			sort.Slice(cp.Before, func(a, b int) bool { return cp.Before[a].Original.Position < cp.Before[b].Original.Position })
			for j, r := range cp.Before {
				if r.Original.Position != j+1 || r.Original.Identity == "" {
					return p, fmt.Errorf("incomplete or ambiguous rule positions in %s", op.Target)
				}
			}
			cp.After = append([]Row{}, cp.Before...)
			p.Chains = append(p.Chains, cp)
		}
		cp := &p.Chains[at]
		find := func() int {
			for j, r := range cp.After {
				if r.Original == op.Existing && r.Original.Identity != "" {
					return j
				}
			}
			return -1
		}
		switch op.Kind {
		case "add", "replace":
			if err := ValidateSpec(c, op.Spec); err != nil {
				return p, err
			}
			spec := op.Spec
			if op.Kind == "replace" {
				j := find()
				if j < 0 {
					return p, fmt.Errorf("original rule unavailable for replacement")
				}
				cp.After[j] = Row{Original: op.Existing, Draft: &spec}
			} else {
				pos := op.Position
				if pos == 0 {
					pos = len(cp.After) + 1
				}
				if pos < 1 || pos > len(cp.After)+1 {
					return p, fmt.Errorf("invalid insertion position")
				}
				cp.After = insert(cp.After, pos-1, Row{Draft: &spec})
			}
		case "delete", "move":
			j := find()
			if j < 0 {
				return p, fmt.Errorf("original rule unavailable")
			}
			r := cp.After[j]
			if op.Kind == "move" && (op.Position < 1 || op.Position > len(cp.After)) {
				return p, fmt.Errorf("invalid destination position")
			}
			cp.After = append(cp.After[:j], cp.After[j+1:]...)
			if op.Kind == "move" {
				cp.After = insert(cp.After, op.Position-1, r)
			}
		default:
			return p, fmt.Errorf("unsupported operation %q", op.Kind)
		}
	}
	return p, nil
}

func insert(rows []Row, index int, row Row) []Row {
	rows = append(rows, Row{})
	copy(rows[index+1:], rows[index:])
	rows[index] = row
	return rows
}
