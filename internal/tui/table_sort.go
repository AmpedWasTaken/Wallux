package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	"github.com/AmpedWasTaken/Wallux/internal/host"
)

type sortChoice struct {
	Key  string `json:"key"`
	Desc bool   `json:"descending"`
}

func (s *state) sortRules(rows []firewall.Rule) {
	c := s.ruleSort
	if c.Key == "" {
		return
	}
	actions := map[string]string{}
	if c.Key == "Action" {
		for _, r := range rows {
			actions[r.Identity] = firewall.Explain(r).Action
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		cmp := 0
		switch c.Key {
		case "#":
			cmp = compareUint(uint64(a.Position), uint64(b.Position))
		case "Action":
			cmp = strings.Compare(actions[a.Identity], actions[b.Identity])
		case "Chain":
			cmp = strings.Compare(a.Chain, b.Chain)
		case "Family":
			cmp = strings.Compare(a.Family, b.Family)
		case "Packets":
			// Unknown counters always sort last, including descending.
			if a.Packets == nil {
				return false
			}
			if b.Packets == nil {
				return true
			}
			cmp = compareUint(*a.Packets, *b.Packets)
		}
		if c.Desc {
			return cmp > 0
		}
		return cmp < 0
	})
}
func compareUint(a, b uint64) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

func (s *state) matchesSocket(v host.Socket) bool {
	return s.filter == "" || match(fmt.Sprintf("%-6s %-6d %s %s %s %s", v.Protocol, v.Port, v.Address, v.Binding(), v.Process, v.PID), s.filter)
}

type serviceView struct {
	sort   sortChoice
	filter string
	rows   []host.Socket
}

func (s *state) visibleSockets() []host.Socket {
	if s.filter == "" && s.socketSort.Key == "" {
		return s.host.Sockets
	}
	if v := s.serviceView; v != nil && v.sort == s.socketSort && v.filter == s.filter {
		return v.rows
	}
	out := make([]host.Socket, 0, len(s.host.Sockets))
	for _, v := range s.host.Sockets {
		if s.matchesSocket(v) {
			out = append(out, v)
		}
	}
	c := s.socketSort
	if c.Key != "" {
		sort.SliceStable(out, func(i, j int) bool {
			a, b := out[i], out[j]
			cmp := 0
			switch c.Key {
			case "Proto":
				cmp = strings.Compare(a.Protocol, b.Protocol)
			case "Port":
				cmp = compareUint(a.Port, b.Port)
			case "Process":
				cmp = strings.Compare(a.Process, b.Process)
			case "Binding":
				cmp = strings.Compare(a.Binding(), b.Binding())
			case "Local address":
				cmp = strings.Compare(a.Address, b.Address)
			}
			if c.Desc {
				return cmp > 0
			}
			return cmp < 0
		})
	}
	s.serviceView = &serviceView{s.socketSort, s.filter, out}
	return out
}
func (m *app) currentSort() *sortChoice {
	if m.s.tab == 2 {
		return &m.s.socketSort
	}
	return &m.s.ruleSort
}
func (m *app) sortBy(key string) {
	if key == "Match / details" {
		return
	}
	ref, ok := m.cursorRef()
	m.clearPointer()
	c := m.currentSort()
	if c.Key == key {
		if c.Desc {
			*c = sortChoice{}
		} else {
			c.Desc = true
		}
	} else {
		*c = sortChoice{Key: key}
	}
	if m.s.tab == 1 {
		m.restoreCursor(ref, ok)
	} else {
		m.s.selected = 0
	}
}
func (m *app) cycleSort() {
	ref, ok := m.cursorRef()
	m.clearPointer()
	cols := m.tableColumns(m.layout())
	c := m.currentSort()
	if c.Key != "" && !c.Desc {
		m.sortBy(c.Key)
		return
	}
	index := -1
	for i, col := range cols {
		if col.label == c.Key {
			index = i
			break
		}
	}
	for i := index + 1; i < len(cols); i++ {
		if cols[i].label != "Match / details" {
			m.sortBy(cols[i].label)
			return
		}
	}
	*c = sortChoice{}
	if m.s.tab == 1 {
		m.restoreCursor(ref, ok)
	} else {
		m.s.selected = 0
	}
}

func scrollbar(row, start, total, visible int) string {
	if total <= visible || visible <= 0 {
		return " "
	}
	thumb := max(1, visible*visible/total)
	top := start * (visible - thumb) / max(1, total-visible)
	if row >= top && row < top+thumb {
		return "█"
	}
	return "│"
}
