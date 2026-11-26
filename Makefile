# Hollow Ward. Needs Go 1.27 and golangci-lint 2.15+ on PATH.
# gd (the graphics.gd build tool) is pinned by go.mod and runs via `go tool`;
# it fetches Godot 4.7 itself on first use.

GO   ?= go
GD   ?= $(GO) tool gd
GOLANGCI ?= golangci-lint

.PHONY: check vet lint test fuzz smoke smoke-full shots spikes spikes-window balance balance-same run editor build build-linux build-macos build-windows clean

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
smoke-full:
	$(GD) run --headless -- --autoplay-full

## shots: play the smoke script in a real window on a virtual display and save
## a PNG of every screen (Linux, needs xvfb).
SHOTS ?= /tmp/hollow-ward-shots
shots:
	mkdir -p $(SHOTS)
	xvfb-run -a -s "-screen 0 1280x720x24" $(GD) run -- --autoplay --shots=$(SHOTS)

## spikes: the UI rebuild's engine spike (game/spike.go), headless: a tween,
## a synthetic mouse click that lands by hit-testing, and drag and drop.
spikes:
	$(GD) run --headless -- --spike

## spikes-window: the same in a real window at two sizes, where it also reads
## back a pixel drawn by a Go-defined control (Linux, needs xvfb).
spikes-window:
	mkdir -p $(SHOTS)
	xvfb-run -a -s "-screen 0 1280x720x24" $(GD) run --resolution 1280x720 -- --spike --screenshot=$(SHOTS)/spike-1280x720.png
	xvfb-run -a -s "-screen 0 1920x1080x24" $(GD) run --resolution 1920x1080 -- --spike --screenshot=$(SHOTS)/spike-1920x1080.png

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
