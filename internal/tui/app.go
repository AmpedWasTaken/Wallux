package tui

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/AmpedWasTaken/Wallux/internal/changes"
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	"github.com/AmpedWasTaken/Wallux/internal/host"
)

type collected struct {
	result
	audit    []firewall.Finding
	baseline string
}
type tick time.Time

type app struct {
	planPassed, decisionSent                                         bool
	recoveryReadError                                                string
	comparison                                                       *interfaceReport
	planSyntax, syntaxReason                                         string
	showSyntax                                                       bool
	journal                                                          journalMonitor
	hintsOff                                                         bool
	access                                                           *ruleAccess
	undo, redo                                                       []draftState
	windowIndex, windowBack                                          int
	frozen                                                           *trafficFrame
	socketPending, socketPaused                                      bool
	exportPending                                                    bool
	mouseOff, compactColumns                                         bool
	startup, refreshSeconds                                          int
	lastAttempt                                                      time.Time
	ctx                                                              context.Context
	paneFocus                                                        pane
	navCursor, inspectorOffset                                       int
	paneHint                                                         bool
	preferencesPending, recoveryPollPending, recoveryDecisionPending bool
	samplePending                                                    bool
	sampleGeneration                                                 uint64
	pointer                                                          pointerState
	marks                                                            map[ruleRef]bool
	s                                                                state
	width, height                                                    int
	help                                                             bool
	helpOffset                                                       int
	chainReturn                                                      ruleRef
	chainReturnValid                                                 bool
	noColor, dimmed                                                  bool
	theme                                                            int
	managed                                                          bool
	planArmed, planStarting                                          bool
	recoveryID, recoveryNotice                                       string
	recoveryStatus                                                   changes.RecoveryStatus
	settingsNotice                                                   string
	commands                                                         *commandPalette
	dialog                                                           *confirmation
	focusMode                                                        bool
	trafficName                                                      string
	trafficPackets                                                   bool
	trafficGraph                                                     int
	builder                                                          *builder
	drafts                                                           []ruleDraft
	draftView                                                        bool
	draftIndex                                                       int
	draftNotice                                                      string
	draftBaseline                                                    string
	changePlan                                                       *changes.Plan
	planOffset                                                       int
	planChecking                                                     bool
	planRevision                                                     uint64
	planCheckResult                                                  string
}

func Run(ctx context.Context, demo bool) error { return run(ctx, demo, false) }
func RunManaged(ctx context.Context) error     { return run(ctx, false, true) }
func run(ctx context.Context, demo, managed bool) error {
	m := &app{
		ctx:     ctx,
		managed: managed,
		s:       state{demo: demo, loading: true, history: trafficHistory{}},
		width:   80, height: 24,
		noColor: os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb",
		theme:   themeIndex(os.Getenv("WALLUX_THEME")),
	}
	if err := m.loadPreferences(); err != nil {
		m.settingsNotice = err.Error()
	}
	if theme := os.Getenv("WALLUX_THEME"); theme != "" {
		m.theme = themeIndex(theme)
	}
	_, err := tea.NewProgram(m, tea.WithContext(ctx)).Run()
	return err
}

func (m *app) collectCmd() tea.Cmd {
	ctx, demo := m.ctx, m.s.demo
	return func() tea.Msg {
		v := collect(ctx, demo)
		return collected{v, firewall.Doctor(v.inv), changes.Baseline(v.inv)}
	}
}

func nextTick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tick(t) })
}

func (m *app) Init() tea.Cmd { return tea.Batch(m.collectCmd(), nextTick()) }

func (m *app) setTab(t int) {
	m.clearPointer()
	m.paneFocus = paneMain
	m.inspectorOffset = 0
	m.comparison = nil
	m.s.tab = (t + len(tabs)) % len(tabs)
	m.s.selected, m.s.detailOffset = 0, 0
	m.s.filter = ""
	m.s.search, m.s.detail, m.s.chainPicker = false, false, false
}

func (m *app) move(n int) {
	if m.s.tab == tabSettings || m.s.tab == tabChanges {
		m.s.selected = max(0, min(m.s.selected+n, len(m.listRows())-1))
		return
	}
	m.inspectorOffset = 0
	if m.s.tab == 3 && !m.s.detail {
		m.cycleTraffic(n)
		return
	}
	if m.s.tab == 0 && !m.s.detail {
		m.s.selected = max(0, min(m.s.selected+n, max(0, len(m.dashboard(m.layout()))-(m.layout().body-2))))
		return
	}
	m.s.selected = max(0, min(m.s.selected+n, m.s.rowCount()-1))
}

