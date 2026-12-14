# Experimental Safe Apply

The default TUI remains read-only. The first live-write path is opt-in via
`sudo wallux manage`, on a systemd-based Linux host in PID 1's network namespace.
Install the binary in a root-owned, non-group/other-writable path before using it.

## Supported scope

Only native nftables **append** operations in an existing, exclusively operator-owned
table named `wallux` are eligible. Wallux does not create that table, claim ownership
from its name alone, modify another manager's tables, flush the ruleset, or persist
firewall rules. Explicit uppercase confirmation asserts that the operator owns
the table. Existing-rule edits, inserts, deletes, moves and iptables remain previews.
Incomplete inventory is rejected. The review action is available only for a
plan within the managed scope. F3 in a compatible preview shows the check-mode
JSON before the independent worker adds its own tags. Displaying that document
neither runs the backend check nor authorizes a live write.

In management mode, press **b** to check the current plan. A successful check enables **a** to review. Verify ownership and read the complete proposal before pressing uppercase **A**. A refresh or reported loss of terminal focus invalidates the check. The worker validates again before writing.

## Recovery lifecycle

1. Fresh observed baseline and typed validation; reject incompatible operations.
2. Reject restrictive output changes and restrictive inbound changes intersecting
   any local TCP/UDP socket port for that protocol, regardless of CIDR.
3. Save a short-lived private request and status under /run/wallux-safe-apply; start a transient
   system service. No live rule writes are made by the TUI.
4. The service repeats validation and nft check mode, records an armed state,
   and appends uniquely tagged rules in one nft transaction.
5. Verify the ordered numeric expressions, tags, target chains and remaining observed baseline. Record the observed rule handles and compare them again before keeping or removing the changes.
6. Operator tests access through an independent connection/console. Use uppercase **C** to keep within the 90-second window or **z** to request rollback. Timeout triggers rollback. A missing deadline, a failed status read or a pending decision disables both actions.
7. Recovery deletes only the transaction's uniquely tagged rules and verifies
   their absence and the observed baseline. An interrupted worker restarts into recovery. Esc after a terminal result refreshes the inventory.

Use `sudo wallux recovery list` and `sudo wallux recovery status ID` from another
session. `keep ID` submits confirmation; `rollback ID` submits rollback while
awaiting a decision. A submitted decision is not a successful outcome until the
worker reports kept or rolled-back. Decisions are published atomically and the first decision wins; partial confirmation files are never visible to the worker. Inspect the corresponding systemd unit if a
worker fails. Do not remove recovery records or stop the service during a transaction.

## Limitations / release gates

- This is not a complete SSH reachability simulator. Socket checks do not prove
  VPN, routing, other hooks, future connection attempts or external access.
- Only use an exclusive table with no concurrent writer. There is no atomic
  compare-and-swap of the entire host firewall. Concurrent modifications to tags
  or handles may require manual recovery; missing tags cannot distinguish removal
  from comment stripping. Rollback never recreates pre-existing rules.
- The worker is independent of SSH and restarts on failure under systemd; stopping
  its unit, failure of systemd, host reboot, or storage/kernel failure is outside
  that guarantee. /run state is volatile and configuration persistence is absent.
- Integration tests exercise actual add/check/verify/delete in a disposable network
  namespace, including timeout, interrupted-state recovery, abrupt worker-process termination and restart, and keep/rollback decisions. A separate [offline Debian VM](../scripts/vm/guest.sh) exercises systemd restart and an abandoned SSH session. The guest is also killed during an unconfirmed transaction and restarted on the same virtual disk. This simulates abrupt loss of guest memory. It does not simulate loss of host disk caches.

## Review invalidation and status

Losing terminal focus or refreshing inventory cancels an armed review. A delayed backend check cannot authorize a different plan revision. A missing source, collection warning or changed baseline blocks review. The observed baseline now includes retained nft objects and chain priorities. Dynamic objects may conservatively cause extra drift. Unobserved objects and namespaces remain outside the comparison.

Changes shows local drafts. Undo and redo affect the in-memory queue only. History records worker phase observations received during the session. A missing observation cannot prove a transaction finished. Use an independent console and inspect the worker's recorded state with the transaction ID.

```sh
wallux recovery list
wallux recovery status ID
```

If status is unknown or verification failed, preserve the current state and obtain independent operator review before making a decision. A request to keep or roll back is not evidence that the worker completed it. Check the final status, current inventory and independent management access. Never replay a normal inventory snapshot as a repair.

## After an unexpected reboot

Management requires persistent, private local storage under /var/lib. Before the worker arms an append it syncs a small root-only record at `/var/lib/wallux-recovery/pending.json`. This contains the transaction ID, boot ID and observed baseline digest. The worker clears it after recording a terminal outcome. An interruption between those steps can leave a conservative warning.

1. From an independent administrative session, run `sudo wallux recovery boot`. If PreviousBoot is false, check the current service and transaction before taking any action. Never move a record while its worker might still run.
2. On a new boot, the operating system's configured firewall manager loads its own persistent policy. Wallux never reapplies the interrupted transaction. A comparison of **matches** covers only the observed baseline. **different** requires inspection of the current rules and the owning manager. **unknown** indicates incomplete observations. An absent record proves no outcome.
3. Verify current policy, ownership and independent access. Correct any discrepancy using the owning manager. New management sessions remain blocked while evidence is pending. Only after independent review of a previous boot and verification of the expected configuration should an administrator archive the pending file under a unique name in a private root-only directory. Preserve the audit evidence.

A read-only or ephemeral /var/lib, loss of the underlying storage, systemd outage, and changes captured by another manager while the transaction was open require operator recovery. No snapshot is used to write rules.
