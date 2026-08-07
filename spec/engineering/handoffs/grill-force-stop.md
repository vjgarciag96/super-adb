---
handoff: grill-force-stop
workflow: grill → implement
from: step-1 — grilling session (design decisions settled)
to: step-2 — implementation
date: 2026-08-08
---

# Handoff: Grill → Implement `force-stop`

## Resume Instructions

Fresh session. Load only this file and `CONTEXT.md`.

**Goal:** Implement `sadb force-stop` as a new curated subcommand, following the exact pattern of `clear-data`, `uninstall`, and `launch`, and commit it.
**Files to open for editing** (do not load into context until writing):
- `internal/cli/forcestop.go` (new file)
- `internal/cli/adb_commands.go` (add `force-stop` to completion list)

---

## Spec

### What it does

`sadb force-stop [package]` kills a running app on the active device via `adb shell am force-stop <pkg>`.

### Behaviour

| Decision | Resolution |
|---|---|
| Command name | `force-stop` |
| ADB command fired | `adb shell am force-stop <pkg>` |
| Package arg | Optional — falls back to package search TUI (BubbleTeaSelector) when omitted |
| Device resolution | Via `withDevice()` wrapper — identical to all other curated commands |
| Confirmation prompt | None |
| Output on success | Silent — returns nil, no stdout/stderr |
| Implementation file | `internal/cli/forcestop.go` |
| Fuzzy package search TUI | `search.BubbleTeaSelector{Stderr: os.Stderr}` — same wiring as clear-data |
| Shell completion | Add `"force-stop"` to `adbCommands` slice in `internal/cli/adb_commands.go` (alphabetical order, between `"forward"` and the next entry) |

### Description strings

- **Short:** `"Force-stop an app on the active device"`
- **Long:** mirror `clear-data`'s Long string, substituting `force-stop` for `clear-data`, `adb shell am force-stop` for `adb shell pm clear`, and "kills" for "clears the stored data for"

### Reference implementations to copy exactly

- `internal/cli/cleardata.go` — closest match; copy structure verbatim, swap the `runner.Run` call
- `internal/cli/uninstall.go` and `internal/cli/launch.go` — confirm the pattern is consistent

### ADB command

```go
runner.Run(serial, "shell", "am", "force-stop", pkg)
```

Error wrap string: `"force-stop %s: %w"` (matches `"clear data %s: %w"` pattern)

---

## Tests

Write `internal/cli/forcestop_test.go` mirroring `internal/cli/cleardata_test.go`. Required cases:

1. **Direct package arg** — fires exactly `["shell", "am", "force-stop", "com.example.app"]`, no selector called
2. **No package arg** — pm list called first, selector called, then force-stop fired with selected package
3. **Selector aborted** — `search.ErrAborted` returned → nil error, no force-stop call
4. **ADB error** — `runner.Run` returns error → error propagates

Test helpers (`stubSelector`, `errFake`) are already defined in `internal/cli/uninstall_test.go` and `internal/cli/shot_test.go` — do not redeclare.

---

## Next Step

1. Read `internal/cli/cleardata.go` and `internal/cli/cleardata_test.go` as the canonical reference.
2. Write `internal/cli/forcestop_test.go` — red first.
3. Write `internal/cli/forcestop.go` — green.
4. Add `"force-stop"` to `adbCommands` in `internal/cli/adb_commands.go` (alphabetical).
5. Run `go test ./...` — all green.
6. Commit: `feat: add force-stop subcommand`
