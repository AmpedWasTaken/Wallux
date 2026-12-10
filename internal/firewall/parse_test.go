package firewall

import "testing"

func TestIPTablesIdentity(t *testing.T) {
	a, e := ParseIPTables([]byte("*filter\n:INPUT DROP [0:0]\n[1:20] -A INPUT -j DROP\n[2:30] -A INPUT -j DROP\nCOMMIT\n"), "ipv4", "legacy")
	if e != nil || len(a.Rules) != 2 {
		t.Fatalf("%+v %v", a, e)
	}
	if a.Rules[0].Identity != a.Rules[1].Identity || *a.Rules[1].Packets != 2 {
		t.Fatal("counter identity")
	}
	if len(Audit(a)) != 1 {
		t.Fatal("duplicate observation missing")
	}
}
func TestNFTCounter(t *testing.T) {
	a, e := ParseNFT([]byte(`{"nftables":[{"rule":{"family":"inet","table":"f","chain":"in","expr":[{"counter":{"packets":1,"bytes":42}},{"accept":null}]}},{"rule":{"family":"inet","table":"f","chain":"in","expr":[{"counter":{"packets":9,"bytes":99}},{"accept":null}]}}]}`))
	if e != nil || len(a.Rules) != 2 || a.Rules[0].Identity != a.Rules[1].Identity {
		t.Fatalf("%+v %v", a, e)
	}
}
func TestIncomplete(t *testing.T) {
	if _, e := ParseIPTables([]byte("*filter\n"), "ipv4", "legacy"); e == nil {
		t.Fatal("expected error")
	}
	if _, e := ParseNFT([]byte("{}")); e == nil {
		t.Fatal("expected error")
	}
}
