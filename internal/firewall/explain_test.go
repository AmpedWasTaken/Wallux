package firewall

import "testing"

func TestExplainSimpleAndOpaque(t *testing.T) {
	r := Rule{Backend: "iptables-legacy", Chain: "INPUT", Raw: "[1:20] -A INPUT -p tcp --dport 443 -j ACCEPT"}
	if e := Explain(r); e.Action != "ACCEPT" || len(e.Details) != 2 {
		t.Fatalf("%+v", e)
	}
	r.Raw = "-A INPUT -m comment --comment \"-j DROP\" -j ACCEPT"
	if Explain(r).Action != "UNKNOWN" {
		t.Fatal("comment confused parser")
	}
	r.Chain = "DOCKER-USER"
	if e := Explain(r); e.Owner == "Unknown" {
		t.Fatal("missing ownership hint")
	}
	r.Backend = "nftables"
	r.Raw = `{"expr":[{"counter":{"packets":1,"bytes":2}},{"drop":null}]}`
	if Explain(r).Action != "DROP" {
		t.Fatal("missing nft verdict")
	}
}
