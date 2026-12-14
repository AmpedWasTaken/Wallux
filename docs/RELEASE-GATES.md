# Firewall management release gates

The inspection build is not a production firewall manager yet.

| Gate | State |
| --- | --- |
| Typed add, replace, delete and move model | Implemented for previews of supported filter chains |
| TUI ordered change preview | Implemented for supported staged operations |
| Drift check | Observed rule order, chain metadata, retained raw objects, sources and warnings |
| Kernel/backend transaction validation | Native nftables append-only check mode; other operations/backends open |
| Existing rule management UI | Staged edit/copy for a conservative subset, delete and move previews; live application open |
| Independent management-access recovery | Experimental systemd worker and conservative socket guard; SSH session loss tested inside an offline Debian guest |
| Rollback and full-fidelity capture | Tagged append inverse only; complete restoration open |
| Persistence through owning manager | Open |
| Isolated Linux integration tests | Native nftables check, live tagged append and inverse recovery fixture; systemd restart tested in Debian |

Do not treat snapshots as restorable firewall configurations. Do not overwrite
manager-owned chains or apply a plan based on partial inventory. Before expanding
live writes, require actual backend validation, a fresh configuration baseline,
explicit user confirmation, isolated recovery tests and a recovery channel that
does not depend on the session being modified. Verify independently before
claiming success.

## Evidence required before a stable release

| Area | Preview evidence | Outstanding acceptance |
| --- | --- | --- |
| Correctness | Unit, race, fuzz and parser coverage. Review invalidation and failed-refresh tests. | Distribution-specific mixed backend and unsupported object fixtures. |
| Terminal | 60 ANSI golden frames, six size targets, 27 synthetic screenshots, four local PTY profiles and a private tmux navigation and resize test in CI. | Live SSH, nested terminal multiplexing, Kitty, Windows Terminal and WSL checks with actual fonts and clipboard behavior. |
| Performance | A 10,000-rule benchmark and 86,400 simulated sample slots. Timed demo PTY measurements include CPU time, sampled resident memory and open descriptors. | Long-running wall-clock CPU and memory measurements under realistic churn. |
| Recovery | Isolated nftables fixture checks, tagged append, timeout, rollback and abrupt process restart tests. QEMU power cut and same-disk cold boot with a provisioned nftables service. | Physical storage failure, systemd outage, manager conflicts and external access over real deployment routes. |
| Distribution | AMD64 and ARM64 binaries, Debian previews, checksum checks, duplicate build comparison and extracted-package startup on AMD64, emulated ARM64 and native ARM64. | Native system-wide ARM64 installation and broader distribution coverage. The native ARM64 runner also exercises install, upgrade and removal in a private dpkg root. Debian AMD64 install, upgrade, ownership and removal run in the VM. Signing and owner-approved licensing. |

CI creates review artifacts only. No job publishes a stable release. See the [milestone evidence](ROADMAP.md) and [operational limitations](LIMITATIONS.md).

## Repeatable platform tests

The native job requires aarch64 and checks Go host and target architecture. It runs tests, race detection, vet and four terminal profiles using the extracted package. In the Native ARM64 and terminal soak workflow, pull requests use a five-minute demo run. Manual dispatch defaults to two hours. Select 30 to 18,000 seconds. The Linux PTY driver enforces a sampled 128 MiB memory ceiling and 64 file descriptor ceiling, checks navigation periodically and requires a normal exit. The JSONL artifact records cumulative CPU seconds. These are demo regression budgets, not production capacity guarantees.

The [endurance procedure](ENDURANCE.md) requires an uninterrupted 48-hour run for multi-day acceptance. The automated [manager fixtures](BACKENDS.md#manager-integration-fixtures) and guest storage error tests have separate acceptance criteria. A successful virtual fault test cannot establish physical disk durability.
