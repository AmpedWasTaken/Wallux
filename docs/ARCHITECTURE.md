# Wallux architecture

## Data flow

The Linux CLI in cmd/wallux dispatches to inspection commands, the TUI, inventory files or the explicitly experimental recovery worker. CLI inspection uses the same collectors and Doctor logic as the TUI. The demo substitutes local synthetic fixtures. It never requests a live journal sample or contacts a firewall backend.

| Package | Responsibility |
| --- | --- |
| internal/firewall | Run fixed-path local tools with time and output limits. Parse save text and JSON, retain raw records, derive explanations and observations. |
| internal/host | Read Linux proc counters and socket tables, correlate visible descriptors, inspect local interfaces and optionally summarize selected journal entries. |
| internal/tui | Route Bubble Tea messages, manage focus, render Lip Gloss components and project immutable samples into the selected workspace. |
| internal/changes | Validate typed operations, compare collected baselines, build ordered before/after plans and implement restricted experimental recovery. |
| internal/snapshot | Store and inspect versioned inventory data, verify checksums and compare content, order and chain attributes. |

## State and concurrency

The Bubble Tea model owns transitions. The initial preference read occurs before the program runs. Collection, rate sampling, socket polling, journal reads, preference writes, report writes and recovery decisions use commands. Tick handlers avoid overlapping polls of the same kind. Sample generations and transaction identifiers prevent older completions from replacing newer state. A new inventory invalidates stale reviews and cached projections.

Rule identity describes normalized content in a backend, family, table and chain. Position distinguishes repeated occurrences. View sorting works on a projection, never on the authoritative inventory. The model retains only the current projection and one previous comparable rule collection for counter differences. A missing or changed baseline prevents delta comparison.

## Bounded data

- At most 128 interfaces have one hour of one-second sample slots. A paused display owns a single frozen copy. A fixed interface comparison retains references to one immutable counter sample and caches its rows at the current width. Counter resets and failed intervals break the graph.
- Each socket pass admits up to 32,768 records. Best-effort attribution has a two-second context and a 24,000-descriptor budget, with at most 2,048 descriptors per process.
- The Events timeline retains 256 observations. Inventory and transaction history keeps 16, 64 or 128 records. Events are ordered by observation time even when journal results arrive later.
- The session holds up to 128 drafts and 32 undo steps. No ordinary export contains restorable recovery state.
- Preferences are versioned, validated and replaced through a private temporary file. Snapshots and reports are private files. Review their contents before sharing.

## Reproducing checks

```sh
go mod verify
gofmt -l .
go test ./...
go test -race ./...
go vet ./...
go build -trimpath -o wallux ./cmd/wallux
go test ./internal/firewall -fuzz '^FuzzInventory$' -fuzztime=10s -parallel=2
go test ./internal/tui -run '^$' -bench Rules10000 -benchmem
python3 scripts/demo-pty.py ./wallux
sh scripts/demo-tmux.sh
sh scripts/capture-readme.sh
```

The tmux smoke test navigates the demo on a private socket and resizes its window. The Python checks need pyte, Pillow, pexpect and DejaVu Sans Mono. Inspect the generated demo PNGs before deliberately recording revised ANSI frame hashes with `WALLUX_UPDATE_GOLDEN=1 go test -count=1 ./internal/tui -run '^TestGoldenWorkbench$'`. The hash suite covers every combination of theme and workspace. Its fixtures are independent of terminal transport.

Integration tests that write nftables rules belong exclusively in an isolated disposable environment. The separate GitHub workflow creates a fresh network namespace before loading fixtures. Never set the integration flag on an ordinary host.

## Offline recovery test boundary

The VM workflow builds two Debian package versions and a separate test driver under internal/changes/testdata. The driver uses the recovery API. The installed binary handles the worker. A QEMU guest without an external NIC connects a private SSH client namespace to the test input chain. The test compares the final nft JSON with the initial inventory and authenticates a fresh session. The driver is excluded from distributed binaries. The guest uses a permissive baseline, so successful reconnection only establishes access in this fixture.
