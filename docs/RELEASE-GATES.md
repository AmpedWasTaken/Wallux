# Firewall management release gates

The inspection build is not a production firewall manager yet.

| Gate | State |
| --- | --- |
| Typed add, replace, delete and move model | Implemented for previews of supported filter chains |
| TUI ordered change preview | Implemented for queued additions |
| Drift check | Observed rules/order, chain metadata, sources and warnings only |
| Kernel/backend transaction validation | Native nftables append-only check mode; other operations/backends open |
| Existing rule management UI | Staged edit/copy for a conservative subset, delete and move previews; live application open |
| Independent management-access recovery | Experimental systemd worker and conservative socket guard; real SSH disconnect tests open |
| Rollback and full-fidelity capture | Tagged append inverse only; complete restoration open |
| Persistence through owning manager | Open |
| Isolated Linux integration tests | Native nftables check, live tagged append and inverse recovery fixture; service lifecycle tests open |

Do not treat snapshots as restorable firewall configurations. Do not overwrite
manager-owned chains or apply a plan based on partial inventory. Before enabling
live writes, require actual backend validation, a fresh configuration baseline,
explicit user confirmation, isolated recovery tests and a recovery channel that
does not depend on the session being modified. Verify independently before
claiming success.
