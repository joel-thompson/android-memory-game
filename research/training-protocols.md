# Session design, difficulty and progress

[Research index](README.md) · [Controller design](rg477v-controller-design.md) · [Population evidence](evidence-and-limitations.md)

## What studies actually tested

These are examples, not prescriptions. A session often contained several exercises. Do not assign the full duration to one component or assume a shorter handheld version reproduces the results.

| Study | Training exposure | Why it matters |
| --- | --- | --- |
| [Salmi, ADHD](references.md#a2) | Planned 15 sessions, about 25 min each, three per week; some sessions supervised | Dual n-back vs active game, selective transfer |
| [Linares, updating](references.md#g1) | Six sessions of about 30 min, two exercises per condition; one vs three weeks | Spacing did not reliably change transfer in this study |
| [Waris, mixed updating](references.md#g2) | 15 sessions of about 45 min across five weeks | Three tasks shared each session, including Moving Figures |
| [Harrison, complex span](references.md#g3) | 20 sessions of about 45 min | Both verbal and spatial versions trained together |
| [Foster, running/complex span](references.md#g5) | 20 training sessions plus three assessment visits | Improvements during practice did not imply broad transfer |
| [Rennie & Astle, dual change detection](references.md#g6) | 12 adaptive sessions, about 20–25 min each for the dual group | The single-feature and dual tasks were closely related |
| [Li, filtering](references.md#g7) | 20 sessions of 50 min, five days per week | Uncontrolled evidence; not a reason to require long sessions |
| [Older adults, home n-back](references.md#o2) | 16 sessions over four or eight weeks | Similar practice gains, no demonstrated transfer to digit span |
| [NeuroRacer, older adults](references.md#o3) | One hour, three days per week for four weeks | Benefit was in test response speed, not accuracy |

## Proposed handheld sessions

- **Learn:** one worked example, then two or three guided rounds. No score. If the issue is steering, hearing a cue or entering answers, practice that action separately.
- **Quick play:** one short block, roughly 2–5 minutes. End at a natural boundary, not in the middle of a memorized list. Unhurried answers may take longer.
- **Longer play:** optionally repeat two or three blocks with breaks. Offer the same game or a different one. Don't automatically change the rules at the break.
- **Stop:** keep completed results, allow a fresh start next time and never punish missed days. No evidence here establishes a minimum therapeutic dose or a unique optimal schedule.

These lengths are **usability hypotheses** for a handheld. They are not the study doses above. Show the number of rounds when useful, but not the remaining items in an intentionally unpredictable sequence.

## Suggested adaptation for play, not assessment

1. Start with an easy load and a visible-copy or guided round. Give a manual fixed-level option.
2. Vary **one dimension per block**. Raise the number of remembered items before trying shorter exposures. Never silently increase both speed and load.
3. For a simple discrete recall game, a starting playtest rule is two consecutive blocks of at least 8 correct rounds out of 10 to offer a level increase; below 6 of 10, offer a step down. Otherwise hold. Tune by task; this is **not** a validated threshold. Partial-credit results can be shown even when a round was not perfect.
4. Do not apply that rule to imbalanced detection streams, dual scores or steering. Require enough targets and non-targets to interpret each stream. Check both judgments and recall for complex span, both features for color/direction, both component tasks for steering.
5. Permit “stay here” and “make easier.” A comfort change is not a failure. If a player changes cues, assist mode or pace, mark a new condition instead of treating the difference as progress.

## Give feedback that matches the task

| Task | Primary feedback | Check alongside it |
| --- | --- | --- |
| N-back / signal detection | Hits out of targets and false alarms out of non-targets | Misses, correct rejections and each stream separately |
| Updating / Moving Figures | Correct final values or positions out of total | Entire boards correct at the same load |
| Span | Items recalled in the correct serial positions | Perfect sequences; intervening judgment accuracy if applicable |
| Change detection | Correct judgments per feature | Both correct; color and angle discrimination in a visible example |
| Filtering | Accuracy on change and no-change trials | Performance at the same target count without distractors |
| Steering and signals | Time on path and signal accuracy, separately | Single-task baselines; speed only on correct responses |

**Example:** suppose 4 of 20 scored n-back opportunities are matches. Never pressing scores 16/20 by raw accuracy, yet detects 0/4 matches. Report “3/4 matches detected; 2/16 false alarms” instead. For an internal summary, balanced accuracy is the mean of hit rate and correct-rejection rate, here (0.75 + 0.875) / 2 = 81.25%. If either denominator is zero, do not calculate it or adapt. One short block is noisy.

## Separate enjoyment, practice and evidence of transfer

- **Session result:** game, mode, fixed/adaptive flag, load, cue speed, input method, assistance, completed trials, correct/error counts and interruptions. Save only what is useful. No diagnosis or medication field is needed.
- **Personal trend:** compare several blocks at the same settings. Higher load at stable accuracy can be useful, but a single peak is not a baseline. Keep speed and accuracy separate. Offer local-only history and deletion rather than public ranking.
- **Optional check-in:** reserve an unfamiliar test with different rules, fixed difficulty, fresh equivalent lists, no adaptive feedback and the same input method. For example, after n-back-only practice, try recall of the last few spatial locations. If the player also practices Last Few, it is no longer an untrained check. Label it accordingly.
- **Retention:** repeat a comparable check after a specified break and report the actual interval. Don't promise durability from a score taken immediately after practice.
- **Interpretation:** an individual's before/after trend cannot separate practice, sleep, motivation or controller familiarity from training. A causal test would need a prespecified outcome, an appropriate active comparison, random assignment, comparable exposure and reporting of dropouts and null results. This is not a diagnostic assessment.

The most useful question for early playtesting is whether people can comfortably perform the intended mental operation. A falling score caused by awkward input is a design problem.
