# Troubleshooting

| Symptom | Check |
| --- | --- |
| No firewall data or partial coverage | Read Overview and Doctor. Run `wallux diagnostics` to check utility paths and `wallux status` for actual errors. Verify local permissions and the current namespace. |
| A rule disappears after filtering | Esc clears the filter. If the previous occurrence was hidden, choose a row explicitly. The displayed sort order never changes chain evaluation. |
| Edit or Copy is dim | Hover for the reason or inspect the original with Enter. Unsupported syntax cannot be edited without losing information. |
| No new journal observations | Check Events and Local journal in Settings. The first 15-second interval starts after opt-in. Access can be partial. Demo never reads live logs. |
| Process is unknown | The descriptor may have closed or access may be restricted. Process names are best-effort hints. |
| Traffic is blank or interrupted | Wait for two valid counter readings. Check the selected interface and pause state. Refresh, resets, missing slots and unavailable proc data can produce gaps. |
| Borders or charts look wrong | Use a UTF-8 monospace terminal and try the ASCII graph. Try Mono, Transparent or NO_COLOR=1. Rendering and OSC 52 support vary by terminal. |
| No inspector is visible | F4 restores hidden side panels when space permits. Enter opens full details for supported records. The minimum view is 38 columns by 12 rows. |
| Ctrl+S is intercepted | Some remote terminals reserve it for flow control. Ctrl+Q may resume output. Use Ctrl+E for JSON if CSV is unavailable. |
| Settings are ignored | Check the reported error, file ownership, private permissions and JSON version. Back up damaged settings. Ctrl+R in Settings restores defaults locally and F6 saves them. |
| A draft becomes stale | Inspect current rules first. Remove obsolete drafts and rebuild the proposed change against the new inventory. |
| Recovery status is unclear | Use an independent management channel to inspect the transaction ID. Follow [Safe Apply](SAFE-APPLY.md). Never use a normal inventory file for recovery. |

Exit status 0 means the CLI command returned successfully. Read the warnings in structured inventory output even on success. A runtime error normally returns 1 and invalid user-facing syntax returns 2.
