package model

import (
	"fmt"
	"strings"

	"hollowward/internal/content"
	"hollowward/internal/sim"
)

// Action is anything on screen that can be pressed: a button, a region of the
// map, a card. Its ID names it for clicks, keys, drops and autoplay alike.
type Action struct {
	ID      string
	Label   string
	Hint    string            // one line for the tooltip
	Key     string            // the shortcut, shown in the tooltip
	Enabled bool              // the rules accept its command now
	Reason  string            // the rule's own words when they do not
	On      bool              // the current choice among several
	Cost    content.Cost      // shown as icons
	Mats    content.Materials // shown as icons
	Cmd     *sim.Command      // the command it sends; nil for a view choice
}

// Tip is the action's hover text: the hint, or the reason it is refused, and
// its key.
func (a Action) Tip() string {
	s := a.Hint
	if !a.Enabled && a.Reason != "" {
		s = a.Reason
	}
	if a.Key != "" {
		if s != "" {
			s += "\n"
		}
		s += "Key: " + a.Key
	}
	return s
}

// Choice is an action that changes what the player is looking at, never the
// game. It is always enabled.
func Choice(id, label, hint string) Action {
	return Action{ID: id, Label: label, Hint: hint, Enabled: true}
}

// Offer makes the action that sends a command. It is enabled only if the
// rules accept the command now: it asks them, by applying the command to a
// copy of the state. A refused command keeps the rule's reason.
func Offer(s *sim.State, label, hint string, c sim.Command) Action {
	a := Action{ID: ActionID(c), Label: label, Hint: hint, Cmd: &c}
	if s == nil {
		a.Reason = "No tenure."
		return a
	}
	if _, _, err := sim.Apply(*s, c); err != nil {
		a.Reason = Capital(err.Error()) + "."
		return a
	}
	a.Enabled = true
	return a
}

// ActionID names the UI action for a command: the id of the control that
// sends it.
func ActionID(c sim.Command) string {
	switch c.Kind {
	case sim.CmdAssignSteward:
		return fmt.Sprintf("assign:%d:%s:%d:%d", c.Steward, c.District.Slug(), c.Need, c.Building)
	case sim.CmdRecallSteward:
		return fmt.Sprintf("recall:%d", c.Steward)
	case sim.CmdIssueDecree:
		if content.Decrees[c.Decree].Targeted {
			return fmt.Sprintf("decree:%s:%s", content.Decrees[c.Decree].Slug, c.District.Slug())
		}
		return "decree:" + content.Decrees[c.Decree].Slug
	case sim.CmdResolveEvent:
		return fmt.Sprintf("choice:%d", c.Choice)
	case sim.CmdBuyUpgrade:
		if content.Upgrades[c.Upgrade].Building {
			return fmt.Sprintf("upgrade:%s:%s:%d", content.Upgrades[c.Upgrade].Slug, c.District.Slug(), c.Building)
		}
		return "upgrade:" + content.Upgrades[c.Upgrade].Slug
	case sim.CmdAdvance:
		return fmt.Sprintf("advance:%d", c.Room)
	case sim.CmdAct:
		return fmt.Sprintf("act:%s:%d", c.Action, c.Target)
	}
	return string(c.Kind) // end-day, stay-home, go-home, send-party
}

// Capital upper-cases the first letter.
func Capital(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// Tenths prints a value kept in tenths of a point: 235 is "23.5".
func Tenths(v int) string { return fmt.Sprintf("%d.%d", v/10, v%10) }

// DistrictBySlug finds a district by its slug.
func DistrictBySlug(slug string) content.DistrictID {
	for d := content.DistrictID(0); d < content.NumDistricts; d++ {
		if d.Slug() == slug {
			return d
		}
	}
	return content.NoDistrict
}

// Level is how things stand: good, worth watching, or dangerous. It is always
// shown with a number, an icon or a word beside the colour.
type Level int

// The levels.
const (
	Good Level = iota
	Warn
	Danger
)

// NeglectLevel grades a district's Neglect against the point where it can turn.
func NeglectLevel(n int) Level {
	switch {
	case n >= content.T.TurnThreshold:
		return Danger
	case n >= content.T.TurnThreshold-10:
		return Warn
	}
	return Good
}

// NeedLevel grades a need against the point below which it breeds enemies.
func NeedLevel(v int) Level {
	switch {
	case v < content.T.EnemyNeedBelow:
		return Danger
	case v < content.T.EnemyNeedBelow+15:
		return Warn
	}
	return Good
}
