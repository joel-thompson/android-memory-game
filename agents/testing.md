# Desktop setup and testing

## Desktop setup

Install [Go](../go.mod) and the [Fyne desktop prerequisites](https://docs.fyne.io/started/quick/). On Debian, Ubuntu or Mint:

```sh
sudo apt install build-essential pkg-config libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev
```

For manual play, see [Run locally](../README.md#run-locally). The default build opens no audio device. With cgo and the sound tag, malgo plays a short tone when you place a shape or submit a set of numbers. Agents must launch only on the [private display](visual-testing.md).

## Automated and headless tests

Install [Task](https://taskfile.dev/docs/installation) for [lint](../Taskfile.yml), which runs vet and pinned Staticcheck. The analyzer needs Go 1.26+ (automatic toolchain selection works).

Run from the project root. Format changed Go with `gofmt`. After each logical Go change that builds run `task lint`, fix new findings and rerun. For a focused `-run`, use `-v` to confirm that tests actually ran.

```sh
task lint
go test -count=1 ./...
go test -race -count=1 ./...
GOFLAGS=-tags=virtualpad,sound task lint
go test -tags virtualpad,sound -count=1 ./...
/usr/bin/python3 -I scripts/test_ui.py -v
```

Without native GUI dependencies:

```sh
CGO_ENABLED=0 GOFLAGS=-tags=ci task lint
CGO_ENABLED=0 go test -tags ci,migrated_fynedo -count=1 ./...
```

The ci driver is for tests, never a desktop preview. The Python checks need the [Linux preview dependencies](visual-testing.md#linux-prerequisites) but no live display or audio server.

## Test the decision where it happens

- **Rules:** [board_test.go](../board_test.go) exercises the shell. [figures_test.go](../figures_test.go) and [boxes_test.go](../boxes_test.go) check generation, timing, answer entry, practice and scoring with explicit times. Test ignored actions as well as successful ones. Avoid sleeps for business rules.
- **Widgets:** use [Fyne's graphical testing helpers](https://docs.fyne.io/started/testing/) with `test.NewTempApp(t)` and `newView()`. Never run tests replacing the current app in parallel. Keep control references instead of indexing children. Use `test.Tap` for touch, not for controller holds. Check visible state as well as the model. See [view_test.go](../view_test.go) for shared screens and Moving Figures, and [boxes_view_test.go](../boxes_view_test.go) for hidden updates, digit entry and review.
- **History:** Exercise [journal recovery and locking](../history/store_test.go), [scored transitions and retries](../scores_test.go), [navigation](../history_view_test.go) and [trends and clearing](../progress_test.go). Use temporary journals and deliver worker callbacks explicitly. Run the race detector and the headless migrated-Fyne command above. For a native restart check, copy only the private session's test journal outside its temporary home before stopping, restore it to the same relative path in a fresh private session before opening History, and compare the displayed dates and counts. Never touch the player's files.
- **Audio:** [audio_test.go](../audio_test.go) drives in-memory buffers and a fake device without opening a real output. Verify exact silence, buffer independence, allocations, slow open, release without another callback, failure and recovery. Use the race detector for worker changes.
- **Harness:** [test_ui.py](../scripts/test_ui.py) checks rejected and interrupted actions, held keys, uncertain delivery, capture deadlines, replay compatibility, inspection, cleanup and named checkpoints. Also run an actual [private session](visual-testing.md), inspect the screens, compare a replay and verify shutdown. Offline tests are not evidence of a repaint or correct audio routing.

## Android integration

1. `go test -race ./android` checks decoded reports, merging, chord order and focus recovery. Check every emitted message, including silence. Direct F1 delivery alone cannot prove that a Start tap was recognized once.
2. `scripts/check-controller-keys` applies the patches in a disposable Fyne copy on Linux with cgo and X11/EGL/GLES development libraries. It checks the shipped mobile key constructor, stock and test-only extended mappings and the real activity owner with stand-in native handles. Also try `GOFLAGS=-race scripts/check-controller-keys`. Never edit the module cache.
3. Use the [playtests](../playtests/README.md) in both modes. The virtual pad bypasses NDK decoding and Fyne's mobile queue. Normal Android builds exclude the Linux socket.
4. For release changes, follow the [build skill](../.agents/skills/build-rg477v/SKILL.md) to build and verify an actual APK. Check changes against the [handheld checklist](../playtests/handheld.md) when authorized. The probes cannot prove physical delivery, activity scheduling, touch alignment or output ownership.
