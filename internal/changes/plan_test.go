package changes

import (
	"testing"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

func TestPlanOperations(t *testing.T) {
	i := firewall.Demo()
	target := ChainTarget(i.Chains[0])
	r := i.Rules[2]
	ref := Reference{r.Position, r.Identity}
	spec := Spec{Action: "DROP", Protocol: "tcp", Port: 443, Peer: "192.0.2.0/24"}
	p, err := Build(i, []Operation{
		{Kind: "replace", Target: target, Existing: ref, Spec: spec},
		{Kind: "move", Target: target, Existing: ref, Position: 1},
		{Kind: "delete", Target: target, Existing: Reference{i.Rules[3].Position, i.Rules[3].Identity}},
		{Kind: "add", Target: target, Spec: spec},
	})
	if err != nil {
		t.Fatal(err)
	}
	c := p.Chains[0]
	if len(c.Before) != 4 || len(c.After) != 4 || c.After[0].Draft == nil || c.After[3].Draft == nil || c.Before[2].Draft != nil || c.After[0].Original != ref {
		t.Fatalf("bad preview: %+v", c)
	}
	if err = p.Check(i); err != nil {
		t.Fatal(err)
	}
	var count uint64 = 900
	i.Rules[0].Packets = &count
	if err = p.Check(i); err != nil {
		t.Fatal("counter change invalidated preview")
	}
	i.Rules[0].Position = 2
	if p.Check(i) == nil {
		t.Fatal("missed observed configuration drift")
	}
}

func TestPlanRejectsInvalid(t *testing.T) {
	i := firewall.Demo()
	target := ChainTarget(i.Chains[0])
	for _, op := range []Operation{
		{Kind: "delete", Target: target, Existing: Reference{1, "wrong"}},
		{Kind: "add", Target: target, Spec: Spec{Action: "ACCEPT", Protocol: "tcp", Port: 0, Peer: "192.0.2.0/24"}},
		{Kind: "add", Target: target, Spec: Spec{Action: "ACCEPT", Protocol: "tcp", Port: 22, Peer: "2001:db8::/32"}},
		{Kind: "move", Target: target, Existing: Reference{1, i.Rules[0].Identity}, Position: 99},
	} {
		if _, err := Build(i, []Operation{op}); err == nil {
			t.Fatalf("accepted %+v", op)
		}
	}
}

func TestBaselinePriorityAndRawCounters(t *testing.T) {
	i := firewall.Inventory{Chains: []firewall.Chain{{Name: "in", Priority: "0", Raw: "[1:12]"}}}
	base := Baseline(i)
	i.Chains[0].Raw = "[2:24]"
	if Baseline(i) != base {
		t.Fatal("volatile raw counters")
	}
	i.Chains[0].Priority = "-10"
	if Baseline(i) == base {
		t.Fatal("priority change missed")
	}
}
