package firewall

import (
	"encoding/json"
	"strings"
)

// Explanation describes recognized syntax, not the effective packet verdict.
type Explanation struct {
	Conditions    []Condition
	Comment       string
	Unsupported   []string
	Action        string
	Details       []string
	Owner         string
	OwnerEvidence string
}

func Explain(r Rule) Explanation {
	e := Explanation{Action: "UNKNOWN", Owner: "Unknown", OwnerEvidence: "No recognized chain-name hint; ownership is not established."}
	if r.Backend == "nftables" {
		var n struct {
			Comment string
			Expr    []map[string]json.RawMessage
		}
		if json.Unmarshal([]byte(r.Raw), &n) == nil {
			e.Comment = n.Comment
			if n.Comment != "" {
				e.Details = append(e.Details, "Comment: "+n.Comment)
			}
			for _, expr := range n.Expr {
				if len(expr) != 1 {
					e.opaque("expression")
					continue
				}
				for key := range expr {
					switch key {
					case "accept", "drop", "reject", "return":
						e.Action = strings.ToUpper(key)
					case "jump", "goto":
						var dst struct{ Target string }
						if json.Unmarshal(expr[key], &dst) == nil && dst.Target != "" {
							e.Action = strings.ToUpper(key)
							e.Details = append(e.Details, "Target: "+dst.Target)
						} else {
							e.opaque(key)
						}
					case "match":
						if !e.nftMatch(expr[key]) {
							e.opaque("match")
						}
					case "log":
						e.Details = append(e.Details, "Requests logging. Delivery is unknown.")
					case "limit":
						var limit struct {
							Rate uint64
							Per  string
							Inv  bool
						}
						if json.Unmarshal(expr[key], &limit) == nil && limit.Rate > 0 && limit.Per != "" {
							e.Details = append(e.Details, "Rate limit expression: "+string(expr[key]))
						} else {
							e.opaque(key)
						}
					case "snat", "dnat", "masquerade", "redirect":
						e.Details = append(e.Details, "Address translation ("+key+"): "+string(expr[key]))
					case "counter":
						e.Details = append(e.Details, "Counts matching packets and bytes.")
					default:
						e.opaque(key)
					}
				}
			}
		}
	} else {
		// Avoid guessing from comments, quoted arguments, or unknown extensions.
		// Only exact, simple records are interpreted here.
		raw := strings.TrimSpace(r.Raw)
		if strings.HasPrefix(raw, "[") {
			if end := strings.IndexByte(raw, ']'); end >= 0 {
				raw = strings.TrimSpace(raw[end+1:])
			}
		}
		if !strings.ContainsAny(raw, "'\"\\!") {
			f := strings.Fields(raw)
			if len(f) >= 2 && f[0] == "-A" && f[1] == r.Chain {
				valid := true
				for i := 2; i < len(f); i += 2 {
					if i+1 >= len(f) {
						valid = false
						break
					}
					arg := f[i+1]
					switch f[i] {
					case "-p", "--protocol":
						e.condition("Protocol", "==", arg)
					case "-s", "--source":
						e.condition("Source", "==", arg)
					case "-d", "--destination":
						e.condition("Destination", "==", arg)
					case "-i", "--in-interface":
						e.condition("Incoming interface", "==", arg)
					case "-o", "--out-interface":
						e.condition("Outgoing interface", "==", arg)
					case "--dport", "--destination-port":
						e.condition("Destination port", "==", arg)
					case "--sport", "--source-port":
						e.condition("Source port", "==", arg)
					case "--comment":
						e.Comment = arg
						e.Details = append(e.Details, "Comment: "+arg)
					case "-m":
						if arg != "tcp" && arg != "udp" && arg != "conntrack" && arg != "state" && arg != "comment" {
							valid = false
						}
					case "--ctstate", "--state":
						e.condition("Connection state", "==", arg)
					case "-j", "--jump":
						switch arg {
						case "ACCEPT", "DROP", "REJECT", "RETURN":
							e.Action = arg
						default:
							e.Action = "JUMP"
							e.condition("Target", "==", arg)
						}
					default:
						valid = false
					}
				}
				if !valid {
					e.Action = "UNKNOWN"
					e.Details = nil
					e.Conditions = nil
				}
			}
		}
	}
	if e.Action == "UNKNOWN" {
		e.Details = append(e.Details, "Not fully interpreted. Inspect the original rule.")
	}
	// Chain names are hints only: local programs can create arbitrary names.
	for _, h := range []struct{ prefix, owner string }{
		{"DOCKER", "Docker"}, {"ufw-", "UFW"}, {"f2b-", "Fail2Ban"}, {"KUBE-", "Kubernetes"}, {"ts-", "Tailscale"},
	} {
		if r.Chain == h.prefix || strings.HasPrefix(r.Chain, h.prefix+"-") || (strings.HasSuffix(h.prefix, "-") && strings.HasPrefix(r.Chain, h.prefix)) {
			e.Owner = h.owner + " (unverified hint)"
			e.OwnerEvidence = "Chain name: " + r.Chain + ". Name alone does not establish ownership."
			break
		}
	}
	return e
}

func (e Explanation) Meaning() string {
	switch e.Action {
	case "ACCEPT":
		return "An accept verdict at this rule; later hooks may still restrict traffic."
	case "DROP":
		return "Discards matching traffic without a reject response."
	case "REJECT":
		return "Rejects matching traffic with a response where supported."
	case "RETURN":
		return "Returns to the calling chain or base-chain policy."
	case "JUMP", "GOTO":
		return "Transfers evaluation to another target or chain; inspect the original."
	default:
		return "Effective behavior is not established."
	}
}
