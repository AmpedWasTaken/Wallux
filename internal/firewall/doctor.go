package firewall

import (
	"fmt"
	"strings"
)

type Finding struct {
	ID, Check, Level, Title, Evidence, Advice, Confidence, Limit string
	Context                                                      string
	Position                                                     int
}

func (f Finding) Summary() string { return fmt.Sprintf("[%s] %s — %s", f.Level, f.Title, f.Evidence) }

func Audit(i Inventory) []Finding {
	out := []Finding{}
	add := func(check, level, title, evidence, advice, limit, context string, position int) {
		confidence := "Observed"
		if level == "UNKNOWN" {
			confidence = "Unknown"
		}
		id := fingerprint(check, context, fmt.Sprint(position), evidence)
		out = append(out, Finding{ID: check + "-" + id[:16], Check: check, Level: level, Title: title, Evidence: evidence, Advice: advice, Confidence: confidence, Limit: limit, Context: context, Position: position})
	}
	for _, w := range i.Warnings {
		add("collection", "UNKNOWN", "Incomplete collection", w, "Check permissions and backend support.", "Missing data prevents complete analysis.", "", 0)
	}
	seen := map[string]bool{}
	for _, r := range i.Rules {
		if r.Identity == "" {
			continue
		}
		if seen[r.Identity] {
			add("repeat", "REVIEW", "Repeated rule content", fmt.Sprintf("%s rule %d (%s)", r.Context(), r.Position, r.Identity[:min(12, len(r.Identity))]), "Review ordering and side effects before editing.", "Identical content alone does not justify removal.", r.Context(), r.Position)
		}
		seen[r.Identity] = true
	}
	type peer struct{ backend, table, name string }
	v4 := map[peer]string{}
	for _, c := range i.Chains {
		if (c.Family == "ipv4" || c.Family == "ip") && c.Policy != "" {
			v4[peer{c.Backend, c.Table, c.Name}] = c.Policy
		}
	}
	for _, c := range i.Chains {
		target := c.Backend + "/" + c.Family + "/" + c.Table + "/" + c.Name
		if strings.EqualFold(c.Policy, "accept") {
			add("policy", "INFO", "Accept default policy", target, "Review against intended policy.", "Other hooks and rules may restrict traffic.", target, 0)
		}
		if c.Family == "ipv6" || c.Family == "ip6" {
			if other := v4[peer{c.Backend, c.Table, c.Name}]; other != "" && c.Policy != "" && !strings.EqualFold(other, c.Policy) {
				add("families", "REVIEW", "Different IPv4 and IPv6 policies", fmt.Sprintf("%s · IPv4 %s, IPv6 %s", target, other, c.Policy), "Check the intended policy for each family.", "Matching names do not prove identical roles.", target, 0)
			}
		}
	}
	return out
}

// Doctor reports syntax coverage separately from configuration observations.
func Doctor(i Inventory) []Finding {
	out := Audit(i)
	if len(i.Sources) == 0 && len(i.Warnings) == 0 {
		out = append(out, Finding{ID: "inventory-empty", Check: "collection", Level: "UNKNOWN", Title: "No successful source", Evidence: "No inventory source reported.", Confidence: "Unknown", Advice: "Refresh inventory and check local permissions.", Limit: "No coverage established."})
	}
	var opaque, hints int
	var first Rule
	for _, r := range i.Rules {
		e := Explain(r)
		if len(e.Unsupported) > 0 || e.Action == "UNKNOWN" {
			if opaque == 0 {
				first = r
			}
			opaque++
		}
		if e.Owner != "Unknown" {
			hints++
		}
	}
	if opaque > 0 {
		out = append(out, Finding{ID: "syntax-coverage", Check: "syntax", Level: "UNKNOWN", Confidence: "Unknown", Title: "Partial rule interpretation", Evidence: fmt.Sprintf("%d rules have unknown operations or verdicts.", opaque), Context: first.Context(), Position: first.Position, Advice: "Read the original syntax for the affected rules.", Limit: "Unrecognized expressions can affect evaluation."})
	}
	if hints > 0 {
		out = append(out, Finding{ID: "manager-hints", Check: "ownership", Level: "UNKNOWN", Confidence: "Unknown", Title: "Unverified manager hints", Evidence: fmt.Sprintf("%d rules in chains with manager-like names.", hints), Advice: "Confirm the controlling service locally before changing configuration.", Limit: "Names cannot establish ownership."})
	}
	return out
}
