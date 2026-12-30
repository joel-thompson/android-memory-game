# Memory Game

Memory Game is a collection of short working memory puzzles. Memorize the shapes or numbers on a board. Once they disappear, can you track the changes in your head and reconstruct the final board?

| Moving Figures | Updating Boxes |
| --- | --- |
| ![Moving Figures replay: the purple square moves up one cell while the circle and triangle stay put.](art/concepts/figures-replay.png) | ![Updating Boxes replay: the right box goes from 6 to 7 while the left stays at 4.](art/concepts/boxes-replay.png) |
| Remember where each shape starts. Each arrow moves just the pictured shape one cell. Place the shapes where they finish, then choose **Done**. | Remember each box’s digit. Add or subtract 1 only in the lit box. Enter the final digits and choose **Submit choices**. |

The screenshots show the controller layout. During play you see only the moves or ±1 updates. The **replays** above show what you can check after answering: where each shape landed or how each total changed.

## Start playing

Pick a game with **Up/Down** and open it with **Enter** (controller **A**). Set the level with **Left/Right**. For a walkthrough, press **H** (controller **Select**) and choose **Try example**.

Choose a mode with **Up/Down** and confirm to start:

- **Practice** gives you one unscored board. Confirm each change at your own pace.
- **Play** gives you ten boards at the same level. Study each for three seconds, then follow one change every 1.5 seconds. Take as long as you like to answer.

In Play, each correct shape or box earns one point. Results also count perfect boards. Replays never change your score. Choose **Results** after board ten to save locally. Open **History** from setup or results to compare your last five games with the previous five at the same level.

[History and privacy](PLAYING.md#history-and-privacy) · [Levels, examples and answer entry](PLAYING.md) · [Research behind the games](research/README.md)

## Controls

| Controller | Desktop | Action |
| --- | --- | --- |
| D-pad | Arrows | Navigate, move a shape or compare answers. In History, Left/Right changes level and Up/Down browses results. For boxes, Left/Right picks a box and Up/Down changes its digit. |
| A | Enter / Space / A | Confirm, open result details, step forward or place a shape. In Boxes, advance or submit if all are filled. |
| — | 0–9 (including keypad) | Type a digit to fill a box and jump to the next blank. Confirm separately. |
| B | Backspace / B | Go back, undo a placement, revisit the previous box or resume from pause. |
| Start | P / F1 | Pause play. In History, ask to clear this game’s results. On save failure, retry from Results. |
| Select | H / F2 | Open library help, or **How to play** from setup or results. |
| — | Esc | Go back in menus, leave an example or replay, or pause and resume play. |
| System Back | — | Pause active play and return control to Android. |

Touch and sound are optional. **End run** discards only the current run, even during the final review. Saved results survive closing the app.

## Run locally

Install [Go and the desktop dependencies](agents/testing.md#desktop-setup), then run `go run .` from the repository root. For sound, use `go run -tags sound .` instead.

You can play with just a keyboard. The Anbernic RG477V is our main handheld test platform.

## How it works

Each game stores a starting board and a sequence of changes. [Moving Figures](figures.go) and [Updating Boxes](boxes.go) apply the first *n* changes to show a replay step, or all of them to check your answer.

The [catalog](catalog.go) connects each game to the [menus and session manager](board.go). Plain Go handles [cue timing](cues.go) and [scoring](recall.go). The [history store](history/store.go) keeps completed results. The [Fyne view](view.go) draws the current state without advancing the game.

[Architecture](agents/architecture.md) · [Add a game](agents/customizing.md) · [Tests](agents/testing.md) · [Playtests](playtests/README.md) · [Android builds and installation](.agents/skills/build-rg477v/SKILL.md)
