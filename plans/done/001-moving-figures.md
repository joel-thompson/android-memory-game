# First challenge: Moving Figures

**Status: Done** — verified on the native Linux app with desktop keys and the virtual pad. Physical [handheld checks](../../README.md#handheld-verification) remain separate.

> Remember two shapes. Follow their moves in your head. Where did they land?

Start with [Moving Figures](../../research/games/moving-figures.md). The player has to update a location while keeping track of which shape owns it. A 3 × 3 grid leaves room for a clear cue on the RG477V. Unlike Updating Boxes, it requires no arithmetic; unlike N-Back, it needs no timed button presses. It works silently with the existing controls. This is a design choice: [the study](../../research/references.md#g2) tested three exercises together, not Moving Figures alone.

## Try a round

```text
  Remember        Follow one cue at a time       Reveal after Done
    · ● ·                                           · · ·
    · · ·         ● ↓    ▲ →    ● →    ▲ ↑          · ▲ ●
    ▲ · ·                                           · · ·
```

Both shapes visit the center, but only the triangle finishes there. That's the trick: remembering which cells were visited isn't enough.

- **Practice:** Let A step through this example with the pieces visible. Then try a fresh hidden round at the player's pace. Allow retries; practice never counts toward results.
- **Play:** Show the starting board for 3 seconds. Hide both pieces and present four single-step moves, each with a shape, name and arrow in the same panel beside the blank grid. Try 1.25 seconds per cue plus a 0.25-second gap so identical cues read as two moves. Ignore answer buttons, directions and taps. No cursor, trail or cue history.
- **Recall:** Prompt “Place circle,” then “Place triangle.” D-pad moves one cell per press; A places. Hide the first answer and reset to center for the next prompt. B undoes the last placement. A fresh A on **Done** submits both. No time limit. Generate moves that stay on the board and never overlap, and teach that rule. Still accept duplicate guesses without a hint.
- **Reveal:** Show the player's guesses against the solution. Offer **Next** or **Show moves** using the practice walkthrough. Never give feedback before submission or score a replay.

Try [ten boards per block](../../research/training-protocols.md), roughly 2–5 minutes. End with **“16/20 shapes correct · 7/10 perfect boards”** and **Play again / Choose challenge**. Treat timing as a playtest starting point. Keep the first block fixed; the first harder option should add one move, not speed up the cues.

## Prepare for more challenges

**Share navigation, not game rules.** Start with one playable entry, no locked placeholders. Up/Down selects a challenge and shows its rule and controls inline. A opens **Practice / Play**, B returns, Select shows Help outside play. Restore focus to the chosen challenge on return.

| Shared app | Each challenge |
| --- | --- |
| Small ordered catalog: stable ID, name, one-line goal and how to start a fresh session | Its own plain Go state, generation, timing, allowed actions and scoring |
| Controller routing, Help, pause, return to list and play-again actions | Its own play area, hints, interruption policy and result details |

Keep [startup and lifecycle](../../main.go) separate from the UI. Replace the [sample board](../../board.go), not the controller adapters. Route actions and elapsed time to the active session only; redraws never advance play. On Start or focus loss, hide the board and cancel pending input and cue timers. Explicit Resume deals a fresh board without losing completed rounds. Keep results in memory for now.

[Updating Boxes](../../research/games/arithmetic-updating.md) can reuse the navigation with a digit selector. [N-Back](../../research/games/n-back.md) needs responses **during** cues and reports hits and false alarms. Don't require every challenge to have a grid, a recall phase or a common score. Extract shared gameplay code only when a second challenge needs it.

## First implementation checks

1. Follow the [challenge checklist](../../agents/customizing.md). Test the worked solution, legal random moves, exact cue boundaries, undo, partial credit and single submission in plain Go. Use a second test-only catalog entry to check focus restoration and that old timers cannot affect a new session.
2. Update [controls](../../README.md#controls), Help, [playtests and their index](../../playtests/README.md) together. On the [private native display](../../agents/visual-testing.md), use desktop keys and virtual pad: `hidden` (held Right and A do nothing), `recall` (centered), `fresh` (new Right moves once), `undo`, `paused`, `replacement`, `results`, `catalog`.
3. On the handheld, complete practice and a block without touch. Check cue readability, physical bindings and sleep/resume. If visible practice is awkward, fix that before tuning memory difficulty.
