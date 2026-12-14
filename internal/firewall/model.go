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
