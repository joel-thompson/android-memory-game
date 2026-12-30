# Controller-first architecture

Trace a single action before adding layers. A starts a session in setup, does nothing during timed cues, places a shape in recall and submits only on Done. A redraw does none of these.

```text
Android NDK → shared controller → mobile canvas → mobileKey ─┐
Linux pad   → shared controller ────────────────→ mobileKey ─┤
Desktop raw edges ──────────────────────────────────────────┤
Touch shortcut → selected target ───────────────────────────┘
                                 ↓
                         logical action → plain Go model → view
                                                        ↘ optional cue
```

[main.go](../main.go) owns startup and foreground callbacks. [window.go](../window.go) binds the real canvas; the testable [view](../view.go) has no window dependency. Keep the UI thread as the sole model writer. [board.go](../board.go) owns library focus, navigation and the active session. The [catalog](../catalog.go) connects each challenge to the shell. [Moving Figures](../figures.go) and [Updating Boxes](../boxes.go) own their generated paths, drafts, legal actions and answer comparisons. They use a [cue clock](../cues.go) and [board tally and review](../recall.go) without making the shell depend on either. Route from model state, not widget visibility. Use the action's result for one-time effects; never infer them from what you draw.

Use `model.back` for menu cancellation, not confirmation of the current selection. Check B with Restart and exit highlighted: it must resume the exact state, never reset a board or change a score. During play the session still owns B, for example to undo a guess.

Route Select by page, not by the highlighted game. Library help is about browsing and opening challenges. Only setup and results open How to play. Keep worked examples separate from Practice. Challenge Help holds the caller’s page, choice and completed session while the player reads Controls or tries an example. The example can use the normal pause flow without overwriting the caller’s focus or results. Return to Help on completion, B or explicit exit from Pause. Test all three paths from results with Return to library focused, then check B restores the same score and selection.

When work crosses threads, pass a value or an immutable snapshot. A pointer swap alone does not protect reused slice backing storage. Apply a multi-part edit together and test that a retained old snapshot stays unchanged. Do not add queues or copy-on-write just for a synchronous screen. For timers or games with a clock, separate elapsed time from paint frequency; exercise boundaries with explicit times or frame counts.

## Local history

A game owns its stats. Follow the [stats checklist](customizing.md#stats-checklist) even when only a mode, cue speed or assist changes. Keep the shared record version separate from per-game rules revisions. [scores.go](../scores.go) freezes the result as JSON on the model thread only for a real transition to Results. The final board can still be discarded before that. Never save from the result card, on exit or on every `finished`: Help examples also finish.

[main.go](../main.go) resolves Fyne's local storage root, not the cache or working directory. [history/store.go](../history/store.go) keeps one append-only JSON Lines journal per game so clearing requires no rewriting of other games. The OS lock serializes desktop instances; retry with the same result ID. Don't drop unreadable lines during normal operations. Only confirmed Clear removes a game’s entire journal. Android uses app-private files, subject to system backup policy.

[history_io.go](../history_io.go) orders background operations, so an immediate History request follows the save. Return immutable data via `fyne.Do`, check the original request before applying a callback and keep failures nonfatal. The [browser](../history_model.go) keeps its own level and cursor; backing out must restore the same setup choice or completed session. Keep file operations and aggregation out of redraws.

## Controller protocol

[Reports](../android/reports.go), [direction merging](../android/directions.go) and [button chords](../android/chord.go) are compiled into the staged Android driver **and** the Linux virtual pad. The [NDK adapter](../android/controller.go.in) serializes native events and focus changes; it samples hat X/Y and the larger of LTRIGGER/BRAKE. The [typed key map](../android/controller_keys.go.in) uses synthetic key presses, not typed text. The Linux pad starts after native decoding and invokes the same [mobile receiver](../input.go), bypassing the NDK and mobile canvas.

| Typed message | Meaning |
| --- | --- |
| F1 / F2 | Start / Select tap on release. Cancellation suppresses the tap. |
| F3 | Start+Select in either order, once on the second down. No individual tap; release both to rearm. Unbound. |
| A / B / X / Y | Face button down. X and Y are unbound. Filter OS repeats and duplicate downs. Only B has a separate release message. |
| F4 / F5 | B up / cancel input (controller blur or cancelled held B). |
| Arrows / F6–F9 | D-pad press / Left, Right, Up, Down release respectively. Hat and button merge into one hold. |
| F10 / F11 | L2 down / up. Trigger presses at ≥0.5 and releases at ≤0.25. Unbound. L1, R1 and R2 are not mapped. A held button or axis keeps it down. |

Desktop uses raw down/up, not typed keys with OS autorepeat. Keep keyboard aliases and digit actions in `desktopKey`, outside the mobile protocol. Check modifiers on press, never suppress releases. F1 and F2 are independent; Z maps to L2. Escape sends Cancel: examples and replays consume it, otherwise active play pauses. The desktop window opts into keyboard hints; Android and the virtual pad keep controller hints. Use one step per press. A change of screen or prompt must **not** make held directions fresh. The active session supplies the next deadline, or zero for no timer. For a countdown, schedule display changes from the original end time so a late tick never extends the study period. Test delayed ticks as well as exact boundaries. Check timer identity on the Fyne thread: stopping it cannot retract a callback already queued. Blur cancels pending taps and the timer, and pauses active play. Record the first pause time only, even across repeated blur events. On explicit Resume shift active deadlines by the pause duration, never by a full new interval. Check the next tick just before and at its shifted boundary. Only explicit Restart may replace an unfinished board. The recognizer keeps tracking hat and trigger samples silently so unchanged holds do not become new presses.

When adding a binding, separate recognition from its screen-specific meaning. For new physical buttons update the NDK map, shared recognizer, typed map, mobile receiver, virtual pad allowlist, player in `scripts/ui-play.py`, desktop equivalent, tests, Help and controls. Add an independent trigger state for R2. Fyne 2.8.3's mobile key map ends at F12; F13–F24 require explicit mapping in the **staged** parent mobile package. The extended host probe is test-only, not a shipped extension.

## Lifecycle

Controller blur is not the same as leaving the foreground. A focus-only overlay cancels input but need not close resources. Actual foreground exit also gates app actions and releases Android audio. System Back is not controller B: use [mobile.Driver.GoBack](https://docs.fyne.io/api/v2/driver/mobile/driver/) after cancellation. Closing Fyne's only window can leave an active Android process without an input target.

On this device a replacement activity can resume **before** the old one is destroyed. The [activity owner](../android/activity.go.in) retires the old queue and window before replacement and ignores stale callbacks. [The patch](../android/activity.patch) handles queue changes on every looper wake and routes pause/resume through the GL loop even when the surface survives. Don't infer foreground from a redraw. Verify rapid Home and Back separately, with a fresh press and repaint after each. A painted but unresponsive screen is a failure.

## Optional audio

The default [silent build](../audio_off.go) opens no output. With `sound` and cgo, [malgo](../audio_device.go) calls [effect.render](../audio.go) on mono 48 kHz PCM. A nonblocking atomic request starts a short fading tone; very close requests may coalesce. The callback alone owns sample position. Keep it allocation-free, with no Fyne calls, locks or I/O.

A single worker closes the old device before opening the next. Each foreground gets a fresh effect, so a late open cannot make a replacement ready or replay a queued sound. While opening or after failure the app remains usable; retry on Android foreground return. Desktop keeps one stream for private capture. Silent PCM is **not** evidence that an Android track was released. Check track lifetime separately using the [handheld procedure](../playtests/handheld.md).
