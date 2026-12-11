package tui

import (
	"fmt"
	"net/netip"
	"strconv"
	"strings"

	"github.com/AmpedWasTaken/Wallux/internal/changes"
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	tea "github.com/charmbracelet/bubbletea"
)

// A draft is a declarative, local preview. It never executes firewall commands.
type ruleDraft struct {
	target                       firewall.Chain
	action, protocol, port, peer string
	iface                        string
	kind, raw                    string
	existing                     changes.Reference
	position                     int
}

// direction is based on the actual nftables hook, never the chain name.
func direction(c firewall.Chain) string {
	if c.Backend == "nftables" {
		if c.Type == "filter" && (c.Family == "ip" || c.Family == "ip6" || c.Family == "inet") {
			if c.Hook == "input" || c.Hook == "output" {
				return c.Hook
			}
		}
		return ""
	}
	if c.Backend != "iptables-legacy" && c.Backend != "iptables-nft" && c.Backend != "demo" {
		return ""
	}
	if c.Table != "filter" || (c.Family != "ipv4" && c.Family != "ipv6") {
		return ""
	}
	switch c.Name {
	case "INPUT":
		return "input"
	case "OUTPUT":
		return "output"
	}
	return ""
}

func eligibleChains(inv firewall.Inventory) []firewall.Chain {
	out := []firewall.Chain{}
	for _, c := range inv.Chains {
		if direction(c) != "" {
			out = append(out, c)
		}
	}
	return out
}

func (d ruleDraft) validate() error {
	if direction(d.target) == "" {
		return fmt.Errorf("select a supported input or output filter chain")
	}
	if d.action != "ACCEPT" && d.action != "DROP" && d.action != "REJECT" {
		return fmt.Errorf("select an action")
	}
	if d.protocol != "tcp" && d.protocol != "udp" {
		return fmt.Errorf("select TCP or UDP")
	}
	p, err := strconv.Atoi(d.port)
	if err != nil || p < 1 || p > 65535 || strconv.Itoa(p) != d.port {
		return fmt.Errorf("enter one numeric port from 1 to 65535")
	}
	prefix, err := netip.ParsePrefix(d.peer)
	if err != nil || prefix.Addr().Is4In6() || (d.target.Family != "inet" && prefix.Addr().Is4() != (d.target.Family == "ipv4" || d.target.Family == "ip")) {
		return fmt.Errorf("enter a CIDR matching the address family")
	}
	if prefix != prefix.Masked() {
		return fmt.Errorf("enter the network address of the CIDR")
	}
	return nil
}

func (d ruleDraft) summary() string {
	if d.kind == "delete" {
		return fmt.Sprintf("DELETE #%d · %s", d.existing.Position, d.raw)
	}
	if d.kind == "move" {
		return fmt.Sprintf("MOVE #%d → %d", d.existing.Position, d.position)
	}
	label := "Inbound from"
	if direction(d.target) == "output" {
		label = "Outbound to"
	}
	result := fmt.Sprintf("%s · %s %s · %s/%s", d.action, label, d.peer, d.port, strings.ToUpper(d.protocol))
	if d.iface != "" {
		result += " · interface " + d.iface
	}
	if d.kind == "replace" {
		result = fmt.Sprintf("EDIT #%d · %s", d.existing.Position, result)
	}
	return result
}

type builder struct {
	chains               []firewall.Chain
	target, step, offset int
	draft                ruleDraft
	err                  string
	preset               int
	editIndex            int
	advanced             bool
	interfaces           []string
	hover                int
	sourceBaseline       string
	menu                 *selectMenu
	input                cursorInput
}

func newBuilder(inv firewall.Inventory, selected string) *builder {
	b := &builder{chains: eligibleChains(inv), draft: ruleDraft{action: "DROP", protocol: "tcp"}, editIndex: -1, hover: -99}
	for i, c := range b.chains {
		if fmt.Sprintf("%s/%s/%s/%s", c.Backend, c.Family, c.Table, c.Name) == selected {
			b.target = i
			break
		}
	}
	if len(b.chains) > 0 {
		b.draft.target = b.chains[b.target]
	}
	return b
}

var builderSteps = []string{"Target chain", "Action", "Protocol", "Destination port", "Peer CIDR", "Review draft"}

