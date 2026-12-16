# Single and Dual N-Back

[Catalog](../README.md) · [Controls](../rg477v-controller-design.md) · [Progress](../training-protocols.md)

**Player rule:** press when the current item is the same as the one exactly N steps ago. In dual mode, evaluate the location and sound separately. A match in one stream says nothing about the other.

## Example: dual 2-back

| Step | Location | Spoken item | Correct response |
| --- | --- | --- | --- |
| 1 | Top left | B | Learn only |
| 2 | Bottom right | K | Learn only |
| 3 | Top left | D | Location only |
| 4 | Center left | K | Sound only |
| 5 | Top left | D | Both |
| 6 | Top right | D | Neither; D was one step ago, not two |

## Research

- [Soveri et al.](../references.md#s1) found considerably more transfer to untrained n-back variants than to other working-memory tests. No significant overall advantage for dual over single was detected. This is not proof that the two are identical.
- In [Salmi et al.](../references.md#a2), adults with ADHD practiced adaptive dual n-back against an active game. They improved more on dual n-back and an untrained spatial running-memory test, but not across the whole battery or overall symptom ratings. The task paired eight possible locations with spoken syllables, presenting the cues for 500 ms with a 2,500 ms interval afterward. The protocol planned 15 sessions of about 25 minutes.
- A [home study in older adults](../references.md#o2) found practice gains but no advantage on digit span or abstract reasoning. The [population summary](../evidence-and-limitations.md) explains why no group-specific therapeutic setting is justified.

## Proposed RG477V version

- Start with silent spatial 1-back, using eight outer positions around a central fixation point. Offer auditory-only practice with distinguishable recorded items and a preview. Dual mode combines the two. A silent two-visual-stream alternative is a separate variant, not an auditory substitute for scoring.
- **L1 = location, R1 = sound.** Let either button be remapped. Accept the two presses independently, in either order, during one response window. Never require a simultaneous chord. Do nothing on a non-match.
- Make the first N steps unscored warm-up items. Show a clear “remember” indicator, then switch to “compare.” If N changes, start a fresh stream. No visible history, persistent cursor trail or target-specific sound.
- Start with the study's three-second cadence as one option; offer a slower preset and keep it constant within a block. Preview timing before the block. Do not silently convert missing audio or a pause into a miss.
- Generate enough target and non-target trials for **each** stream. Verify matches after building the full sequence, including accidental matches and overlapping targets. Include occasional nearby repeats only after the basic rule is understood.

## Scoring and progression

Track hits, misses, false alarms and correct rejections per stream. A both-match trial with only L1 pressed is a spatial hit and a sound miss. Count each fresh press at most once per stream per step. Review errors after the block rather than breaking the sequence.

Raise N only when both streams are reliably handled, not when a high non-target count inflates raw accuracy. Let players stay on single mode indefinitely. Report the level sustained with accuracy, not just the highest N briefly reached.
