package changes

import (
	"context"
	"os"
	"testing"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

func TestManagementGuardPorts(t *testing.T) {
	data := []byte("sl local_address rem_address st\n0: 00000000:0016 00000000:0000 0A\n")
	if guardSocketPorts(data, Spec{Protocol: "tcp", Port: 20, PortEnd: 25}) == nil {
		t.Fatal("SSH socket not protected")
	}
	if err := guardSocketPorts(data, Spec{Protocol: "tcp", Port: 443}); err != nil {
		t.Fatal(err)
	}
	if guardSocketPorts([]byte("broken"), Spec{Port: 443}) == nil {
		t.Fatal("malformed inventory accepted")
	}
}
func TestManagedTagScope(t *testing.T) {
	p := Plan{Operations: []Operation{{Kind: "add", Target: Target{"nftables", "inet", "wallux", "input"}}}}
	if err := managedPlan(p); err != nil {
		t.Fatal(err)
	}
	data := []byte(`{"nftables":[{"rule":{"family":"inet","table":"wallux","chain":"input","handle":7,"comment":"wallux:abc:0"}},{"rule":{"family":"inet","table":"other","chain":"input","handle":8,"comment":"other"}}]}`)
	rows, err := parseTagged(data, p, "abc")
	if err != nil || len(rows) != 1 || rows[0].Handle != 7 {
		t.Fatalf("%+v %v", rows, err)
	}
	p.Operations[0].Target.Table = "other"
	if _, err = parseTagged(data, p, "abc"); err == nil {
		t.Fatal("moved tag accepted")
	}
	if managedPlan(p) == nil {
		t.Fatal("unmanaged table accepted")
	}
}
func TestManagedNFTIntegration(t *testing.T) {
	if os.Getenv("WALLUX_NFT_INTEGRATION") != "1" {
		t.Skip("requires disposable network namespace")
	}
	ctx := context.Background()
	inv := firewall.Collect(ctx)
	var target Target
	for _, c := range inv.Chains {
		if c.Backend == "nftables" && c.Table == "wallux" && c.Name == "input" {
			target = ChainTarget(c)
		}
	}
	if target.Chain == "" {
		t.Fatal("fixture missing")
	}
	p, err := Build(inv, []Operation{{Kind: "add", Target: target, Spec: Spec{Action: "ACCEPT", Protocol: "tcp", Peer: "192.0.2.0/24", Port: 443}}})
	if err != nil {
		t.Fatal(err)
	}
	if err = preflightManaged(inv, p); err != nil {
		t.Fatal(err)
	}
	id := "isolated-test"
	data, err := taggedTransaction(inv, p, id)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := rollbackTagged(ctx, p, id); err != nil {
			t.Error(err)
		}
	}()
	if _, err = nftCommand(ctx, data, "--check", "--json", "--file", "-"); err != nil {
		t.Fatal(err)
	}
	if _, err = nftCommand(ctx, data, "--json", "--file", "-"); err != nil {
		t.Fatal(err)
	}
	if err = verifyTagged(ctx, p, id); err != nil {
		t.Fatal(err)
	}
	if err = rollbackTagged(ctx, p, id); err != nil {
		t.Fatal(err)
	}
	if err = p.Check(firewall.Collect(ctx)); err != nil {
		t.Fatal("rollback did not restore observed baseline", err)
	}
}
