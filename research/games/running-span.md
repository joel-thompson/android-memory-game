# Last Few: running span

[Catalog](../README.md) · [Controls](../rg477v-controller-design.md) · [Progress](../training-protocols.md)

**Player rule:** the stream can stop unexpectedly. Always be ready to recall the last K items, oldest to newest. Unlike n-back, there is no match decision during the stream.

## Worked round

Remember the last **three**. The stream is **left, up, right, right, down, up**. The final three are **right, down, up**. If it had stopped one step earlier, the correct answer would be **right, right, down**.

## Research

[Foster et al.](../references.md#g5) compared running letters and locations, complex span and an active visual-search condition. The study had 116 completers aged 18–35 selected from higher and lower baseline spans, with 20 training sessions. Participants improved on trained tasks, but results gave little support for broad transfer. The restricted sample also limits generalization.

Running memory can be an **outcome**, not just an exercise. [Salmi et al.](../references.md#a2) found a visuospatial running-memory advantage after dual n-back training in adults with ADHD, not the corresponding digit advantage. That does not establish transfer in the opposite direction.

## Proposed RG477V version

- Announce K before the sequence. Choose an unpredictable length at least K. Avoid a progress bar, shrinking timer, predictable final beat or distinct last-item sound. The player should know the approximate block length, not where a stream will stop.
- Start with four cardinal arrows. After a clear stop marker, each D-pad press enters one arrow. Require release before another answer so intentional repeats work. Back undoes, Finish submits. No input is needed during presentation.
- To reduce reliance on motor rehearsal, offer locations on a 3 × 3 grid or letters from a fixed panel. Navigate and Confirm for these variants. Mark arrow, location and verbal results separately. A four-direction stream is a simplification, not identical to the published running-location task.
- A no-pressure walkthrough can show the moving window of the last K items. Hide it completely when scored. Changing the rate can alter how players rehearse; keep it constant while adapting K.

## Scoring and progression

Report correct serial positions and perfect tails. Start at K = 2. Increase K only when several streams of varying lengths can be recalled. Varying stream length and increasing K are different changes.

**Design decision:** offer this as a game **or** reserve one variant for occasional transfer checks after practicing another exercise. Once a player trains it regularly, that version is not an independent test. Even a new stimulus set with the same rules is a very close comparison.
