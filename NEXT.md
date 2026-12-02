# Next

Last updated: 2026-12-02.

## Waiting on Mikael

1. **Review and merge the two open pull requests.** [#1](https://github.com/muxare/HollowWard/pull/1) merges `ui` into `main`. It holds U0 to U6 and the old warden's notes. `UI_DESIGN.md` is the plan it followed, `PROGRESS.md` (under "The UI rebuild: definition of done") says what is proven and what is not, and `DECISIONS.md` D84 to D126 record where the build departs from the plan. [#2](https://github.com/muxare/HollowWard/pull/2) is the `cmd/balance` core/shell refactor, stacked on `ui`. Merge #1 first, then retarget #2 to `main` and merge it.
2. **Play one tenure by hand.** Nobody has played this build. `PROGRESS.md`, under "What a first hand playtest should look for", lists eleven things to watch, in order of importance. The forecast, the map's legibility and steward dragging matter most. Note how long a tenure takes, because the 65 to 89 minute estimate is from the old screens.

## Ready to pick up

3. **Fix the smaller known issues from the UI rebuild.** These are listed in `PROGRESS.md` under "Known issues in the UI rebuild". The most useful two are a highlight on the district under a dragged steward, and extending `make smoke-mouse` beyond the first night. The playtest in step 2 may reorder this list, so it is best done after that.