func (m *app) applyCollection(v result) {
	m.installCollection(collected{v, firewall.Doctor(v.inv), changes.Baseline(v.inv)})
}
func (m *app) installCollection(v collected) {
	s := &m.s
	m.sampleGeneration++
	ref, ok := m.cursorRef()
	old := s.baseline
	if old == "" {
		old = changes.Baseline(s.inv)
	}
	same := old == v.baseline
	s.baseline = v.baseline
	s.previousRules = nil
	if same && len(s.inv.Warnings) == 0 && len(s.inv.Sources) > 0 {
		s.previousRules = s.inv.Rules
	}
	initial := s.loading && len(s.inv.Sources) == 0
	m.clearPointer()
	if !same {
		m.chainReturnValid = false
		m.marks = nil
	}
	before := result{s.inv, s.host}
	s.inv, s.host = v.inv, v.host
	s.connView = nil
	s.view = nil
	m.access = nil
	s.audit = v.audit
	s.serviceView = nil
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
	s.socketAt = s.sampled
	s.recordInventory(before, same, s.sampled)
	if len(s.inv.Sources) > 0 && len(s.inv.Warnings) == 0 {
		s.updated = s.sampled
	}
	m.planArmed, m.planPassed = false, false
	m.planCheckResult = ""
	m.planChecking = false
	m.planRevision++
	m.showSyntax = false
	s.rates = nil
	// A refresh interrupts the sampling interval; do not draw through it.
	gaps := make([]host.Rate, 0, len(s.host.Interfaces))
	for _, v := range s.host.Interfaces {
		gaps = append(gaps, host.Rate{Name: v.Name})
	}
	s.history.recordWindow(gaps, s.sampled.Unix(), retentionSeconds)
	s.loading = false
	m.lastAttempt = s.sampled
	if s.tab != tabSettings && s.tab != tabChanges {
		s.selected = max(0, min(s.selected, s.rowCount()-1))
	}
	if s.tab == 1 && !s.chainPicker && !initial {
		m.restoreCursor(ref, ok && same)
	}
	s.detail = false
	m.comparison = nil
}

type trafficSample struct {
	generation uint64
	counters   []host.Interface
	warnings   []string
	at         time.Time
}

func (m *app) sampleCmd() tea.Cmd {
	if m.s.loading || m.samplePending {
		return nil
	}
	m.samplePending = true
	generation, demo := m.sampleGeneration, m.s.demo
	counters := append([]host.Interface(nil), m.s.host.Interfaces...)
	return func() tea.Msg {
		var warnings []string
		if demo {
			phase := uint64(time.Now().Unix()%12 + 1)
			for i := range counters {
				counters[i].RxBytes += 125000 + phase*32000
				counters[i].TxBytes += 32000 + phase*8000
				counters[i].RxPackets += 120 + phase*9
				counters[i].TxPackets += 32 + phase*3
			}
		} else {
			counters, warnings = host.ReadInterfaces()
		}
		return trafficSample{generation: generation, counters: counters, warnings: warnings, at: time.Now()}
	}
}
func (m *app) applySample(v trafficSample) {
	m.samplePending = false
	s := &m.s
	if v.generation != m.sampleGeneration || s.loading || !v.at.After(s.sampled) {
		return
	}
	s.rates = host.Rates(s.host.Interfaces, v.counters, v.at.Sub(s.sampled))
	if len(v.warnings) > 0 {
		// Preserve the measured window across an interrupted read. Never use
		// missing counters to calculate rates for the following interval.
		seen := map[string]bool{}
		for _, r := range s.rates {
			seen[r.Name] = true
		}
		gaps := s.rates
		for name := range s.history {
			if !seen[name] {
				gaps = append(gaps, host.Rate{Name: name})
			}
		}
		s.history.recordWindow(gaps, v.at.Unix(), retentionSeconds)
		if strings.Join(s.trafficWarnings, " ") != strings.Join(v.warnings, " ") {
			s.observe(observation{v.at, "traffic", "UNKNOWN", "Interface coverage limited", strings.Join(v.warnings, " · ")}, false)
		}
	} else {
		s.history.recordWindow(s.rates, v.at.Unix(), retentionSeconds)
	}
	for _, r := range s.rates {
		if !r.Valid {
			s.observe(observation{v.at, "traffic", "INFO", r.Name + " · sampling gap", "New interface or counter reset. No rate inferred."}, false)
			break
		}
	}
	s.host.Interfaces, s.trafficWarnings, s.sampled = v.counters, v.warnings, v.at
}

