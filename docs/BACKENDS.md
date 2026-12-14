# Backend compatibility

| Source | Read support | Limits |
| --- | --- | --- |
| Native nftables | Local nft JSON, chains, hooks, priorities, rule order, counters and raw objects | Selected expressions have explanations. Sets, maps and unknown records remain opaque. |
| iptables legacy | IPv4 save output including counters | Quoted, inverted and extension-heavy syntax can be opaque. |
| ip6tables legacy | IPv6 save output including counters | Coverage depends on available utilities and permissions. |
| iptables-nft | Native nft collection takes priority. Version-detected xtables save is a fallback when native collection fails and explicit legacy-save is absent. | No attempt to merge or deduplicate arbitrary mixed views. |
| UFW | Explicit verbose status, active or inactive state and original report | No rule attribution or manager writes. |
| firewalld | Daemon state, runtime and permanent zones, active and default markers and original zone details | Only zone names are compared. Rules, interfaces and effective policy may differ even with the same names. |
| Docker, Kubernetes, Tailscale, Fail2Ban | Chain-name hints where recognized. Optional journal summaries for Fail2Ban. | Hints do not establish ownership. No automatic changes. |
| Linux sockets | Local TCP, TCP6, UDP and UDP6 proc tables in the current network namespace | PID filters and local address matches are observational. No external probes, exact connection age, route attribution or cross-namespace census. |
| Interface counters | Bytes, packets, errors, drops, measured byte and packet rates, addresses, flags and MTU where available | No independent hardware link verification, packet error charts or attribution to a firewall verdict. |

Run `wallux diagnostics` to see executable paths and basic proc readability. An installed tool is only a prerequisite. Check the observed sources and warnings in `wallux status`. A successful source can still contain unsupported syntax. An inventory may be partial even if one backend succeeds. Use the original backend tools to verify semantics in an isolated environment.

All ordinary views are read-only. The sole experimental live scope remains native nftables tagged append operations on an existing, exclusively operator-owned wallux table. See [Safe Apply](SAFE-APPLY.md) for all restrictions. No other write path is enabled.

Use `wallux managers` for JSON observations from fixed executable paths. Missing utilities, permission errors, unrecognized formats and timeouts are reported as warnings. A successful runtime query remains visible if the permanent query fails. Queries run sequentially within a 20-second context and may reflect different moments. These observations never authorize an operation. Treat the output as private configuration data.

## Manager integration fixtures

The [offline compatibility matrix](../.github/workflows/managers.yml) builds individual Debian 12 and Ubuntu 24.04 guests for UFW and firewalld. Each boots with its own distribution kernel and no network adapter. Guest setup tools configure the fixture. Wallux only reads it.

- UFW starts inactive. The test enables it with a TCP port rule and compares the complete verbose report against the native command.
- Firewalld receives a runtime-only port and a permanent-only zone. Both zone lists, original details and the difference in names must match the manager's reports.
- The guest compares nftables JSON before and after the Wallux command. No external traffic or host firewall is involved.

These cases exclude manager coexistence, live policy reloads, arbitrary extensions and proof of reachability.
