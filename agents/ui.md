# Widgets and layout

Build widgets separately from app and window startup. A test should be able to construct the same controls and exercise their behavior without starting the desktop event loop.

## One collection, different games

Reuse the [menu screens](../view.go) rather than recreating them per challenge. Players should recognize setup, Help, Pause and results and know where to look for focus and button hints. Keep the dark palette, rounded panels and mint focus ring. Follow the [painted icon guide](../art/ART_DIRECTION.md) for new artwork. Keep typography, focus and controller symbols consistent through play. If a common control needs improving, change the [shared primitive](../primitives.go) for the collection.

Give each game its identity through its pieces, cues and playfield. Paint a small library thumbnail from those elements and keep the setup cover separate. An illustration can suggest a move; a live cue must show exactly one move. Change the playfield layout when the task benefits; a row of digits doesn't need a square grid.

Compare a new challenge with an existing one side by side on both [native profiles](visual-testing.md). Keep each library goal to one short line so the thumbnail, title and duration fit together. Move the highlight between rows without shifting their contents, open setup, then compare play, Pause and results. Can you tell the games apart by their artwork and still find the selected action without reading the title?

## Sign the turn, not every mile

**What would the player miss or get wrong without this cue?** Start with the task itself. Add a hint or status only if it helps the player act now, stay oriented or avoid a costly mistake. An empty corner or footer is fine.

- **Show each action once.** Let the focus ring, button label or selector do the work. Put routine navigation and confirmation in Help, not beside every choice. In the library, the rows show what can be opened; show only **Select Help** on the controller. Desktop adds **Enter Open** beside **H Help** so players can discover the keyboard bindings without a mouse. Keep key hints on the primary button when it already exists.
- **Show exceptions where they matter.** For example, B means **Undo** during recall rather than Back. Keep the countdown near the board and the score-loss warning beside the exit choice. Don't make the player read instructions during a timed cue.
- **Give status one job.** Prefer one short piece of context, such as **Practice** or **Board 3 / 10**. Leave setup details in setup or Pause. Don't restate what the body already shows.

Start a `screen` with just `title` and `body`. The default is no status and no footer. Aim for one short `status` at most and zero to two `shortcuts`. Treat that as a design review question, not a reason to silently drop a control. In a [board prompt](../recall_view.go), use `cue` for what to watch, `primary` for the single A button and `back` only for a distinct B action like Undo.

Review a screenshot at handheld size. Can you tell at a glance what to do or watch? Try removing the least useful cue before shrinking anything. If a shortcut is the only touch control for an action, keep it or provide a direct target first. Check both controller and touch paths.

## Layout and controls

Choose the layout by asking **what should grow when the window grows?**

- To keep a short column of controls together at its natural size, stack them in a VBox and center the group.
- A results pane should expand while a toolbar stays at the top: put the toolbar on the top edge of a border layout and the results in its center. A VBox alone won't give the results the remaining height.
- Let the layout position and size its children. Changing the initial window size is not a fix for clipped labels or controls at smaller sizes.

Prefer standard widgets for labels, buttons, and inputs. After changing a layout, try a small window and a longer label before adding custom positioning.

Start with [shared primitives](../primitives.go) for typography, spacing, panels, focus, controller legends and touch targets. Targets must not steal keyboard focus. Route taps through the same actions as the pad and ignore taps retained from a previous screen. Ensure every interactive screen has a visible selection or unambiguous prompt.

**Changing content must stay aligned.** Give the changing value a stable position and reserve enough space for every variant. Never let a different digit, plural ending, label or focus state shift neighboring text or controls. For example, center the study countdown as a single monospaced digit without a unit. Compare the positions and sizes at **every** transition (including 2 → 1) in [view tests](../view_test.go) and on both native profiles.

Draw focus inside the shared button’s existing bounds so it never shifts the label. Anchor persistent shortcuts at the right end of the footer so contextual actions can appear to their left without shifting them. Check Pause before and after Undo appears.

[Moving Figures](../figures_view.go) fits a [fixed-column grid](https://docs.fyne.io/container/grid/) in a square beside the cue panel. Use the actual silhouettes from [art.go](../art.go), not letters or font symbols. Only construct pieces that are safe to show in that phase. Check the smallest shared cell with all three guesses at both native scales. Keep the arrow separate from the piece so the light stays at the upper left in every direction.

Decode [painted crops](../art.go) once before input. Reuse the pixels, not the image widget. Use [contain](https://docs.fyne.io/canvas/image/) for pieces, thumbnails and covers. Stretch only the blank number-box faces; keep digits and signs as live text so a change in box width never distorts them. Check the first Down and A as well as repeats in the virtual pad trace.

Make each `shortcut` a live tap target. Test a fresh tap and a stale one across transitions like Next box → Submit choices: a tap retained from navigation must never submit the board.

Keep button references on **Controls**, separate from actionable choices like **Try example**. Group `controlRef` diagrams by context and draw them with `keyPair` without a tap target. Check that the rules never show the same button as both a gameplay instruction and a shortcut. Check `v.content.MinSize()` against the small window’s 612 × 392 inner area in [view tests](../view_test.go). An oversized legend can widen the native window and clip even the next page.

Check the default and small [native profiles](visual-testing.md). On Android the [tap patch](../android/tap.patch) removes Fyne 2.8.3's −8 logical-unit offset before hit testing. Correcting coordinates inside a tap callback is too late if another widget already won. Test a visible row boundary and the footer on the handheld after driver changes.

Source: [Fyne standard layouts](https://docs.fyne.io/explore/layouts/).
