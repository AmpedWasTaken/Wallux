# Endurance and storage acceptance

## Continuous terminal workload

Use an uninterrupted Linux host with Python 3, pexpect 4.9 and the Go version from go.mod. Build a clean checkout. Use a new directory per run. Keep the process alive for the full duration, for example in an existing persistent terminal session.

```sh
set -eu
out=$(mktemp -d)
echo "$out"
git rev-parse HEAD > "$out/revision"
go build -trimpath -o "$out/wallux" ./cmd/wallux
sha256sum "$out/wallux" > "$out/sha256"
python3 scripts/soak.py "$out/wallux" 172800 > "$out/trace.jsonl"
python3 scripts/check-soak.py "$out/trace.jsonl" 172800
```

The test drives one real process in synthetic demo mode for 48 hours. It resizes a PTY across six sizes, navigates workspaces, samples Linux process statistics, checks screen responses and requires a clean exit. The validator rejects missing or repeated cycles, sample gaps above 30 seconds, decreasing CPU time, more than 64 descriptors, sampled RSS above 128 MiB and missing completion. The peak is sampled, not a kernel high-water mark. Do not combine traces across restarts. A passing result says nothing about multi-day live inventory collection. Hosted PR tests use 300 seconds. A workflow dispatch supports at most five hours.

## Offline storage faults

The recovery workflow gives the isolated Debian guest a separate 64 MiB disk with serial WalluxFault. The guest checks its DMI identity, kernel command line, interfaces, disk identity and size before exercising it. The tests cover read-only storage, a full tmpfs and an error target in Linux device mapper. Each case must fail before applying, preserve the observed nftables inventory, leave no newly published snapshot and permit another guest SSH connection. The I/O case also verifies an earlier snapshot after restoring the virtual device mapping.

Run only via the disposable VM workflow. Never run guest scripts directly on an operator system. This simulates the errors returned to Linux. It does not test physical media, controller caches, a power supply, torn writes or host disk durability. Independent hardware acceptance requires an expendable test system and separate console access. Preserve hardware and filesystem details, exact build ID, external observations, boot evidence and post-recovery inventory.
