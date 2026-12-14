# Wallux readiness ledger

Wallux is a development preview. Each line describes a specific deliverable. A passing build alone does not close a release gate.

## Editor, staged management and persistent History

- [ ] Preserve ranges and local address matches when editing existing rules.
- [ ] Check ordered native changes in isolation and preserve the independent append-only live gate.
- [ ] Save private inventories, reopen across sessions and compare from History.

## Service workflow

- [x] Prepare an editable inbound proposal from the selected listener, with explicit peer review and no automatic write. Cover keyboard, context menu, cancellation and queue preview.

## Extended acceptance

- [x] P0. [Exercise full, read-only and failing virtual storage](https://github.com/AmpedWasTaken/Wallux/actions/runs/49316284124/job/151747061257). Confirm the original ruleset, earlier snapshot and management connection survive.
- [x] P2. Add [UFW and firewalld comparisons](BACKENDS.md#manager-integration-fixtures) in separate Debian and Ubuntu guests. Check all four jobs for the reviewed revision.
- [x] P5. Add a [continuous PTY driver and trace validator](ENDURANCE.md) with completion and gap checks.
- [ ] P5. Complete a continuous 48-hour PTY run. Short runs do not establish this result. Physical media tests require dedicated hardware.

## Platform verification

- [x] P0. Record an interrupted transaction across boots and compare the baseline without replay.
- [x] P2. Collect UFW and firewalld status with explicit unknowns.
- [x] P5. [Run Go tests and the extracted Debian binary on native ARM64](https://github.com/AmpedWasTaken/Wallux/actions/runs/49310194386/job/151725354514). Exercise four PTY profiles.
- [ ] P5. Validate longer live monitoring sessions and native distribution installation outside a private package root.

[PR #27](https://github.com/AmpedWasTaken/Wallux/pull/27) includes a repeatable PTY workload and the [offline QEMU power interruption test](../scripts/vm/guest.sh). The operating system owns startup policy. Wallux compares observations and blocks unresolved writes. Manager adapters have simulated output and error coverage in TestManagerEvidence and dedicated VM jobs. They do not prove rule ownership or compare full policies.

## Production verification follow-up

The merge of #25 landed on the previous feature branch after #24 had already reached main. The follow-up merged the missing work into main. The original implementation evidence below describes the predecessor. At the start of this follow-up, all local packages passed tests, race detection, vet and build on Go 1.26.0.

[PR #26](https://github.com/AmpedWasTaken/Wallux/pull/26) was merged into main. The checks below apply only to their stated fixtures.

- [x] P0. [Exercise service restart and an abandoned SSH session](https://github.com/AmpedWasTaken/Wallux/actions/runs/49298477389) in a disposable Debian guest. Compare the observed ruleset to the initial one and open another authenticated session.
- [x] P0. [Reject changed content with a copied tag](https://github.com/AmpedWasTaken/Wallux/actions/runs/49302415490), verify handles and report conflicts. Keep partial inventory visible and block incomplete management requests.
- [x] P1. Require a current backend check, invalidate stale results, hide unavailable decisions and render the [worker failure state](screenshots/recovery.png) consistently. Covered by TestReviewRequiresCurrentBackendCheck and TestRecoveryControlsReflectWorkerState.
- [x] P5. Exercise AMD64 Debian install, upgrade, binary ownership and removal. [Build and check preview artifacts](https://github.com/AmpedWasTaken/Wallux/actions/runs/49302415483). Test concurrent snapshot publication and reject named pipes and symlinks.
- [ ] Verify physical storage failure, systemd outages, mixed managers and additional distributions. Keep write scope restricted.

## Baseline

Reviewed 103 tracked paths at 63430c9, including 82 Go files, both workflows, documentation and nine synthetic captures. [PR #25](https://github.com/AmpedWasTaken/Wallux/pull/25) builds on [PR #24](https://github.com/AmpedWasTaken/Wallux/pull/24). The initial inventory included all 26 then-visible branches, recent commits and the open pull request and issue lists. Main at 15a1c29 lacks the consistent frames and navigation fixes from #24. At baseline, #24 was the only open PR. There were no open issues or newer PRs.

The CLI dispatches to read-only collection, the interactive Bubble Tea model, snapshot utilities or the explicitly experimental recovery path. Background commands feed the model. The change planner and independent worker validate observed baselines separately. Source review found discarded nft objects, missing priority data, a stale confirmation across refresh, a six-view shell, repeated sorting during rendering and a CLI-only snapshot history page.

Go 1.26.0 baseline passed formatting, tests, race tests, vet and build. Local integration tests stay disabled. The isolated CI workflow owns the nft fixture.

## Prioritized checklist

Checks apply only to the scoped item. Each priority still has outstanding release work. The [full diff](https://github.com/AmpedWasTaken/Wallux/pull/25/files) and linked commits identify all files and tests. The captures use synthetic fixtures from the real renderer.

### P0 · Correctness and stability

- [x] Preserve opaque nft objects and original records, retain priorities, report malformed records and guard short identities.
- [x] Compare structural inventory without volatile rule counters. Clear stale authorizations on focus loss and refresh. Discard out-of-date backend checks. Advance the last complete collection clock only on successful inventory.
- [ ] Verify mixed backend coverage, missing utilities, recovery service failures and concurrent writers across disposable Linux distributions.

Review [e065da3](https://github.com/AmpedWasTaken/Wallux/commit/e065da3bccafe05fbe030d25692e3eba64306da5) and [dfa6efb](https://github.com/AmpedWasTaken/Wallux/commit/dfa6efbd7fb1aeea8285bc905be43f9593709fbd). See `internal/firewall/{model,parse,collect}.go`, `internal/changes/plan.go`, `internal/tui/plan.go`, `coverage_test.go` and both `plan_test.go` suites. [Preview](screenshots/preview.png) illustrates the UI. A screenshot cannot verify recovery.

### P1 · Controls and navigation

- [x] Reuse #24's independent frame and label renderer. Keep disabled, hovered and pressed button edges consistent. Explain unavailable actions and remove them from context menus.
- [x] Route ten workspaces, scrollable navigation, fuzzy commands and searchable selects through shared keyboard and pointer state. Handle resize, filtered choices and paste. Validate supported settings, save asynchronously and reset locally.
- [ ] Complete mouse-only parity, configurable keymaps, arbitrary column layouts, additional component states and real-terminal clipboard verification.

Review [e878a14](https://github.com/AmpedWasTaken/Wallux/commit/e878a14ef79ccc26cfd1314a4c24bab23ddcf423), [f3413ee](https://github.com/AmpedWasTaken/Wallux/commit/f3413ee727affc6f528125e329be48ece5cf2b33) and [54bad6c](https://github.com/AmpedWasTaken/Wallux/commit/54bad6c4c75ddf33c7a465814da69b63a6be2d65). See `internal/tui/{controls,interaction,settings,inputs,palette,layout}.go` and `{controls,settings,workbench}_test.go`. [Rules](screenshots/rules.png) · [Pressed](screenshots/pressed.png) · [Settings](screenshots/settings.png) · [Palette](screenshots/palette.png) · [Light](screenshots/light.png)

### P2 · Rule interpretation and editing

- [x] Explain selected nft payload, metadata and state tests. Preserve unknown expressions. Search combined attributes including numeric ports in supported sets and ranges. Filtering covers syntax, including negations. It cannot determine effective reachability.
- [x] Cache the current projection, retain original order separately, show comparable packet and byte changes and flag counter resets. Ctrl+E and Ctrl+S export private JSON and CSV. Marks take precedence over filters. CSV protects spreadsheet formula prefixes.
- [x] Expand service presets and display the native check document for supported previews. Unsupported edits remain unavailable.
- [ ] Resolve more compound nft and xtables syntax, named set and map semantics, evidence-based manager ownership, UFW and firewalld policy adapters and additional lossless editor fields.

Review [7014c0b](https://github.com/AmpedWasTaken/Wallux/commit/7014c0b516e670fc4e7d8988062e01323c0c006c), [050337d](https://github.com/AmpedWasTaken/Wallux/commit/050337d7b59c85903d0655ec7c759b7824c03d66) and [78b7e19](https://github.com/AmpedWasTaken/Wallux/commit/78b7e19dc5448c02c48003298e74ad393560af87). See `internal/firewall/conditions.go`, `internal/tui/{explorer,counters,export,rule_editor}.go` and `{conditions,counters,export,plan}_test.go`. [Context menu](screenshots/context.png) · [Builder](screenshots/builder.png) · [Dropdown](screenshots/dropdown.png)

### P3 · Local monitoring

- [x] Separate listening and bound sockets from connected TCP and UDP peers. Add five-second background polling while visible, pause, search, clickable connection headers, exact PID filtering and exports. Report unique local address assignment and observed spans only where supported.
- [x] Add host information, bounded session observations and optional journal summaries for selected kernel, sshd and Fail2Ban log patterns. Journal processing is disabled by default. It records no raw journal messages.
- [x] Add 1, 5, 15 and 60 minute windows, historical paging, time bounds, valid-sample means, independent peaks and visible gaps. Compare interfaces at a single timestamp with byte, packet, error and drop counters. A failed poll preserves previous graph history.
- [ ] Verify journal permissions and distribution differences on live hosts. Add configurable sampling and scale, graph overlays, service names, additional log sources and validated anomaly criteria. Actual connection age and routing remain unknown.

Review [fe2872b](https://github.com/AmpedWasTaken/Wallux/commit/fe2872baa37da6f2ee47a76eaa4451eb88e28b45), [10cfa5a](https://github.com/AmpedWasTaken/Wallux/commit/10cfa5a2f8c784ca9838bd37d02e7bfaf7bdb386), [050337d](https://github.com/AmpedWasTaken/Wallux/commit/050337d7b59c85903d0655ec7c759b7824c03d66), [926f6dd](https://github.com/AmpedWasTaken/Wallux/commit/926f6dda7d61273c48ecb7bba1d2d803c0bcfc7a), [fe0f481](https://github.com/AmpedWasTaken/Wallux/commit/fe0f481efa34620ba0a81dabfdb176accf379099) and [3c12ccb](https://github.com/AmpedWasTaken/Wallux/commit/3c12ccbfd89a75eddc28e2d0d77dfe29fdc6d12b). See `internal/host/{sockets,connection,journal}.go`, `internal/tui/{monitor,windows,compare_interfaces}.go` and `{sockets,rates,journal,monitor,windows,compare_interfaces}_test.go`. [Services](screenshots/services.png) · [Connections](screenshots/connections.png) · [Events](screenshots/events.png) · [Traffic](screenshots/traffic.png) · [Comparison](screenshots/interfaces.png)

### P4 · Changes, history and diagnostics

- [x] Provide a Changes workspace, 32-step local undo and redo with baseline checks, in-session transaction observations, labeled inventory snapshots and comparison of hook, type, priority, order and policy.
- [x] Expose stable Doctor findings with evidence, confidence, limitations, review classifications and links to applicable rules. Family differences prompt review. Filtering, sorting and export use the same findings.
- [x] Keep the experimental live scope limited to supported native appends on an existing, exclusively operator-owned wallux table. Require matching scope before offering live review. A check preview or ordinary snapshot provides no recovery guarantee.
- [ ] Verify management access across real deployment routes. Persistent transaction history, manager configuration reconciliation, full restoration and reviewed remediation proposals remain open.

Review [e2e8243](https://github.com/AmpedWasTaken/Wallux/commit/e2e82438028a217e2cf0b7d3a460fc691ae01d77), [325e4c4](https://github.com/AmpedWasTaken/Wallux/commit/325e4c4f9f3484c161a6ae478493f4bdead90047) and [78b7e19](https://github.com/AmpedWasTaken/Wallux/commit/78b7e19dc5448c02c48003298e74ad393560af87). See `internal/tui/{undo,doctor,recovery}.go`, `internal/firewall/doctor.go`, `internal/snapshot/compare.go`, `internal/changes/{nft_check,recovery_nft}.go` and `{undo,monitor,compare,plan}_test.go`. [Changes](screenshots/changes.png) · [Doctor](screenshots/doctor.png) · [History](screenshots/history.png)

### P5 · Verification and distribution

- [x] Add CLI diagnostics, build metadata, connection and Doctor output, snapshot inspection and command usage checks. Generate versioned Linux AMD64 and ARM64 binaries and Debian preview packages with SHA-256 checksums.
- [x] Exercise CI formatting, module checks, race tests, vet, build, fuzzing, benchmarks, screenshots, PTY and tmux navigation. Compare two package builds and run extracted programs natively on AMD64 and under QEMU on ARM64.
- [ ] Complete native ARM64 and distribution installation, upgrade and removal tests. Validate real SSH, Kitty, Windows Terminal and WSL. Evaluate RPM packaging and establish signing, owner-approved licensing and a gated release workflow. Current CI publishes preview artifacts only.

Review [831ffc3](https://github.com/AmpedWasTaken/Wallux/commit/831ffc3475f3add6679ba7dbc296c697784329bf), [2534304](https://github.com/AmpedWasTaken/Wallux/commit/25343046fae7e41a8c45a367b1565c10914da8aa) and [33b202d](https://github.com/AmpedWasTaken/Wallux/commit/33b202d10c02eaab5380c522a11f7e046b9bd980). See `cmd/wallux/{cli,main,main_test}.go`, `scripts/`, the CI workflow, `readme_capture_test.go` and `workbench_test.go`. [Screenshot gallery](screenshots/) · [Architecture and test commands](ARCHITECTURE.md) · [Installation](INSTALL.md)

## Validation record

The following measurements cover the code at [3c12ccb](https://github.com/AmpedWasTaken/Wallux/commit/3c12ccbfd89a75eddc28e2d0d77dfe29fdc6d12b). Both workflows passed. See [CI](https://github.com/AmpedWasTaken/Wallux/actions/runs/49290939936) and [isolated nftables validation](https://github.com/AmpedWasTaken/Wallux/actions/runs/49290939931). The checks below apply across priorities.

| Check | Result and boundary |
| --- | --- |
| Local Go 1.26.0 on Linux AMD64 | Clean gofmt, tests, race detector, vet, module verification and build. 108 top-level tests passed. Seven conditional entries skipped in the normal run. |
| Conditional tests | Capture invoked separately. Five integration tests run in a disposable CI network namespace. A worker subprocess helper runs only through its parent test. No host firewall fixture was loaded. |
| Parser | 314,492 fuzz executions in a 15-second run with two workers. No failure observed. |
| 10,000 rules | A new filter and sort averaged 27.77 ms and 11.56 MB per operation. Cached movement and rendering averaged 0.88 ms and 200 kB. Single-run benchmarks exclude terminal transport. |
| Retention | A simulated 86,400-sample session checks a 3,600-slot bound, pause isolation and gaps. Long-running wall-clock resource use remains unverified. |
| Renderer | 60 ANSI golden hashes cover all ten views and six themes. Geometry checks cover 38×12, 80×24, 100×30, 120×40, 160×50 and 300×66. 27 PNGs illustrate selected combinations and overlays. |
| Terminal transport | Local pseudo-terminal demo sessions passed in NO_COLOR, mono, ANSI 256 and RGB profiles. CI checks tmux navigation and modal resize. These tests do not establish end-to-end remote terminal compatibility. |
| Packaging | Matching SHA-256 manifests from two builds with the same toolchain. CI also exercises a private dpkg root and a booted AMD64 Debian guest. Native ARM64 execution is covered above. |

**Release decision.** Keep this work in preview. The [release gates](RELEASE-GATES.md) and [known limitations](LIMITATIONS.md) describe the remaining acceptance work. No stable publication or live write expansion is authorized by this ledger.
