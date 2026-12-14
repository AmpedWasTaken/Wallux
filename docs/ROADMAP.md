# Wallux readiness ledger

Wallux is a development preview. Each line describes a specific deliverable. A passing build alone does not close a release gate.

## Baseline

Reviewed 103 tracked paths at 63430c9, including 82 Go files, both workflows, documentation and nine synthetic captures. PR #24 is the open predecessor to this work. Main at 15a1c29 lacks its consistent frames and navigation fixes. No newer PR or open issue was present during review.

The CLI dispatches to read-only collection, the interactive Bubble Tea model, snapshot utilities or the explicitly experimental recovery path. Background commands feed the model. The change planner and independent worker validate observed baselines separately. Source review found discarded nft objects, missing priority data, a stale confirmation across refresh, a six-view shell, repeated sorting during rendering and a CLI-only snapshot history page.

Go 1.26.0 baseline passed formatting, tests, race tests, vet and build. Local integration tests stay disabled. The isolated CI workflow owns the nft fixture.

## Ordered work

- [ ] P0. Preserve partial data and raw objects, report malformed records, invalidate stale confirmations and report refresh failures.
- [ ] P1. Finish keyboard and pointer navigation, searchable selects, fuzzy commands, settings and responsive checks. Reuse PR #24 control styles.
- [ ] P2. Expand deterministic explanations, typed filters, inventory export and large-table performance. Keep unsupported editor operations unavailable.
- [ ] P3. Add local connection and event views, richer host information, bounded traffic windows, pause and evidence of gaps.
- [ ] P4. Add draft undo and redo, session history, richer diagnostics, snapshot review and recovery verification.
- [ ] P5. Exercise captures, validation, distribution builds, installation diagnostics and release documentation.

## Independent release blockers

Real SSH interruption and systemd failure exercises on disposable VMs, verified restoration and manager persistence, cross-terminal checks and packaging acceptance remain open. No stable publication or live write expansion is authorized by this ledger. License selection belongs to the owner.

### P0 progress

Implemented raw nft object retention, chain priority tracking, malformed entry errors, a short-identity guard, stale backend-result invalidation, review cancellation on blur/refresh and a complete-refresh clock. See coverage_test.go and both plan_test.go files. Partial inventory still blocks live preflight. Unknown nft objects are opaque. Recovery service and SSH interruption evidence remain open.

### P1 progress

Implemented searchable builder dropdowns, fuzzy palette abbreviations, scrolling sidebar hit testing and a Settings view. F6 saves the current selection of supported preferences asynchronously. Ctrl+R resets locally in Settings. Tests cover resizing, filtered index mapping and keyboard recovery of mouse reporting. Key remapping and full pointer parity remain open.

### P2 progress

Implemented structured nft payload, metadata and state interpretation, explicit unknowns, rule filters and a right-click action menu. Ctrl+E exports JSON and Ctrl+S CSV to private files. Rule exports prefer marks across filters, otherwise the visible projection. The original syntax stays in JSON. CSV neutralizes formula prefixes. Marked operations remain inspection-only.

The 10,000-rule benchmark on linux/amd64 measured about 16 ms for a new filter plus sort and 0.59 ms for a cached move and render (300 ms run). This measures the local model, excluding terminal transport. Arbitrary nft expressions, quoted xtables extensions and manager ownership are unresolved. Filters describe syntax, including negated operands. They do not simulate reachability.

### P3 local observation progress

Implemented Linux socket parsing and best-effort local descriptor attribution, connection sorting, bounded session events and inventory history, asynchronous five-second refresh on Services and Connections, pause, filtering, details and exports. Dashboard shows observed host context and sample status. Connected UDP is separate from locally bound services. Tests cover malformed records, interruption, retention, pause and concurrent sample suppression. No external probes. Connection age, guaranteed process identity, journal ingestion and incident classification remain unavailable.

### Traffic evidence

Implemented 1/5/15/60 minute windows, frozen inspection with historical paging, local timestamps, peak buckets, sample means and explicit gaps. A simulated 86,400-sample session checks retention and pause isolation. The test does not measure continuous real-time resource usage. Live collection stays at a nominal one-second cadence. Multi-interface overlays and selectable scale limits remain open.

### P4 progress

Implemented the Changes workspace, 32-step local draft undo/redo with baseline protection, transaction phase observations, labeled snapshot storage and comparison of hook, type and priority. Doctor findings include stable identifiers, confidence and limits. Filtering, sorting, export and navigation to affected rules share one projection. Cross-family policy differences are review prompts. Unknown syntax and ownership remain explicitly limited. Session history is not persistent. Manager configuration reconciliation, automated remediation and operational recovery certification remain open.
