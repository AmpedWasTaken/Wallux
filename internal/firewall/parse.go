package firewall

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

func ParseIPTables(data []byte, family, backend string) (Inventory, error) {
	var out Inventory
	table := ""
	pos := map[string]int{}
	s := bufio.NewScanner(bytes.NewReader(data))
	s.Buffer(make([]byte, 4096), 4<<20)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "*") {
			if table != "" || line == "*" {
				return out, fmt.Errorf("nested table")
			}
			table = strings.TrimPrefix(line, "*")
			continue
		}
		if line == "COMMIT" {
			if table == "" {
				return out, fmt.Errorf("unexpected COMMIT")
			}
			table = ""
			continue
		}
		if table == "" {
			return out, fmt.Errorf("record outside table")
		}
		if strings.HasPrefix(line, ":") {
			f := strings.Fields(line)
			if len(f) < 2 || f[0] == ":" {
				return out, fmt.Errorf("invalid chain")
			}
			out.Chains = append(out.Chains, Chain{Backend: backend, Family: family, Table: table, Name: strings.TrimPrefix(f[0], ":"), Policy: f[1], Raw: line})
			continue
		}
		raw := line
		var packets, octets *uint64
		if strings.HasPrefix(line, "[") {
			end := strings.IndexByte(line, ']')
			if end < 0 {
				return out, fmt.Errorf("invalid counter")
			}
			f := strings.Split(line[1:end], ":")
			if len(f) != 2 {
				return out, fmt.Errorf("invalid counter")
			}
			p, e := strconv.ParseUint(f[0], 10, 64)
			if e != nil {
				return out, e
			}
			b, e := strconv.ParseUint(f[1], 10, 64)
			if e != nil {
				return out, e
			}
			packets = &p
			octets = &b
			line = strings.TrimSpace(line[end+1:])
		}
		f := strings.Fields(line)
		if len(f) < 2 || f[0] != "-A" {
			return out, fmt.Errorf("unsupported rule record")
		}
		key := table + "/" + f[1]
		pos[key]++
		r := Rule{Backend: backend, Family: family, Table: table, Chain: f[1], Position: pos[key], Raw: raw, Packets: packets, Bytes: octets}
		r.Identify(line)
		out.Rules = append(out.Rules, r)
	}
	if e := s.Err(); e != nil {
		return out, e
	}
	if table != "" {
		return out, fmt.Errorf("missing COMMIT")
	}
	return out, nil
}
func ParseNFT(data []byte) (Inventory, error) {
	var out Inventory
	var doc struct {
		NFT []map[string]json.RawMessage `json:"nftables"`
	}
	if e := json.Unmarshal(data, &doc); e != nil {
		return out, e
	}
	if doc.NFT == nil {
		return out, fmt.Errorf("missing nftables array")
	}
	pos := map[string]int{}
	for _, entry := range doc.NFT {
		if len(entry) != 1 {
			return out, fmt.Errorf("expected exactly one nft object per entry")
		}
		if raw, ok := entry["chain"]; ok {
			var c struct {
				Family, Table, Name, Policy, Hook, Type string
				Prio                                    json.RawMessage
			}
			if e := json.Unmarshal(raw, &c); e != nil {
				return out, e
			}
			if c.Family == "" || c.Table == "" || c.Name == "" {
				return out, fmt.Errorf("incomplete nft chain")
			}
			out.Chains = append(out.Chains, Chain{Backend: "nftables", Raw: string(raw), Priority: string(c.Prio), Family: c.Family, Table: c.Table, Name: c.Name, Policy: c.Policy, Hook: c.Hook, Type: c.Type})
		}
		if raw, ok := entry["rule"]; ok {
			var n struct {
				Family, Table, Chain string
				Expr                 []json.RawMessage
				Comment              string
			}
			if e := json.Unmarshal(raw, &n); e != nil {
				return out, e
			}
			if n.Family == "" || n.Table == "" || n.Chain == "" || n.Expr == nil {
				return out, fmt.Errorf("incomplete nft rule")
			}
			r := Rule{Backend: "nftables", Family: n.Family, Table: n.Table, Chain: n.Chain, Raw: string(raw)}
			pos[r.Context()]++
			r.Position = pos[r.Context()]
			// Canonicalize JSON objects without reordering expression arrays. Only
			// strip volatile values from anonymous counter expressions.
			var canonical []any
			for _, expr := range n.Expr {
				var v any
				d := json.NewDecoder(bytes.NewReader(expr))
				d.UseNumber()
				if e := d.Decode(&v); e != nil {
					return out, e
				}
				if obj, ok := v.(map[string]any); ok && len(obj) == 1 {
					if counter, ok := obj["counter"].(map[string]any); ok && len(counter) == 2 {
						p, pok := counter["packets"].(json.Number)
						b, bok := counter["bytes"].(json.Number)
						if pok && bok {
							pv, pe := strconv.ParseUint(string(p), 10, 64)
							bv, be := strconv.ParseUint(string(b), 10, 64)
							if pe == nil && be == nil {
								r.Packets = &pv
								r.Bytes = &bv
								obj["counter"] = map[string]any{}
							}
						}
					}
				}
				canonical = append(canonical, v)
			}
			b, e := json.Marshal(canonical)
			if e != nil {
				return out, e
			}
			r.Identify(fingerprint(string(b), n.Comment))
			out.Rules = append(out.Rules, r)
		}
		for k, raw := range entry {
			switch k {
			case "rule", "chain", "metainfo":
				continue
			}
			var meta struct{ Family, Table, Name string }
			if err := json.Unmarshal(raw, &meta); err != nil && k == "table" {
				return out, fmt.Errorf("invalid nft table: %w", err)
			}
			if k == "table" && (meta.Family == "" || meta.Name == "") {
				return out, fmt.Errorf("incomplete nft table")
			}
			out.Objects = append(out.Objects, Object{k, meta.Family, meta.Table, meta.Name, string(raw)})
			if k != "table" {
				out.Warnings = append(out.Warnings, "NFT "+k+" retained as raw JSON, semantic analysis incomplete")
			}
		}
	}
	return out, nil
}
