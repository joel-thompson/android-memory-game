# Handheld verification

These checks need a connected RG477V and a [controller-enabled build](../.agents/skills/build-rg477v/SKILL.md). Run only with permission. Record version, OS, display, input source and observed results. A [virtual pad](../agents/visual-testing.md#virtual-controller) cannot establish physical button reports, touch alignment, audibility or latency.

## Protect player history

Use **Practice** for routine checks. For timed play, choose **End run** before Results. Run synthetic scoring, trend and deletion tests in an [isolated desktop session](../agents/visual-testing.md), not on the player's device.

Only finish a scored block on the player's device when testing scoring or persistence specifically. Test scores affect personal bests and averages. Prefer an existing result for restart and update checks. Report any test scores left behind by game and level. Never clear player history to remove test scores.

## Moving Figures

- **Library:** Check both rows and thumbnails fit, with Moving Figures highlighted and only **Select Help** in the footer. Without touch, press Select. Only library guidance should appear. Press B, then A.
- **Help:** From setup and again from results, open How to play. Check Controls is a separate reference and B restores its highlight. Try example should open with one A by default from the rules. Finish or leave early, then check B restores mode, level and score.
- **Practice:** Level 5 starts directly on a 4 × 4 board. Check X does nothing, then A hides the pieces. Finish a Practice board, compare picks and replay moves. Check silhouettes, arrows, footer and insets.
- **Held inputs:** Check a held direction never moves the next cursor and Start+Select does nothing. Try a fresh action afterward.

## Updating Boxes

- **Switch games:** Return to the library from Moving Figures via Pause or Results. Check Moving Figures stays selected. Press Down, then A to open Updating Boxes at Level 1. Press Select, then A for the example. Verify it ends at **5, 5**.
- **Recall:** Play Level 4 Practice without touch. Check both signs, repeated cues and all three digits are readable. Hold Up through a cue; recall should start blank. Release and press again for 0.
- **Edit and review:** Pick the middle digit first. Check A and Right both advance, B goes back and Pause preserves digits. Edit after **Submit choices** appears, then press A once to review. Compare answers and replay updates.
- **Touch:** In Practice, tap **Next box**, a filled box, its arrows and **Submit choices**. Return to the library and check Updating Boxes stays selected.

## History

- **Scored block (when needed):** Complete a block without touch and choose Results on the last review. Open History immediately, inspect the dated row with A and compare both counts. B twice should restore History focus and the same score. Check that a Help example, a replay and an abandoned game add nothing.
- **Persistence:** Compare the same dated result after Home, Back, a cold launch and an [authorized in-place update](../.agents/skills/build-rg477v/SKILL.md#install-only-on-explicit-request). Switch levels with Left/Right, browse with Up/Down and tap a row; confirm a new press works after each return.
- **Cancellation:** Start on the list must offer Cancel first. Highlight Clear, press B, then reopen the details. Never clear real player history for testing. Only on an authorized disposable profile, confirm deletion and check that the other game survives a relaunch.

## Touch and interruption

- **Navigation:** Press Up and tap the highlighted row. Check Moving Figures opens at Level 1. Press B, tap the Updating Boxes thumbnail and check it opens directly. Return and tap the Moving Figures title. Tap **Try example** and **Controls** on separate visits to How to play.
- **Placement:** During recall, tap **Place Circle**, **Place Triangle** and **Done** in the prompt panel. Expect one action each. Tap just inside a middle-row tile during recall and again during a hidden cue; only the first should place a shape.
- **Focus:** Pull down the notification shade during a timed board. Check the board is hidden and a late Start release does nothing. Choose **Restart board**: a new layout appears at the same board number.
- **Resume:** During **3 → 2 → 1**, only the digit should change. Pause at 2, highlight **End run**, wait a few seconds and press B. The same board should continue from 2. Repeat during placement, review and replay: B should restore the cursor, comparison or current move without rescoring.
- **Android navigation:** Compare B in Help with system Back. Reopen after Back and after Home, both normally and as soon as the launcher appears. Verify a fresh D-pad press repaints, including when activities overlap. State should survive within the same live process. Stop on input timeout and check Android logs.

## Optional sound

With sound enabled at a safe volume, check one tone per shape placement or submitted number board and silence on navigation and resume. Inspect per-PID tracks in `dumpsys media.audio_flinger`: one stream in front, unchanged for focus-only loss, none after Home or Back, just one on return. Check rapid pause/resume without surface loss separately.
