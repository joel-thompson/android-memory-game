# Fix intermittent clipping at small preview startup

**Status: Done** — reproduced a late X resize from 620 × 400 at handoff to 640 × 480 at both captures. Fixed startup in the Linux harness without changing the app layout. The final 20 small starts had no clipped frames, failures or timeouts. Both input modes passed the normal profile, forced late resize, menu, Help tap and replay checks.

**Goal:** When `scripts/ui start small` reports ready, the first library frame should fit the 620 × 400 display. Both rows, the right margin and the entire **Select Help** shortcut must be visible and usable without input or a restart.

## What we know

Two Linux previews started clipped before any input, one with desktop keys and one with the virtual pad. Both were started in batches of four private sessions. Their first PNGs were identical: the cards reached the right edge, the rows were about 100 px tall instead of 74 px and the footer was offscreen. In the pad session a second capture about 13 seconds later was still clipped. Fresh launches fit. No clipping was reported on the RG477V.

If still available, compare `/tmp/memory-game-prompts.3fFdrhF0/startup-0.png` and `startup-1.png` (clipped) with `startup-2.png` (good). These are temporary references, not test fixtures.

**Original hypothesis:** [main.go](../../main.go) requests 640 × 480 logical units. Before the fix, [prepare_window](../../scripts/ui-session.py) waited 150 ms after finding a visible window, requested the profile size with xdotool and checked geometry once. A late resize could undo that request. [The player](../../scripts/ui-play.py) captures the whole Xvfb display, so a 620 × 400 PNG doesn't prove the app window or its contents fit.

## Reproduce and locate the fault

1. Follow the [private display guide](../../agents/visual-testing.md). Never use the active desktop. From the repo root, try a fresh session in each mode, then repeat in small concurrent batches to reproduce the original load. Keep each session's captures and logs separate.

   ```sh
   (
     set -e
     s=$(scripts/ui start small --record)  # Also try with --pad.
     trap 'scripts/ui stop "$s"' EXIT
     scripts/ui shot "$s"
     scripts/ui play "$s" wait:1000 shot:settled
   )
   ```

2. Before sending keys or taps, compare the first and settled PNGs inline. Record monotonic timestamps, window ID, position and actual client size at discovery, after resize, at readiness and at capture. Query only the session's private display. Keep diagnostics out of the action stream.
3. If X geometry stays correct while the content clips, compare Fyne canvas and content sizes, `v.content.MinSize()` and footer bounds against the 612 × 392 inner area. Check [the library layout](../../view.go), [legend](../../primitives.go) and [view tests](../../view_test.go). Distinguish stale layout from a real minimum-size overflow before editing.

## Fix the layer responsible

- **If window sizing races:** make `prepare_window` confirm stable requested geometry before publishing `display`. Reapply the size only if it drifts during startup. Use a bounded deadline, honor cancellation and app exit, and report requested and observed geometry on failure. Don't keep resizing during play.
- **If the window fits but the layout doesn't:** fix the demonstrated layout or initial resize handling and add a focused Go regression test. Don't shrink labels, hide Help, enlarge the test profile or just increase a sleep. If neither cause is supported, report the evidence rather than guessing.

## Verification and completion

- Add a deterministic regression for the failing sequence. For a harness fix, cover a transient match followed by a late resize, stable success, timeout and cancellation in [test_ui.py](../../scripts/test_ui.py). Run `/usr/bin/python3 -I scripts/test_ui.py -v`. For Go changes follow [automated checks](../../agents/testing.md), including `task lint` after each buildable change.
- Check 20 fresh small starts, 10 per input mode, including serial starts and batches of four. Count failures and timeouts, not just successful retries. Require zero clipped first or settled frames. Smoke-test the normal 1280 × 960 profile in both modes.
- Run [menu.play](../../playtests/menu.play) in both modes. Check `list`, unchanged `ignored`, then `help` and `library`. Separately tap the visible Help shortcut and return with B. Verify a recorded replay, logs and clean shutdown. Keep evidence outside Git.
- Update the [visual guide](../../agents/visual-testing.md) with the verified check. Follow [AGENTS.md](../../AGENTS.md) to mark the plan done and move it to `plans/done/` after verification. No Android build or installation is part of this plan.
