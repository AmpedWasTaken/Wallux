package tui

import (
	"context"
	"fmt"
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	"github.com/AmpedWasTaken/Wallux/internal/host"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const reset = "\x1b[0m"
const accent = "\x1b[38;5;112m"
const muted = "\x1b[38;5;245m"
const bold = "\x1b[1m"

type state struct {
	inv                     firewall.Inventory
	host                    host.State
	demo                    bool
	tab, selected           int
	filter                  string
	search, detail, loading bool
	updated                 time.Time
}

var tabs = []string{"Overview", "Rules", "Services", "Traffic", "Audit", "History"}

type result struct {
	inv  firewall.Inventory
	host host.State
}

func collect(ctx context.Context, demo bool) result {
	if demo {
		return result{firewall.Demo(), host.Demo()}
	}
	return result{firewall.Collect(ctx), host.Read()}
}
func stty(args ...string) (string, error) {
	c := exec.Command("/bin/stty", args...)
	c.Stdin = os.Stdin
	b, e := c.Output()
	return strings.TrimSpace(string(b)), e
}
func dimensions() (int, int) {
	s, e := stty("size")
	if e == nil {
		f := strings.Fields(s)
		if len(f) == 2 {
			h, _ := strconv.Atoi(f[0])
			w, _ := strconv.Atoi(f[1])
			if w > 0 && h > 0 {
				return w, h
			}
		}
	}
	return 80, 24
}
func safe(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf) {
			return ' '
		}
		return r
	}, s)
}
func clip(s string, w int) string {
	s = safe(s)
	r := []rune(s)
	if w <= 0 {
		return ""
	}
	if len(r) > w {
		if w < 2 {
			return string(r[:w])
		}
		return string(r[:w-1]) + "…"
	}
	return s
}
func pad(s string, w int) string {
	s = clip(s, w)
	return s + strings.Repeat(" ", max(0, w-len([]rune(s))))
}
func match(s, f string) bool { return strings.Contains(strings.ToLower(s), strings.ToLower(f)) }
func (s *state) rows() []string {
	var rows []string
	switch s.tab {
	case 0:
		rows = append(rows, fmt.Sprintf("  %d rules     %d chains     %d audit observations", len(s.inv.Rules), len(s.inv.Chains), len(firewall.Audit(s.inv))), "", "  COLLECTION SOURCES")
		for _, v := range s.inv.Sources {
			rows = append(rows, "  • "+v)
		}
		if len(s.inv.Sources) == 0 {
			rows = append(rows, "  No firewall data available")
		}
		rows = append(rows, "", "  COVERAGE / WARNINGS")
		for _, v := range s.inv.Warnings {
			rows = append(rows, "  ! "+v)
		}
		for _, v := range s.host.Warnings {
			rows = append(rows, "  ! "+v)
		}
		if len(s.inv.Warnings)+len(s.host.Warnings) == 0 {
			rows = append(rows, "  No collection warnings; this is not a security verdict.")
		}
		rows = append(rows, "", "  CHAIN POLICIES")
		for _, c := range s.inv.Chains {
			rows = append(rows, fmt.Sprintf("  %s/%s/%s  policy: %s", c.Family, c.Table, c.Name, c.Policy))
		}
	case 1:
		for _, r := range s.inv.Rules {
			if match(r.Context()+" "+r.Raw, s.filter) {
				counter := ""
				if r.Packets != nil {
					counter = fmt.Sprintf(" [%d pkts]", *r.Packets)
				}
				rows = append(rows, fmt.Sprintf("%s/%s/%s #%d%s  %s", r.Family, r.Table, r.Chain, r.Position, counter, r.Raw))
			}
		}
	case 2:
		for _, v := range s.host.Sockets {
			line := fmt.Sprintf("%-6s %-6d %s (kernel hex)", v.Protocol, v.Port, v.Address)
			if match(line, s.filter) {
				rows = append(rows, line)
			}
		}
	case 3:
		rows = append(rows, "  Cumulative interface counters — not live rates", "")
		for _, v := range s.host.Interfaces {
			rows = append(rows, fmt.Sprintf("  %-12s RX %d B / %d pkts", v.Name, v.RxBytes, v.RxPackets), fmt.Sprintf("  %-12s TX %d B / %d pkts", "", v.TxBytes, v.TxPackets))
		}
	case 4:
		for _, f := range firewall.Audit(s.inv) {
			line := fmt.Sprintf("[%s] %s — %s", f.Level, f.Title, f.Evidence)
			if match(line, s.filter) {
				rows = append(rows, line)
			}
		}
	case 5:
		rows = append(rows, "  Save an explicit local snapshot:", "  wallux snapshot create FILE", "", "  Compare rule membership:", "  wallux diff OLD NEW", "", "  Interactive history and policy/order diffs are planned.")
	}
	return rows
}
func (s *state) detailLines() []string {
	if s.tab == 1 {
		j := 0
		for _, r := range s.inv.Rules {
			if !match(r.Context()+" "+r.Raw, s.filter) {
				continue
			}
			if j == s.selected {
				return []string{"Rule details", r.Context(), fmt.Sprintf("Position: %d", r.Position), "Identity: " + r.Identity, "Raw rule: " + r.Raw, "Identity compares content, not semantic equivalence."}
			}
			j++
		}
	}
	if s.tab == 4 {
		j := 0
		for _, f := range firewall.Audit(s.inv) {
			if !match(fmt.Sprintf("[%s] %s — %s", f.Level, f.Title, f.Evidence), s.filter) {
				continue
			}
			if j == s.selected {
				return []string{f.Title, "Level: " + f.Level, "Evidence: " + f.Evidence, "Advice: " + f.Advice}
			}
			j++
		}
	}
	return nil
}
func render(s *state) {
	w, h := dimensions()
	w = max(1, w-1)
	h = max(1, h)
	var b strings.Builder
	line := func(v string) { b.WriteString(clip(v, w)); b.WriteString("\r\n") }
	b.WriteString("\x1b[H\x1b[2J")
	b.WriteString(accent + bold)
	line(" WALLUX  ·  Linux Firewall Workbench")
	b.WriteString(reset)
	status := "READ ONLY"
	if s.demo {
		status += "  /  SYNTHETIC DEMO"
	}
	if s.loading {
		status += "  /  Refreshing"
	} else if !s.updated.IsZero() {
		status += "  /  " + s.updated.Format("15:04:05")
	}
	b.WriteString(muted)
	line(" " + status)
	b.WriteString(reset)
	nav := ""
	for i, t := range tabs {
		if i == s.tab {
			nav += fmt.Sprintf(" [%d %s] ", i+1, t)
		} else {
			nav += fmt.Sprintf(" %d %s ", i+1, t)
		}
	}
	line(nav)
	line(strings.Repeat("─", w))
	if s.search {
		line(" / " + s.filter + "█")
	} else {
		line(" " + tabs[s.tab] + "   Filter: " + s.filter)
	}
	rows := s.rows()
	if s.detail {
		if d := s.detailLines(); len(d) > 0 {
			rows = d
		}
	}
	if len(rows) == 0 {
		rows = []string{"No matching records."}
	}
	if !s.detail {
		s.selected = max(0, min(s.selected, len(rows)-1))
	}
	visible := max(1, h-8)
	start := 0
	if !s.detail && s.selected >= visible {
		start = s.selected - visible + 1
	}
	for j := 0; j < visible; j++ {
		i := start + j
		if i >= len(rows) {
			line("")
			continue
		}
		prefix := "  "
		if i == s.selected && !s.detail {
			prefix = "› "
			b.WriteString(accent + bold)
		}
		line(prefix + rows[i])
		b.WriteString(reset)
	}
	line(strings.Repeat("─", w))
	b.WriteString(muted)
	line(" 1–6 Tabs  j/k Move  / Filter  Enter Details")
	line(" Esc Back  r Refresh  q Quit")
	b.WriteString(reset)
	fmt.Print(b.String())
}
func Run(ctx context.Context, demo bool) error {
	old, e := stty("-g")
	if e != nil {
		return fmt.Errorf("interactive terminal required; use wallux help for JSON commands")
	}
	if _, e = stty("-icanon", "-echo", "min", "1", "time", "0"); e != nil {
		return e
	}
	fmt.Print("\x1b[?1049h\x1b[?25l")
	defer func() { _, _ = stty(old); fmt.Print(reset + "\x1b[?25h\x1b[?1049l") }()
	s := state{demo: demo, loading: true}
	updates := make(chan result, 1)
	refresh := func() { go func() { updates <- collect(ctx, demo) }() }
	refresh()
	keys := make(chan byte, 32)
	go func() {
		var b [1]byte
		for {
			n, e := os.Stdin.Read(b[:])
			if e != nil {
				close(keys)
				return
			}
			if n > 0 {
				select {
				case keys <- b[0]:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	render(&s)
	for {
		select {
		case <-ctx.Done():
			return nil
		case v := <-updates:
			s.inv = v.inv
			s.host = v.host
			s.updated = time.Now()
			s.loading = false
			render(&s)
		case <-tick.C:
			render(&s)
		case k, ok := <-keys:
			if !ok {
				return nil
			}
			if s.search {
				switch k {
				case 13, 10:
					s.search = false
				case 27:
					s.search = false
					s.filter = ""
				case 127, 8:
					if len(s.filter) > 0 {
						s.filter = s.filter[:len(s.filter)-1]
					}
				default:
					if k >= 32 && k <= 126 && len(s.filter) < 128 {
						s.filter += string(k)
					}
				}
				s.selected = 0
				render(&s)
				continue
			}
			switch {
			case k == 'q':
				return nil
			case k >= '1' && k <= '6':
				s.tab = int(k - '1')
				s.selected = 0
				s.filter = ""
				s.detail = false
			case k == 'j' && !s.detail:
				s.selected++
			case k == 'k' && !s.detail:
				s.selected = max(0, s.selected-1)
			case k == '/':
				s.search = true
				s.detail = false
			case k == 13 || k == 10:
				if s.tab == 1 || s.tab == 4 {
					s.detail = !s.detail
				}
			case k == 27:
				s.detail = false
				s.filter = ""
			case k == 'r':
				if !s.loading {
					s.loading = true
					refresh()
				}
			case k == '?':
				s.tab = 5
				s.selected = 0
				s.detail = false
			}
			render(&s)
		}
	}
}
