<div align="center">

# WALLUX

**Your firewall. Without the complexity.**

A terminal-first Linux firewall workbench.<br>
Inspect rules, understand policies, monitor traffic and prepare changes — from one TUI.

[![CI](https://github.com/AmpedWasTaken/Wallux/actions/workflows/ci.yml/badge.svg)](https://github.com/AmpedWasTaken/Wallux/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)
![Platform](https://img.shields.io/badge/platform-Linux-ededed?logo=linux&logoColor=black)
![Status](https://img.shields.io/badge/status-development-555555)

[Quick start](#quick-start) · [Screenshots](#screenshots) · [Controls](#controls) · [Roadmap](#roadmap)

<img src="docs/screenshots/traffic.png" alt="Wallux live traffic demo with mirrored RX and TX graphs" width="100%">

</div>

> **Development preview.** Live inspection is read-only. Rule changes are staged locally by default. Experimental Safe Apply is restricted to native nftables append operations in an exclusively operator-owned table; see the recovery limitations. Demo data is synthetic.

## Quick start

Requires Linux, Go 1.26+ and the local firewall utilities for live inspection.

```bash
git clone https://github.com/AmpedWasTaken/Wallux.git
cd Wallux
go build -o wallux ./cmd/wallux

# Try the TUI without root
./wallux demo

# Inspect the local firewall
sudo ./wallux
```

## Screenshots

All images are generated from Wallux's actual TUI renderer, using a richer synthetic documentation fixture. Braille charts and single-line borders are rendered directly on the terminal cell grid. They are not design mockups.

| Overview | Rules |
| :---: | :---: |
| [![Overview](docs/screenshots/overview.png)](docs/screenshots/overview.png) | [![Rule explorer](docs/screenshots/rules.png)](docs/screenshots/rules.png) |
| Inventory, coverage and chain policies | Sortable tables, selection and rule inspector |

### Smart Rule Builder

<img src="docs/screenshots/builder.png" alt="Wallux Smart Rule Builder with bordered controls and live preview" width="100%">

Create a draft from scratch or start with a service preset. Select a chain, verdict, protocol, destination port or range, and explicit peer network. Advanced mode adds interface, local endpoint CIDR and insertion position. Existing supported simple rules can be opened in the same editor.

### What makes Wallux different?

| | |
| --- | --- |
| **Rule explorer** | iptables, ip6tables and native nftables; original order and syntax retained. |
| **Smart editor** | Presets, dropdowns, cursor input, contextual help, live validation, and staged edits. |
| **Live traffic** | Per-interface RX/TX rates, large numeric meters, mirrored Braille area charts and line/ASCII modes. |
| **Change manager** | Ordered before/after previews, observed configuration drift detection, and native nftables append-only check mode. |
| **Local diagnostics** | Readable rule explanations, local sockets, audit observations and unverified ownership hints. |
| **History** | Local checksummed snapshots, chain policy comparisons and rule-order diffs. |

## Controls

| Key | Action |
| --- | --- |
| `1–6` / Tab | Switch views |
| `Ctrl+K` | Search commands |
| `/` | Filter records |
| `c` | Choose a chain. Esc returns to the previous rule and filter |
| Space / click a checkbox | Mark or unmark a rule for inspection |
| `[` / `]` | Jump to the previous or next visible mark |
| Ctrl+U | Clear marks in Rules or clear text while searching |
| `s` / click column | Sort displayed rows; original firewall order is preserved |
| `n` / `p` | New draft / presets |
| `e` / `d` / `x` | Edit / duplicate supported rule / confirm staged deletion |
| `K` / `J` | Stage a rule move |
| `w`, then `v` | Change queue, then preview |
| `b` in preview | Native nftables append-only backend check |
| `F2` / Space or `F5` | Advanced form / open select menu |
| `F4` | Focus mode |
| `g` / `u` | Graph mode / bits or packets |
| `t` / `F6` | Cycle theme / save preferences |
| `?` / `q` | Help / quit |

Use arrow keys, Home/End, Page Up/Down, mouse clicks and wheel scrolling. Mouse hover depends on terminal support.

Mark a few rules, sort the table, then use `[` and `]` to cycle through them in display order. Filtering hides unrelated marks until you clear the filter. Marks never trigger bulk changes.

Press `?` for a scrollable shortcut guide. Help, full details and change previews support Home, End, Page Up, Page Down and the mouse wheel. The title shows the visible line range when the content spans multiple pages.

<details>
<summary>Keyboard shortcut guide</summary>

![Wallux shortcut guide](docs/screenshots/shortcuts.png)

</details>

## Themes & settings

Minimal is the default: white and gray typography, thin single-line borders, subtle hover backgrounds and semantic status colors. Dracula, Catppuccin, Mono, Transparent and Light are also available.

```bash
WALLUX_THEME=transparent ./wallux demo
NO_COLOR=1 ./wallux demo
```

Press F6 to save appearance, graph units, focus mode and table sorting. Non-root preferences live under the user's configuration directory in `wallux/preferences.json`. Root uses its own home-directory `.wallux/preferences.json`. The two profiles are separate; files use private permissions. Drafts are not persisted.

## Experimental Safe Apply

The default remains read-only. An opt-in root/systemd management mode supports a restricted native nftables append transaction with independent timeout recovery, conservative socket-port protection and explicit keep/rollback. Read [Safe Apply scope and limitations](docs/SAFE-APPLY.md) before use. Existing rule edits and other backends remain staged only.

### Keyboard pane focus

Use F7 / Shift+F7 to cycle visible panes, F1 for a contextual hint and Esc to return to the workspace. Navigation and inspector focus do not execute rule-edit shortcuts. The inspector scrolls independently.

<img src="docs/screenshots/focus.png" alt="Independent inspector focus and contextual tooltip" width="100%">

### Floating controls

| Select menu | Command palette |
| --- | --- |
| ![Dropdown](docs/screenshots/dropdown.png) | ![Command palette](docs/screenshots/palette.png) |

### Light theme

<img src="docs/screenshots/light.png" alt="Wallux light theme and independent table interaction states" width="100%">

Press `y` in Rules to request copying the original displayed rule through OSC 52 (terminal support varies). Bracketed paste is accepted only as text in supported fields. Traffic now collects interface counters outside the UI update handler, with bounded one-second history slots and explicit peaks.

## CLI

```bash
wallux help
sudo wallux status
sudo wallux rules
sudo wallux audit
wallux services
wallux traffic
sudo wallux snapshot create before.json
wallux snapshot verify before.json
wallux diff before.json after.json
```

## Roadmap

- [x] Local firewall inventory and rule inspector
- [x] Responsive terminal UI, charts and themes
- [x] Staged rule editor, change preview and drift checks
- [x] Native nftables append-only check mode
- [ ] Expanded rule syntax and complete backend validation
- [x] Experimental tagged append recovery and management socket guard
- [ ] Complete Safe Apply, SSH disconnect/restart tests and full rollback
- [ ] Persistence through the owning firewall manager
- [ ] Firewall Doctor, ownership evidence and local threat monitoring
- [ ] Linux release packages

See [release gates](docs/RELEASE-GATES.md), [design system](docs/TUI-DESIGN.md) and [threat detection plan](docs/THREAT-DETECTION.md).

## Development

```bash
go test ./...
go vet ./...
go build ./cmd/wallux
```

Regenerate documentation screenshots with `sh scripts/capture-readme.sh` (Python with pyte and Pillow, and DejaVu Sans Mono installed). Captures use a deterministic fixture of the actual TUI.

Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lip Gloss](https://github.com/charmbracelet/lipgloss). Charts are inspired by [Flow](https://github.com/programmersd21/flow). Backend references: [iptables](https://git.netfilter.org/iptables/) and [nftables](https://git.netfilter.org/nftables/). No upstream source has been copied. Project license pending owner selection.
