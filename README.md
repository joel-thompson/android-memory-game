# Memory Game

A controller-first challenge library for the Anbernic RG477V. Browse with **Up/Down**, press **A** to open [Moving Figures](#moving-figures) or [Updating Boxes](#updating-boxes), then choose a level with **Left/Right**.

| Moving Figures · Memorize the starting cells | Updating Boxes · Add one to the right box |
| --- | --- |
| ![A mint circle, orange triangle and purple square on a 4 × 4 board.](art/concepts/figures-study.png) | ![The right box lights up with +1 while the left shows only a dot.](art/concepts/boxes-update.png) |

- **Practice** starts a fresh, unscored board at your level. Press A to step through each hidden move or update.
- **Play** gives you ten boards at a fixed level. Memorize the starting board during the 3 → 2 → 1 countdown. Cues start automatically, one every 1.5 seconds. Answer at your own pace.

From setup or results, press **Select** for **How to play**. Press A on **Try example** to step through a visible board, or choose **Controls** for the buttons. Finish or press B to return to the rules, then B again to go back without losing your selection or results.

## Moving Figures

Memorize the starting cells, then track the shapes after they disappear. Each arrow moves just the named shape by one cell. No wrapping or overlaps.

| Level | Grid | Shapes | Moves |
| --- | --- | --- | --- |
| 1 | 3 × 3 | Circle and triangle | 4 |
| 2 | 3 × 3 | Circle and triangle | 5 |
| 3 | 3 × 3 | Circle and triangle | 6 |
| 4 | 3 × 3 | Add a square | 6 |
| 5 | 4 × 4 | All three | 6 |

Answer at your own pace. Each placement disappears before the next prompt. Choose **Done** to submit. Only then do checks and crosses show which shapes you got right. Compare **Solution** and **Your picks**, or step through **Show moves** without changing your score. Results count shapes in their correct cells and fully correct boards, not reaction speed or a general memory score. See the [research notes](research/README.md).

## Updating Boxes

Remember the digit in each box. After the digits disappear, **+1** or **−1** lights up in one box at a time. Update only that number in your head. Totals always stay between 0 and 9. Two boxes can finish on the same digit.

In **Try example**, start at **3, 7**. Add 1 on the left, subtract 1 on the right twice, then add 1 on the left. The answer is **5, 5**. In Practice and Play you'll see only the changes, not the running totals.

| Level | Boxes | Updates |
| --- | --- | --- |
| 1 | 2 | 4 |
| 2 | 2 | 5 |
| 3 | 2 | 6 |
| 4 | 3 | 6 |

On **Your answers**, every box starts blank. Use Up/Down to pick a digit (Up starts at 0, Down at 9). The picker cycles; the arithmetic never wraps. While any box is blank, **A** and **Right** both move to the next box. **Left** or **B** moves back. Moving past either end takes you to the other end.

As soon as every box has a digit, **Next box** becomes **Submit choices**. You can still move with Left/Right and edit any digit. Press **A** or tap **Submit choices** once to check the whole board. Compare **Solution** and **Your answers**, or replay the calculations with **Show updates**. Only the original submission counts, one point per correct box. Results also count perfect boards.

## Controls

| RG477V | Desktop | Action |
| --- | --- | --- |
| D-pad | Arrows | One step per press. Up/Down highlights a game in the list or moves between menu actions. Left/Right sets the level or compares answers. In Moving Figures, move the shape. In Updating Boxes, Left/Right chooses a box and Up/Down changes its digit. |
| A | A | Open the highlighted game or confirm a choice. Step through the example, Practice or replay. In Moving Figures, place a shape or choose **Done**. In Updating Boxes, go to the next box until all have digits, then **Submit choices**. |
| B | B | Go back one screen. In Pause, resume regardless of the highlighted action. During recall, undo a shape placement or move to the previous number box. |
| Start | F1 | Pause. Choose Resume (default), restart an unfinished board or example, or leave for the library (Help in the example). |
| Select | F2 | From the library, open Library help. From setup or results, open How to play for that challenge. |
| System Back | — | Pause active play and hand navigation to Android. Not controller B. |

No touch or audio required. Tap anywhere on a game’s row to open its levels and modes. You can also tap buttons, footer shortcuts, recall cells or any number box. Tap the arrows inside the active box to change its digit. The main buttons work without a matching footer shortcut. In Pause, tap **Resume** to continue. The diagrams on Controls are for reference, not shortcuts. During timed cues, watch without entering answers. The pad recognizes Start and Select on release; pressing both together emits a separate, unbound chord. Desktop shortcuts act independently on key down. X, Y and L2 are decoded but unbound. L1, R1 and R2 are not mapped.

Pause or focus loss hides the board and freezes the timer. **Resume** or **B** preserves the layout, remaining time, cue, cursor, drafts, guesses and review or replay position. **Restart board** deals a new layout for the same board without losing completed boards. **Restart example** rewinds the demonstration. Neither restart is available after submission.

**End run and return to library** discards your score immediately, without a second prompt. Scores are not saved when the process exits.

## Run locally

Use Go (see [go.mod](go.mod)), [Task](https://taskfile.dev/docs/installation) and the [Fyne desktop prerequisites](https://docs.fyne.io/started/quick/). On Debian/Ubuntu/Mint:

```sh
sudo apt install build-essential pkg-config libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev
```

For a manual launch on your desktop, run `go run .`. The default build never opens an audio device. With cgo and malgo, `go run -tags sound .` plays a short tone when you place a shape or submit a set of numbers. Agents should use the private display below, never the user's desktop.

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
scripts/ui shot "$s"                         # Check both thumbnails and the highlight on Moving Figures.
scripts/ui play "$s" < playtests/practice.play
scripts/ui stop "$s" && trap - EXIT
r=$(scripts/ui replay "$s/actions.play")
scripts/ui inspect "$s" "$r"
```

Omit `--pad` for desktop keys. For free play run `scripts/ui play "$s"` and enter e.g. `A Select A shot:example`. For optional WAV capture install `pulseaudio-utils` and use `--record --audio` with a local PulseAudio or PipeWire-Pulse server. See the [playtest index](playtests/README.md) and [visual guide](agents/visual-testing.md) for expected checkpoints, gestures, cleanup and evidence.

## Android releases

Use the [local build and install skill](.agents/skills/build-rg477v/SKILL.md) to set up the toolchain and **your own** signing identity. Then `scripts/build-rg477v 0.1.0 1` (or `scripts/build-rg477v --sound 0.1.0 1`) produces a verified arm64 APK and signed AAB under `bin/`. Choose a fresh, increasing build code. A stock Fyne package does not include the controller, activity and touch fixes. Building never installs. Installation and [ES-DE registration](scripts/register-es-de) are separate, explicit operations.

To register Memory Game under **Android Games** in ES-DE, run `scripts/register-es-de SERIAL` after installation. The shortcut is `ROMs/androidgames/Memory Game.app`. If it's already in Android Apps, move that shortcut rather than creating a duplicate. After adding or moving it, use **Main Menu → Utilities → Rescan ROM Directory** in ES-DE.

### Handheld verification

On a connected RG477V with a controller-enabled build, record version, OS, display, input source and observed results:

1. **Moving Figures.** Check both game rows and thumbnails fit, with Moving Figures highlighted and only **Select Help** in the footer. Without touch, press Select in the library. Check that only library guidance appears. Press B, then A on Moving Figures. From setup and results, open How to play. Check that Controls is a separate reference, B restores its highlight and Try example still opens with one A from the rules by default. Finish or leave early, then check B restores the mode, level and score. Level 5 Practice must start directly on a 4 × 4 board. Check X does nothing, then A hides the pieces. Finish a Practice board and a scored block, compare picks and replay moves. Check shape silhouettes, direction arrows, footer and insets. Confirm a held direction never moves the next cursor and Start+Select does nothing. Try a fresh action afterward.
2. **Updating Boxes.** From Moving Figures results, choose **Return to library**. Check that Moving Figures is still selected. Press **Down**, then **A** to open Updating Boxes at Level 1. Press Select, then A for the example. Verify it ends at **5, 5**. Play Level 4 Practice, then a scored block without touch. Check readability of both signs, repeated cues and all three digits. Hold Up through a cue; recall should start blank. Release and press again for 0. Pick the middle digit first. Check that A and Right both advance, B goes back and Pause preserves your digits. Edit a digit after **Submit choices** appears, then press A once to review. Compare answers and replay the updates. In Practice, also try tapping **Next box**, a filled box, its arrows and **Submit choices**. Return to the library and check that Updating Boxes is still selected.
3. **Back to Moving Figures.** Press **Up** in the library and tap the highlighted row. Check that Moving Figures opens at Level 1. Press B, tap the Updating Boxes thumbnail and check it opens directly. Return, then tap the Moving Figures title. In How to play, tap **Try example** and **Controls** on separate visits. During recall, tap the **Place Circle**, **Place Triangle** and **Done** buttons in the prompt panel. Expect one action each. Tap just inside a middle-row tile during recall and again during a hidden cue; only the first should place a shape. Pull down the notification shade during a timed board. Check that the board is hidden and a late Start release does nothing. Choose **Restart board**: a new layout appears at the same board number.
4. Watch the single digits **3 → 2 → 1**: only the digit should change. Pause at 2, highlight **End run**, wait a few seconds and press B. The same board should continue from 2. Repeat during placement, review and replay: B should restore the cursor, selected comparison or current move without rescoring. Compare B in Help with system Back. Reopen after Back and after Home, both normally and as soon as the launcher appears. Verify a fresh D-pad press repaints, including when activities overlap. State should survive within the same live process. Stop on input timeout and check Android logs.
5. With sound enabled and a safe volume, check one tone per shape placement or submitted number board and silence on navigation and resume. Inspect per-PID tracks in `dumpsys media.audio_flinger`: one stream in front, unchanged for focus-only loss, none after Home or Back, just one on return. Check rapid pause/resume without surface loss separately. A software trace cannot verify physical reports, audibility or latency.

See [AGENTS.md](AGENTS.md) and [architecture](agents/architecture.md) before changing input or lifecycle behavior.
