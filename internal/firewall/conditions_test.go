package firewall

import (
	"strings"
	"testing"
)

func TestConditionFilters(t *testing.T) {
	r := Rule{Backend: "nftables", Family: "inet", Chain: "input", Table: "filter", Raw: `{"comment":"edge https","expr":[{"match":{"left":{"payload":{"protocol":"ip6","field":"saddr"}},"op":"==","right":{"prefix":{"addr":"2001:db8::","len":32}}}},{"match":{"op":"==","left":{"payload":{"protocol":"tcp","field":"dport"}},"right":443}},{"match":{"op":"!=","left":{"meta":{"key":"iifname"}},"right":"lo"}},{"match":{"op":"in","left":{"ct":{"key":"state"}},"right":{"set":["new","established"]}}},{"future":{}},{"accept":null}]}`}
	e := Explain(r)
	if len(e.Unsupported) != 1 || !strings.Contains(strings.Join(e.Details, " "), "!= lo") {
		t.Fatal(e)
	}
	if !Filter(r, "chain:input table:filter family:inet src:2001:db8::/32 port:443 proto:TCP interface:lo action:accept comment:edge state:new") {
		t.Fatal(e)
	}
	if Filter(r, "port:44") || Filter(r, "proto:udp") {
		t.Fatal("false match")
	}
	r.Raw = `{"expr":[{"match":{"op":"==","left":{"payload":{"protocol":"tcp","field":"dport"}},"right":{"range":[80,90]}}},{"jump":{"target":"services"}}]}`
	if !Filter(r, "port:80-90 action:jump") {
		t.Fatal(Explain(r))
	}
}

func TestDoctorPolicyScope(t *testing.T) {
	i := Inventory{Sources: []string{"test"}, Chains: []Chain{{Family: "ip", Name: "INPUT", Table: "test", Policy: "drop"}, {Family: "ip6", Name: "INPUT", Table: "test", Policy: "accept"}}}
	a := Doctor(i)
	b := Doctor(i)
	if len(a) != 2 || a[1].ID != b[1].ID || a[1].Check != "families" {
		t.Fatal(a)
	}
	i.Chains[0].Table = "other"
	if len(Doctor(i)) != 1 {
		t.Fatal("compared unrelated objects")
	}
}
