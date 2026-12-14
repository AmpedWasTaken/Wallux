package tui

import (
	"fmt"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
)

// selectMenu is a reusable single-choice controller. Navigation never commits
// a value; Enter or an explicit click commits, Escape cancels.
type selectMenu struct {
	field, selected, offset int
	title                   string
	options, all            []string
	query                   string
	indices                 []int
}

func (p *selectMenu) filter(query string) {
	if len([]rune(query)) > 80 || strings.IndexFunc(query, func(r rune) bool { return unicode.IsControl(r) || unicode.In(r, unicode.Cf) }) >= 0 {
		return
	}
	p.query = query
	p.options = nil
	p.indices = nil
	p.selected, p.offset = 0, 0
	for i, v := range p.all {
		if strings.Contains(strings.ToLower(v), strings.ToLower(query)) {
			p.options = append(p.options, v)
			p.indices = append(p.indices, i)
		}
	}
}
func (p *selectMenu) visible(height int) int { return max(1, height-4) }
func (p *selectMenu) start(height int) int {
	return max(0, min(p.offset, max(0, len(p.options)-p.visible(height))))
}
func (p *selectMenu) move(delta, height int) {
	p.selected = max(0, min(len(p.options)-1, p.selected+delta))
	p.offset = min(p.start(height), p.selected)
	if p.selected >= p.offset+p.visible(height) {
		p.offset = p.selected - p.visible(height) + 1
	}
}
func (p *selectMenu) rows(g layout) []cell {
	out := []cell{{" " + p.title, "brand"}, {" " + strings.Repeat("─", max(1, g.main-5)), "border"}}
	out[1] = cell{queryLine(" Filter: ", p.query, g.main-3), "muted"}
	if len(p.options) == 0 {
		return append(out, cell{" No matches · Ctrl+U clears", "muted"})
	}
	start := p.start(g.body)
	for i := start; i < len(p.options) && i < start+p.visible(g.body); i++ {
		prefix, tone := "  ", ""
		if i == p.selected {
			prefix, tone = "▸ ", "selected"
		}
		out = append(out, cell{prefix + p.options[i], tone})
	}
	return out
}

func (b *builder) openSelect() bool {
	p := &selectMenu{field: b.step}
	switch b.step {
	case 0:
		p.title = "Select target chain"
		p.selected = b.target
		for _, c := range b.chains {
			p.options = append(p.options, fmt.Sprintf("%s / %s / %s / %s", c.Backend, c.Family, c.Table, c.Name))
		}
	case 1:
		p.title = "Select action"
		p.options = []string{"DROP", "ACCEPT", "REJECT"}
		for i, v := range p.options {
			if v == b.draft.action {
				p.selected = i
			}
		}
	case 2:
		p.title = "Select protocol"
		p.options = []string{"TCP", "UDP"}
		if b.draft.protocol == "udp" {
			p.selected = 1
		}
	case formInterface:
		p.title = "Select local interface"
		p.options = append([]string(nil), b.interfaces...)
		for i, v := range p.options {
			if v == b.draft.iface {
				p.selected = i
			}
		}
		if len(p.options) > 0 {
			p.options[0] = "Any (no restriction)"
		}
	default:
		return false
	}
	if len(p.options) == 0 {
		return false
	}
	p.offset = p.selected
	p.all = p.options
	b.menu = p
	return true
}
func (b *builder) commitSelect(index int) {
	p := b.menu
	if p == nil || index < 0 || index >= len(p.options) {
		return
	}
	value := p.options[index]
	if p.indices != nil {
		index = p.indices[index]
	}
	switch p.field {
	case 0:
		if index >= len(b.chains) {
			return
		}
		b.target = index
		b.draft.target = b.chains[index]
	case 1:
		b.draft.action = value
	case 2:
		b.draft.protocol = strings.ToLower(value)
	case formInterface:
		if index == 0 {
			b.draft.iface = ""
		} else {
			b.draft.iface = value
		}
	}
	b.menu = nil
	b.err = ""
	b.hover = noHover
}
func (b *builder) menuKey(v tea.KeyPressMsg, height int) {
	p := b.menu
	switch v.String() {
	case "esc":
		b.menu = nil
	case "up":
		p.move(-1, height)
	case "down":
		p.move(1, height)
	case "pgup":
		p.move(-p.visible(height), height)
	case "pgdown":
		p.move(p.visible(height), height)
	case "home":
		p.move(-len(p.options), height)
	case "end":
		p.move(len(p.options), height)
	case "enter":
		b.commitSelect(p.selected)
	case "ctrl+u":
		p.filter("")
	case "backspace":
		r := []rune(p.query)
		if len(r) > 0 {
			p.filter(string(r[:len(r)-1]))
		}
	default:
		if v.Text != "" {
			p.filter(p.query + v.Text)
		}
	}
}
func (b *builder) menuMouse(v pointerEvent, g layout) {
	p := b.menu
	switch v.Button {
	case tea.MouseWheelUp:
		p.move(-3, g.body)
		return
	case tea.MouseWheelDown:
		p.move(3, g.body)
		return
	}
	row := v.Y - 6
	if v.Action == pointerActionPress && v.Button == tea.MouseLeft && v.X > g.sidebar && v.X < g.sidebar+g.main-1 && row >= 0 && row < p.visible(g.body) {
		b.commitSelect(p.start(g.body) + row)
	}
}

