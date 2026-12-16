# Working-memory games for the Anbernic RG477V

Research and design notes for a selectable library of Android exercises. The built-in controller is the primary input. Touch is optional, including during setup and results review. These are design proposals, not an implementation or a tested intervention.

**Recommendation:** start the catalog with **Moving Figures**, **Updating Boxes** and **Single / Dual N-Back**. Together they offer three different experiences: mentally moving hidden objects, editing several values in place, and matching a continuous stream. Only the last needs timed button presses, and none requires touch. Moving Figures is a design pick, **not** the one with the strongest evidence in isolation.

## Exercise catalog

The names in the first column are descriptive menu ideas. “Evidence” refers to the published tasks, not to the handheld adaptations.

| Exercise | What the player does | Main control | What the evidence supports |
| --- | --- | --- | --- |
| [Moving Figures](games/moving-figures.md) | Track hidden pieces from movement cues | D-pad, confirm | Positive results for a **bundle** including n-back; isolated effect unknown |
| [Updating Boxes](games/arithmetic-updating.md) | Update hidden numbers as operations appear | D-pad digit selector | Transfer to a similar non-arithmetic updating task after paired exercises |
| [Single / Dual N-Back](games/n-back.md) | Match locations, sounds or both to N steps ago | Independent bumpers | Strongest for other n-back variants; smaller gains on other memory tests |
| [Color & Direction](games/change-detection.md) | Remember two features of each arrow | Left/right, confirm | Dual training helped related single-feature tests in a controlled study |
| [Symmetry Span / Operation Span](games/complex-span.md) | Remember a sequence between unrelated judgments | Two choices, then D-pad recall | Some positive studies, mixed replication |
| [Last Few](games/running-span.md) | Recall the end of an unpredictable stream | D-pad, confirm | Clear practice task; little evidence of wider benefit |
| [Filter](games/distractor-filtering.md) | Remember only the cued objects | Two choices | Interesting preliminary evidence without an adequate training control |
| [Track & Signal](games/multitasking.md) | Steer and respond selectively to signs | Left stick, face button | Faster memory-test responses in older adults, not increased recall accuracy |

A second set of choices would be **Color & Direction** for visual precision and **Symmetry Span** for remembering through interruptions. Offer all choices independently; a rotation may be engaging but has not been shown superior to a single exercise. For an entirely silent session, every choice except the audio modes of n-back can work without sound.

## Reading guide

- [Working-memory fundamentals](working-memory-fundamentals.md) — what counts as memory practice, what counts as transfer, and why a score can increase.
- [Evidence by adult population](evidence-and-limitations.md) — healthy adults, adults with ADHD, autistic adults and older adults. Includes positive, mixed and null findings.
- [RG477V controller and display design](rg477v-controller-design.md) — select, play, pause, remap and review without taking a hand off the controls.
- [Training and progress](training-protocols.md) — study schedules, shorter play options, difficulty and measurement.
- [Conventional games and commercial programs](conventional-video-games.md) — what Brain Age, Tetris, hidden-object games and training suites add to the picture.
- [Sources and scope](references.md) — linked studies, reviews, hardware specifications and Android guidance.

**Claim boundary:** “You tracked three objects through five moves” is a meaningful result. “Your working memory improved by 20%” is not supported by that score. Neither are claims to treat ADHD, change autistic traits, prevent decline or raise intelligence.
