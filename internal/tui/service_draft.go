package tui

import (
	"fmt"
	"net/netip"
	"strconv"
	"strings"

	"github.com/AmpedWasTaken/Wallux/internal/changes"
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	"github.com/AmpedWasTaken/Wallux/internal/host"
)

// A listener supplies a local endpoint only. Never infer a client network.
func serviceBuilder(inv firewall.Inventory, socket host.Socket) (*builder, error) {
	addr, err := netip.ParseAddr(socket.Address)
	proto := strings.TrimSuffix(socket.Protocol, "6")
	if err != nil || addr.Is4In6() || addr.Zone() != "" || addr.IsLinkLocalUnicast() || addr.IsMulticast() ||
		addr.Is6() != strings.HasSuffix(socket.Protocol, "6") || (proto != "tcp" && proto != "udp") || socket.Port == 0 || socket.Port > 65535 {
		return nil, fmt.Errorf("Unsupported service endpoint")
	}
	b := newBuilder(inv, "")
	inputs := b.chains[:0]
	for _, c := range b.chains {
		if direction(c) == "input" && (c.Family == "inet" || addr.Is4() == (c.Family == "ip" || c.Family == "ipv4")) {
			inputs = append(inputs, c)
		}
	}
	if len(inputs) == 0 {
		return nil, fmt.Errorf("No compatible IPv%d input chain", map[bool]int{true: 4, false: 6}[addr.Is4()])
	}
	b.chains = inputs
	b.draft.target = inputs[0]
	b.draft.protocol = proto
	b.draft.port = strconv.FormatUint(socket.Port, 10)
	bits := addr.BitLen()
	if addr.IsUnspecified() {
		bits = 0
	}
	b.draft.local = netip.PrefixFrom(addr, bits).String()
	b.advanced = true
	b.sourceBaseline = changes.Baseline(inv)
	return b, nil
}

func (m *app) draftService() {
	if why := m.actionReason("n"); why != "" {
		m.draftNotice = why
		return
	}
	rows := m.s.visibleSockets()
	if m.s.selected < 0 || m.s.selected >= len(rows) {
		m.draftNotice = "Select a service first"
		return
	}
	b, err := serviceBuilder(m.s.inv, rows[m.s.selected])
	if err != nil {
		m.draftNotice = err.Error()
		return
	}
	m.builder = b
	m.syncBuilderInterfaces()
}
