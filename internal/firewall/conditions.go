package firewall

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"strconv"
	"strings"
)

// Condition describes an explicit operand. It never predicts packet reachability.
type Condition struct{ Field, Operator, Value string }

func (e *Explanation) condition(field, op, value string) {
	e.Conditions = append(e.Conditions, Condition{field, op, value})
	label := field + ": "
	if op != "==" {
		label += op + " "
	}
	e.Details = append(e.Details, label+value)
}

func scalar(raw json.RawMessage) string {
	var v any
	d := json.NewDecoder(strings.NewReader(string(raw)))
	d.UseNumber()
	if d.Decode(&v) != nil {
		return ""
	}
	switch n := v.(type) {
	case string:
		return n
	case json.Number:
		return n.String()
	}
	return ""
}

func operand(raw json.RawMessage) string {
	if v := scalar(raw); v != "" {
		return v
	}
	var obj map[string]json.RawMessage
	if json.Unmarshal(raw, &obj) != nil || len(obj) != 1 {
		return ""
	}
	if b, ok := obj["prefix"]; ok {
		var prefix struct {
			Addr string
			Len  *int
		}
		if json.Unmarshal(b, &prefix) == nil && prefix.Len != nil {
			text := prefix.Addr + "/" + strconv.Itoa(*prefix.Len)
			if _, err := netip.ParsePrefix(text); err == nil {
				return text
			}
		}
	}
	for _, k := range []string{"range", "set"} {
		var list []json.RawMessage
		if json.Unmarshal(obj[k], &list) != nil || len(list) == 0 || len(list) > 64 {
			continue
		}
		var parts []string
		for _, item := range list {
			v := scalar(item)
			if v == "" {
				return ""
			}
			parts = append(parts, v)
		}
		if k == "set" {
			return "{" + strings.Join(parts, ", ") + "}"
		}
		if len(parts) == 2 {
			return strings.Join(parts, "-")
		}
	}
	return ""
}

func (e *Explanation) nftMatch(raw json.RawMessage) bool {
	var match struct {
		Op    string
		Left  map[string]struct{ Protocol, Field, Key string }
		Right json.RawMessage
	}
	if json.Unmarshal(raw, &match) != nil || len(match.Left) != 1 {
		return false
	}
	switch match.Op {
	case "==", "!=", "in", "<", "<=", ">", ">=":
	default:
		return false
	}
	value := operand(match.Right)
	if value == "" {
		return false
	}
	field := ""
	if p, ok := match.Left["payload"]; ok {
		switch p.Protocol {
		case "tcp", "udp", "sctp":
			field = map[string]string{"sport": "Source port", "dport": "Destination port"}[p.Field]
			if field != "" {
				e.condition("Protocol", "==", p.Protocol)
			}
		case "ip", "ip6":
			field = map[string]string{"saddr": "Source", "daddr": "Destination", "protocol": "Protocol", "nexthdr": "IPv6 next header"}[p.Field]
		}
	} else if meta, ok := match.Left["meta"]; ok {
		field = map[string]string{"iifname": "Incoming interface", "oifname": "Outgoing interface", "l4proto": "Protocol", "nfproto": "Network family"}[meta.Key]
	} else if match.Left["ct"].Key == "state" {
		field = "Connection state"
	}
	if field == "" {
		return false
	}
	e.condition(field, match.Op, value)
	return true
}
func (e *Explanation) opaque(kind string) {
	e.Unsupported = append(e.Unsupported, kind)
	e.Details = append(e.Details, fmt.Sprintf("Unknown %s semantics. Inspect original syntax.", kind))
}

// Filter matches displayed attributes, including references in negated conditions.
// Free text still searches the exact original syntax and backend context.
func Filter(r Rule, query string) bool {
	var e *Explanation
	var plain []string
	for _, word := range strings.Fields(strings.ToLower(query)) {
		key, value, ok := strings.Cut(word, ":")
		if !ok || value == "" {
			plain = append(plain, word)
			continue
		}
		var got string
		switch key {
		case "backend":
			got = r.Backend
		case "family":
			got = r.Family
		case "chain":
			got = r.Chain
		case "table":
			got = r.Table
		case "action", "owner", "comment", "protocol", "proto", "source", "src", "destination", "dst", "port", "interface", "state":
			if e == nil {
				parsed := Explain(r)
				e = &parsed
			}
			switch key {
			case "action":
				got = e.Action
			case "owner":
				got = e.Owner
			case "comment":
				got = e.Comment
			default:
				found := false
				for _, c := range e.Conditions {
					valid := false
					switch key {
					case "protocol", "proto":
						valid = c.Field == "Protocol"
					case "source", "src":
						valid = c.Field == "Source"
					case "destination", "dst":
						valid = c.Field == "Destination"
					case "interface":
						valid = strings.HasSuffix(c.Field, " interface")
					case "port":
						valid = strings.HasSuffix(c.Field, " port")
					case "state":
						valid = c.Field == "Connection state"
					}
					if !valid {
						continue
					}
					if key == "port" && portMatch(c.Value, value) || key != "port" && strings.Contains(strings.ToLower(c.Value), value) {
						found = true
						break
					}
				}
				if !found {
					return false
				}
				continue
			}
		default:
			plain = append(plain, word)
			continue
		}
		if key == "owner" || key == "comment" {
			if !strings.Contains(strings.ToLower(got), value) {
				return false
			}
		} else if !strings.EqualFold(got, value) {
			return false
		}
	}
	return len(plain) == 0 || strings.Contains(strings.ToLower(r.Context()+" "+r.Raw), strings.Join(plain, " "))
}

// A port reference matches whole members and inclusive range operands.
// Unknown named sets stay opaque.
func portMatch(operand, query string) bool {
	if strings.EqualFold(operand, query) {
		return true
	}
	n, err := strconv.ParseUint(query, 10, 16)
	if err != nil {
		return false
	}
	for _, part := range strings.Split(strings.Trim(operand, "{}"), ",") {
		part = strings.TrimSpace(part)
		if part == query {
			return true
		}
		lo, hi, pair := strings.Cut(strings.ReplaceAll(part, ":", "-"), "-")
		if !pair {
			continue
		}
		a, e1 := strconv.ParseUint(lo, 10, 16)
		b, e2 := strconv.ParseUint(hi, 10, 16)
		if e1 == nil && e2 == nil && a <= n && n <= b {
			return true
		}
	}
	return false
}
