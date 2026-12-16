# RG477V: controller-first design

[Research index](README.md) · [Training and progress](training-protocols.md)

**Acceptance criterion:** a player can launch the app, learn the controls, choose any exercise, complete a session, adjust settings, see results and leave without touching the screen. No account, text keyboard, swipe tutorial or touch-only dialog is necessary. This is a proposed interaction design, not a device test.

## The handheld

[Anbernic lists](references.md#h1) a 4.7-inch 1280 × 960 multitouch display, up to 120 Hz, Android 14 and Hall-effect sticks. The case is vertical but the **screen is 4:3**, not a tall phone viewport. No particular firmware mapping, audio latency or refresh mode is assumed.

- One main task area, a short rule above and a stable input legend below. Keep results, progress graphs and explanatory text off the stimulus display.
- Fit the grid to the available **height**. Prefer 3 × 3 or 4 × 4 to shrinking cells. Offer a large-text layout that pages instructions instead of clipping the legend.
- Keep corners, stroke widths and symbol silhouettes easily distinguished at playing distance. Use a border plus shape or text for focus; don't rely on color alone. Use consistent positions for cue, response and feedback.
- In timed tasks, define exposure and response windows in elapsed milliseconds, not frames. A 120 Hz option does not imply that every frame arrives at 120 Hz. Avoid background motion, rumble or sounds that disclose a target.

## Shared controls

These are **actions** with suggested defaults. On first use, identify the physical buttons and let the player confirm or swap the two main actions. Show the selected on-device glyphs thereafter. Do not assume a printed letter corresponds to the same Android key in every controller mode.

| Action | Proposed default | Behavior |
| --- | --- | --- |
| Navigate | D-pad | One step per press; repeat only in long menus. Left stick optional |
| Confirm | Right face button | Open, select an answer or place a piece |
| Back | Bottom face button | Undo during answer entry; otherwise go up one level |
| Finish | Top face button | Submit a complete answer; also provide a focusable **Done** item |
| Help | Left face button | Show rule and practice example outside a scored trial |
| Primary / secondary signals | L1 / R1 | Independent n-back responses; allow two face buttons instead |
| Pause | Start | Pause menu with Resume, Restart block, Settings and End session |
| System Back | Android Back | During play open Pause; otherwise go back normally. Never score as an answer |

Use the same confirm, undo and finish actions across all ordered recall games. A single binary judgment can use D-pad left/right to focus a choice and Confirm, with optional direct L1/R1 shortcuts. Do not use Back as a timed “no” answer.

[Android controller guidance](references.md#h2) distinguishes button events, directional hat axes and analog axes. A future implementation should handle D-pad key and hat input without double steps, ignore repeated downs on answer buttons, require return to neutral on stick navigation, and filter drift. Do not let the press that opened a task answer the first item. Validate every binding on the actual unit before treating it as a default.

## From game list to result

1. **Choose.** Up/down moves through a single list. Each row has a short name, one-line goal and tags such as *silent*, *sound needed*, *timed* or *stick*. Restore focus to the last game on return. Keep settings and control check reachable from this list.
2. **Preview.** Show one example, rule, control legend, approximate block length and fixed/adaptive choice. Include a sound sample for auditory n-back. Offer Practice, Start and Options. No countdown until the player chooses Start.
3. **Practice.** Demonstrate one correct response and a common mistake. Allow free retries and slower cues. Separate practice from scored history.
4. **Play.** The gameplay phase determines which input is legal. During hidden updates the D-pad must not move an onscreen cursor that can act as a memory aid. During recall, show the selected cell but not the solution.
5. **Review.** Show one useful result and the next action: “2 of 3 final positions correct. Try again / Change difficulty / Pick a game / Finish.” Restore a predictable default focus. Do not auto-start the next block.

### Example layout during Moving Figures

```text
+-----------------------------------------+
| Keep track of both pieces      Block 1  |
|                                         |
|       +---+---+---+                     |
|       |   |   |   |      Triangle       |
|       +---+---+---+                     |
|       |   |   |   |       RIGHT →       |
|       +---+---+---+                     |
|       |   |   |   |                     |
|       +---+---+---+                     |
|                                         |
|                            Start: Pause |
+-----------------------------------------+
```

The cue identifies the piece and motion, not its origin. The prompt changes to “Place triangle” only after the movement phase. Showing the last selected position when moving on to another piece would leak information; reset to a neutral starting point.

## Input must not become the memory test

- **Prefer discrete answers.** Place with D-pad and Confirm, not dragging, precise stick aiming or a virtual mouse. Use direct choices for timed responses. See [Android ergonomics](references.md#h3).
- **No required chords.** A dual match is two independent responses accepted anywhere within the same window, in either order. A one-hand alternative can use adjacent face buttons or single-stream mode. The optional steering exercise still requires concurrent actions; separate practice is a different challenge.
- **Don't reward fast menu use.** A trip across a digit grid takes longer than a tap. Provide untimed recall, fixed initial focus and an explicit undo. Longer recall can still increase forgetting; record input mode separately and avoid comparing latencies across devices or modes.
- **Interrupt safely.** On pause, sleep, lost focus or controller loss, hide cues and stop scoring. Preserve completed trials. Discard the interrupted sequence, or the current continuous block for n-back or steering. Explain the restart and use fresh stimuli, not a replay counted as a first attempt. Resume only on explicit action.
- **Touch is secondary.** Tap a cell or an equivalent button, never require drag, pinch or multitouch. Keep both input methods available. Suppress duplicate submissions and restore visible controller focus after a tap. Don't let a screen tap reveal hidden state.

## Comfort choices, not diagnosis profiles

Offer reduced motion, no vibration, quiet feedback, adjustable contrast and text, longer cue exposure, rest prompts and button remapping to everyone. Show which settings change the task. A silent visual stream is not the same measure as auditory n-back. A pattern substitution can help someone who cannot discriminate hues, but it is a distinct task. Avoid flash-based cues, streak loss, surprise sounds and negative feedback loops.

## Future checks on the actual RG477V

- Start from a clean install and finish **every** exercise with touch unused. Verify that focus never disappears or gets trapped, including help and confirmation screens.
- Test each physical control, swapped face buttons, both bumpers in either order, held buttons, stick drift, and D-pad/hat duplicates. Verify Start and system Back never submit a response.
- Compare the easiest and densest boards at normal viewing distance. Check large type, grayscale, muted audio, low brightness and any available refresh modes.
- Pause during presentation, retention, response and results; sleep/wake and return from another app. No lost completed block, accidental answer or scored interruption.
- Compare a no-memory visible-copy round with hidden recall. If many copy errors arise, fix visibility, focus, audio or bindings before interpreting memory scores.
- Invite adults with varied sensory, motor and attention preferences to try the controller-only path. Ask which step was tiring or unclear, not just whether the score improved.
