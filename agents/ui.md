# Widgets and layout

Build widgets separately from app and window startup. A test should be able to construct the same controls and exercise their behavior without starting the desktop event loop.

## One collection, different games

Reuse the [menu screens](../view.go) rather than recreating them per challenge. Players should recognize setup, Help, Pause and results and know where to look for focus and button hints. Keep the dark palette, rounded panels, type sizes, mint focus ring and controller symbols consistent through play. If a common control needs improving, change the [shared primitive](../primitives.go) for the collection.

Give each game its identity through its pieces, cues and playfield. Draw the cover as a simple, flat illustration of those elements in the collection palette, legible at thumbnail size. Change the playfield layout when the task benefits; a row of digits doesn't need a square grid.

Compare a new challenge with an existing one side by side on both [native profiles](visual-testing.md). Browse between covers, open setup, then compare play, Pause and results. Can you tell the games apart by their artwork and still find the selected action without reading the title?

## Layout and controls

Choose the layout by asking **what should grow when the window grows?**

- To keep a short column of controls together at its natural size, stack them in a VBox and center the group.
- A results pane should expand while a toolbar stays at the top: put the toolbar on the top edge of a border layout and the results in its center. A VBox alone won't give the results the remaining height.
- Let the layout position and size its children. Changing the initial window size is not a fix for clipped labels or controls at smaller sizes.

Prefer standard widgets for labels, buttons, and inputs. After changing a layout, try a small window and a longer label before adding custom positioning.

Start with [shared primitives](../primitives.go) for typography, spacing, panels, focus, controller legends and touch targets. Targets must not steal keyboard focus. Route taps through the same actions as the pad and ignore taps retained from a previous screen. Ensure every interactive screen has a visible selection or unambiguous prompt.

**Changing content must stay aligned.** Give the changing value a stable position and reserve enough space for every variant. Never let a different digit, plural ending, label or focus state shift neighboring text or controls. For example, center the study countdown as a single monospaced digit without a unit. Compare the positions and sizes at **every** transition (including 2 → 1) in [view tests](../view_test.go) and on both native profiles.

Draw the mint focus ring inside the shared button rather than adding a marker beside the text. Fyne box layouts collapse hidden children; use `hint.reserved` for a missing shortcut without a tap target and `hint.alternate` to reserve the larger of two captions, such as Place and Done.

[Moving Figures](../figures_view.go) fits a [fixed-column grid](https://docs.fyne.io/container/grid/) in a square beside the cue panel. Use the actual silhouettes from [art.go](../art.go), not letters or font symbols. Only construct pieces that are safe to show in that phase. Check the artwork at both native scales: specify **both axes** in SVG scale transforms, and use filled paths for bold arrows. The Moving Figures cover uses the pieces, a single move arrow and dots instead of perspective or decoration. Reuse the rasterized library cover across menu actions; rendering it on every press causes noticeable input lag. Check option changes in the virtual pad trace as well as the screen.

Keep routine directions in Help and use the footer for contextual actions. Make each advertised button shortcut tappable. A main button and footer can share an action: register both targets for the current frame, then invalidate both on redraw. Test both orders with Open and Done so neither target disables the other or acts on the next screen. Keep button references on **Controls**, separate from actionable choices like **Try example**. Group the diagrams by context and use `hint.pair()` without a tap target. Check that the rules never show the same button as both a gameplay instruction and a shortcut. Check `v.content.MinSize()` against the small window’s 612 × 392 inner area in [view tests](../view_test.go). An oversized legend can widen the native window and clip even the next page.

Check the default and small [native profiles](visual-testing.md). On Android the [tap patch](../android/tap.patch) removes Fyne 2.8.3's −8 logical-unit offset before hit testing. Correcting coordinates inside a tap callback is too late if another widget already won. Test a visible row boundary and the footer on the handheld after driver changes.

Source: [Fyne standard layouts](https://docs.fyne.io/explore/layouts/).
