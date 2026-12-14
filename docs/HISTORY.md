# Saved configuration history

In History, press **a** (or click Save) to explicitly save the current complete inventory. Press **h** to switch between the session timeline and saved snapshots. Select a saved snapshot and press **Enter** to inspect its captured recovery observations, or **d** to compare it with the current observed inventory. Press **Space** to pin a baseline, select a second snapshot, then press **d** to compare the two. Press **l** to reload the archive.

The archive is stored in the private Wallux configuration directory, under `history/`. Root uses its own configuration directory. The archive is not written automatically, and demo mode does not write history. Snapshots are checksummed; checksum verification detects corruption, not authenticity. A corrupted entry is reported separately. Snapshot files may contain sensitive local addresses and firewall rules, and are not restorable configuration backups. Recovery observations are the bounded session observations available when Save was pressed, not a durable transaction log.

Wallux retains at most 32 snapshots in the archive and does not automatically delete any. Move older snapshots to a private backup to free space. Comparison describes observed rule identity, order and chain policies, not effective reachability. No history operation applies firewall changes.