func (m *app) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.BlurMsg:
		m.planArmed = false
		if m.planPassed || m.planChecking {
			m.planRevision++
			m.planChecking, m.planPassed = false, false
			m.planCheckResult = "Focus lost. Repeat the backend check before review."
		}
		m.clearPointer()
	case tea.WindowSizeMsg:
		m.clearPointer()
		m.width, m.height = max(1, v.Width), max(1, v.Height)
		if m.builder != nil && m.builder.menu != nil {
			m.builder.menu.move(0, m.modalHeight())
		}
		m.paneFocus = m.activePane()
		m.clampInspector()
	case collected:
		m.installCollection(v)
	case checkedPlan:
		if m.changePlan == v.plan && m.planRevision == v.revision && m.planChecking {
			m.planChecking = false
			m.planPassed = v.passed
			m.planOffset = 0
			m.planCheckResult = v.message
		}
	case recoveryStarted:
		m.planStarting = false
		m.recoveryID, m.recoveryNotice = v.id, v.message
		m.planOffset = 0
		m.planPassed = false
		m.planCheckResult = ""
	case journalResult:
		m.applyJournal(v)
	case socketResult:
		m.applySockets(v)
	case trafficSample:
		m.applySample(v)
	case archiveResult:
		m.applyArchiveResult(v)
	case exported:
		m.exportPending = false
		m.settingsNotice = string(v)
	case preferencesSaved:
		m.preferencesPending = false
		m.settingsNotice = v.message
	case recoveryPolled:
		m.applyRecoveryPoll(v)
	case recoveryDecided:
		m.applyRecoveryDecision(v)
	case tick:
		if m.refreshSeconds > 0 && !m.s.loading && m.workspaceActive() && !m.s.chainPicker && time.Time(v).Sub(m.lastAttempt) >= time.Duration(m.refreshSeconds)*time.Second {
			m.s.loading = true
			return m, tea.Batch(nextTick(), m.collectCmd(), m.recoveryPollCmd())
		}
		return m, tea.Batch(nextTick(), m.sampleCmd(), m.socketCmd(time.Time(v)), m.journalCmd(time.Time(v)), m.recoveryPollCmd())
	case tea.MouseMsg:
		p := normalizePointer(v)
		if m.s.tab == tabHistory && !m.s.demo && m.workspaceActive() && p.Action == pointerActionPress && p.Button == tea.MouseLeft && p.Y == m.height-2 {
			if cmd, ok := m.archiveClick(p.X); ok {
				return m, cmd
			}
		}
		m.mouse(p)
	case tea.PasteMsg:
		m.paste(v.Content)
	case tea.KeyPressMsg:
		return m, m.key(v)
	}
	return m, nil
}

