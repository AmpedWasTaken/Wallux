# Known limitations

Wallux is a development preview. Local observation and preparation are the intended uses.

- **Firewall interpretation.** Packet matching is partial. Named sets, maps, extension semantics, some log and NAT operations, policy routing, other namespaces and manager persistence can change effective behavior. The [compatibility matrix](BACKENDS.md) describes the available evidence.
- **Editing.** The form supports a constrained TCP/UDP subset. It does not round-trip arbitrary comments, stateful extensions or manager policies. There is no general raw syntax editor. Only the documented experimental append path can write.
- **Recovery.** No guarantee covers SSH loss, VM shutdown, storage failure, systemd failure or concurrent writers. A checksummed inventory cannot restore a firewall. Review the [release gates](RELEASE-GATES.md).
- **Monitoring.** Local sockets and journal data may be incomplete. Descriptor attribution does not establish a unique process owner. Exact PID filtering is available. Wallux cannot infer original connection age, process lifetime or routing from a local address and successive socket samples. Journal summaries are opt-in and limited to recognized patterns. No threat verdict is inferred.
- **Traffic.** A table compares one sample across interfaces. Custom scale ceilings, selectable sampling intervals, packet-error and drop charts, and simultaneous time-series overlays remain open. Very narrow displays prioritize current measurements.
- **Interaction.** A keyboard remains necessary for text entry, some shortcuts and management confirmations. Key remapping, arbitrary column layouts and full mouse-only operation remain open. A native terminal controls clipboard and selection support.
- **Persistence.** Drafts, observations, undo history and the current timeline are session-local. Explicit exports and snapshots are separate. No migration to a central history database is performed.
- **Verification.** Local pseudo-terminal profiles and automated tmux checks cannot certify SSH, Kitty, Windows Terminal or WSL behavior. Native ARM64 execution, real package installation, long-running resource measurements and disposable VM recovery drills remain open.
