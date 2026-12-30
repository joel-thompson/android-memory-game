# Memory Game art direction — painted game pieces

**Keep the original dark interface. Paint the objects.** Use the library and [gameplay references](#gameplay-references) below as the visual target. The pieces should look like small game tokens you could pick up. The mint ring, not the brightest illustration, tells you which game is selected.

![The two navy library rows, with Moving Figures selected. The logo and both thumbnails use rounded shapes, a little shade and a small highlight.](concepts/library-icons-in-game.png)

[Layered Krita source](concepts/library-icons.kra) · [Transparent sheet](concepts/library-icons.png) · [Runtime icons](library/)

The earlier Signal Press poster is a study, not the target. Keep the existing typography, navy background, rounded panels, spacing and controls. See the [UI guide](../agents/ui.md) for layout and focus. The setup covers and live pieces come from the same painting as the library icons. The [play sheet](concepts/play-icons.png) adds blank number boxes, the eye, results star, answer marks, arrow and pause bars. [Edit the layers in Krita](concepts/play-icons.kra).

## Gameplay references

These are native 1280 × 960 captures. Open each image at full size to judge the strokes, then use the [painted artwork checks](../playtests/README.md#painted-artwork-checks) to check readability on the smaller profile.

| Moving Figures | Updating Boxes |
| --- | --- |
| ![Study: three shaded pieces on a 4 × 4 board, with the eye beside the grid.](concepts/figures-study.png) | ![Timed update: a pale corner highlight and violet lower edge leave the +1 clear.](concepts/boxes-update.png) |
| ![Replay: the square has moved up one cell. The cue shows the same square beside an upward arrow.](concepts/figures-replay.png) | ![Review: a mint check below the left box and a peach cross below the right show one correct answer.](concepts/boxes-review.png) |

In **Moving Figures**, the same piece must read at cell size and cue size. The arrow changes direction; the highlight stays at the upper left. Replay shows the landing cell, but a hidden move shows only the piece and arrow beside an empty grid.

In **Updating Boxes**, keep the middle of each tile clear for a digit, sign or dot. The lit face identifies a change. Only the mint ring identifies the box being edited. Put answer marks below the boxes so they can't be mistaken for arithmetic.

## How to paint a matching icon

1. **Start with the game's objects.** Draw front-facing silhouettes with generous gaps. Keep the landmarks that make the game recognizable. Moving Figures has three pieces, one right arrow and five dots on a 3 × 3 grid. Updating Boxes has a lit `+1` tile beside a quiet tile with a dot. Neither picture changes with focus.
2. **Give the pieces a little depth.** Use opaque fills with smooth, rounded corners. Paint one broad curved patch of a deeper colour toward the lower right and a short, lighter stroke toward the upper left. Follow the form: an arc on the circle, a taper on the triangle, a turn around the square's corner. Keep the centre clear. No glow, bevels, grain, heavy outlines or cast shadows.
3. **Keep symbols simpler than pieces.** Use round-ended strokes and a clear gap between sign and digit. Leave the arrow, clock, dots and four-point star flat. A highlight must never look like an extra dot, move or digit. Preserve the silhouette and contrast if the detail disappears at small sizes.
4. **Work in Krita on transparent layers.** Separate silhouettes, lettering, colour patches and accents. The reference uses shaped fills and `b) Basic-5 Size` for rounded strokes. On the 800 px Moving Figures tile the accent strokes are about 17–18 px wide; the arrow shaft is about 38 px. Judge the result against navy at display size, not just enlarged on the canvas.

| Piece | Base | Lower right | Upper left |
| --- | --- | --- | --- |
| Circle | `#50E9C3` | `#26CEB3` | `#A4FFE4` |
| Triangle | `#FFBE61` | `#FF9F53` | `#FFE19C` |
| Square | `#B39AFF` | `#987DF3` | `#D7C8FF` |
| Lit box | `#BCA8FF` | `#A28AF7` | `#DED1FF` |

Use navy `#1A1837` for the thumbnail ground and `+1`, pale ink `#E6E7FF` for the arrow and clock, and muted blue `#606697` for empty cells. The quiet box uses `#292C51` with edge `#666EA6` and dot `#8A92CE`. Use the [shared UI colours](../primitives.go) for controls, including mint `#5FF0C5` for focus.

## Export and review

Keep the editable KRA and matching full-size transparent PNG together. Verify the composite before cropping. For the 2000 × 800 sheet, measure from the top left in pixels. Crop the full square **without trimming transparent margins**, then resize in RGBA with Lanczos filtering. Only the PNG crops in [library/](library/) and [play/](play/) ship with the app. Keep the [Android allowlist](../scripts/build-rg477v) in sync.

| Output | Source x, y | Square side | Output side at 2× |
| --- | --- | --- | --- |
| [moving-figures.png](library/moving-figures.png) | 0, 0 | 800 | 160 |
| [updating-boxes.png](library/updating-boxes.png) | 800, 0 | 800 | 160 |
| [brand.png](library/brand.png) | 1600, 0 | 400 | 60 |
| [clock.png](library/clock.png) | 1600, 400 | 400 | 32 |

### Setup and play crops

From the same library sheet, export the two 800 px thumbnail regions at 640 px as `figures-cover` and `boxes-cover`. Use these square crops at source size for Moving Figures: circle (65, 295; 210 px), triangle (290, 56; 220 px), square (525, 525; 210 px). The margins keep the pieces centered in a cell and in a cue.

The 1600 × 800 play sheet has four 400 px columns. Export each cell separately, left to right:

| Row | Column 1 | Column 2 | Column 3 | Column 4 |
| --- | --- | --- | --- | --- |
| Top | lit · 320 px | quiet · 320 px | watch · 88 px | star · 88 px |
| Bottom | correct · 44 px | incorrect · 44 px | right · 130 px | pause · 56 px |

For **lit** and **quiet** only, inset the crop by 4 px on all sides before resizing. Leave digits, signs and dots out of the paint. The game centers them separately and uses the shared mint ring during entry. Rotate the exported right arrow counterclockwise by 90°, 180° and 270° to make up, left and down. Don't rotate the pieces or their highlights.

### Review

- Compare one new asset with this set before painting the rest. Check the actual [native profiles](../agents/visual-testing.md) at 1280 × 960 and 620 × 400. At the smaller size the picture can be only 58 px wide. Can you distinguish the pieces, the arrow and both parts of `+1`?
- Use the [menu playtest](../playtests/menu.play) to move focus down and back. Neither artwork nor text should move. The ring must remain obvious in greyscale. The controller shows only **Select Help**; desktop shows **Enter Open** and **H Help**.
- During play, show just the information allowed in that phase. Keep hidden destinations hidden, clear the previous cue between identical updates and reserve checks and crosses for scored answers. Remove decoration before shrinking a cue or touch target.
