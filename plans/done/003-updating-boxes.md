# Second challenge: Updating Boxes

**Status: Done** — verified on the native Linux app with desktop keys and the virtual pad at 1280 × 960 and 620 × 400. [Handheld checks](../../README.md#handheld-verification) remain separate.

> Remember each number. When a box lights up, apply its change in your head. What numbers are left?

## Try one board

Start with [arithmetic updating](../../research/games/arithmetic-updating.md): two boxes, four changes of ±1. Show **3 | 7**, hide both digits, then show **Left +1 → Right −1 → Right −1 → Left +1** one at a time inside the affected box. The answer is **5 | 5**. This tests two easy mistakes: identical consecutive cues must look like two events, and equal answers must be legal. Every intermediate value stays in 0–9; arithmetic never wraps.

- **Try example** in Help steps through that board with totals visible. **Practice** deals a fresh hidden board at the selected level; A steps through it. Neither scores.
- **Play** starts with ten boards, 3 seconds of study, 1.25 seconds per update and a 0.25-second gap. Treat these as playtest defaults, not a dependency on Moving Figures. Add updates before adding a third box. Leave larger operations and “Keep the highest” for later.
- **Recall** is untimed. Start blank (0 is an answer). Left/Right selects a box, Up/Down changes its digit, A confirms and advances, B reopens the last confirmation. Only a fresh A on **Done** submits a complete board. Show correct boxes and perfect boards; replay never scores.
- **First Practice playtest:** keep confirmed guesses visible as **Your answers**. If the player enters 5 on the left, show **5 | —** with focus on the right. B should let them correct the 5. Check whether a first-time player understands that 5 is their entry, not feedback. No running totals, checks or crosses during recall. Try hiding entries only if the visible version causes confusion or gives too much help.

## Fit with the collection

Use the [collection style](../../agents/ui.md#one-collection-different-games) and the same library, setup, Help, Pause and results screens as Moving Figures. Keep the header, status badge, mint focus ring and footer shortcuts familiar. Reuse the check and cross artwork after Done.

Give Boxes its own flat cover: two rounded tiles, a bold **+1** in one and a quiet dot in the other. Echo those tiles in a fixed row during play. Put the operation inside the affected box so the player never has to match a separate cue to a location. Use the mint focus ring for the editable box, not for a timed update.

Compare both games side by side at both native sizes before expanding the levels. The covers should be easy to distinguish, while switching games should leave the player looking in the same place for Open, level selection, Play and Practice.

## What to share

| Boundary | Decision |
| --- | --- |
| Reuse unchanged | Register `updating-boxes` as a second [catalog](../../catalog.go) entry implementing `session`. Use the [shell](../../board.go), [input and timer dispatch](../../input.go), [menu screens](../../view.go), [UI primitives](../../primitives.go) and existing device adapters. Supply the game's own cover, levels, Help, controls and factories. |
| Extract for these two games | When wiring timed Play, pull the study countdown and cue/gap timing out of [figures.go](../../figures.go) into a small plain-Go helper. Give it durations and a cue count, not pieces or digits. Preserve the original study deadline, full exposure for a late cue and exact remaining time on resume. It reports when the last gap ends; each game decides what happens next. |
| Build new | `boxes.go` owns generation, applying an update, answer drafts, undo, submission and scoring by box. Use the same calculation for the answer key, example and replay. `boxes_view.go` draws the labeled row, in-box cues, digit editor and feedback. No grid, collision rules or shape-placement cursor. |
| Compare after both work | If both sessions repeat the same block tally, pause text or result layout, share a counter or rendering function. Keep the decision about what counts as a hit in each game. Prefer two short explicit handlers to a shared one that branches on game ID. |

Keep `session` unchanged. Neither a recall phase nor a board score belongs in the shell: [N-Back](../../research/games/n-back.md) takes input during cues and counts hits and false alarms.

## Build and check in order

1. Prove the worked board and digit editor in plain Go, then try the example and Practice with the controller. Test boundary digits, duplicate answers, blank confirmation, editing out of order and undo from Done. Check that hidden screens contain no totals or active answer targets.
2. Add timed Play and review. Run the existing Moving Figures timing tests across the extraction. Use explicit times for both games, including a late tick and a pause partway through a gap. Check partial credit, one submission, restart only before submission and no score change on replay.
3. Check both real entries. Use the real switch in [TestCatalog](../../board_test.go) and [the stale-timer test](../../view_test.go) instead of a second copy of Figures. Check multi-game Library help, cover changes, level reset, returning to Boxes and a stale Figures tick during Boxes. In [menu.play](../../playtests/menu.play), held Down now selects Boxes before A opens setup; preserve the held-input check without silently changing the game under test.
4. Follow the [challenge checklist](../../agents/customizing.md). Update [controls](../../README.md#controls), in-app Help, scenarios and [index](../../playtests/README.md) together. Run [automated checks](../../agents/testing.md) including `task lint` after each buildable Go change. On both [private native profiles](../../agents/visual-testing.md), use keys and virtual pad for Help, Practice and a full block. Inspect `hidden` (held Up and A ignored in timed play), `blank` (no carried digit), `fresh` (release and press Up once), `undo`, `resumed`, `review`, `results` and `library`. Recheck Moving Figures; report handheld checks separately.
