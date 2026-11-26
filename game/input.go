package game

import (
	"graphics.gd/classdb/Input"
	"graphics.gd/classdb/InputEvent"
	"graphics.gd/classdb/InputEventKey"
	"graphics.gd/variant/Object"

	"hollowward/internal/content"
)

// Keyboard shortcuts. A key never does anything of its own: it presses the
// action it stands for, through App.press, exactly as a click would. Which
// action a key stands for is whatever is on screen with that key: an action
// names its key, its tooltip shows it, and drawing it binds it.

type keyRef struct {
	id     string
	region string
}

// bindKey makes a key press an action for as long as its region stands.
func (a *App) bindKey(key, id string) {
	if !a.dry {
		a.keys[key] = keyRef{id: id, region: a.building}
	}
}

var keyNames = map[Input.Key]string{
	Input.KeyE: "E", Input.KeyL: "L", Input.KeySpace: "Space", Input.KeyEscape: "Esc",
	Input.Key1: "1", Input.Key2: "2", Input.Key3: "3",
}

// UnhandledKeyInput is the engine's call for a key no control took.
func (a *App) UnhandledKeyInput(event InputEvent.Instance) {
	key, ok := Object.As[InputEventKey.Instance](event)
	if !ok || !event.IsPressed() || event.IsEcho() {
		return
	}
	a.key(key.Keycode(), key.AsInputEventWithModifiers().ShiftPressed())
}

// key acts on a shortcut. It reports whether the key did anything.
func (a *App) key(code Input.Key, shift bool) bool {
	switch code {
	case Input.KeyTab: // Tab and Shift-Tab cycle the districts
		if a.screen != "city" {
			return false
		}
		step := 1
		if shift {
			step = int(content.NumDistricts) - 1
		}
		next := content.DistrictID((int(a.ch.Selected) + step) % int(content.NumDistricts))
		return a.press("select:" + next.Slug())
	case Input.KeyLeft, Input.KeyUp:
		return a.screen == "combat" && a.aimID != "" && a.press("aim:-1")
	case Input.KeyRight, Input.KeyDown:
		return a.screen == "combat" && a.aimID != "" && a.press("aim:+1")
	case Input.KeySpace:
		if a.aimID != "" { // an action is armed: Space confirms the target
			return a.press(a.aimID)
		}
	case Input.KeyEscape:
		if ref, ok := a.keys["Esc"]; ok {
			return a.press(ref.id)
		}
		return a.press("disarm") // nothing to close: let go of whatever is armed
	}
	name, ok := keyNames[code]
	if !ok {
		return false
	}
	if ref, ok := a.keys[name]; ok {
		return a.press(ref.id)
	}
	return false
}
