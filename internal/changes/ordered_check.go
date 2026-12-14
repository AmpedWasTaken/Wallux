package changes

import (
	"encoding/json"
	"fmt"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

// checkJSON is only used for F3 and nft --check. The live worker continues
// to use the independent append-only encoder and managedPlan gate.
func checkJSON(inv firewall.Inventory, p Plan) ([]byte, error) {
	if err := p.Check(inv); err != nil {
		return nil, err
	}
	if len(inv.Warnings) > 0 {
		return nil, fmt.Errorf("incomplete inventory")
	}
	appendOnly := true
	for _, op := range p.Operations {
		if op.Target.Backend != "nftables" {
			return nil, fmt.Errorf("native nftables required")
		}
		if op.Kind != "add" || op.Position != 0 {
			appendOnly = false
		}
	}
	if appendOnly {
		return nftAppendJSON(inv, p)
	}
	rebuilt, err := Build(inv, p.Operations)
	if err != nil {
		return nil, err
	}
	chains := map[Target]firewall.Chain{}
	for _, c := range inv.Chains {
		chains[ChainTarget(c)] = c
	}
	var commands []obj
	for _, cp := range rebuilt.Chains {
		c := chains[cp.Target]
		// Untouched original rows are stable anchors. Materialize all changes
		// from the final order, never using a handle created in this batch.
		moved := map[Reference]bool{}
		for _, op := range rebuilt.Operations {
			if op.Target == cp.Target && op.Kind == "move" {
				moved[op.Existing] = true
			}
		}
		kept := map[Reference]bool{}
		for _, r := range cp.After {
			if r.Draft == nil && !moved[r.Original] {
				kept[r.Original] = true
			}
		}
		handles := map[Reference]uint64{}
		seen := map[uint64]bool{}
		for _, r := range cp.Before {
			var orig struct {
				Family, Table, Chain string
				Handle               uint64
			}
			if json.Unmarshal([]byte(r.Raw), &orig) != nil || orig.Handle == 0 || seen[orig.Handle] || orig.Family != c.Family || orig.Table != c.Table || orig.Chain != c.Name {
				return nil, fmt.Errorf("missing or ambiguous rule handle in %s", cp.Target)
			}
			handles[r.Original] = orig.Handle
			seen[orig.Handle] = true
			if !kept[r.Original] {
				commands = append(commands, obj{"delete": obj{"rule": obj{"family": c.Family, "table": c.Table, "chain": c.Name, "handle": orig.Handle}}})
			}
		}
		var pending []obj
		flush := func(anchor uint64) {
			for _, rule := range pending {
				action := "add"
				if anchor != 0 {
					action = "insert"
					rule["handle"] = anchor
				}
				commands = append(commands, obj{action: obj{"rule": rule}})
			}
			pending = nil
		}
		for _, r := range cp.After {
			if kept[r.Original] {
				flush(handles[r.Original])
				continue
			}
			var rule obj
			if r.Draft != nil {
				rule, err = typedRule(c, *r.Draft)
				if err != nil {
					return nil, err
				}
			} else {
				// Preserve the expression array as data from the fresh kernel listing.
				// Unknown top-level attributes cannot be reproduced safely.
				var raw map[string]json.RawMessage
				if err = json.Unmarshal([]byte(r.Raw), &raw); err != nil {
					return nil, err
				}
				for key := range raw {
					switch key {
					case "family", "table", "chain", "expr", "handle", "comment":
					default:
						return nil, fmt.Errorf("unsupported rule attribute %q", key)
					}
				}
				var expressions []json.RawMessage
				if json.Unmarshal(raw["expr"], &expressions) != nil || len(expressions) == 0 {
					return nil, fmt.Errorf("missing original expressions")
				}
				rule = obj{"family": c.Family, "table": c.Table, "chain": c.Name, "expr": expressions}
				if comment, ok := raw["comment"]; ok {
					rule["comment"] = comment
				}
			}
			pending = append(pending, rule)
		}
		flush(0)
	}
	return json.Marshal(obj{"nftables": commands})
}
