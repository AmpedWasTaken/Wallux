package tui

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/AmpedWasTaken/Wallux/internal/changes"
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

// Only losslessly representable, simple rules enter the form. Unknown
// expressions, comments, counters in nft rules and extensions are refused.
func editableRule(r firewall.Rule, c firewall.Chain) (ruleDraft, error) {
	d := ruleDraft{target: c}
	fail := func() (ruleDraft, error) {
		return ruleDraft{}, fmt.Errorf("Rule cannot be represented losslessly in the current editor; inspect original syntax.")
	}
	if direction(c) == "" || r.Context() != changes.ChainTarget(c).String() {
		return fail()
	}
	peerKey, localKey, ifaceKey := "-s", "-d", "-i"
	if direction(c) == "output" {
		peerKey, localKey, ifaceKey = "-d", "-s", "-o"
	}
	if r.Backend == "nftables" {
		var raw map[string]json.RawMessage
		if json.Unmarshal([]byte(r.Raw), &raw) != nil {
			return fail()
		}
		for k := range raw {
			switch k {
			case "family", "table", "chain", "handle", "expr":
			default:
				return fail()
			}
		}
		var expr []map[string]json.RawMessage
		if json.Unmarshal(raw["expr"], &expr) != nil || len(expr) < 3 || len(expr) > 5 {
			return fail()
		}
		var addrFamily string
		for i, e := range expr {
			if len(e) != 1 {
				return fail()
			}
			if i == len(expr)-1 {
				for k, v := range e {
					if (k != "accept" && k != "drop") || string(v) != "null" {
						return fail()
					}
					d.action = strings.ToUpper(k)
				}
				continue
			}
			var match map[string]json.RawMessage
			if json.Unmarshal(e["match"], &match) != nil || len(match) != 3 || string(match["op"]) != "\"==\"" {
				return fail()
			}
			var left map[string]json.RawMessage
			if json.Unmarshal(match["left"], &left) != nil || len(left) != 1 {
				return fail()
			}
			if meta, ok := left["meta"]; ok {
				var obj map[string]string
				key := "iifname"
				if direction(c) == "output" {
					key = "oifname"
				}
				if i != 0 || json.Unmarshal(meta, &obj) != nil || len(obj) != 1 || obj["key"] != key || json.Unmarshal(match["right"], &d.iface) != nil || d.iface == "" {
					return fail()
				}
				continue
			}
			var obj map[string]string
			if json.Unmarshal(left["payload"], &obj) != nil || len(obj) != 2 {
				return fail()
			}
			proto, field := obj["protocol"], obj["field"]
			addressField := "saddr"
			if direction(c) == "output" {
				addressField = "daddr"
			}
			switch {
			case (proto == "ip" || proto == "ip6") && (field == "saddr" || field == "daddr") && d.protocol == "":
				if addrFamily != "" && addrFamily != proto {
					return fail()
				}
				dst := &d.peer
				if field != addressField {
					dst = &d.local
				}
				if *dst != "" {
					return fail()
				}
				var p map[string]json.RawMessage
				if json.Unmarshal(match["right"], &p) == nil && len(p) == 1 {
					var prefix map[string]json.RawMessage
					var addr string
					var bits int
					if json.Unmarshal(p["prefix"], &prefix) != nil || len(prefix) != 2 || json.Unmarshal(prefix["addr"], &addr) != nil || json.Unmarshal(prefix["len"], &bits) != nil {
						return fail()
					}
					*dst = fmt.Sprintf("%s/%d", addr, bits)
				} else {
					var addr string
					if json.Unmarshal(match["right"], &addr) != nil {
						return fail()
					}
					ip, err := netip.ParseAddr(addr)
					if err != nil {
						return fail()
					}
					*dst = netip.PrefixFrom(ip, ip.BitLen()).String()
				}
				addrFamily = proto
			case (proto == "tcp" || proto == "udp") && field == "dport" && d.peer != "" && d.protocol == "":
				var port int
				if json.Unmarshal(match["right"], &port) == nil {
					d.port = strconv.Itoa(port)
				} else {
					var value map[string][]int
					if json.Unmarshal(match["right"], &value) != nil || len(value) != 1 || len(value["range"]) != 2 {
						return fail()
					}
					d.port = fmt.Sprintf("%d-%d", value["range"][0], value["range"][1])
				}
				d.protocol = proto
			default:
				return fail()
			}
		}
		p, err := netip.ParsePrefix(d.peer)
		if err != nil || (p.Addr().Is4() != (addrFamily == "ip")) {
			return fail()
		}
	} else {
		raw := strings.TrimSpace(r.Raw)
		if strings.HasPrefix(raw, "[") {
			end := strings.IndexByte(raw, ']')
			if end < 0 {
				return fail()
			}
			raw = strings.TrimSpace(raw[end+1:])
		}
		if strings.ContainsAny(raw, "'\"\\!") {
			return fail()
		}
		f := strings.Fields(raw)
		if len(f) < 4 || f[0] != "-A" || f[1] != c.Name || len(f)%2 != 0 {
			return fail()
		}
		seen := map[string]bool{}
		module := ""
		for i := 2; i < len(f); i += 2 {
			key, value := f[i], f[i+1]
			if seen[key] {
				return fail()
			}
			seen[key] = true
			switch key {
			case peerKey:
				d.peer = value
			case localKey:
				d.local = value
			case ifaceKey:
				d.iface = value
			case "-p":
				d.protocol = value
			case "-m":
				module = value
			case "--dport":
				if strings.Contains(value, "-") {
					return fail()
				}
				d.port = strings.Replace(value, ":", "-", 1)
			case "-j":
				if i != len(f)-2 || (value != "ACCEPT" && value != "DROP") {
					return fail()
				}
				d.action = value
			default:
				return fail()
			}
		}
		if module != "" && module != d.protocol {
			return fail()
		}
		if d.peer == "" {
			if c.Family == "ipv4" {
				d.peer = "0.0.0.0/0"
			} else {
				d.peer = "::/0"
			}
		}
		for _, field := range []*string{&d.peer, &d.local} {
			if ip, err := netip.ParseAddr(*field); err == nil {
				*field = netip.PrefixFrom(ip, ip.BitLen()).String()
			}
		}
	}
	if strings.ContainsAny(d.iface, "+*@?[]") || d.validate() != nil {
		return fail()
	}
	if err := changes.ValidateSpec(c, d.operation().Spec); err != nil {
		return fail()
	}
	return d, nil
}

