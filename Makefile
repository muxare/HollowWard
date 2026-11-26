# Hollow Ward. Needs Go 1.27 and golangci-lint 2.15+ on PATH.
# gd (the graphics.gd build tool) is pinned by go.mod and runs via `go tool`;
# it fetches Godot 4.7 itself on first use.

GO   ?= go
GD   ?= $(GO) tool gd
GOLANGCI ?= golangci-lint
SHELL := /bin/bash

.PHONY: check vet lint test fuzz smoke smoke-full smoke-mouse shots swatch balance balance-same run editor build build-linux build-macos build-windows clean

## check: vet, lint and race tests. Must pass before every commit.
check: vet lint test

vet:
	$(GO) vet ./...

lint:
	$(GOLANGCI) run ./...

test:
	$(GO) test -race ./...

## fuzz: run the hollow generator fuzz test for a while (from M2).
fuzz:
	$(GO) test ./internal/sim/... -run '^$$' -fuzz FuzzGenerateHollow -fuzztime 60s

## smoke: start the game headless and autoplay through the real UI path.
smoke:
	$(GD) run --headless -- --autoplay

## smoke-full: the careful warden plays a whole tenure through the UI's buttons.
SEEDS ?= 20261126 1 2 3 4 5 6 7 8
smoke-full:
	@for seed in $(SEEDS); do \
		echo "seed $$seed"; \
		$(GD) run --headless -- --autoplay-full --seed=$$seed 2>&1 | grep -E "^(autoplay|verify):|FAIL" ; \
		test $${PIPESTATUS[0]} -eq 0 || exit 1; \
	done

## smoke-mouse: the smoke script again, but every press is a synthetic mouse
## click at the control that carries the action, found by the engine's own
## hit test. Fails if a click lands on nothing or on the wrong control.
smoke-mouse:
	$(GD) run --headless -- --autoplay-mouse

## shots: play the smoke script in a real window on a virtual display and save
## a PNG of every screen, then of four late-tenure states, at four window
## sizes (Linux, needs xvfb). Look at them.
SHOTS ?= /tmp/hollow-ward-shots
shots:
	mkdir -p $(SHOTS)
	@for size in 1280x720 1600x900 1920x1080 1440x900; do \
		mkdir -p $(SHOTS)/$$size; \
		xvfb-run -a -s "-screen 0 $${size}x24" $(GD) run --resolution $$size -- --autoplay --shots=$(SHOTS)/$$size 2>&1 | grep -E "^(autoplay|verify):|FAIL"; \
		test $${PIPESTATUS[0]} -eq 0 || exit 1; \
	done

## swatch: a picture of the design system: every colour, icon and widget.
swatch:
	mkdir -p $(SHOTS)
	xvfb-run -a -s "-screen 0 1280x720x24" $(GD) run --resolution 1280x720 -- --swatch --screenshot=$(SHOTS)/swatch.png

## balance: 1,000 tenures per scripted policy. Fails unless the targets are met.
balance:
	$(GO) run ./cmd/balance -n 1000 -check

## balance-same: the UI work must not change a rule. This fails unless
## `make balance` prints exactly what it printed on main before that work began.
balance-same:
	$(GO) run ./cmd/balance -n 1000 -check | diff - cmd/balance/testdata/balance-main.txt

## run: play in a window.  editor: open the Godot editor on graphics/.
run:
	$(GD) run

editor:
	$(GD)

## build: desktop builds into releases/. gd fetches Godot's export templates
## and, for macOS and Windows, the zig compiler.
build: build-linux build-macos build-windows

# `go tool` would cross-compile gd itself if GOOS were set for it, so gd is
# built for this machine first and then told the target.
build-linux:
	GOOS=linux "$$($(GO) tool -n gd)" build

build-macos:
	GOOS=macos "$$($(GO) tool -n gd)" build

build-windows:
	GOOS=windows "$$($(GO) tool -n gd)" build

clean:
	rm -rf releases graphics/.godot graphics/*.so graphics/*.dll graphics/*.dylib