func (m *app) mouse(v pointerEvent) {
	if m.modalPointer(v) {
		return
	}
	if m.tooltipPointer(v) {
		return
	}
	if m.paneMouse(v) {
		return
	}
	if m.tablePointer(v) {
		return
	}
	if m.dialog != nil || m.commands != nil {
		g := m.layout()
		if g.valid {
			if m.dialog != nil {
				m.dialogMouse(v, g)
			} else {
				m.paletteMouse(v, g)
			}
		}
		return
	}
	if m.changePlan != nil || m.help || (m.s.detail && m.builder == nil && !m.draftView) {
		switch v.Button {
		case tea.MouseWheelUp:
			m.scrollReader("wheelup")
			return
		case tea.MouseWheelDown:
			m.scrollReader("wheeldown")
			return
		}
		if m.help || m.changePlan != nil {
			return
		}
	}
	if m.builder != nil {
		g := m.layout()
		if g.valid {
			m.syncBuilderInterfaces()
			m.builderMouse(v, g)
		}
		return
	}
	if m.draftView {
		g := m.layout()
		if !g.valid {
			return
		}
		if v.Button == tea.MouseWheelUp {
			m.draftIndex = max(0, m.draftIndex-3)
		}
		if v.Button == tea.MouseWheelDown {
			m.draftIndex = max(0, min(len(m.drafts)-1, m.draftIndex+3))
		}
		if v.Action == pointerActionPress && v.Button == tea.MouseLeft && v.X > g.sidebar && v.X < g.sidebar+g.main-1 && v.Y >= 5 && v.Y < 4+g.body-2 {
			i := scrollStart(m.draftIndex, len(m.drafts), max(1, g.body-3)) + v.Y - 5
			if i >= 0 && i < len(m.drafts) {
				m.draftIndex = i
			}
		}
		return
	}
	if m.s.search {
		return
	}
	if !m.s.detail && v.Action == pointerActionPress && v.Button == tea.MouseLeft && v.Y == m.height-1 && v.X >= 1 && v.X < 1+len(m.focusLabel()) && m.layout().valid {
		m.focusMode = !m.focusMode
		m.paneFocus = m.activePane()
		return
	}
	if v.Button == tea.MouseWheelUp {
		m.move(-3)
		return
	}
	if v.Button == tea.MouseWheelDown {
		m.move(3)
		return
	}
	if v.Action != pointerActionPress || v.Button != tea.MouseLeft {
		return
	}
	g := m.layout()
	if !g.valid {
		return
	}
	if m.activePane() == paneMain && m.s.tab == 1 && !m.s.chainPicker && !m.s.detail && v.Y == m.height-2 {
		m.ruleFooterClick(v.X)
		return
	}
	if g.sidebar > 0 && v.X < g.sidebar && v.Y >= 4 && v.Y < 4+len(tabs) {
		m.setTab(v.Y - 4)
		return
	}
	if m.s.tab == tabTraffic {
		if m.s.detail {
			if v.Y == m.height-2 && v.X >= 1 && v.X <= len(closeCompareShortcut) {
				m.toggleComparison()
			}
			return
		}
		if v.Y == m.height-2 && m.activePane() == paneMain && v.X >= 1 && v.X <= len(compareShortcut) {
			m.toggleComparison()
			return
		}
		if v.Y == 4 && v.X > g.sidebar && v.X < g.sidebar+g.main-1 {
			m.cycleTraffic(1)
		}
		return
	}
	if m.s.tab == 0 {
		return
	}
	if m.s.detail || v.X < g.sidebar || v.X >= g.sidebar+g.main {
		return
	}
	if m.tableActive() {
		m.draftNotice = ""
		m.inspectorOffset = 0
		m.tableClick(v, g)
		return
	}
	if m.s.tab == tabConnections {
		list := m.s.connections()
		if v.Y == 4 && len(list) > 0 {
			m.s.connectionHeader(g, v.X)
			m.inspectorOffset = 0
			return
		}
		i := v.Y - 5
		n := max(1, g.body-3)
		if i >= 0 && i < n {
			index := scrollStart(m.s.selected, len(list), n) + i
			if index < len(list) {
				m.s.selected = index
			}
		}
		return
	}
	rows := m.listRows()
	visible := g.body - 2
	row := v.Y - 4
	if row < 0 || row >= visible {
		return
	}
	index := scrollStart(m.s.selected, len(rows), visible) + row
	if index >= 0 && index < len(rows) {
		m.s.selected = index
		if m.s.tab == tabChanges {
			m.draftView = true
			m.draftIndex = index
		}
		if m.s.tab == tabSettings {
			m.changeSetting(index)
		}
	}
}

