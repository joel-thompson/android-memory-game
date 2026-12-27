# Updating Boxes: arithmetic and selective replacement

[Catalog](../README.md) · [Controls](../rg477v-controller-design.md) · [Progress](../training-protocols.md)

**Player rule:** remember a value for each box. When an instruction appears, update that box in your head and keep the others unchanged. Enter the final values after the last instruction.

## Worked round

| Event | Left | Middle | Right |
| --- | --- | --- | --- |
| Show starting values | 4 | 7 | 2 |
| Show only “left +2” | 6 | 7 | 2 |
| Show only “middle −3” | 6 | 4 | 2 |
| Show only “left −1” | 5 | 4 | 2 |
| Show only “right +3” | 5 | 4 | 5 |

The table is an **answer key**. After the initial display the player sees only one operation in its box, never the running totals. The answer is **5, 4, 5**. Duplicate values must be valid.

## Research

[Linares et al.](../references.md#g1) studied 193 undergraduates. The arithmetic arm trained **two** tasks: applying operations to hidden values and retaining the largest or smallest number in each box. One task used 2–5 boxes, 6–9 operations and changes from −3 to +3. Participants trained for six roughly 30-minute sessions.

Compared with n-back and active-game groups, this arm improved more at a new task that required remembering the most recent animal word per box while ignoring objects. That is positive transfer across **materials with a similar structure**, not a general increase in working-memory capacity. There was no corresponding advantage on operation span or fluid intelligence. The two exercises were not isolated.

## Proposed RG477V version

- Start with two labeled boxes, one-digit values and four ±1 updates. Highlight the relevant outline without revealing its previous value. End with a distinct recall prompt.
- During recall, D-pad left/right selects a box and up/down adjusts a digit. Start blank, not at the initial or correct digit. While a box is blank, A works like Right. B moves back one box. Once all boxes have digits, A activates **Submit choices**. Keep every digit editable until submission. No Android keyboard.
- Keep all generated intermediate values in 0–9 for the first mode. Never wrap **arithmetic** from 9 to 0. Reject impossible operations and avoid making the next step predictable at a boundary. Use a separate signed or multi-digit mode only if entry remains comfortable.
- Alternative **Keep the highest**: show candidate values in different boxes, replacing the remembered value only when larger. A non-numerical “latest animal” mode could remove arithmetic demands but would then cease to be an untrained comparison task.

## Scoring and progression

Count correct boxes and whole boards, with unlimited entry time. Start with a few more updates at a fixed box count, then offer another box at the original pace. Keep operation size and presentation speed separate. If the player struggles with visible arithmetic too, offer smaller steps or [Moving Figures](moving-figures.md), not a judgment about their memory.