func (b *builder) key(v tea.KeyMsg) bool {
	k := v.String()
	if k == "esc" {
		return false
	}
	if len(b.chains) == 0 {
		return true
	}
	b.err = ""
	if b.step == -1 {
		switch k {
		case "up", "left":
			b.preset = (b.preset + len(presets) - 1) % len(presets)
		case "down", "right":
			b.preset = (b.preset + 1) % len(presets)
		case "enter", "tab":
			p := presets[b.preset]
			b.draft.action, b.draft.protocol, b.draft.port = p.action, p.protocol, p.port
			b.step = 0
		}
		return true
	}
	if k == "shift+tab" && b.step > 0 {
		b.step--
		b.offset = 0
		return true
	}
	if b.step == 5 {
		switch k {
		case "up", "k":
			b.offset = max(0, b.offset-1)
		case "down", "j":
			b.offset++
		case "enter":
			b.err = "Preview only. No changes were applied."
		}
		return true
	}
	switch k {
	case "left", "right", "up", "down":
		if b.step == 0 {
			delta := 1
			if k == "left" || k == "up" {
				delta = -1
			}
			b.target = (b.target + delta + len(b.chains)) % len(b.chains)
			b.draft.target = b.chains[b.target]
		} else if b.step == 1 {
			actions := []string{"DROP", "ACCEPT", "REJECT"}
			for i, a := range actions {
				if a == b.draft.action {
					delta := 1
					if k == "left" || k == "up" {
						delta = -1
					}
					b.draft.action = actions[(i+delta+len(actions))%len(actions)]
					break
				}
			}
		} else if b.step == 2 {
			if b.draft.protocol == "tcp" {
				b.draft.protocol = "udp"
			} else {
				b.draft.protocol = "tcp"
			}
		}
	case "enter", "tab":
		if b.step == 3 {
			p, e := strconv.Atoi(b.draft.port)
			if e != nil || p < 1 || p > 65535 || strconv.Itoa(p) != b.draft.port {
				b.err = "Enter a valid numeric port."
				return true
			}
		}
		if b.step == 4 {
			if err := b.draft.validate(); err != nil {
				b.err = err.Error()
				return true
			}
		}
		b.step++
		b.offset = 0
	default:
		var field *string
		if b.step == 3 {
			field = &b.draft.port
		}
		if b.step == 4 {
			field = &b.draft.peer
		}
		if field != nil {
			if k == "backspace" && len(*field) > 0 {
				*field = (*field)[:len(*field)-1]
			} else if k == "ctrl+u" {
				*field = ""
			} else if v.Type == tea.KeyRunes {
				for _, r := range v.Runes {
					if len(*field) < 64 && ((b.step == 3 && strings.ContainsRune("0123456789", r)) || (b.step == 4 && strings.ContainsRune("0123456789abcdefABCDEF.:/", r))) {
						*field += string(r)
					}
				}
			}
		}
	}
	return true
}

func (b *builder) lines() []string {
	if len(b.chains) == 0 {
		return []string{"No supported target chain found.", "", "Select an existing iptables INPUT/OUTPUT or nftables input/output filter base chain.", "Esc returns to the explorer."}
	}
	if b.step == -1 {
		p := presets[b.preset]
		return []string{"QUICK SETUP", "", "‹ " + p.name + " ›", p.description, "", "Arrow keys choose a preset. Enter continues.", "Every preset requires explicit network and target review."}
	}
	d := b.draft
	rows := []string{fmt.Sprintf("STEP %d OF 6 · %s", b.step+1, builderSteps[b.step]), ""}
	switch b.step {
	case 0:
		rows = append(rows, fmt.Sprintf("‹ %s / %s / %s / %s ›", d.target.Backend, d.target.Family, d.target.Table, d.target.Name), "Use arrow keys to choose the existing chain.")
	case 1:
		rows = append(rows, "‹ "+d.action+" ›", "DROP discards matching traffic. ACCEPT permits matching traffic at this rule.")
	case 2:
		rows = append(rows, "‹ "+strings.ToUpper(d.protocol)+" ›", "Choose the transport protocol.")
	case 3:
		rows = append(rows, "Destination port: "+d.port+"▏", "Enter one port, 1–65535.")
	case 4:
		label := "Source CIDR"
		if direction(d.target) == "output" {
			label = "Destination CIDR"
		}
		rows = append(rows, label+": "+d.peer+"▏", "Enter an explicit network or single-host CIDR.")
	case 5:
		rows = append(rows, "DRAFT ONLY — NOT APPLIED", "", d.summary(), "Target: "+d.target.Backend+" / "+d.target.Family+" / "+d.target.Table+" / "+d.target.Name, "", "Review rule ordering and existing management access.", "An ACCEPT rule may broaden access; a DROP rule may interrupt legitimate connections.", "No insertion position, effective reachability or rollback has been validated.", "Enter queues the draft. Shift+Tab revises. Esc discards.")
	}
	if b.err != "" {
		rows = append(rows, "", b.err)
	}
	return rows
}
