package tui

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"
	"unicode"

	"github.com/AmpedWasTaken/Wallux/internal/host"
	tea "github.com/charmbracelet/bubbletea"
)

type collected struct{ result }
type tick time.Time

type app struct {
	ctx           context.Context
	s             state
	width, height int
	help          bool
	noColor       bool
	builder       *builder
	drafts        []ruleDraft
	draftView     bool
	draftIndex    int
	draftNotice   string
}

func Run(ctx context.Context, demo bool) error {
	m := &app{
		ctx:   ctx,
		s:     state{demo: demo, loading: true, history: trafficHistory{}},
		width: 80, height: 24,
		noColor: os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb",
	}
	_, err := tea.NewProgram(m, tea.WithContext(ctx), tea.WithAltScreen(), tea.WithMouseCellMotion()).Run()
	return err
}

func (m *app) collectCmd() tea.Cmd {
	ctx, demo := m.ctx, m.s.demo
	return func() tea.Msg { return collected{collect(ctx, demo)} }
}

func nextTick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tick(t) })
}

func (m *app) Init() tea.Cmd { return tea.Batch(m.collectCmd(), nextTick()) }

func (m *app) setTab(t int) {
	m.s.tab = (t + len(tabs)) % len(tabs)
	m.s.selected, m.s.detailOffset = 0, 0
	m.s.filter = ""
	m.s.search, m.s.detail, m.s.chainPicker = false, false, false
}

func (m *app) move(n int) {
	if m.s.detail {
		m.s.detailOffset = max(0, m.s.detailOffset+n)
	} else {
		m.s.selected = max(0, min(m.s.selected+n, len(m.s.rows())-1))
	}
}

func (m *app) applyCollection(v result) {
	s := &m.s
	s.inv, s.host = v.inv, v.host
	if s.chain != "" {
		found := false
		for _, c := range chainContexts(s.inv) {
			found = found || c == s.chain
		}
		if !found {
			s.chain = ""
		}
	}
	s.sampled = time.Now()
	s.updated = s.sampled
	s.rates = nil
	s.loading = false
	s.selected = max(0, min(s.selected, len(s.rows())-1))
	s.detail = false
}

func (m *app) sample(now time.Time) {
	s := &m.s
	if s.loading {
		return
	}
	var counters []host.Interface
	var warnings []string
	if s.demo {
		counters = append([]host.Interface(nil), s.host.Interfaces...)
		phase := uint64(now.Unix()%12 + 1)
		for i := range counters {
			counters[i].RxBytes += 125000 + phase*32000
			counters[i].TxBytes += 32000 + phase*8000
			counters[i].RxPackets += 120 + phase*9
			counters[i].TxPackets += 32 + phase*3
		}
	} else {
		counters, warnings = host.ReadInterfaces()
	}
	s.rates = host.Rates(s.host.Interfaces, counters, now.Sub(s.sampled))
	s.history.record(s.rates)
	s.host.Interfaces, s.trafficWarnings, s.sampled = counters, warnings, now
}

func (m *app) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = max(1, v.Width), max(1, v.Height)
	case collected:
		m.applyCollection(v.result)
	case tick:
		m.sample(time.Now())
		return m, nextTick()
	case tea.MouseMsg:
		m.mouse(v)
	case tea.KeyMsg:
		return m, m.key(v)
	}
	return m, nil
}

func (m *app) mouse(v tea.MouseMsg) {
	if m.help || m.s.search || m.builder != nil || m.draftView {
		return
	}
	if v.Button == tea.MouseButtonWheelUp {
		m.move(-3)
		return
	}
	if v.Button == tea.MouseButtonWheelDown {
		m.move(3)
		return
	}
	if v.Action != tea.MouseActionPress || v.Button != tea.MouseButtonLeft {
		return
	}
	g := geometry(m.width, m.height)
	if !g.valid {
		return
	}
	if g.sidebar > 0 && v.X < g.sidebar && v.Y >= 4 && v.Y < 4+len(tabs) {
		m.setTab(v.Y - 4)
		return
	}
	if m.s.detail || v.X < g.sidebar || v.X >= g.sidebar+g.main {
		return
	}
	rows := m.s.rows()
	visible := g.body - 2
	row := v.Y - 4
	if row < 0 || row >= visible {
		return
	}
	index := scrollStart(m.s.selected, len(rows), visible) + row
	if index >= 0 && index < len(rows) {
		m.s.selected = index
	}
}

