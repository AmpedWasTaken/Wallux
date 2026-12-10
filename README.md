# Wallux

**Your firewall. Without the complexity.**

A planned Linux firewall workbench for iptables, ip6tables and nftables. Keyboard-first, local-first and read-only by default.

> Development status: design and initial implementation. Not ready for production firewall management.

## Vision

- Clean responsive TUI: Overview, Rules, Services, Traffic, Threats, Advisor and History.
- Unified ruleset inspection with original expressions preserved.
- Evidence-based rule identity and ownership fingerprints.
- Local traffic monitoring and defensive threat detection.
- Actionable remediation advice with evidence, limitations and verification steps.
- Configuration snapshots and diffs; reviewed changes and recovery workflows only in later releases.
- No account, telemetry or cloud dependency.

## Planned interface

```sh
wallux demo
sudo wallux
sudo wallux rules
sudo wallux audit
sudo wallux traffic
sudo wallux threats
sudo wallux advisor
sudo wallux snapshot create
wallux diff
```

These commands describe the target interface; they are not yet all implemented.

## Architecture

Go + Bubble Tea, Bubbles, Lip Gloss and Cobra. Start with read-only iptables-save, ip6tables-save and nft JSON ruleset adapters. Preserve unsupported expressions and distinguish iptables legacy from the nft compatibility backend. Use local socket and interface statistics; add journal and conntrack adapters with explicit access and coverage status.

## Security

Threats are observations, not proof of compromise. A firewall cannot patch vulnerable application code or inspect encrypted HTTP payloads. Advice is local and review-only; no automatic blocking, external probing, firewall disabling or network uploads. Never hide incomplete telemetry.

See [the security detection design](docs/THREAT-DETECTION.md) for the architecture, acceptance tests and roadmap.

Official implementation references: [iptables](https://git.netfilter.org/iptables/), [nftables](https://git.netfilter.org/nftables/), [google/nftables](https://github.com/google/nftables). No upstream source has been copied. Respect applicable licenses and notices before incorporating code.
