# Signal Press — Memory Game art direction

**Approved direction for the RG477V revamp:** Swiss poster typography, flat geometric forms and a restrained palette. **One focal point per screen.** In the library it’s the selected game. During play it’s the piece, number or action that matters now.

## Reference

![Signal Press library study. The selected title is black on warm paper. A notch joins it to an orange poster made from the three game pieces and a single arrow.](concepts/b-signal-press.png)

[Full-size PNG](concepts/b-signal-press.png) · [Layered Krita source](concepts/b-signal-press.kra)

Treat the poster as an **upper limit on visual density**. The style is approved, not the exact split, footer or number of stripes. Use the [UI guide](../agents/ui.md) for controls and screen content. For example, keep **Select Help** as the library’s only shortcut; don’t copy **A Open** from the study.

## What to carry across

- **Composition:** Align titles, goals and rules to a common left edge. Use open paper between groups. Try space first, then a thin rule if the groups still run together. Avoid enclosing every item in a card.
- **Type:** The study uses Inter Bold for titles and Inter Medium for supporting text. At 640 × 480 the game title is about 44 logical units and the goal 16. That jump in scale is for browsing. In play, give the largest type to the cue or answer. Keep changing digits in a fixed space.
- **Drawing:** Use solid, front-facing circles, triangles and squares, blunt filled arrows and crisp edges. Let the paper cut through the ink. No bevels, glow, gradients, grain or drop shadows.
- **Focus:** Keep the selected label in ink. A notch or an inset edge can locate it even without colour. Keep the geometry fixed as focus moves. Don’t combine a pointer, outline, tinted panel and badge to say the same thing.

| Colour from the study | Role |
| --- | --- |
| Paper `#F5F2E8` | Main background and negative space. Leave some of it empty. |
| Ink `#121210` | Type, pieces, arrows and essential boundaries. Reverse to paper on ink. |
| Signal orange `#FF4B17` | One area of emphasis. A broad field can work on a cover; in play, spend it on the current cue **or** focus. Use ink on orange. |
| Warm grey `#817F76` / `#656459` | Lighter for large unselected titles and supporting shapes; darker for small secondary text on paper. |

Orange against paper is only about 3:1 contrast. Don’t use it for small text or as the only way to find the cursor, distinguish a sign or judge an answer.

## Examples: from poster to play

**Cover → small mark → live cue.** In the study, repeated silhouettes on the right suggest motion. The small mark beside *Moving Figures* drops all the repetitions. A live cue goes further: one piece and one direction. Never put an echo on a board where it could be counted as another piece or move.

These are examples for the revamp, not additional approved layouts:

| Moment | Signal Press treatment | Leave out |
| --- | --- | --- |
| Library, *Moving Figures* selected | Try the circle and one broad arrow on orange. If it needs movement, repeat just the circle’s edge. | Three competing stripe patterns, a second large illustration or a patterned background. |
| Library, *Updating Boxes* selected | Enlarge the small mark in the study: a solid square with `+1` cut out beside an outlined square with a dot. | Extra digits, an equation or a trail of boxes. |
| Setup | Give the selected mode the strongest contrast. Keep `Level 3 of 5` and the board description together in smaller type. | A second poster competing with Play and Practice. |
| Moving Figures, circle moves right while hidden | Keep the grid empty of pieces. Show the circle and one right arrow together beside it. Clear the cue for the gap. | A highlighted destination, a path on the grid or a ghost of the previous piece. |
| Updating Boxes, two subtractions on the right | Show `−1` in the right box, return both boxes to neutral, then show `−1` on the right again. Keep the sign and digit centred as a pair. | Running totals, a second copy of the sign or a lingering highlight across the gap. |
| Recall and review | Mark the editable cell with an inset edge. Use **Set** for confirmed digits. After **Done**, use distinct checks and crosses for correctness. | Decorative colour coding that makes a confirmed answer look correct before scoring. |

## Review at handheld size

The reference is 1280 × 960 at 2×. Judge it at 640 × 480, then check the [small 620 × 400 profile](../agents/visual-testing.md). Compare both games, including the 4 × 4 grid and three-box layout.

1. Glance at the screen in greyscale. Can you find the selected action or the live cue without reading the footer?
2. Step through `3 → 2 → 1`, two identical updates and a change of focus. Only the relevant mark should change. Can you see the gap between updates?
3. If the screen feels busy, remove echoes, duplicate labels and unnecessary rules before shrinking text, pieces or touch targets.
