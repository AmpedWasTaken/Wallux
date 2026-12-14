package changes

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/netip"
	"reflect"
	"strings"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

// A comment alone is insufficient to identify a transaction. Decode the
// numeric kernel listing, derive the expected expressions from typed operations
// and compare each chain's append order. Never evaluate arbitrary syntax.
func matchTransaction(data []byte, p Plan, id string) ([]taggedRule, error) {
	rows, err := parseTagged(data, p, id)
	if err != nil {
		return nil, err
	}
	inv, err := firewall.ParseNFT(data)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return rows, nil
	}
	if len(rows) != len(p.Operations) {
		return nil, fmt.Errorf("partial transaction, manual review required")
	}
	shape := firewall.Inventory{Chains: inv.Chains, Sources: []string{"nftables"}}
	typed, err := Build(shape, p.Operations)
	if err != nil {
		return nil, err
	}
	expected, err := taggedTransaction(shape, typed, id)
	if err != nil {
		return nil, err
	}
	var document struct {
		NFT []struct {
			Add struct {
				Rule struct{ Expr json.RawMessage }
			}
		} `json:"nftables"`
	}
	if err = json.Unmarshal(expected, &document); err != nil {
		return nil, err
	}
	if len(document.NFT) != len(p.Operations) {
		return nil, fmt.Errorf("invalid expected transaction")
	}
	order := map[Target][]int{}
	for index, op := range p.Operations {
		order[op.Target] = append(order[op.Target], index)
	}
	for _, rule := range inv.Rules {
		var raw struct {
			Comment string
			Expr    json.RawMessage
		}
		if err = json.Unmarshal([]byte(rule.Raw), &raw); err != nil {
			return nil, err
		}
		if !strings.HasPrefix(raw.Comment, "wallux:"+id+":") {
			continue
		}
		target := ruleTarget(rule)
		pending := order[target]
		if len(pending) == 0 || raw.Comment != tagFor(id, pending[0]) {
			return nil, fmt.Errorf("transaction order changed, manual review required")
		}
		want := document.NFT[pending[0]].Add.Rule.Expr
		if !sameExpression(raw.Expr, want) {
			return nil, fmt.Errorf("transaction content changed or unsupported representation for %s, manual review required", raw.Comment)
		}
		order[target] = pending[1:]
	}
	return rows, nil
}

func receiptMatches(rows []taggedRule, handles []uint64) bool {
	// An interruption before the first verification leaves no receipt.
	if handles == nil {
		return true
	}
	if len(handles) != len(rows) {
		return false
	}
	for i, r := range rows {
		if r.Handle != handles[i] {
			return false
		}
	}
	return true
}

func sameExpression(got, want json.RawMessage) bool {
	decode := func(data []byte) ([]map[string]any, error) {
		var expr []map[string]any
		d := json.NewDecoder(bytes.NewReader(data))
		d.UseNumber()
		if err := d.Decode(&expr); err != nil {
			return nil, err
		}
		for _, stmt := range expr {
			// nft may display a full-length address prefix as a single host.
			if match, ok := stmt["match"].(map[string]any); ok {
				right, _ := match["right"].(map[string]any)
				prefix, _ := right["prefix"].(map[string]any)
				if len(right) == 1 && len(prefix) == 2 {
					addr, _ := prefix["addr"].(string)
					ip, err := netip.ParseAddr(addr)
					if err == nil && prefix["len"] == json.Number(fmt.Sprint(ip.BitLen())) {
						match["right"] = ip.String()
					}
				}
			}
			if reject, ok := stmt["reject"].(map[string]any); ok && len(reject) == 0 {
				stmt["reject"] = nil
			}
		}
		return expr, nil
	}
	a, err := decode(got)
	if err != nil || len(a) == 0 {
		return false
	}
	b, err := decode(want)
	return err == nil && reflect.DeepEqual(a, b)
}