func (d ruleDraft) operation() changes.Operation {
	kind := d.kind
	if kind == "" {
		kind = "add"
	}
	port, end, _ := changes.ParsePorts(d.port)
	position := d.position
	if kind == "add" && d.positionInput != "" {
		position, _ = strconv.Atoi(d.positionInput)
	}
	return changes.Operation{Kind: kind, Target: changes.ChainTarget(d.target), Existing: d.existing, Position: position, Spec: changes.Spec{Action: d.action, Protocol: d.protocol, Port: port, PortEnd: end, Peer: d.peer, Local: d.local, Interface: d.iface}}
}

func (m *app) queueCurrent() bool {
	if m.s.loading || len(m.s.inv.Sources) == 0 {
		m.draftNotice = "Inventory unavailable; refresh first."
		return false
	}
	if len(m.drafts) > 0 && m.draftBaseline != changes.Baseline(m.s.inv) {
		m.draftNotice = "Inventory changed. Remove stale drafts and review current rules."
		return false
	}
	return true
}

func (m *app) selectedRuleAction(kind string) {
	s := &m.s
	if s.tab != 1 || s.chainPicker || s.detail || !m.queueCurrent() {
		return
	}
	rules := s.visibleRules()
	if s.selected < 0 || s.selected >= len(rules) {
		m.draftNotice = "Select a rule first."
		return
	}
	r := rules[s.selected]
	var c firewall.Chain
	for _, candidate := range eligibleChains(s.inv) {
		if changes.ChainTarget(candidate).String() == r.Context() {
			c = candidate
			break
		}
	}
	if direction(c) == "" {
		m.draftNotice = "This chain is not supported by the editor."
		return
	}
	d := ruleDraft{target: c, existing: changes.Reference{Position: r.Position, Identity: r.Identity}, raw: r.Raw}
	switch kind {
	case "replace", "copy":
		parsed, err := editableRule(r, c)
		if err != nil {
			m.draftNotice = err.Error()
			return
		}
		// Reopening an edited rule must preserve the user's staged changes.
		for j := len(m.drafts) - 1; j >= 0; j-- {
			previous := m.drafts[j]
			if !sameChain(previous.target, c) || previous.existing != d.existing {
				continue
			}
			if previous.kind == "delete" {
				m.draftNotice = "Rule already staged for deletion."
				return
			}
			if previous.kind == "replace" {
				m.draftIndex = j
				m.editDraft(kind == "copy")
				return
			}
		}
		parsed.kind = "replace"
		parsed.existing = d.existing
		parsed.raw = r.Raw
		if kind == "copy" {
			parsed.kind = "add"
			parsed.existing = changes.Reference{}
			parsed.raw = ""
		}
		b := newBuilder(s.inv, r.Context())
		b.chains = []firewall.Chain{c}
		b.target = 0
		b.draft = parsed
		b.advanced = parsed.iface != "" || parsed.local != ""
		b.sourceBaseline = changes.Baseline(s.inv)
		m.builder = b
		m.draftNotice = ""
	case "delete", "up", "down":
		d.kind = "delete"
		if kind != "delete" {
			d.kind = "move"
			// Compute position in the staged chain, not the filtered view.
			rows := []changes.Row{}
			for _, r2 := range s.inv.Rules {
				if r2.Context() == r.Context() {
					rows = append(rows, changes.Row{Original: changes.Reference{Position: r2.Position, Identity: r2.Identity}})
				}
			}
			if len(m.drafts) > 0 {
				p, err := changes.Build(s.inv, m.operations())
				if err != nil {
					m.draftNotice = err.Error()
					return
				}
				for _, chain := range p.Chains {
					if chain.Target == changes.ChainTarget(c) {
						rows = chain.After
						break
					}
				}
			}
			pos := 0
			for i, row := range rows {
				if row.Original == d.existing {
					pos = i + 1
					break
				}
			}
			if pos == 0 {
				m.draftNotice = "Rule is no longer in the proposed chain."
				return
			}
			d.position = pos + 1
			if kind == "up" {
				d.position = pos - 1
			}
			if d.position < 1 || d.position > len(rows) {
				m.draftNotice = "Rule is already at the chain boundary."
				return
			}
		}
		if len(m.drafts) >= maxDrafts {
			m.draftNotice = "Change queue is full."
			return
		}
		proposed := append(m.operations(), d.operation())
		if _, err := changes.Build(s.inv, proposed); err != nil {
			m.draftNotice = err.Error()
			return
		}
		if kind == "delete" {
			m.confirmDeletion(d)
			return
		}
		m.appendDraft(d)
		m.draftNotice = "Change staged — no firewall changes."
	}
}