func (m *app) key(v tea.KeyPressMsg) tea.Cmd {
	m.clearPointer()
	s := &m.s
	k := v.String()
	if k == "ctrl+c" {
		return tea.Quit
	}
	if m.dialog != nil {
		m.dialogKey(v)
		return nil
	}
	if m.commands != nil {
		return m.paletteKey(v)
	}
	if k == "ctrl+k" && m.builder == nil && !m.draftView && m.changePlan == nil && !m.help && !s.search {
		m.commands = &commandPalette{}
		return nil
	}
	if m.changePlan != nil {
		return m.planKey(v)
	}
	if m.builder != nil {
		m.syncBuilderInterfaces()
		m.smartKey(v)
		return nil
	}
	if m.draftView {
		m.draftKey(v)
		return nil
	}
	if m.help {
		m.scrollReader(k)
		if k == "?" || k == "esc" || k == "enter" {
			m.help = false
		}
		if k == "q" {
			return tea.Quit
		}
		return nil
	}
	if s.detail && m.scrollReader(k) {
		return nil
	}
	if s.detail && s.tab == tabTraffic {
		switch k {
		case "esc", "enter":
			m.toggleComparison()
			return nil
		case "g", "u", "p", "w", "[", "]", "r":
			return nil
		}
	}
	if s.search {
		ref, ok := m.cursorRef()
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
			if v.Code == tea.KeySpace && v.Text == "" {
				v.Text = " "
			}
			if v.Text != "" {
				for _, r := range v.Text {
					if !unicode.IsControl(r) && !unicode.In(r, unicode.Cf) && len([]rune(s.filter)) < 128 {
						s.filter += string(r)
					}
				}
			}
		}
		if s.tab == 1 {
			m.restoreCursor(ref, ok)
		} else {
			s.selected = 0
		}
		return nil
	}
	if !m.preferencesPending {
		m.settingsNotice = ""
	}
	m.draftNotice = ""
	if m.paneKey(k) {
		return nil
	}
	m.inspectorOffset = 0
	if s.tab == tabHistory && !s.demo && !s.detail {
		if cmd, ok := m.archiveKey(k); ok {
			return cmd
		}
	}
	if s.tab == tabRules && !s.chainPicker && !s.detail {
		if msg := m.actionReason(k); msg != "" {
			m.draftNotice = msg
			return nil
		}
	}
	if s.tab == tabChanges {
		switch k {
		case "enter", "w", "n", "v", "ctrl+z", "ctrl+y":
			m.draftView = true
			m.draftIndex = max(0, min(s.selected, len(m.drafts)-1))
			if k != "enter" && k != "w" {
				m.draftKey(v)
			}
			return nil
		}
	}
	if s.tab == tabSettings {
		switch k {
		case "enter", "space":
			m.changeSetting(s.selected)
			return nil
		case "ctrl+r":
			m.applyPreferences(preferences{Version: 1, Theme: "minimal"})
			m.settingsNotice = "Defaults restored · F6 to save"
			return nil
		}
	}
	switch k {
	case "[", "]":
		if s.tab == tabTraffic {
			if k == "[" {
				m.browseHistory(1)
			} else {
				m.browseHistory(-1)
			}
		}
		if m.plainTable() && s.tab == 1 {
			m.jumpMark(k == "[")
		}
	case "space":
		if m.plainTable() && s.tab == 1 {
			m.toggleMark()
		}
	case "ctrl+u":
		if m.plainTable() && s.tab == 1 {
			m.marks = nil
		}
	case "y":
		if m.plainTable() && s.tab == 1 {
			rows := s.visibleRules()
			if s.selected >= 0 && s.selected < len(rows) {
				m.draftNotice = "Copy requested · terminal OSC 52 support required"
				return tea.SetClipboard(safe(rows[s.selected].Raw))
			}
		}
	case "ctrl+e", "ctrl+s":
		return m.exportCmd(k == "ctrl+s")
	case "f6":
		return m.savePreferencesCmd()
	case "s":
		if s.tab == tabDoctor && !s.detail {
			s.byLevel = !s.byLevel
			s.selected = 0
		}
		if s.tab == tabConnections && !s.detail {
			s.changeConnections((s.connSort+1)%len(connectionOrders), s.filter)
		}
		if m.tableActive() {
			m.cycleSort()
		}
	case "f4":
		m.focusMode = !m.focusMode
		m.paneFocus = m.activePane()
	case "t":
		m.theme = (m.theme + 1) % len(palettes)
	case "g":
		if s.tab == 3 {
			m.trafficGraph = (m.trafficGraph + 1) % 3
		}
	case "u":
		if s.tab == 3 {
			m.trafficPackets = !m.trafficPackets
		}
	case "q":
		return tea.Quit
	case "tab", "right":
		m.setTab(s.tab + 1)
	case "shift+tab", "left":
		m.setTab(s.tab - 1)
	case "1", "2", "3", "4", "5", "6", "7", "8", "9", "0":
		i := (int(k[0]-'0') + 9) % 10
		if i < len(tabs) {
			m.setTab(i)
		}
	case "up", "k":
		m.move(-1)
	case "down", "j":
		m.move(1)
	case "pgup", "pgdown":
		g := m.layout()
		page := max(1, g.body-2)
		if m.tableActive() {
			page = max(1, page-m.tableHeaderRows(g))
		}
		if k == "pgup" {
			page = -page
		}
		m.move(page)
	case "home":
		s.selected, s.detailOffset = 0, 0
	case "end":
		if s.tab == tabSettings || s.tab == tabChanges {
			m.move(len(m.listRows()))
		} else if s.tab == 0 {
			m.move(len(m.dashboard(m.layout())))
		} else {
			s.selected = max(0, s.rowCount()-1)
		}
	case "e":
		m.selectedRuleAction("replace")
	case "d":
		m.selectedRuleAction("copy")
	case "x":
		m.selectedRuleAction("delete")
	case "K":
		m.selectedRuleAction("up")
	case "J":
		m.selectedRuleAction("down")
	case "n":
		if s.tab == tabServices {
			m.draftService()
		}
		if s.tab == 1 {
			m.builder = newBuilder(s.inv, s.chain)
		}
	case "f":
		if s.tab == tabConnections {
			rows := s.connections()
			if s.selected >= 0 && s.selected < len(rows) && rows[s.selected].PID != "" {
				s.changeConnections(s.connSort, "pid:"+rows[s.selected].PID)
				s.detail = false
			} else {
				m.settingsNotice = "No observed PID for this connection"
			}
			return nil
		}
		if s.tab == tabDoctor {
			m.openAffected()
		}
		if s.tab == tabServices {
			rows := s.visibleSockets()
			if s.selected >= 0 && s.selected < len(rows) {
				v := rows[s.selected]
				m.setTab(tabRules)
				s.chain = ""
				s.filter = fmt.Sprintf("proto:%s port:%d", strings.TrimSuffix(v.Protocol, "6"), v.Port)
				m.draftNotice = "Syntax matches only · no reachability inference"
			}
		}
	case "p":
		if s.tab == tabTraffic {
			m.freezeTraffic()
		}
		if (s.tab == tabServices || s.tab == tabConnections) && !s.demo {
			m.socketPaused = !m.socketPaused
		}
		if s.tab == 1 {
			m.builder = newBuilder(s.inv, s.chain)
			m.builder.step = -1
		}
	case "w":
		if s.tab == tabTraffic {
			m.windowIndex = (m.windowIndex + 1) % len(windows)
			m.windowBack = 0
		}
		if s.tab == 1 {
			m.draftView = true
		}
	case "c":
		if s.tab == 1 {
			if s.chainPicker {
				m.cancelChainPicker()
			} else {
				m.openChainPicker()
			}
		}
	case "/":
		if !s.chainPicker && (s.tab == 1 || s.tab == 2 || s.tab == tabDoctor || s.tab == tabConnections || s.tab == tabEvents || s.tab == tabHistory) {
			s.search = true
			s.detail = false
		}
	case "enter":
		if s.tab == tabTraffic {
			m.toggleComparison()
		} else if s.tab == 1 && s.chainPicker {
			s.selectChain()
		} else if len(s.detailLines()) > 0 {
			s.detail = !s.detail
			s.detailOffset = 0
		}
	case "esc":
		if s.chainPicker {
			m.cancelChainPicker()
		} else if s.detail {
			s.detail = false
		} else {
			ref, ok := m.cursorRef()
			s.filter = ""
			if s.tab == 1 {
				m.restoreCursor(ref, ok)
			} else {
				s.selected = 0
			}
		}
	case "r":
		if !s.loading {
			s.loading = true
			return m.collectCmd()
		}
	case "?":
		m.help = true
		m.helpOffset = 0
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
	if s.tab == tabTraffic {
		if s.detail && m.comparison != nil {
			return m.comparison.caption
		}
		return m.trafficLabel()
	}
	if s.search {
		return "Search / "
	}
	if s.tab == 1 && s.chainPicker {
		return "Choose a chain · Enter to select"
	}
	if s.tab == 1 {
		chain := s.chain
		if chain == "" {
			chain = "All chains"
		}
		return chain + " · " + fmt.Sprintf("%d matching rules", s.rowCount())
	}
	if s.filter == "" && (s.tab == tabConnections || s.tab == tabServices || s.tab == tabEvents || s.tab == tabHistory) {
		return m.monitorTitle()
	}
	if s.filter != "" {
		return "Filter: " + s.filter
	}
	return strings.ToUpper(tabs[s.tab])
}
