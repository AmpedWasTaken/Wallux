package firewall

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

type Rule struct {
	Backend  string  `json:"backend"`
	Family   string  `json:"family"`
	Table    string  `json:"table"`
	Chain    string  `json:"chain"`
	Position int     `json:"position"`
	Raw      string  `json:"raw"`
	Identity string  `json:"identity"`
	Packets  *uint64 `json:"packets,omitempty"`
	Bytes    *uint64 `json:"bytes,omitempty"`
}

// Object retains non-rule nftables records even when their semantics are opaque.
type Object struct {
	Kind, Family, Table, Name, Raw string
}
type Chain struct {
	Backend, Family, Table, Name, Policy string
	Hook                                 string `json:",omitempty"`
	Priority                             string `json:",omitempty"`
	Raw                                  string `json:",omitempty"`
	Type                                 string `json:",omitempty"`
}
type Inventory struct {
	Rules    []Rule
	Chains   []Chain
	Sources  []string
	Warnings []string
	Objects  []Object `json:",omitempty"`
}

func (r Rule) Context() string {
	return fmt.Sprintf("%s/%s/%s/%s", r.Backend, r.Family, r.Table, r.Chain)
}
func fingerprint(parts ...string) string {
	b, _ := json.Marshal(parts)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
func (r *Rule) Identify(canonical string) { r.Identity = fingerprint(r.Context(), canonical) }

type Finding struct{ Level, Title, Evidence, Advice string }

func Audit(i Inventory) []Finding {
	out := []Finding{}
	for _, w := range i.Warnings {
		out = append(out, Finding{"UNKNOWN", "Incomplete collection", w, "Check permissions and backend support; do not assume the firewall is healthy."})
	}
	seen := map[string]bool{}
	for _, r := range i.Rules {
		if r.Identity == "" {
			continue
		}
		if seen[r.Identity] {
			out = append(out, Finding{"REVIEW", "Repeated rule content", fmt.Sprintf("%s rule %d (%s)", r.Context(), r.Position, r.Identity[:min(12, len(r.Identity))]), "Review ordering and side effects. Identical content alone does not justify removal."})
		}
		seen[r.Identity] = true
	}
	for _, c := range i.Chains {
		if c.Policy == "ACCEPT" || c.Policy == "accept" {
			out = append(out, Finding{"INFO", "Accept default policy", c.Backend + "/" + c.Family + "/" + c.Table + "/" + c.Name, "Review against intended policy; other hooks and rules may restrict traffic."})
		}
	}
	return out
}
