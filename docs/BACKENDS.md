# Backend compatibility

| Source | Read support | Limits |
| --- | --- | --- |
| Native nftables | Local nft JSON, chains, hooks, priorities, rule order, counters and raw objects | Selected expressions have explanations. Sets, maps and unknown records remain opaque. |
| iptables legacy | IPv4 save output including counters | Quoted, inverted and extension-heavy syntax can be opaque. |
| ip6tables legacy | IPv6 save output including counters | Coverage depends on available utilities and permissions. |
| iptables-nft | Native nft collection takes priority. Version-detected xtables save is a fallback when native collection fails and explicit legacy-save is absent. | No attempt to merge or deduplicate arbitrary mixed views. |
| UFW and firewalld | Underlying kernel inventory and installed-tool checks | No manager policy adapter, persistence comparison or manager writes. |
| Docker, Kubernetes, Tailscale, Fail2Ban | Chain-name hints where recognized. Optional journal summaries for Fail2Ban. | Hints do not establish ownership. No automatic changes. |
| Linux sockets | Local TCP, TCP6, UDP and UDP6 proc tables in the current network namespace | PID filters and local address matches are observational. No external probes, exact connection age, route attribution or cross-namespace census. |
| Interface counters | Bytes, packets, errors, drops, measured byte and packet rates, addresses, flags and MTU where available | No independent hardware link verification, packet error charts or attribution to a firewall verdict. |

Run `wallux diagnostics` to see executable paths and basic proc readability. An installed tool is only a prerequisite. Check the observed sources and warnings in `wallux status`. A successful source can still contain unsupported syntax. An inventory may be partial even if one backend succeeds. Use the original backend tools to verify semantics in an isolated environment.

All ordinary views are read-only. The sole experimental live scope remains native nftables tagged append operations on an existing, exclusively operator-owned wallux table. See [Safe Apply](SAFE-APPLY.md) for all restrictions. No other write path is enabled.
