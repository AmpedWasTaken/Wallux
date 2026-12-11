package changes

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

func TestNFTCheckJSON(t *testing.T) {
	i := firewall.Inventory{Sources: []string{"fixture"}, Chains: []firewall.Chain{{Backend: "nftables", Family: "inet", Table: "test", Name: "input", Type: "filter", Hook: "input", Policy: "accept"}}}
	op := Operation{Kind: "add", Target: ChainTarget(i.Chains[0]), Spec: Spec{Action: "DROP", Protocol: "tcp", Port: 443, Peer: "192.0.2.0/24", Interface: "eth0"}}
	p, err := Build(i, []Operation{op})
	if err != nil {
		t.Fatal(err)
	}
	data, err := nftAppendJSON(i, p)
	if err != nil || !json.Valid(data) {
		t.Fatalf("invalid check document: %v", err)
	}
	p.Operations[0].Position = 1
	if _, err = nftAppendJSON(i, p); err == nil {
		t.Fatal("accepted non-append transaction")
	}
	p.Operations[0].Position = 0
	p.Operations[0].Spec.Interface = "eth*"
	if _, err = nftAppendJSON(i, p); err == nil {
		t.Fatal("accepted wildcard interface")
	}
}

func TestNFTIntegration(t *testing.T) {
	if os.Getenv("WALLUX_NFT_INTEGRATION") != "1" {
		t.Skip("requires isolated network namespace fixture")
	}
	ctx := context.Background()
	i := firewall.Collect(ctx)
	var target Target
	for _, c := range i.Chains {
		if c.Backend == "nftables" && c.Family == "inet" && c.Table == "wallux_ci" && c.Name == "input" {
			target = ChainTarget(c)
		}
	}
	if target.Chain == "" {
		t.Fatal("isolated test fixture missing")
	}
	var ops []Operation
	for _, spec := range []Spec{
		{Action: "DROP", Protocol: "tcp", Port: 443, Peer: "192.0.2.0/24", Interface: "lo"},
		{Action: "REJECT", Protocol: "udp", Port: 53, Peer: "2001:db8::/32"},
		{Action: "ACCEPT", Protocol: "tcp", Port: 22, Peer: "192.0.2.1/32"},
		{Action: "DROP", Protocol: "tcp", Port: 8000, PortEnd: 8100, Peer: "192.0.2.0/24", Local: "198.51.100.10/32"},
	} {
		ops = append(ops, Operation{Kind: "add", Target: target, Spec: spec})
	}
	p, err := Build(i, ops)
	if err != nil {
		t.Fatal(err)
	}
	if err = CheckNFT(ctx, p); err != nil {
		t.Fatal(err)
	}
	if err = p.Check(firewall.Collect(ctx)); err != nil {
		t.Fatal("check changed observed configuration", err)
	}
}
