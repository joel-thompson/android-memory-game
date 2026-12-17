# Memory Game

A controller-first challenge library for the Anbernic RG477V. The first game is **Moving Figures**: remember the shapes, follow their moves without seeing them, then put each one where it landed.

## Moving Figures

Press **A** to open the challenge and choose a level. Memorize the starting cells, then track the shapes after they disappear. Each arrow moves just the named shape by one cell. No wrapping or overlaps.

- **Practice** starts a fresh, unscored board at your level. Press A for each hidden move.
- **Play** gives you ten boards at a fixed level. Study the layout during the 3 → 2 → 1 countdown. Moves then start automatically, one every 1.5 seconds.
From setup or results, press **Select** for **How to play**. Press A on **Try example** to watch four moves on a visible 3 × 3 board, or choose **Controls** to see the buttons for each part of the game. Step through the example with A. Finish or press B to return to the rules, then B again to go back without losing your selection or results.

| Level | Grid | Shapes | Moves |
| --- | --- | --- | --- |
| 1 | 3 × 3 | Circle and triangle | 4 |
| 2 | 3 × 3 | Circle and triangle | 5 |
| 3 | 3 × 3 | Circle and triangle | 6 |
| 4 | 3 × 3 | Add a square | 6 |
| 5 | 4 × 4 | All three | 6 |

Answer at your own pace. Each placement disappears before the next prompt. Choose **Done** to submit. Only then do checks and crosses show which shapes you got right. Compare **Solution** and **Your picks**, or step through **Show moves** without changing your score. Results count shapes in their correct cells and fully correct boards, not reaction speed or a general memory score. See the [research notes](research/README.md).

## Controls

| RG477V | Desktop | Action |
| --- | --- | --- |
| D-pad | Arrows | One step per press. Up/Down chooses a mode or menu action. Left/Right sets the level or compares picks. Dim arrows mark the level limits. During recall, move the highlighted shape. |
| A | A | Confirm the highlighted option. During the example, Practice or replay, step through moves. During recall, place a shape or submit on Done. |
| B | B | Go back one screen, including from Controls or the example to How to play. In Pause, resume exactly where you stopped, regardless of the highlighted action. During recall, undo a placement before Done. |
| Start | F1 | Pause. Choose Resume (default), restart an unfinished board or example, or leave for the library (Help in the example). |
| Select | F2 | From the library, open Library help. From setup or results, open How to play for that challenge. |
| System Back | — | Pause active play and hand navigation to Android. Not controller B. |

No touch or audio required. Tap a button, a recall cell or a footer shortcut to act. The diagrams on Controls are for reference, not shortcuts. During scored moves, watch without entering answers. The pad recognizes Start and Select on release; pressing both together emits a separate, unbound chord. Desktop shortcuts act independently on key down. X, Y and L2 are decoded but unbound. L1, R1 and R2 are not mapped.

Pause or focus loss hides the board and freezes the timer. **Resume** or **B** preserves the layout, remaining time, move, cursor, guesses and review or replay position. **Restart board** deals a new layout for the same board without losing completed boards. **Restart example** rewinds the demonstration. Neither restart is available after Done.

**End run and return to library** discards your score immediately, without a second prompt. Scores are not saved when the process exits.

## Run locally

Use Go (see [go.mod](go.mod)), [Task](https://taskfile.dev/docs/installation) and the [Fyne desktop prerequisites](https://docs.fyne.io/started/quick/). On Debian/Ubuntu/Mint:

```sh
sudo apt install build-essential pkg-config libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev
```

For a manual launch on your desktop, run `go run .`. The default build never opens an audio device. `go run -tags sound .` enables a short tone on each placement with cgo and malgo. Agents should use the private display below, never the user's desktop.

```sh
task lint
go test ./...
go test -race ./...
go test -tags virtualpad,sound ./...
# Headless alternative without desktop build dependencies:
CGO_ENABLED=0 go test -tags ci,migrated_fynedo ./...
```

[Taskfile.yml](Taskfile.yml) runs vet and pinned Staticcheck; the analyzer needs Go 1.26+ (automatic toolchain selection works). See [testing](agents/testing.md) for tagged lint, harness tests and the separate Android driver probes.

## Playtest on Linux

Install the desktop dependencies above, system Python 3.10+ and:

```sh
sudo apt install xvfb xauth xdotool dbus-daemon util-linux python3-xlib python3-pil
```

From the project root, run one line at a time. No handheld, microphone or audio server required.

```sh
s=$(scripts/ui start --pad --record)
trap 'scripts/ui stop "$s"' EXIT
scripts/ui shot "$s"                         # Inspect the Moving Figures cover.
scripts/ui play "$s" < playtests/practice.play
scripts/ui stop "$s" && trap - EXIT
r=$(scripts/ui replay "$s/actions.play")
scripts/ui inspect "$s" "$r"
```

Omit `--pad` for desktop keys. For free play run `scripts/ui play "$s"` and enter e.g. `A Select A shot:example`. For optional WAV capture install `pulseaudio-utils` and use `--record --audio` with a local PulseAudio or PipeWire-Pulse server. See the [playtest index](playtests/README.md) and [visual guide](agents/visual-testing.md) for expected checkpoints, gestures, cleanup and evidence.

## Android releases

Use the [local build and install skill](.agents/skills/build-rg477v/SKILL.md) to set up the toolchain and **your own** signing identity. Then `scripts/build-rg477v 0.1.0 1` (or `scripts/build-rg477v --sound 0.1.0 1`) produces a verified arm64 APK and signed AAB under `bin/`. Choose a fresh, increasing build code. A stock Fyne package does not include the controller, activity and touch fixes. Building never installs. Installation and [ES-DE registration](scripts/register-es-de) are separate, explicit operations.

### Handheld verification

On a connected RG477V with a controller-enabled build, record version, OS, display, input source and observed results:

1. Without touch, press Select in the library. Check that only library guidance appears. From setup and results, open How to play. Check that Controls is a separate reference, B restores its highlight and Try example still opens with one A from the rules by default. Finish or leave early, then check B restores the mode, level and score. Level 5 Practice must start directly on a 4 × 4 board. Check X does nothing, then A hides the pieces. Finish a Practice board and a scored block, compare picks and replay moves. Check shape silhouettes, direction arrows, footer and insets. Confirm a held direction never moves the next cursor and Start+Select does nothing. Try a fresh action afterward.
2. Tap the **Try example** and **Controls** buttons and the **Open**, **Place** and **Done** footer shortcuts. Expect one action each. Tap just inside a middle-row tile during recall and again during a hidden cue; only the first should place a shape. Pull down the notification shade during a timed board. Check that the board is hidden and a late Start release does nothing. Choose **Restart board**: a new layout appears at the same board number.
3. Watch the single digits **3 → 2 → 1**: only the digit should change. Pause at 2, highlight **End run**, wait a few seconds and press B. The same board should continue from 2. Repeat during placement, review and replay: B should restore the cursor, selected comparison or current move without rescoring. Compare B in Help with system Back. Reopen after Back and after Home, both normally and as soon as the launcher appears. Verify a fresh D-pad press repaints, including when activities overlap. State should survive within the same live process. Stop on input timeout and check Android logs.
4. With sound enabled and a safe volume, check one tone per placement and silence on resume. Inspect per-PID tracks in `dumpsys media.audio_flinger`: one stream in front, unchanged for focus-only loss, none after Home or Back, just one on return. Check rapid pause/resume without surface loss separately. A software trace cannot verify physical reports, audibility or latency.

See [AGENTS.md](AGENTS.md) and [architecture](agents/architecture.md) before changing input or lifecycle behavior.
