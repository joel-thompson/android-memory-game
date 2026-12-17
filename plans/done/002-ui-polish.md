# Moving Figures UI polish

**Status: Done** — all three passes verified on native Linux with desktop keys and the virtual pad at both display sizes. Pass 1 (0.1.1, build 2) and Pass 2 (0.1.5, build 6) approved on the RG477V. Pass 3 [handheld checks](../../README.md#handheld-verification) remain separate.

Keep the dark palette, mint focus, large arrows and fixed board position. Make focus changes easy to follow without moving the surrounding content. Preserve timing, scoring, hidden information and controller-first play. No new saved state.

## 1. Stabilize the layout and flatten the artwork

- In [shared controls](../../primitives.go), reserve the chevron's width in every row. Change only the marker and colors on focus. Keep the unselected buttons distinct from the panel.
- In [Moving Figures](../../figures_view.go), reserve space for Undo during recall and anchor the practice and replay action row independently of the prompt above it. Keep unused space inert. Strengthen grid boundaries without competing with the cursor.
- In [the artwork](../../art.go), use one rounded silhouette per piece in the header colors. Remove offset bases, gloss, cover shadows and extruded tile edges. Reuse the same pieces throughout play.

**Visual checkpoint:** Compare both focus states in setup, pause, review and results. At 1280 × 960 the original labels moved 15 px and Place and Pause each moved 92 px when Undo appeared. Target zero movement at both native sizes. Check that Next move stays put from the example through the first cue. Inspect the cover, all three pieces in prompts and both grid sizes. Share before/after captures at 1280 × 960 and 620 × 400.

## 2. Clarify choices and feedback

- Simplify the [library and setup cover](../../art.go) to a flat 3 × 3 arrangement of the three pieces, one move arrow and dots for empty cells. Remove the perspective board, rings and sparkles.
- Keep library and setup separate but align the title and cover. Show **Level 1 of 5**, mute unavailable arrows without shifting them, and distinguish timed, ten-board Play from self-paced, unscored Practice.
- After the build 3 handheld review, replace the chevron with a rounded mint focus ring. Keep the type and control sizes. Move routine D-pad instructions to **How to play** and keep contextual shortcuts in the footer.
- Count down **3 → 2 → 1** with one fixed-position digit, no unit. Keep surrounding labels and controls still as their contents change. Start moves automatically and keep Practice self-paced.
- On pause, select **Resume** by default. Resume or **B** restores the same board, remaining time, move, cursor, guesses, review or replay state, regardless of focus. Separately offer **Restart board** for a fresh layout on an unfinished board or **Restart example** to rewind the demonstration. No restart after submission.
- When a scored run is paused, show **Leaving discards your score.** next to **End run and return to library** even before the exit is focused. Activating it returns directly to the library without a confirmation prompt. Omit the warning in Practice and the example.
- After Done only, show which pieces were correct without relying on color alone. Arrange three guesses in one cell as two above one. Keep Solution, Your picks and replay available; never expose guesses or correctness early.

**Checkpoint:** Check the longest labels on the small display, both level limits, pause from each context, and zero, partial and full credit. Verify the warning is visible on opening Pause during a scored run and that one A press on the focused exit or one tap returns to the library. Check that B from the same selection resumes without losing time or progress. Only explicit Restart should reset an unfinished board. Compare repeated guesses and confirm replay never changes the score.

## 3. Separate the example from Practice and make shortcuts consistent

- **Practice** starts immediately with a fresh board at the selected level. Show the starting positions, then hide the pieces for self-paced moves. No introductory example or skip button. X stays unbound. **Play** still starts a scored block.
- **Select → How to play** offers **Try example** alongside the rules. Keep the fixed 3 × 3, four-move demonstration visible and let A step through it. Finishing or backing out returns to Help, not Practice. Preserve the originating screen, focus, level and any completed results.
- Make advertised A actions tappable like B, Start and Select. Direction diagrams remain hints. Keep the main button and footer live together, dispatch exactly once through the same action as the pad, and reject stale taps. Keep edits to behavior in [plain Go](../../agents/architecture.md).

**Checkpoint:** Enter Level 5 Practice directly on a 4 × 4 board. Verify X does nothing and a fresh A shows the first hidden cue. Open the example from library, setup and results Help; check early exit and completion, then return to the original screen unchanged. Verify equivalent pad, desktop and tap outcomes, including held input, hidden cells, Undo, pause and recovery.

## Verification for each pass

Follow [testing](../../agents/testing.md) and the [private display guide](../../agents/visual-testing.md). Run `task lint` after each buildable Go change and focused tests as work lands. Update [controls](../../README.md#controls) and in-app Help together; change each affected scenario and its [index entry](../../playtests/README.md) together, with named checkpoints including ignored inputs and a fresh action afterward.

Before handoff run the full relevant test matrix, play Practice and a scored block with desktop keys and virtual pad, inspect both native sizes and compare the controller trace with visible results. Report [physical RG477V checks](../../README.md#handheld-verification) separately. No Android install as part of this plan.
