# Inspect the running native app

Launch **only** with [scripts/ui](../scripts/ui) on its private Xvfb display. Never fall back to the user's desktop. Each session builds a fresh native app, with a temporary home, software rendering and a private D-Bus without service activation. This is not a filesystem or network sandbox.

## Linux prerequisites

Install the [desktop dependencies](testing.md#desktop-setup), system Python 3.10+ and:

```sh
sudo apt install xvfb xauth xdotool dbus-daemon util-linux python3-xlib python3-pil
```

No handheld, microphone or audio server is needed for silent playtests. For optional audio capture, install `pulseaudio-utils` and see [Record and replay](#record-and-replay).

## Play one decision at a time

1. Pick a context and expected result from the [index](../playtests/README.md). Start at the project root: `s=$(scripts/ui start --pad --record)`. In one shell set `trap 'scripts/ui stop "$s"' EXIT`. Across tool calls save the printed absolute path instead of relying on shell state.
2. Run `scripts/ui shot "$s"` and **inspect the printed PNG inline**. Never open a viewer. If the image isn't available say so; a successful command doesn't prove a repaint. For `start small`, [check the first frame](#small-preview-startup) before any input.
3. Choose one walkthrough from a fresh library session. Inspect each PNG before continuing.
   - **Moving Figures:** Run `scripts/ui play "$s" A Select A shot:example`. Expect a circle at top middle and a triangle at bottom left. Run `scripts/ui play "$s" A shot:down` to move the circle to the center.
   - **Updating Boxes:** Run `scripts/ui play "$s" Down A Select A shot:example`. Expect **3, 7**. Run `scripts/ui play "$s" Right X shot:still` and check that neither input changes the board. Then run `scripts/ui play "$s" A shot:left A shot:right A shot:repeat A shot:equal`. Expect **4, 7 → 4, 6 → 4, 5 → 5, 5**. The two consecutive subtractions on the right must appear as separate steps.
   - For a full scenario instead, run `scripts/ui play "$s" < playtests/example.play` for [Moving Figures](../playtests/example.play) or `scripts/ui play "$s" < playtests/boxes.play` for [Updating Boxes](../playtests/boxes.play).
4. Always run `scripts/ui stop "$s"`, even on failure. Clear a shell trap after stopping with `trap - EXIT`. Check exit status and `session.log`. Captures stay in the private directory. A session expires after 30 minutes.

The default is **1280×960 pixels at scale 2**, approximating the RG477V's 640×480 logical content at 280 dpi. `start small` is a separate 620×400 scale-1 clipping check. Android system insets, touch, physical buttons and latency still require a [handheld check](../playtests/handheld.md).

## Small preview startup

After `scripts/ui shot "$s"`, run `scripts/ui play "$s" wait:1000 shot:settled` without pressing anything. Both frames should show two complete rows, a right margin and the entire footer (**Select Help** on pad, **Enter Open** and **H Help** on desktop). Check with desktop keys and `--pad`. To verify the touch target, tap Help in a fresh session and press B to return from **Library help**.

A 620×400 PNG shows the Xvfb display, not necessarily the whole app window. The [session owner](../scripts/ui-session.py) logs window changes in `session.log` and waits for half a second of matching geometry before handoff. Look for `stable: 620x400 at 0,0`. The harness never resizes during play. If either frame clips, save both screenshots and the log. Count that start as a failure even if the next one fits.

## Actions

`scripts/ui play "$s"` reads one or more whitespace-separated actions per line. Alternatively pass each action as a shell argument. Names are case-sensitive. Blank lines and whole-line # comments are ignored. Ctrl-D ends input without releasing buttons or closing the app. Ctrl-C interrupts the reader, not the session. Don't retry an uncertain edge: stop and start fresh.

| Input | Meaning |
| --- | --- |
| `Up Down Left Right A B X Y L2 Start Select` | Taps. Desktop uses arrows, letters, Z, F1 and F2. In pad mode use physical names, not synthetic F-keys. |
| `press:Down`, `release:Down`, `hold:Right:900`, `wait:400` | Separate edges persist across calls. Holds and waits take 1–60000 ms. Desktop rejects duplicate holds and stray releases. Xvfb autorepeat is off; movement requires fresh presses. |
| `Start+Select` | Press in order, release in reverse. Only the pad recognizes a chord. |
| `shot:label`, `burst:change:600` | Wait 150 ms for paint then save a PNG, or sample immediately and roughly every 100 ms for 100–3000 ms. Missed frames are possible. Use unique short labels containing letters, digits, hyphens or underscores; start with a letter or digit. |
| `click:X:Y` | Left click at physical pixels from top left. Pick coordinates from the current image, not source code. |
| `blur wait:400 focus` | Move X focus to the private root and back. This exercises desktop lifecycle, not Android focus-only loss. |
| `key:F1`, `key:ctrl+Right`, `key:Digit5`, `key:KP_5` | Desktop only. Named X keysyms or Digit0–Digit9 for the number row, never numeric codes. `scripts/ui key "$s" F1` uses the same path. |

## Virtual controller

Use `--pad` at launch. It replaces desktop key bindings with a Linux-only private socket, not a different model. Duplicate downs and stray ups are allowed deliberately. The [adapter](../virtualpad_linux.go) sends decoded reports through the [shared recognizer](architecture.md#controller-protocol), collects all messages **before** routing and uses `fyne.DoAndWait` to acknowledge dispatch, not paint or sound.

| Pad-only action | Meaning |
| --- | --- |
| `repeat:A`, `cancel:B` | Down flagged as OS repeat; up flagged as cancelled. |
| `motion:1:0:0.6`, `motion:cancel` | Hat X/Y (−1…1, positive right/down) and L2 (0…1) together; or clear only the joystick sources. Expect F10 then Right for the sample. |
| `pad:blur`, `pad:focus` | Controller-only focus. A blur emits F5. A held hat is not another press after refocus. |
| `background`, `foreground` | Invoke foreground callbacks without inventing pad focus reports. To combine, use `pad:blur background` then `foreground pad:focus`. Linux keeps its desktop audio stream. |

Check `trace.jsonl` even without recording. Each report has `raw`, `at_us`, and, when acknowledged, `ack_us` and ordered `messages`. An empty array means silence, not a missing reply. Compare the next frame too: an unbound chord should emit F3 once but change nothing on screen. The virtual pad cannot establish what the hardware emits, NDK decoding, Android lifecycle delivery or native queue ownership.

## Record and replay

`--record` saves timed inputs and labeled images without audio. Add `--audio` to build with sound and capture mono signed 16-bit 48 kHz output. The latter needs `pactl` with JSON, `parec` and a local PulseAudio/PipeWire-Pulse server under `$XDG_RUNTIME_DIR/pulse/native` with an existing non-disposable default output. The owner creates a silent sink and records the app PID's stream only, never a microphone.

After a **successful stop**, use:

```sh
r=$(scripts/ui replay "$s/actions.play")
scripts/ui inspect "$s" "$r"
scripts/ui clean "$s" "$r"   # preview only
```

- **Authored vs recorded:** `play SESSION < FILE` runs a recipe. `replay FILE` rebuilds a fresh matching mode, size, scale and audio profile, dispatches timed inputs through the same parser, preserves the final observation interval, reports drift and stops its own session. Only harness actions are captured, not global keys.
- **Evidence:** inspect `sheet-01.png` and the original captures, `trace.jsonl`, `session.json` and `session.log`. Compare actions, reports, intermediate results and final state. Replay reproduces input timing, not random boards. Use the fixed Help example for exact visual comparisons. Practice starts with a random board. Rejected inputs remain in the trace, not the replay. A missing or partial reply, interruption after dispatch or orphaned `inflight` marker makes the capture non-replayable. An early app or recorder exit marks it incomplete.
- **Audio:** `inspect` aligns approximate WAV seconds to recorder launch, groups 10 ms windows above 16/32768 and separates signals after 30 ms of quiet. Compare signal count, gaps and peaks. Scheduling, buffering and paint can drift. Neither timing nor pixel differences alone decide correctness.
- **Cleanup:** `stop` releases resources and verifies sink ownership before unloading. Never unload a sink by type or stale ID. Keep evidence outside Git; after reviewing explicit stopped paths and saving what you need, use `scripts/ui clean --delete "$s" "$r"`. Never use wildcards.
