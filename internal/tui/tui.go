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
	rates                   []host.Rate
	trafficWarnings         []string
	sampled                 time.Time
	detailOffset            int
	chain                   string
	chainPicker             bool
	history                 trafficHistory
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
		if s.chainPicker {
			return s.chainRows()
		}
		for _, r := range s.visibleRules() {
			counter := ""
			if r.Packets != nil {
				counter = fmt.Sprintf(" [%d pkts]", *r.Packets)
			}
			rows = append(rows, fmt.Sprintf("%s/%s/%s #%d%s  %s", r.Family, r.Table, r.Chain, r.Position, counter, r.Raw))
		}
	case 2:
		for _, v := range s.host.Sockets {
			line := fmt.Sprintf("%-6s %-6d %s", v.Protocol, v.Port, v.Address)
			if match(line, s.filter) {
				rows = append(rows, line)
			}
		}
	case 3:
		rows = append(rows, "  Live rates per interface (not a sum)", "  Recent samples: RX/TX share a scale; · = missing", "")
		for _, v := range s.rates {
			if !v.Valid {
				rows = append(rows, fmt.Sprintf("  %-12s waiting for a valid sample", v.Name))
				continue
			}
			rows = append(rows, fmt.Sprintf("  %-12s ↓ %s / %.0f pps", v.Name, rateText(v.RxBPS), v.RxPPS), fmt.Sprintf("  %-12s ↑ %s / %.0f pps", "", rateText(v.TxBPS), v.TxPPS))
			if points := s.history[v.Name]; len(points) > 0 {
				rx, tx, peak := graph(points, 32)
				rows = append(rows, "  RX "+rx, "  TX "+tx+"  max "+rateText(peak), "")
			}
		}
		for _, warning := range s.trafficWarnings {
			rows = append(rows, "  ! "+warning)
		}
		rows = append(rows, "", "  Cumulative counters")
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
		rows = append(rows, "  Save an explicit local snapshot:", "  wallux snapshot create FILE", "", "  Compare rules, order and chain policies:", "  wallux diff OLD NEW", "", "  Verify checksum: wallux snapshot verify FILE")
	}
	return rows
}
func (s *state) detailLines() []string {
	if s.tab == 1 && !s.chainPicker {
		for j, r := range s.visibleRules() {
			if j == s.selected {
				return []string{"Rule details", r.Context(), fmt.Sprintf("Position: %d", r.Position), "Identity: " + r.Identity, "Raw rule: " + r.Raw, "Identity compares content, not semantic equivalence."}
			}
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
	if len([]rune(nav)) > w {
		nav = fmt.Sprintf(" [%d/6 %s]  Tab → next", s.tab+1, tabs[s.tab])
	}
	line(nav)
	line(strings.Repeat("─", w))
	if s.search {
		line(" / " + s.filter + "█")
	} else {
		if s.tab == 1 && s.chainPicker {
			line(" Choose chain · Enter select · Esc cancel")
		} else if s.tab == 1 {
			chain := s.chain
			if chain == "" {
				chain = "All chains"
			}
			line(" Rules · " + chain + " · Filter: " + s.filter)
		} else {
			line(" " + tabs[s.tab] + "   Filter: " + s.filter)
		}
	}
	rows := s.rows()
	if s.detail {
		if d := s.detailLines(); len(d) > 0 {
			rows = wrapLines(d, max(1, w-2))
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
	if s.detail {
		s.detailOffset = max(0, min(s.detailOffset, max(0, len(rows)-visible)))
		start = s.detailOffset
	}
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
	line(" Tab/1–6 Views  ↑↓/j/k Move  / Filter")
	if s.tab == 1 {
		line(" c Chains  Enter Select/Details  Esc Back  q Quit")
	} else {
		line(" Enter Details  Esc Back  r Refresh  q Quit")
	}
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
	s := state{demo: demo, loading: true, history: trafficHistory{}}
	updates := make(chan result, 1)
	refresh := func() { go func() { updates <- collect(ctx, demo) }() }
	refresh()
	rawKeys := make(chan byte, 32)
	keys := make(chan key, 32)
	go decodeKeys(ctx, rawKeys, keys)
	go func() {
		var b [1]byte
		for {
			n, e := os.Stdin.Read(b[:])
			if e != nil {
				close(rawKeys)
				return
			}
			if n > 0 {
				select {
				case rawKeys <- b[0]:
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
			if s.chain != "" {
				found := false
				for _, c := range chainContexts(s.inv) {
					found = found || c == s.chain
				}
				if !found {
					s.chain = ""
				}
			}
			s.host = v.host
			s.sampled = time.Now()
			s.rates = nil
			s.updated = time.Now()
			s.loading = false
			render(&s)
		case <-tick.C:
			if !s.loading {
				now := time.Now()
				var counters []host.Interface
				var warnings []string
				if s.demo {
					counters = append([]host.Interface(nil), s.host.Interfaces...)
					for i := range counters {
						counters[i].RxBytes += 125000
						counters[i].TxBytes += 32000
						counters[i].RxPackets += 120
						counters[i].TxPackets += 32
					}
				} else {
					counters, warnings = host.ReadInterfaces()
				}
				s.rates = host.Rates(s.host.Interfaces, counters, now.Sub(s.sampled))
				s.history.record(s.rates)
				s.host.Interfaces = counters
				s.trafficWarnings = warnings
				s.sampled = now
			}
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
						s.filter += string(rune(k))
					}
				}
				s.selected = 0
				render(&s)
				continue
			}
			switch {
			case k == 'q':
				return nil
			case k == 9 || k == keyRight || k == keyLeft || k == keyShiftTab:
				step := 1
				if k == keyLeft || k == keyShiftTab {
					step = -1
				}
				s.tab = (s.tab + step + len(tabs)) % len(tabs)
				s.selected = 0
				s.filter = ""
				s.detail = false
				s.chainPicker = false
			case k >= '1' && k <= '6':
				s.tab = int(k - '1')
				s.selected = 0
				s.filter = ""
				s.detail = false
				s.chainPicker = false
			case k == 'j' || k == keyDown:
				if s.detail {
					s.detailOffset++
				} else {
					s.selected++
				}
			case k == 'k' || k == keyUp:
				if s.detail {
					s.detailOffset = max(0, s.detailOffset-1)
				} else {
					s.selected = max(0, s.selected-1)
				}
			case k == 'c' && s.tab == 1:
				s.chainPicker = !s.chainPicker
				s.selected = 0
				s.detail = false
			case k == '/' && !s.chainPicker:
				s.search = true
				s.detail = false
			case k == 13 || k == 10:
				if s.tab == 1 && s.chainPicker {
					s.selectChain()
				} else if s.tab == 1 || s.tab == 4 {
					s.detail = !s.detail
					s.detailOffset = 0
				}
			case k == 27:
				if s.chainPicker {
					s.chainPicker = false
					s.selected = 0
				} else if s.detail {
					s.detail = false
				} else {
					s.filter = ""
					s.selected = 0
				}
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
