# Next milestones

- Rule Explain: deterministic descriptions, original source retained, unsupported expressions explicitly marked. Context help follows the focused wizard field; small terminals require scrolling or a help overlay.
- Ownership: chain-name hints are unverified, never claim ownership without corroborating local manager metadata.
- Consistency: compare intended policies and observed manager configuration; Docker/UFW interaction requires evidence and is not inferred from names. No external probes.
- Lockout protection: explicitly review existing administrative access, require a recovery channel and an independently tested recovery procedure before live changes.
- History and rollback: verified local snapshots already exist; complete configuration capture and isolated restore tests are prerequisites. Do not overwrite concurrent changes or automatically restore incomplete snapshots.

This milestone does not add live firewall changes, an effective reachability simulator or automatic attack response.
