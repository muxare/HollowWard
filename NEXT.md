# Next

Last updated: 2026-12-02.

## Waiting on Mikael

1. **Review and merge the UI rebuild.** The `ui` branch holds U0 to U6 and the old warden's notes, and it has not been pushed or opened as a pull request. `UI_DESIGN.md` is the plan it followed. `PROGRESS.md`, under "The UI rebuild: definition of done", says what is proven and what is not. `DECISIONS.md` D84 to D126 record where the build departs from the plan. `refactor/balance-run` branches from `ui` and goes in after it or together with it. It splits `run` in `cmd/balance/main.go` into a pure core and a thin I/O shell, and it does not change the output.
2. **Play one tenure by hand.** Nobody has played this build. `PROGRESS.md`, under "What a first hand playtest should look for", lists eleven things to watch, in order of importance. The forecast, the map's legibility and steward dragging matter most. Note how long a tenure takes, because the 65 to 89 minute estimate is from the old screens.

## Ready to pick up

3. **Fix the smaller known issues from the UI rebuild.** These are listed in `PROGRESS.md` under "Known issues in the UI rebuild". The most useful two are a highlight on the district under a dragged steward, and extending `make smoke-mouse` beyond the first night. The playtest in step 2 may reorder this list, so it is best done after that.
