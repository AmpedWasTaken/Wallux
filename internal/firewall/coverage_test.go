package firewall

import (
	"strings"
	"testing"
)

func TestRetainObjects(t *testing.T) {
	i, err := ParseNFT([]byte(`{"nftables":[{"table":{"family":"inet","name":"host"}},{"chain":{"family":"inet","table":"host","name":"in","prio":-5}},{"set":{"name":"peers","elem":[1]}},{"new_type":{"opaque":1}}]}`))
	if err != nil || len(i.Objects) != 3 || len(i.Warnings) != 2 || i.Chains[0].Priority != "-5" || !strings.Contains(i.Objects[1].Raw, "elem") {
		t.Fatal(i, err)
	}
	for _, bad := range []string{`{"nftables":[{}]}`, `{"nftables":[{"chain":null}]}`, `{"nftables":[{"table":{}}]}`} {
		if _, err := ParseNFT([]byte(bad)); err == nil {
			t.Fatal(bad)
		}
	}
	if len(Audit(Inventory{Rules: []Rule{{Identity: "x"}, {Identity: "x"}}})) != 1 {
		t.Fatal("short identity")
	}
}
func FuzzInventory(f *testing.F) {
	f.Add([]byte(`{"nftables":[]}`))
	f.Add([]byte("*filter\n:INPUT DROP [0:0]\nCOMMIT\n"))
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) > 65536 {
			return
		}
		n, _ := ParseNFT(b)
		i, _ := ParseIPTables(b, "ipv4", "legacy")
		for _, inv := range []Inventory{i, n} {
			Audit(inv)
			for _, r := range inv.Rules {
				Explain(r)
			}
		}
	})
}
