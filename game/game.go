// Package game is the Godot presentation of Hollow Ward. It renders sim state
// and sends commands; it never mutates state. It is the only package that may
// import graphics.gd.
//
// The whole UI is rebuilt from the state after every command. Every button
// has an action id; pressing the button and pressing the id (which is what
// autoplay does) run the same code.
package game

import (
	"strconv"
	"strings"

	"graphics.gd/classdb"
	"graphics.gd/classdb/OS"
	"graphics.gd/classdb/SceneTree"
	"graphics.gd/startup"
)

// Main registers the Go-defined classes, builds the scene and runs the engine
// until it shuts down.
func Main() {
	classdb.Register[App]()
	classdb.Register[Canvas]()
	classdb.Register[Spike]()
	classdb.Register[spikeCanvas]()
	classdb.Register[spikeToken]()
	classdb.Register[spikeDrop]()
	startup.LoadingScene()
	opts := parseOptions(OS.GetCmdlineUserArgs())
	if opts.spike {
		SceneTree.Add(&Spike{opts: opts})
	} else {
		SceneTree.Add(&App{opts: opts})
	}
	startup.Scene()
}

// options are the user arguments, the ones after "--" on the engine's command
// line (gd run -- --autoplay).
type options struct {
	autoplay   bool   // play a scripted session through the UI, then quit
	fail       bool   // autoplay reports a failure (proves the exit code path)
	full       bool   // autoplay plays a whole tenure through the buttons
	mouse      bool   // autoplay presses by moving and clicking a synthetic mouse
	spike      bool   // run the U0 engine spike instead of the game (spike.go)
	swatch     bool   // show the design system on one page (swatch.go)
	screenshot string // save the first screen to this PNG, then quit
	shots      string // autoplay saves a PNG of each screen into this folder
	seed       uint64 // seed for new tenures (0: from the clock)
}

func parseOptions(args []string) options {
	var o options
	for _, arg := range args {
		switch {
		case arg == "--autoplay":
			o.autoplay = true
		case arg == "--autoplay-fail":
			o.autoplay, o.fail = true, true
		case arg == "--autoplay-full":
			o.autoplay, o.full = true, true
		case arg == "--autoplay-mouse":
			o.autoplay, o.mouse = true, true
		case arg == "--swatch":
			o.swatch = true
		case arg == "--spike":
			o.spike = true
		case strings.HasPrefix(arg, "--screenshot="):
			o.screenshot = strings.TrimPrefix(arg, "--screenshot=")
		case strings.HasPrefix(arg, "--shots="):
			o.shots = strings.TrimPrefix(arg, "--shots=")
		case strings.HasPrefix(arg, "--seed="):
			if v, err := strconv.ParseUint(strings.TrimPrefix(arg, "--seed="), 10, 64); err == nil {
				o.seed = v
			}
		}
	}
	return o
}
