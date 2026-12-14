package changes

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

func TestTransactionEvidence(t *testing.T) {
	c := firewall.Chain{Backend: "nftables", Family: "inet", Table: "wallux", Name: "input", Type: "filter", Hook: "input", Policy: "accept"}
	inv := firewall.Inventory{Sources: []string{"nftables"}, Chains: []firewall.Chain{c}}
	ops := []Operation{}
	for _, port := range []int{443, 8080} {
		ops = append(ops, Operation{Kind: "add", Target: ChainTarget(c), Spec: Spec{Action: "ACCEPT", Protocol: "tcp", Port: port, Peer: "192.0.2.1/32"}})
	}
	p, err := Build(inv, ops)
	if err != nil {
		t.Fatal(err)
	}
	data, err := taggedTransaction(inv, p, "drill")
	if err != nil {
		t.Fatal(err)
	}
	type object = map[string]any
	var body struct {
		Nftables []struct{ Add struct{ Rule object } }
	}
	if err = json.Unmarshal(data, &body); err != nil {
		t.Fatal(err)
	}
	entries := []object{{"chain": c}}
	for i, op := range body.Nftables {
		op.Add.Rule["handle"] = 10 + i
		entries = append(entries, object{"rule": op.Add.Rule})
	}
	list := func(rows []object) []byte {
		b, e := json.Marshal(object{"nftables": rows})
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	raw := list(entries)
	rows, err := matchTransaction(raw, p, "drill")
	if err != nil || len(rows) != 2 {
		t.Fatal(err, rows)
	}
	if !receiptMatches(rows, []uint64{10, 11}) || receiptMatches(rows, []uint64{11, 10}) || receiptMatches(rows, []uint64{}) {
		t.Fatal("handle mismatch")
	}
	if !sameExpression([]byte(`[{"match":{"right":"192.0.2.1"}}]`), []byte(`[{"match":{"right":{"prefix":{"addr":"192.0.2.1","len":32}}}}]`)) {
		t.Fatal("host prefix changed")
	}
	for name, b := range map[string][]byte{
		"verdict":   []byte(strings.Replace(string(raw), "accept\":null", "drop\":null", 1)),
		"port":      []byte(strings.Replace(string(raw), "443", "444", 1)),
		"duplicate": list([]object{entries[0], entries[1], entries[1]}),
		"reordered": list([]object{entries[0], entries[2], entries[1]}),
		"partial":   list(entries[:2]),
		"malformed": []byte(`{"nftables":[{"rule":null}]}`),
	} {
		if _, err = matchTransaction(b, p, "drill"); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestRecoveryDriftIntegration(t *testing.T) {
	if os.Getenv("WALLUX_NFT_INTEGRATION") != "1" {
		t.Skip("requires disposable network namespace")
	}
	ctx := context.Background()
	inv := firewall.Collect(ctx)
	target := Target{Backend: "nftables", Family: "inet", Table: "wallux", Chain: "input"}
	p, err := Build(inv, []Operation{{Kind: "add", Target: target, Spec: Spec{Action: "ACCEPT", Protocol: "tcp", Port: 443, Peer: "192.0.2.0/24"}}})
	if err != nil {
		t.Fatal(err)
	}
	if err = preflightManaged(inv, p); err != nil {
		t.Fatal(err)
	}
	const id = "drift"
	data, err := taggedTransaction(inv, p, id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = nftCommand(ctx, data, "--json", "--file", "-"); err != nil {
		t.Fatal(err)
	}
	handles, err := verifyAndRecord(ctx, p, id, nil)
	if err != nil {
		t.Fatal(err)
	}
	// An independent writer changed the rule while preserving its tag.
	change := fmt.Sprintf("replace rule inet wallux input handle %d ip saddr 192.0.2.0/24 tcp dport 8443 accept comment \"wallux:drift:0\"\n", handles[0])
	if _, err = nftCommand(ctx, []byte(change), "--file", "-"); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := nftCommand(ctx, nil, "delete", "rule", "inet", "wallux", "input", "handle", fmt.Sprint(handles[0])); err != nil {
			t.Error(err)
		}
	}()
	if _, err = verifyAndRecord(ctx, p, id, handles); err == nil {
		t.Fatal("kept changed rule")
	}
	if err = rollbackVerified(ctx, p, id, handles); err == nil {
		t.Fatal("deleted changed rule")
	}
	after := firewall.Collect(ctx)
	for _, r := range after.Rules {
		if strings.Contains(r.Raw, tagFor(id, 0)) && strings.Contains(r.Raw, "8443") {
			return
		}
	}
	t.Fatal("independent writer's rule lost")
}
