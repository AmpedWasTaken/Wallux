<div align="center">

# Wallux

**Your firewall. Without the complexity.**

A terminal UI for managing and monitoring Linux firewalls.

[![CI](https://github.com/AmpedWasTaken/Wallux/actions/workflows/ci.yml/badge.svg)](https://github.com/AmpedWasTaken/Wallux/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)
![Linux](https://img.shields.io/badge/platform-Linux-555555?logo=linux)
![Status](https://img.shields.io/badge/status-preview-555555)

[Installation](#installation) · [Features](#features) · [Screenshots](#screenshots) · [Controls](#controls)

<img src="docs/screenshots/traffic.png" alt="Wallux traffic monitor" width="100%">

</div>

## Installation

Requires Linux and Go 1.26 or later to build from source.

```bash
git clone https://github.com/AmpedWasTaken/Wallux.git
cd Wallux
go build -trimpath -o wallux ./cmd/wallux
./wallux
```

Try Wallux without root or a configured firewall:

```bash
./wallux demo
```

For prebuilt Linux binaries and Debian packages, see the [installation guide](docs/INSTALL.md).

## Features

- Browse, filter and inspect nftables, iptables and ip6tables rules.
- Create, edit, duplicate, delete and reorder staged rules with the Rule Builder.
- Preview changes and validate supported nftables plans before applying.
- Monitor interface traffic, listening services and active connections.
- Inspect firewall findings, local events and rule ownership hints.
- Save configuration snapshots and compare rules, order and chain policies.
- Export supported views as JSON or CSV.
- Navigate with the keyboard or mouse and choose from six themes.

## Screenshots

| Overview | Rules |
| :---: | :---: |
| [![Overview](docs/screenshots/overview.png)](docs/screenshots/overview.png) | [![Rules](docs/screenshots/rules.png)](docs/screenshots/rules.png) |
| **Rule Builder** | **Changes** |
| [![Rule Builder](docs/screenshots/builder.png)](docs/screenshots/builder.png) | [![Changes](docs/screenshots/changes.png)](docs/screenshots/changes.png) |
| **Connections** | **History** |
| [![Connections](docs/screenshots/connections.png)](docs/screenshots/connections.png) | [![History](docs/screenshots/history.png)](docs/screenshots/history.png) |
| **Firewall Doctor** | **Settings** |
| [![Firewall Doctor](docs/screenshots/doctor.png)](docs/screenshots/doctor.png) | [![Settings](docs/screenshots/settings.png)](docs/screenshots/settings.png) |

[More screenshots](docs/screenshots/)

Screenshots use synthetic data rendered by Wallux.

## Controls

| Key | Action |
| --- | --- |
| `1-9`, `0`, `Tab` | Switch views |
| `Ctrl+K` | Open command palette |
| `/` | Search and filter |
| `Enter` | Inspect selected item |
| `n` / `p` | New rule / presets in Rules |
| `e` / `d` / `x` | Edit / duplicate / stage deletion in Rules |
| `K` / `J` | Stage a rule move |
| `w`, then `v` | Open change queue and preview |
| `Ctrl+Z` / `Ctrl+Y` | Undo / redo drafts |
| `Ctrl+E` / `Ctrl+S` | Export JSON / CSV |
| `F4` | Toggle focus mode |
| `t` / `F6` | Change theme / save preferences |
| `?` / `q` | Help / quit |

Use `?` for the full shortcut list or see the [user guide](docs/USER-GUIDE.md).

## CLI

```bash
./wallux diagnostics
./wallux managers
./wallux rules
./wallux doctor
./wallux connections
./wallux services
./wallux traffic
./wallux snapshot create before.json "Before maintenance"
./wallux snapshot verify before.json
./wallux diff before.json after.json
```

Run `./wallux help` for all commands.

## Firewall management

Wallux is currently a development preview. The default mode is read-only and edits are staged locally.

Experimental Safe Apply supports native nftables append operations in a dedicated, operator-owned table. Live edits, deletions and moves are not supported yet. Saved inventory snapshots are for comparison, not restoration.

See [Safe Apply](docs/SAFE-APPLY.md) and [backend support](docs/BACKENDS.md) before enabling management mode.

## Development

```bash
go test ./...
go test -race ./...
go vet ./...
```

See the [roadmap](docs/ROADMAP.md), [architecture](docs/ARCHITECTURE.md) and [known limitations](docs/LIMITATIONS.md).

Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lip Gloss](https://github.com/charmbracelet/lipgloss). Charts inspired by [Flow](https://github.com/programmersd21/flow).

License pending.