// cursorInput operates on ASCII firewall values only. Paste is all-or-nothing
// so invalid characters cannot silently turn a pasted value into another rule.
type cursorInput struct {
	field, pos int
	active     bool
}

func (c *cursorInput) edit(field int, value *string, v tea.KeyPressMsg, allowed string) bool {
	if !c.active || c.field != field {
		c.field, c.pos, c.active = field, len(*value), true
	}
	c.pos = max(0, min(c.pos, len(*value)))
	switch v.String() {
	case "left":
		c.pos = max(0, c.pos-1)
	case "right":
		c.pos = min(len(*value), c.pos+1)
	case "home", "ctrl+a":
		c.pos = 0
	case "end", "ctrl+e":
		c.pos = len(*value)
	case "ctrl+u":
		*value = ""
		c.pos = 0
	case "backspace":
		if c.pos > 0 {
			*value = (*value)[:c.pos-1] + (*value)[c.pos:]
			c.pos--
		}
	case "delete":
		if c.pos < len(*value) {
			*value = (*value)[:c.pos] + (*value)[c.pos+1:]
		}
	default:
		if v.Text == "" {
			return false
		}
		s := string(v.Text)
		if len(*value)+len(s) > 64 {
			return true
		}
		for _, r := range s {
			if !strings.ContainsRune(allowed, r) {
				return true
			}
		}
		*value = (*value)[:c.pos] + s + (*value)[c.pos:]
		c.pos += len(s)
	}
	return true
}
func (b *builder) inputValue(id int, value string) string {
	if b.step != id {
		return value
	}
	pos := len(value)
	if b.input.active && b.input.field == id {
		pos = max(0, min(b.input.pos, len(value)))
	}
	return value[:pos] + "▏" + value[pos:]
}

// Builder text inputs contain ASCII labels and ASCII values. Keep the
// label pinned and scroll the value under the caret within the frame.
func inputWindow(label string, width int) string {
	before, after, ok := strings.Cut(label, "▏")
	if !ok || len(before)+1+len(after) <= width {
		return label
	}
	start := strings.LastIndexByte(before, ' ') + 1
	if width-start < 4 {
		start = 0
	}
	room := width - start
	left := before[start:]
	if len(left) >= room-1 {
		keep := room - 2
		if after != "" {
			keep--
		}
		left = "…" + left[len(left)-keep:]
	}
	text := before[:start] + left + "▏" + after
	return fit(text, width)
}
