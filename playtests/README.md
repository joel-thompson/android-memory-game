# Interaction playtests

Use a fresh [private native session](../agents/visual-testing.md) per recipe and input mode. **D** = desktop keys, **P** = virtual pad. **Both** means run separately in each mode. Checkpoints are expectations to inspect, not assertions by the player.

```sh
s=$(scripts/ui start --pad --record)  # D: omit --pad. Sound: add --audio.
trap 'scripts/ui stop "$s"' EXIT
scripts/ui shot "$s"
scripts/ui play "$s" < playtests/practice.play
scripts/ui stop "$s" && trap - EXIT
scripts/ui inspect "$s"
```

Start in the library. Check the screenshots in order and the virtual pad messages in `trace.jsonl`. Look for a fresh action after every ignored or cancelled input. On replay, compare phases and controls, **not** random boards or scores. Only the practice example is fixed. The timed recipes allow some slack for rendering; verify the intended phase in the capture.

| Context | Mode · recipe | Named checkpoints and expected results |
| --- | --- | --- |
| Library, Help and level | Both · [menu](menu.play) | `ignored` library after unbound keys; `help` rules despite Down and Select; `library` after A; `held` Play stays selected; `practice` fresh Down selects Practice without moving either label; `mode` and `restored` Practice level 2; `catalog` Moving Figures; `fresh` Play level 2. |
| Guided and hidden practice | Both · [practice](practice.play) | `example` circle top middle, triangle bottom left; `down` circle center, Next move stays put; `landed` circle middle right, triangle center; `study` new board; `hidden` cue only despite Right and B; `recall` centered circle; `noUndo` B ignored; `reset` centered triangle with no circle; `cleared` circle again. Only Undo changes in the footer. `done` blank; `undo` triangle; `solution` correct positions; `guesses` right and bottom middle; `show` Show moves focused, labels stationary; `replay` same start; `step` one move, Next move stays put; `review` solution; `fresh` new study; `catalog` library. |
| All loads, small display | Both · [levels](levels.play) | `first` level 1 despite Left; `five` then `six` moves; `third` adds square; `largest` stays at level 5 despite extra Right; `study` three distinct silhouettes on 4 × 4; `recall` and `square` row 2 column 2; `shared` three guesses in one cell; `catalog` library. |
| Timed play and pause | Both · [board](board.play) | `study` two shapes; `hidden` blank grid, held Right, A, B and Select ignored; `recall` circle center; `fresh` one cell right; `second` and `undo` triangle center; `review` solution; `next` board 2; `paused` B inert; `leave` library focused without moving either label; `replacement` new layout still board 2; `catalog` library. |
| Complete scored block (~100 s) | Both · [block](block.play) | `first`, `half`, `last` review boards 1, 5, 10. `results` Start ignored and `restored` after Help: 0–10 of 20 shapes, 0 perfect boards. `leave` library focused, both labels stationary; `again` board 1; `catalog` library. |
| Desktop focus | D · [desktop focus](desktop-focus.play) | `study` then `cue`; `paused` after blur; `ignored` B and Select do not resume; `replacement` fresh study; `catalog` library. |
| Chords, duplicate face buttons, mixed axes | P · [pad reports](pad-reports.play) | `pending` no action on Start down; `chords` no pause/help, F3 once per order; `once` just options after one A; `merged` level 2 after F10+Right, no second Right, F11, F7; `paused` fresh Start emits F1; `fresh` library. |
| Controller blur vs app exit | P · [pad focus](pad-focus.play) | `study` board 1; `paused` F5 cancels pending Start; `latched` Library highlighted after held hat, no second Down; `retained` background Up/A messages ignored by app; `replacement` new board 1; `pausedAgain` no auto-resume; `catalog` fresh Down/A. |
| Optional sound | Both · [sound](sound.play) with `--record --audio` | `quiet` recall; `first` triangle; `undo` circle; `second` triangle; `paused` pause menu. Inspect WAV: exactly two short placement tones, none on undo or pause. |

**Guided taps (Both):** Use the current PNG and `click:X:Y shot:tapped` to enter Practice, step to a hidden cue, then tap the grid (`hidden`: unchanged). Advance to recall. Tap just inside a middle-row tile (`placed`: centered triangle), press B, place again and submit. Tap a cell behind Pause (`covered`: no change). Resume, then use a fresh A. Do not store coordinates across profiles.

Use the [handheld checks](../README.md#handheld-verification) for actual controls, system Back, activity recovery, audio and touch alignment.