func (m *app) operations() []changes.Operation {
	ops := make([]changes.Operation, 0, len(m.drafts))
	for _, d := range m.drafts {
		ops = append(ops, d.operation())
	}
	return ops
}
func (m *app) appendDraft(d ruleDraft) {
	m.rememberDrafts()
	if len(m.drafts) == 0 {
		m.draftBaseline = changes.Baseline(m.s.inv)
	}
	m.drafts = append(m.drafts, d)
	m.draftIndex = len(m.drafts) - 1
	m.draftView = true
}

// Rule actions use the same visible footer text and mouse offsets.
func (m *app) ruleActions() []toolButton {
	actions := []toolButton{
		{"n New", "n"}, {"e Edit", "e"}, {"/ Search", "/"}, {"? Help", "?"},
		{"w Queue", "w"}, {"c Chains", "c"}, {"s Sort", "s"}, {"Space Mark", "space"},
		{"d Copy", "d"}, {"x Delete", "x"}, {"K Up", "K"}, {"J Down", "J"}, {"p Presets", "p"},
	}
	used := 1
	for i, action := range actions {
		if used+len(action.label) > m.width {
			return actions[:i]
		}
		used += len(action.label) + 2
	}
	return actions
}

func (m *app) ruleActionFooter() string {
	var labels []string
	for _, a := range m.ruleActions() {
		labels = append(labels, a.label)
	}
	return " " + strings.Join(labels, "  ")
}

func (m *app) ruleFooterClick(x int) {
	pos := 1
	for _, a := range m.ruleActions() {
		if x >= pos && x < pos+len(a.label) {
			if a.key == "space" {
				m.key(tea.KeyPressMsg{Code: tea.KeySpace})
			} else {
				m.key(tea.KeyPressMsg{Text: a.key})
			}
			return
		}
		pos += len(a.label) + 2
	}
}
