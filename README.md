# Hollow Ward

A dark fantasy management game with roguelike expeditions. By day you run a walled city with too few stewards. At dusk the most neglected district becomes a dungeon built from what it lacked.

Written in Go on the Godot engine, joined by [graphics.gd](https://github.com/quaadgras/graphics.gd). This repository is the playable vertical slice. Status: see `PROGRESS.md`.

## You need

- Go 1.27
- golangci-lint 2.15 or newer
- A C compiler (cgo)

`gd`, the graphics.gd build tool, is pinned in `go.mod` and runs as `go tool gd`. It downloads Godot 4.7 on first use.

## Commands

| Command | What it does |
| --- | --- |
| `make check` | `go vet`, lint and race tests. Must pass before every commit. |
| `make run` | Play in a window. |
| `make editor` | Open the Godot editor on `graphics/`. |
| `make smoke` | Start headless and autoplay one day and one night through the UI's own actions. |
| `make smoke-mouse` | The same, but every press is a synthetic mouse click or drag, checked against the engine's hit test. |
| `make smoke-full` | Autoplay a whole tenure through the UI's actions, on nine seeds. |
| `make shots` | Save a PNG of every screen and of four late-tenure states, at four window sizes (Linux, needs xvfb). |
| `make swatch` | Save a picture of the design system: every colour, icon and widget. |
| `make balance` | 1,000 tenures per scripted policy, with the balance targets. |
| `make balance-same` | Fail unless `make balance` prints what it printed before the UI rebuild. |
| `go run ./cmd/simcli play -policy farm -nights 0` | Play a whole tenure in the terminal. |
| `go run ./cmd/simcli generate -seed 7` | Print a hollow as text. |
| `make build` | Desktop builds into `releases/` (`build-linux`, `build-macos`, `build-windows`). |

## Playing

`make run`. Twenty nights. By day, drag your three stewards onto the districts that are slipping (or click a steward, then a district), answer the event, issue a decree if you can pay for it, and end the day. The Tonight panel says what dusk will do if the day ended now. At dusk the most neglected district turns, if its Neglect is 40 or more. Send up to four citizens in, or leave it open and let it feed the Dreamer. Notes in the old warden's hand turn up as each rule first matters; they are kept in the Ledger, under Notes. Click anything to see why it exists. Keys: E ends the day, 1 to 3 pick a steward or a combat action, Tab cycles districts, Space is the primary action, L opens the Ledger, Esc closes or lets go.

## Layout

```
main.go              entry point; hands over to game/
cmd/simcli/          headless play and generation from a seed and a policy
cmd/balance/         balance harness
internal/sim/        pure, deterministic game rules
internal/content/    districts, enemies, abilities, events and text as Go data
internal/content/tuning.go   every number
internal/policy/     scripted players
game/                the Godot presentation; the only package that imports graphics.gd
game/model/          view models: what each screen shows, as plain Go data
graphics/            Godot project and assets, managed by gd
```

## Documents

`DESIGN.md` the design. `UI_DESIGN.md` the plan for the screens. `PLAN.md` tasks per milestone. `QUESTIONS.md` open questions. `DECISIONS.md` choices made where the spec was silent. `IDEAS.md` out-of-scope ideas. `PROGRESS.md` done, next, known issues.