func (m *app) key(v tea.KeyMsg) tea.Cmd {
	s := &m.s
	k := v.String()
	if k == "ctrl+c" {
		return tea.Quit
	}
	if m.builder != nil {
		if k == "enter" && m.builder.step == 5 {
			m.queueDraft()
			return nil
		}
		if !m.builder.key(v) {
			m.builder = nil
		}
		return nil
	}
	if m.draftView {
		m.draftKey(v)
		return nil
	}
	if m.help {
		if k == "?" || k == "esc" || k == "enter" {
			m.help = false
		}
		if k == "q" {
			return tea.Quit
		}
		return nil
	}
	if s.search {
		switch k {
		case "enter":
			s.search = false
		case "esc":
			s.search = false
			s.filter = ""
		case "ctrl+u":
			s.filter = ""
		case "backspace":
			r := []rune(s.filter)
			if len(r) > 0 {
				s.filter = string(r[:len(r)-1])
			}
		default:
			if v.Type == tea.KeyRunes {
				for _, r := range v.Runes {
					if !unicode.IsControl(r) && !unicode.In(r, unicode.Cf) && len([]rune(s.filter)) < 128 {
						s.filter += string(r)
					}
				}
			}
		}
		s.selected = 0
		return nil
	}
	switch k {
	case "q":
		return tea.Quit
	case "tab", "right":
		m.setTab(s.tab + 1)
	case "shift+tab", "left":
		m.setTab(s.tab - 1)
	case "1", "2", "3", "4", "5", "6":
		m.setTab(int(k[0] - '1'))
	case "up", "k":
		m.move(-1)
	case "down", "j":
		m.move(1)
	case "pgup":
		m.move(-max(1, m.height-8))
	case "pgdown":
		m.move(max(1, m.height-8))
	case "home":
		s.selected, s.detailOffset = 0, 0
	case "end":
		if s.detail {
			s.detailOffset = len(wrapPanel(s.detailLines(), max(1, m.width-4)))
		} else {
			s.selected = max(0, len(s.rows())-1)
		}
	case "n":
		if s.tab == 1 {
			m.builder = newBuilder(s.inv, s.chain)
		}
	case "p":
		if s.tab == 1 {
			m.builder = newBuilder(s.inv, s.chain)
			m.builder.step = -1
		}
	case "w":
		if s.tab == 1 {
			m.draftView = true
		}
	case "c":
		if s.tab == 1 {
			s.chainPicker = !s.chainPicker
			s.selected, s.detailOffset = 0, 0
			s.detail = false
		}
	case "/":
		if !s.chainPicker && (s.tab == 1 || s.tab == 2 || s.tab == 4) {
			s.search = true
			s.detail = false
		}
	case "enter":
		if s.tab == 1 && s.chainPicker {
			s.selectChain()
		} else if len(s.detailLines()) > 0 {
			s.detail = !s.detail
			s.detailOffset = 0
		}
	case "esc":
		if s.chainPicker {
			s.chainPicker = false
			s.selected = 0
		} else if s.detail {
			s.detail = false
		} else {
			s.filter = ""
			s.selected = 0
		}
	case "r":
		if !s.loading {
			s.loading = true
			return m.collectCmd()
		}
	case "?":
		m.help = true
	}
	return nil
}

func (m *app) status() string {
	if m.s.demo {
		return "DEMO · SYNTHETIC"
	}
	if m.s.loading {
		return "COLLECTING"
	}
	if len(m.s.inv.Sources) == 0 {
		return "NO FIREWALL DATA"
	}
	if len(m.s.inv.Warnings) > 0 {
		return "PARTIAL COVERAGE"
	}
	return "COLLECTED · NOT A VERDICT"
}

func (m *app) subtitle() string {
	s := &m.s
	if s.search {
		return "Search / " + s.filter + "▏"
	}
	if s.tab == 1 && s.chainPicker {
		return "Choose a chain · Enter to select"
	}
	if s.tab == 1 {
		chain := s.chain
		if chain == "" {
			chain = "All chains"
		}
		return chain + " · " + fmt.Sprintf("%d matching rules", len(s.visibleRules()))
	}
	if s.filter != "" {
		return "Filter: " + s.filter
	}
	return strings.ToUpper(tabs[s.tab])
}
