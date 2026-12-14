# Using Wallux

Start with `wallux demo` to learn the controls safely. The demo marks its data as synthetic. Run `wallux` for local read-only collection. The status line distinguishes successful data sources, partial coverage and unavailable inventory. The last complete refresh clock refers to firewall collection. Socket coverage is reported separately.

## Navigation

| Key | Workspace | What to do |
| --- | --- | --- |
| 1 | Overview | Review sources, host, counts, policies and recent observations. Use 7 for findings. |
| 2 | Rules | Filter, inspect, sort, mark or prepare drafts. |
| 3 | Services | Review listening TCP and bound UDP sockets. Use f for related syntax or n to draft an inbound rule. Right-click a service for both actions. |
| 4 | Traffic | Select an interface with the arrow keys. Use w to change the window or Enter to compare interfaces. |
| 5 | Connections | Review local peers and TCP states. Click a column or press s for sorting. Use f to group by the selected PID. |
| 6 | Events | Search recorded session observations by text, source or classification. |
| 7 | Firewall Doctor | Sort by classification with s. Press f for linked chains or rules where available. |
| 8 | Changes | Press Enter for the queue or v for an ordered preview. |
| 9 | History | Inspect recent inventory and recovery observations from this session. |
| 0 | Settings | Change a value with Enter or a click. F6 saves. Ctrl+R resets locally. |

Tab and Shift+Tab move between views. F7 and Shift+F7 cycle visible panes. Esc returns focus to the workspace or exits the current modal. Ctrl+K accepts abbreviations such as `ovrvw`. Type ? for all main shortcuts. Enter opens full details for a record, including on narrow terminals with no inspector. F4 hides side panels. Scroll each visible pane with the mouse wheel. Turn off mouse reporting in Settings to use native terminal selection.

## Find and inspect rules

Open Rules and press /. Try `proto:tcp port:443 action:accept`. Enter keeps the filter. Esc clears it. Supported attributes include backend, family, table, chain, protocol, action, source, destination, port, interface, state, owner and comment. Use src, dst and proto as aliases. Free text searches the original record and context. Attribute terms combine with AND. Matching is case-insensitive. A numeric port matches either direction, including members of supported inline sets and inclusive ranges. Filters search displayed operands, including negative conditions. They do not calculate network membership, reachability or effective policy.

The current rule has a pointer. Space or a checkbox toggles a mark. Use [ and ] to jump between visible marks and Ctrl+U to clear them. Filtering preserves hidden marks and clears the cursor when its rule disappears. Select a new row explicitly. Sorting changes the view only. Rule numbers remain chain positions. When available, packet and byte differences compare the same occurrence across two complete inventories with matching structural baselines. A decreasing value shows a reset.

Use right click on a rule for supported actions. Hovering a disabled editor action explains the limitation. Enter shows original syntax. The y key requests copying the original displayed rule through OSC 52. Support depends on the terminal and multiplexer.

## Prepare a draft

Press n or p in Rules to start. Tab moves through fields. Space or F5 opens a searchable choice list, Enter selects and Esc cancels. F2 toggles advanced controls for interface, local endpoint and insert position. The editor accepts a conservative TCP/UDP subset. It refuses to round-trip rules whose syntax would be lost.

Queueing keeps drafts in memory. In the queue, e edits, d duplicates, x removes a local entry, J and K reorder, and Ctrl+Z and Ctrl+Y undo and redo up to 32 changes. A structural refresh can invalidate a queue. Reinspect the current inventory before rebuilding. Press v to compare the original rules and proposed order. For supported native append previews, F3 shows the JSON that Wallux would submit for a backend check. Esc returns to the preview. The check document excludes the live worker’s transaction tags. Closing the TUI discards drafts. F6 never saves them. In experimental management mode, b must pass on the current plan before a opens live review. Read [experimental management](SAFE-APPLY.md) before using this mode.

Save snapshots in a private directory on a filesystem that supports hard links. Wallux syncs a private temporary file before publishing it under the requested name. Existing names are preserved. Open regular files directly. The reader rejects symbolic links and named pipes. A crash can leave a private temporary file. A checksum detects corruption and cannot establish who created a snapshot.

## Monitor local data

Services and Connections refresh about every five seconds when visible in live mode. Use p to pause these polls. Manual inventory refresh can replace that sample. Unknown processes may reflect permissions, shared sockets or process exit. Visible connection records include transient and closing states. A local binding does not establish external accessibility.

In Connections, f replaces the filter with an exact PID query such as `pid:401`. Esc clears it. Click a heading again for source order. The inspector reports an interface only for a unique matching local address. Routing and actual connection age remain unknown. The observed duration spans adjacent samples with the same namespace, nonzero socket inode, protocol and endpoints. Gaps over eight seconds reset that estimate. Socket reuse between polls is possible.

Traffic samples interface counters at a nominal one-second cadence. Use g for area, line or ASCII graphs, u for bits or packets, and w for 1, 5, 15 or 60 minutes. The time range shows actual sample endpoints. Press p to freeze the display while collection continues. Use [ and ] for older and newer windows and p to resume. Each displayed bucket takes independent directional peaks. Any missing sample breaks that bucket. Sample averages exclude gaps. Counters on virtual interfaces can overlap.

Press Enter or click Compare to hold one sample of up to 128 interfaces while collection continues. Use the wheel or arrow keys to reach cumulative errors and drops. Rate gaps display a dash. The comparison uses the latest sample or the sample held at pause, even when browsing an older graph window. Returning with Esc preserves the previous pause state. Link metadata can be older than counters.

Settings controls session recording, optional journal summaries, history limits and automatic firewall inventory refresh. Journal sampling is disabled by default and always idle in demo. See [local observations](THREAT-DETECTION.md).

## Export and compare

Use Ctrl+E for JSON and Ctrl+S for CSV in Rules, Services, Connections, Events, Doctor and History. In Rules, any marks take precedence across all filters. Otherwise the export follows the filtered display. JSON keeps the original syntax. CSV protects spreadsheet formula prefixes. Exports are private files alongside preferences and may contain local addresses and sensitive rules. A completed export displays its path.

```sh
wallux snapshot create before.json "Before maintenance"
wallux snapshot verify before.json
wallux snapshot inspect before.json
wallux diff before.json after.json
wallux doctor > findings.json
```

Create the second snapshot independently when ready. Shell redirection uses your shell's permissions. Set a private umask for sensitive reports. Snapshots are separate checksummed inventory files. They cannot restore configuration.

## From a listening socket to a rule proposal

Select a row in Services and press **n**, or right-click and choose **Draft inbound rule**. Wallux opens the [advanced form](screenshots/service-draft.png) with the observed TCP or UDP port and local endpoint. Only compatible input filter chains are listed. Review the target and change the default DROP action if appropriate. Supply an explicit source CIDR and review the local destination. A wildcard socket covers the entire observed address family. An exact bind uses a /32 or /128. IPv4-mapped IPv6, multicast and link-local endpoints require manual review.

Use Review change and Queue change, then **v** to inspect the proposed order. Esc cancels an unqueued proposal. The draft is a point-in-time suggestion. Confirm the service still exists and review any changes to the form before using it. No rule is automatically applied.
