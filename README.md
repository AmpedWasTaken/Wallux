# Wallux

**Your firewall. Without the complexity.**

A terminal-first, local, read-only Linux firewall workbench for iptables, ip6tables and nftables.

> Early development. Inspection only: no firewall changes or automatic blocking.

## Quick start

```sh
go build -o wallux ./cmd/wallux
./wallux demo
sudo ./wallux
```

Go 1.23+, Linux, a terminal and installed firewall tools for live inspection. The TUI uses Bubble Tea and Lip Gloss. Demo uses synthetic data and needs no root. Missing permissions and incomplete collection are reported.

## Commands

```sh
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

## Current foundation

- Read-only iptables-save / ip6tables-save and nft JSON parsing.
- Separate backend/family context and conservative duplicate-content fingerprints.
- Responsive Bubble Tea workbench with sidebar, split inspector on wide terminals, mouse selection, keyboard navigation, chain picker, search, details and in-app help.
- Readable IPv4/IPv6 socket inventory and live per-interface rates, bounded RX/TX sample charts, and cumulative counters.
- Local snapshots with exclusive creation, SHA-256 integrity checks, chain policy and pure rule-reordering comparisons. Legacy snapshots remain readable but unverified. Incomplete collection is explicitly flagged.
- CI tests and Linux executable build.

Keyboard: 1–6 or Tab / Shift+Tab views, arrows or j/k navigation, / filter, c chain picker (Rules), Enter details, Esc back, r refresh, ? help, q quit. Mouse click and wheel supported. Set NO_COLOR=1 for a monochrome view.

## Rule builder

Open Rules (2), then press n for a custom draft or p for a service preset. Choose an existing iptables filter INPUT/OUTPUT or native nftables ip/ip6/inet filter base chain with an input/output hook. Review action, TCP/UDP, destination port and explicit peer CIDR. Enter queues a validated draft; Shift+Tab goes back. Press w for the session draft queue: e edits, d duplicates, x removes, J/K reorders. Drafts are not applied or persisted. Placement validation, safe application and rollback remain future work.

The smart form supports mouse focus, hover help (when the terminal reports mouse motion), click-to-cycle options, F2 Basic/Advanced, F3 presets and optional local interface selection. Review and queue remain session-only; no firewall mutation.

Press v in the draft queue to review the observed before/after chain order. The preview is append-only from the UI; the internal change model also supports replace, delete and move. Press r in the preview to refresh the inventory and check for observed configuration drift. Press b in a live (non-demo) preview for a native nftables append-only backend check. The check cannot establish reachability, ownership or safe application. Other operations and iptables backend validation remain unsupported.

## Roadmap

Process/service attribution, rule ownership evidence, full configuration semantics and persistent snapshot browsing, persistent history, and tested release packages. See [Threat Detection & Security Advisor](docs/THREAT-DETECTION.md) for the planned defensive detection system. No automatic changes are implemented.

## Upstream references

[iptables](https://git.netfilter.org/iptables/), [nftables](https://git.netfilter.org/nftables/), [google/nftables](https://github.com/google/nftables). No upstream source has been copied. Respect applicable licenses and notices before incorporating code. Project license pending owner selection.
