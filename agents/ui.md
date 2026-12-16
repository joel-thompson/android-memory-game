# Widgets and layout

Build widgets separately from app and window startup. A test should be able to construct the same controls and exercise their behavior without starting the desktop event loop.

Choose the layout by asking **what should grow when the window grows?**

- To keep a short column of controls together at its natural size, stack them in a VBox and center the group.
- A results pane should expand while a toolbar stays at the top: put the toolbar on the top edge of a border layout and the results in its center. A VBox alone won't give the results the remaining height.
- Let the layout position and size its children. Changing the initial window size is not a fix for clipped labels or controls at smaller sizes.

Prefer standard widgets for labels, buttons, and inputs. After changing a layout, try a small window and a longer label before adding custom positioning.

Start with [shared primitives](../primitives.go) for typography, spacing, panels, focus, controller legends and touch targets. Targets must not steal keyboard focus. Route taps through the same actions as the pad and ignore taps retained from a previous screen. Ensure every interactive screen has a visible selection or unambiguous prompt.

Keep labels and action rows still as focus or prompts change. Fyne box layouts collapse hidden children, so use `spaceFor` for a missing marker or `hint.reserved` for an unavailable shortcut. These reserve the measured size without a tap target. Compare positions across actions in [view tests](../view_test.go) and on both native profiles.

[Moving Figures](../figures_view.go) fits a [fixed-column grid](https://docs.fyne.io/container/grid/) in a square beside the cue panel. Use the actual silhouettes from [art.go](../art.go), not letters or font symbols. Only construct pieces that are safe to show in that phase. Check the artwork at both native scales: specify **both axes** in SVG scale transforms, and use filled paths for bold arrows. Reuse the rasterized library cover across menu actions; rendering it on every press causes noticeable input lag. Check option changes in the virtual pad trace as well as the screen.

Check the default and small [native profiles](visual-testing.md). On Android the [tap patch](../android/tap.patch) removes Fyne 2.8.3's −8 logical-unit offset before hit testing. Correcting coordinates inside a tap callback is too late if another widget already won. Test a visible row boundary and the footer on the handheld after driver changes.

Source: [Fyne standard layouts](https://docs.fyne.io/explore/layouts/).
