package changes

import (
	"context"
	"encoding/json"
	"fmt"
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

func mixedOps(inv firewall.Inventory) []Operation {
	var rows []firewall.Rule
	for _, r := range inv.Rules {
		if r.Table == "wallux_order" {
			rows = append(rows, r)
		}
	}
	if len(rows) != 4 {
		return nil
	}
	target := ruleTarget(rows[0])
	ref := func(j int) Reference { return Reference{rows[j].Position, rows[j].Identity} }
	spec := Spec{Action: "DROP", Protocol: "tcp", Peer: "192.0.2.0/24", Port: 9000}
	return []Operation{{Kind: "replace", Target: target, Existing: ref(0), Spec: spec}, {Kind: "delete", Target: target, Existing: ref(1)}, {Kind: "move", Target: target, Existing: ref(3), Position: 1}, {Kind: "add", Target: target, Spec: spec, Position: 2}}
}

func TestOrderedCheck(t *testing.T) {
	i := firewall.Inventory{Sources: []string{"test"}, Chains: []firewall.Chain{{Backend: "nftables", Family: "inet", Table: "wallux_order", Name: "input", Hook: "input", Type: "filter"}}}
	for j := 1; j <= 4; j++ {
		raw := fmt.Sprintf(`{"family":"inet","table":"wallux_order","chain":"input","handle":%d,"expr":[{"accept":null}]}`, j)
		i.Rules = append(i.Rules, firewall.Rule{Backend: "nftables", Family: "inet", Table: "wallux_order", Chain: "input", Position: j, Identity: raw, Raw: raw})
	}
	p, err := Build(i, mixedOps(i))
	if err != nil {
		t.Fatal(err)
	}
	if ManagedScope(p) == nil {
		t.Fatal("mixed live write allowed")
	}
	doc, err := checkJSON(i, p)
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		NFT []map[string]struct{ Rule struct{ Handle int } } `json:"nftables"`
	}
	if json.Unmarshal(doc, &result) != nil || len(result.NFT) != 6 {
		t.Fatal(string(doc))
	}
	for j, h := range []int{1, 2, 4} {
		if result.NFT[j]["delete"].Rule.Handle != h || result.NFT[j+3]["insert"].Rule.Handle != 3 {
			t.Fatal(string(doc))
		}
	}
	i.Rules[1].Raw = i.Rules[0].Raw
	if _, err = checkJSON(i, p); err == nil {
		t.Fatal("accepted duplicate handle")
	}
}
func TestNFTOrderedIntegration(t *testing.T) {
	if os.Getenv("WALLUX_NFT_INTEGRATION") != "1" {
		t.Skip("requires disposable namespace")
	}
	ctx := context.Background()
	i := firewall.Collect(ctx)
	p, err := Build(i, mixedOps(i))
	if err != nil {
		t.Fatal(err)
	}
	if err = CheckNFT(ctx, p); err != nil {
		t.Fatal(err)
	}
	if err = p.Check(firewall.Collect(ctx)); err != nil {
		t.Fatal(err)
	}
}
