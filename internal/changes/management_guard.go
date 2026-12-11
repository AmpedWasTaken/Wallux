package changes

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

func guardSocketPorts(data []byte, s Spec) error {
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) == 0 || !strings.Contains(lines[0], "local_address") {
		return fmt.Errorf("management socket inventory malformed")
	}
	end := s.PortEnd
	if end == 0 {
		end = s.Port
	}
	for _, line := range lines[1:] {
		fields := strings.Fields(line)
		if len(fields) < 4 {
			return fmt.Errorf("management socket record malformed")
		}
		_, port, ok := strings.Cut(fields[1], ":")
		n, err := strconv.ParseUint(port, 16, 16)
		if !ok || err != nil {
			return fmt.Errorf("management socket port malformed")
		}
		if int(n) >= s.Port && int(n) <= end {
			return fmt.Errorf("lockout protection: restrictive rule overlaps observed local %s port %d", s.Protocol, n)
		}
	}
	return nil
}
func preflightManaged(inv firewall.Inventory, p Plan) error {
	if err := managedPlan(p); err != nil {
		return err
	}
	if len(inv.Warnings) != 0 {
		return fmt.Errorf("partial inventory; apply refused")
	}
	if err := p.Check(inv); err != nil {
		return err
	}
	rebuilt, err := Build(inv, p.Operations)
	if err != nil {
		return err
	}
	for _, op := range rebuilt.Operations {
		for _, c := range inv.Chains {
			if ChainTarget(c) == op.Target && direction(c) == "output" && op.Spec.Action != "ACCEPT" {
				return fmt.Errorf("lockout protection: restrictive output changes are not supported")
			}
		}
	}
	return managementGuard(rebuilt)
}
