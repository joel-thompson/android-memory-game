# Moving Figures

[Catalog](../README.md) · [Controls](../rg477v-controller-design.md) · [Progress](../training-protocols.md)

**Player rule:** memorize the pieces, then follow their moves without seeing them. At the end, place each piece where it finished. This exercises the association between a piece and a changing location.

## Worked round

```text
       1   2   3
     +---+---+---+
  A  |   | ● |   |
     +---+---+---+
  B  |   |   |   |
     +---+---+---+
  C  | ▲ |   |   |
     +---+---+---+
```

The pieces vanish. Show these cues one at a time, away from the hidden positions:

1. Circle down.
2. Triangle right.
3. Circle right.
4. Triangle up.

Solution: **circle B3, triangle B2**. The intermediate circle and triangle both visit B2, but at different times. No wrapping or collision rule is needed.

## Research

[Waris et al.](../references.md#g2) randomized 31 healthy young adults to a three-task working-memory program or three commercial games. Practice lasted about 45 minutes, three times a week for five weeks. The memory program combined Moving Figures, selective updating and dual n-back. It improved measures including untrained n-back and an updating composite. The small sample, exclusions on some outcomes and bundled training limit attribution.

The published Moving Figures task ranged from 3 × 3 to 4 × 4 grids, 2–5 figures and 4–7 turns. Each turn could include 1–3 moves of the same figure. Moves stayed on the board; figures could overlap. **No isolated benefit for Moving Figures was established.**

## Proposed RG477V version

- Start with the worked example's load. Give a visible walkthrough with moving pieces, then switch to a blank grid and a fixed cue panel. During scored movement, do not let a cursor act as an external memory marker.
- Use bold silhouettes with names, not colors alone. Keep arrows large, pointing in screen coordinates. Offer player-paced practice with Confirm to advance, separate from fixed-pace blocks.
- Recall one prompted piece at a time: D-pad moves a neutral cursor, Confirm places it, Back undoes, Finish submits. Reset the cursor and hide earlier answers before the next piece. Keep only a count of answers entered.
- Generate legal moves before presentation. For a beginner variant, disallow overlap and disclose the rule. In the study-like variant allow multiple pieces to finish in one cell and accept repeated selections. Do not silently reject a location because another answer used it; that gives away information.

## Scoring and progression

Show correct piece–cell pairs and whole boards. An optional review can animate the true path **after** submission. Distinguish swapped identities from off-by-one moves without diagnosing the cause. Increase turns, then piece count, then grid size, one change at a time. Avoid adding speed and more pieces together.

This is a strong handheld candidate because no timed input or sound is required. Its design fit is stronger than the evidence for it as a standalone intervention.
