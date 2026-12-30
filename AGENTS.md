# Working on Memory Game

Keep startup, lifecycle and device access in [main.go](main.go), separate from constructing the UI. Keep decisions about edits, drafts, cancellation and timing in plain Go. Add packages when a feature needs them. A redraw never performs an action.

The RG477V controller is the primary input. Every main action and screen must work with the D-pad and buttons. Touch can provide shortcuts and text entry. Change the [control table](README.md#controls) and in-app Help together. When changing an interaction, update its scenario and [index entry](playtests/README.md) together. Include named checkpoints, including meaningful ignored inputs and a fresh working action afterward. Exercise each advertised mode on the running native app. Report visible results, controller messages or recorded evidence, and distinguish device-only checks.

For Go changes, run `task lint` after each logical change that builds, fix new findings and rerun. Test relevant tags before handoff. Never launch on the user's active desktop.

| Task | Read first |
| --- | --- |
| Add a challenge | [Challenge checklist](agents/customizing.md) |
| Add or change scored features, modes, difficulty or timing | [Stats checklist](agents/customizing.md#stats-checklist) · [History](agents/architecture.md#local-history) |
| Change input, model, timing or lifecycle | [Architecture](agents/architecture.md) |
| Build widgets, change layout or create artwork | [UI](agents/ui.md) · [Painted icon art direction](art/ART_DIRECTION.md) |
| Handle callbacks or workers | [Callbacks](agents/callbacks.md) |
| Change behavior | [Automated tests](agents/testing.md) |
| Launch or inspect the native app | [Private display and playtests](agents/visual-testing.md) |
| Package, sign, install or update Android | [Local build skill](.agents/skills/build-rg477v/SKILL.md) |
| Check prerequisites, controls or handheld | [Desktop setup](agents/testing.md#desktop-setup) · [Controls](README.md#controls) · [Handheld checks](playtests/handheld.md) |
| Find a Fyne example | [Reference apps](agents/reference-apps.md) |

Use official Fyne docs and check unfamiliar calls against [go.mod](go.mod) with `go doc`. Do not upgrade Fyne just to match an example: the Android patches are version-specific.

## Protect saved history

- Follow the [stats checklist](agents/customizing.md#stats-checklist) for every scored feature. Record raw measurements once on completion, keep unscored paths out of the journal and verify what players see in History.
- Game and level IDs are permanent. Never rename or recycle them. Add game-specific metrics without changing the shared storage backend. Version changes to scoring rules separately from changes to the file format.
- Never silently reset history. Before an incompatible storage change, define a migration and add regression tests with older records. Verify that existing scores survive migration, a new save and reopening, without mixing incompatible results in trends.
- Use [Practice for routine handheld checks](playtests/handheld.md#protect-player-history). Never delete player history to clean up a test.

## Maintaining the README

Keep the [README](./README.md) short and game-first. Lead with what players do, not the hardware. Mention the RG477V as a test platform, not a requirement. Give curious engineers a local run command and a short path into the code. Link to detailed [rules](PLAYING.md), setup, tests and release guides instead of copying them.

- When adding or changing a game, check its summary against the running app: what to remember, what changes and how to answer. Update affected modes, scoring, the [Controls table](README.md#controls) and in-app Help together. Preserve the Controls heading.
- Show one real gameplay screenshot per game with descriptive alt text. Replace stale shots when the UI or rules change. Use the [private display](agents/visual-testing.md), not mockups. Label replays or examples if they reveal information hidden during play.
- When setup or code moves, refresh the run instructions and source links. Preview the README at reading size, check screenshot legibility and verify local links, images and incoming anchors.

## Plans and decisions

Start new implementation plans in `plans/active/NNN-short-title.md`, using the next number across active and done. After implementation and verification put **Status: Done** below the title and move to `plans/done/` without renaming. Fix links and keep lasting guidance in `agents/`, not in historical plans.

Prefer the simplest reversible option that meets today's requirements. Ask about unresolved product choices, data risk or costly changes. When a verified decision affects future work, update the closest guide with what to prefer, why and how to check it. Do not turn guides into work logs.
