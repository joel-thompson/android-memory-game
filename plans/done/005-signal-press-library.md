# Signal Press revamp — game library

**Status: Done** — The original library with [painted Krita icons](../../art/ART_DIRECTION.md) was approved instead of the poster layout. The brief below records the original experiment, not the direction for future screens.

I want to revamp the entire UI of this memory game using the approved Signal Press art direction. **Start with the game library only.**

Before changing anything, read [AGENTS.md](../../AGENTS.md), the [UI guide](../../agents/ui.md) and the [art direction](../../art/ART_DIRECTION.md). Open the Signal Press mockup from Git history (`80fef56:art/concepts/b-signal-press.png`) and inspect the current running app. Capture the library before you start so we can compare it with the redesign.

## Visual direction

The library should feel like a carefully designed poster. Gameplay should feel like a carefully designed instrument.

Use Swiss graphic design as the reference: strong typography, warm off-white paper, near-black ink, signal orange, bold geometric illustrations, crisp edges and deliberate negative space.

Restraint matters. Give the screen one focal point: the selected game. Avoid generic card layouts, unnecessary borders and badges, repeated patterns, redundant instructions and decoration that competes with the selection. Leave space empty when it helps.

The mockup establishes the visual language, not a pixel-perfect layout. Feel free to improve on it and rethink the current layout. Keep **Select Help** as the only library shortcut.

## Implementation and review

Implement the library in the actual Go/Fyne app for the RG477V. Preserve the existing functionality, game mechanics, controller-first navigation and touch support. Introduce reusable visual primitives where useful without restyling other screens yet.

Follow the repository’s [testing](../../agents/testing.md) and [private display](../../agents/visual-testing.md) instructions. Iterate using screenshots of the running native app. Check that moving focus is obvious, neither game shifts position and nothing clips. Refine the design before presenting it.

Show me before-and-after screenshots with both **Moving Figures** and **Updating Boxes** selected, at the default 1280 × 960 and small 620 × 400 profiles.

**Stop for my approval before redesigning any other screen.**
