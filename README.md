# Memory Game

Memory Game is a collection of short working memory puzzles. Memorize the shapes or numbers on a board. Once they disappear, can you track the changes in your head and reconstruct the final board?

| Moving Figures | Updating Boxes |
| --- | --- |
| ![Moving Figures replay: the purple square moves up one cell while the circle and triangle stay put.](art/concepts/figures-replay.png) | ![Updating Boxes replay: the right box goes from 6 to 7 while the left stays at 4.](art/concepts/boxes-replay.png) |
| Remember where each shape starts. Each arrow moves just the pictured shape one cell. Place the shapes where they finish, then choose **Done**. | Remember each box’s digit. Add or subtract 1 only in the lit box. Enter the final digits and choose **Submit choices**. |

During play you see only the moves or ±1 updates. The **replays** above show what you can check after answering: where each shape landed or how each total changed.

## Start playing

Use **Up/Down** to pick a game and **A** to open it. Set the level with **Left/Right**. For a walkthrough, press **Select** (**F2**) and choose **Try example**.

Choose a mode with **Up/Down** and press **A** to start:

- **Practice** gives you one unscored board. Press **A** for each change.
- **Play** gives you ten boards at the same level. Study each for three seconds, then follow one change every 1.5 seconds. Take as long as you like to answer.

In Play, each correct shape or box earns one point. Results also count perfect boards. Replays never change your score.

[Levels, examples and answer entry](PLAYING.md) · [Research behind the games](research/README.md)

## Controls

| Controller | Desktop | Action |
| --- | --- | --- |
| D-pad | Arrows | Navigate, move a shape or compare answers. For boxes, Left/Right picks a box and Up/Down changes its digit. |
| A | A | Confirm, step forward or place a shape. In Boxes, advance to the next box or submit if all are filled. |
| B | B | Go back, undo a placement, revisit the previous box or resume from pause. |
| Start | F1 | Open the pause menu to resume, restart or leave. |
| Select | F2 | Open library help, or **How to play** from setup or results. |
| System Back | — | Pause active play and return control to Android. |

Touch and sound are optional. **End run** discards your score immediately. Scores aren’t saved when the app closes.

## Run locally

Install [Go and the desktop dependencies](agents/testing.md#desktop-setup), then run `go run .` from the repository root. For sound, use `go run -tags sound .` instead.

You can play with just a keyboard. The Anbernic RG477V is our main handheld test platform.

## How it works

Each game stores a starting board and a sequence of changes. [Moving Figures](figures.go) and [Updating Boxes](boxes.go) apply the first *n* changes to show a replay step, or all of them to check your answer.

The [catalog](catalog.go) connects each game to the [menus and session manager](board.go). Plain Go handles [cue timing](cues.go) and [scoring](recall.go). The [Fyne view](view.go) draws the current state without advancing the game.

[Architecture](agents/architecture.md) · [Add a game](agents/customizing.md) · [Tests](agents/testing.md) · [Playtests](playtests/README.md) · [Android builds and installation](.agents/skills/build-rg477v/SKILL.md)
