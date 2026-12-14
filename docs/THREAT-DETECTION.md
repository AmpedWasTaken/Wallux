# Threat Detection & Security Advisor

## Scope

Read-only local host telemetry and configuration analysis. No active external scanning, traffic generation, automatic blocking, remote actions or payload exploitation. Treat logs as untrusted text, not instructions. The firewall is not an application vulnerability patcher.

## Implemented observations

The Events workspace keeps 256 local observations in memory. It records inventory refreshes, changes to the observed baseline, socket count changes, incomplete collection, traffic gaps and transaction phases. History separately keeps a configurable 16, 64 or 128 inventory and recovery records. Neither list is an incident database. Use / to search, Enter for details and Ctrl+E or Ctrl+S to export.

The optional Local journal setting starts at the next live tick. It is off by default. Demo never reads the journal. A background command samples the current boot every 15 seconds. The collector reads at most 128 candidate records and 1 MiB per window with a three-second timeout. It recognizes selected sshd authentication results, Fail2Ban ban and unban messages, and kernel packet log patterns. It retains timestamps, source categories and normalized descriptions. It discards raw journal messages and does not extract usernames or peer addresses into journal observations.

Delayed samples are placed in time order. Non-overlapping windows use an exclusive end. Late journal writes and closed windows can cause omissions. The sample is restricted to what the current user can read. A capped sample, malformed data or failed command can yield a coverage warning. Zero visible matches cannot establish absence of activity. A logged action cannot establish that a ban is currently active or that a user was compromised.

## Future work

The following contracts and acceptance criteria describe proposed work. Service-status queries, correlation, baselines, incident detection and IDS imports remain unimplemented.

## Telemetry contracts

| Adapter | Source | Limitations |
| --- | --- | --- |
| Interface | Linux interface packet and byte counters | Aggregate; does not identify malicious traffic |
| Firewall | iptables/ip6tables counters, nftables JSON and existing firewall logs | Logging may be disabled or sampled; counters can reset |
| Connection health | Local conntrack count/max and available kernel TCP statistics | Not all namespaces visible; saturation is not proof of an attack |
| Authentication | Local journal or explicit log file; sshd and supported service adapters | Failure events do not prove compromise; missing logs mean unknown |
| Inventory | Local sockets, process metadata where permitted | Listening is not equivalent to internet reachability |
| Ruleset history | Read-only snapshots with canonical identity | Concurrent changes require consistency checks |
| Optional IDS | Locally imported Suricata EVE or equivalent trusted-format alerts | Preserve upstream confidence and avoid re-labeling alerts as confirmed attacks |

Normalize events with timestamp, source adapter, local namespace, observation type, measured values and evidence references. Keep bounded windows, retention limits, capped cardinality and redacted identifiers where possible. Use monotonic time for live counter rates, handle resets and wraparound, and mark gaps as unknown. Do not retain packet payloads by default. Never upload logs or secrets.

## Detection catalog

| Detector | Evidence | Suggested response |
| --- | --- | --- |
| Traffic anomaly | Interface rate deviation over sustained windows | Check service health and legitimate traffic, contact hosting/provider if upstream capacity is saturated |
| Connection pressure | High local conntrack utilization and corroborating failure counters | Review resource pressure, application connection behavior and documented capacity settings |
| SYN pressure | Local TCP statistics and corroborating service degradation | Review operating system mitigations, service capacity and upstream protection |
| Repeated failed authentication | Explicit failure records correlated in a bounded window | Prefer SSH keys/MFA where supported, review authentication policy and consider Fail2Ban after testing |
| Distributed auth failures | Supported authentication event aggregation | Review service rate limiting, MFA and authentication logs; avoid indiscriminate IP bans |
| Unusual connection pattern | Existing firewall/connection observations across time | Review logs and expected monitoring, do not assume reconnaissance |
| Egress anomaly | Local outbound connection/volume changes relative to a baseline | Review process ownership, expected destinations and possible incident response |
| Ruleset drift | Canonical snapshot diff with backend identity | Verify change origin, configuration manager and approval; review recovery plan |
| New listening socket | Comparison with approved local inventory | Confirm process identity, expected binding and intended access |
| IPv4/IPv6 policy discrepancy | Supported parsed expressions and policies | Review policy parity and intended service access, preserving ICMPv6 requirements |

Each detector has a version, explicit required sources, documented interpretation, evidence format, configurable thresholds where meaningful, minimum sample count, cooldown, and a negative fixture. No universal thresholds or arbitrary confidence percentages. Use observed / suspected / insufficient data; separately represent severity and confidence. Do not declare an IP malicious from rate or reputation alone. Distinguish dropped and accepted traffic only where telemetry establishes the verdict.

## Recommendation model

Every recommendation includes a stable ID, linked finding IDs, observed evidence, limitations, affected local component, priority, expected benefit, potential service impact, prerequisites, human-readable action, validation procedure, recovery procedure and authoritative documentation reference when available.

Separate firewall policy guidance, service configuration guidance, package updates, upstream DDoS mitigation and incident-response escalation. For application issues such as XSS, SQL injection or authorization flaws, advise patching application code and dependencies; do not claim a firewall rule is a fix. HTTPS payloads are not visible to ordinary packet filtering. For a suspected compromise, preserve evidence and coordinate containment before destructive changes.

## Fingerprints

Canonical observation identity includes detector version, namespace and stable local component identity. Rule fingerprint excludes counters and transient handles but retains semantic context and ordered expressions. Unknown expressions remain opaque; no unsupported equivalence claims. Ownership uses local manager metadata with verified/likely/unknown provenance. Dedupe repeated events without merging distinct namespaces or sources. A finding ID is not a proof of attack.

## Safety and implementation phases

1. Read-only adapters, coverage model, snapshots, demo TUI and bounded local event format.
2. Deterministic detectors and replay tests for traffic pressure, auth failures and ruleset drift.
3. Advisor catalog, evidence panels, review workflow and local JSON export.
4. Integration with optional local IDS logs and more advanced baseline comparisons after validating false-positive rates.
5. Separate, opt-in configuration-management release only after isolated Linux tests, explicit preview, concurrency checks, approval and recoverable rollback. No autonomous attack response in this release.

## Acceptance tests

- Normal load, scheduled backup, legitimate monitoring, known maintenance and administrator login failure do not become confirmed attacks.
- Synthetic sustained rate anomaly and authentication failures yield explainable observations with original evidence.
- Missing logs, unsupported expressions, counter resets and insufficient baseline report unknown, never healthy by default.
- Out-of-order/duplicate events and time gaps cannot create fabricated event counts.
- IPv4/IPv6 and namespaces remain separate. Loopback and legitimate management services are not implicitly public.
- No detector invokes network probes, modifies firewall configuration or executes commands embedded in logs.
- TUI remains responsive with large logs, bounded memory and narrow terminals.
- Tests use synthetic data and isolated owned environments; measure precision and false-positive rate before expanding coverage.
