package tui

import (
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	"sort"
	"strings"
)

func (s *state) visibleFindings() []firewall.Finding {
	var out []firewall.Finding
	for _, f := range s.findings() {
		if match(f.Summary()+" "+f.ID, s.filter) {
			out = append(out, f)
		}
	}
	if s.byLevel {
		rank := map[string]int{"UNKNOWN": 0, "REVIEW": 1, "INFO": 2}
		sort.SliceStable(out, func(a, b int) bool { return rank[out[a].Level] < rank[out[b].Level] })
	}
	return out
}
func (m *app) openAffected() {
	s := &m.s
	rows := s.visibleFindings()
	if s.selected < 0 || s.selected >= len(rows) {
		return
	}
	f := rows[s.selected]
	if f.Context == "" {
		m.settingsNotice = "No linked chain or rule for this observation."
		return
	}
	m.setTab(tabRules)
	s.chain = f.Context
	if f.Position > 0 {
		s.selected = -1
		for i, r := range s.visibleRules() {
			if r.Position == f.Position {
				s.selected = i
				break
			}
		}
	}
}
func findingDetails(f firewall.Finding) []string {
	lines := []string{f.Title, "Level: " + f.Level, "Confidence: " + f.Confidence, "", "EVIDENCE", f.Evidence, "", "REVIEW", f.Advice, "", "LIMITS", f.Limit, "", f.ID}
	if strings.TrimSpace(f.Context) != "" {
		lines = append(lines, "", "f · Open affected rules")
	}
	return lines
}
