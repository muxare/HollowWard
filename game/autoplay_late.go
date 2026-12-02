package game

import (
	"fmt"
	"path/filepath"

	"hollowward/game/model"
	"hollowward/internal/content"
	"hollowward/internal/policy"
	"hollowward/internal/sim"
)

// Late-tenure pictures for `make shots`. The smoke script only ever sees the
// first night, so three states a first night cannot show are reached by
// playing seeded tenures forward with a scripted warden, in the sim alone,
// until each state turns up. The game then loads that state, as it would a
// save, and the screen is photographed. Nothing here edits a state by hand.

type lateShot struct {
	name string
	find func() (*sim.Game, string)
}

func open(s *sim.State) int {
	n := 0
	for _, h := range s.Hollows {
		if h != nil {
			n++
		}
	}
	return n
}

// neglect plays a day without lifting a finger: answer the card for free,
// post nobody, end the day.
func neglect(g *sim.Game) error {
	s := &g.State
	if s.Card != nil && !s.Card.Resolved {
		for i, ch := range content.EventCards[s.Card.Card].Choices {
			if ch.Cost.IsZero() {
				_, err := g.Do(sim.ResolveEvent(i))
				return err
			}
		}
	}
	_, err := g.Do(sim.EndDay())
	return err
}

// threeHollows: a warden who never sends anyone. By the third dusk three
// hollows are open.
func threeHollows() (*sim.Game, string) {
	for seed := uint64(1); seed <= 60; seed++ {
		g, err := sim.NewGame(seed)
		for steps := 0; err == nil && steps < 200 && g.State.Phase != sim.PhaseOver; steps++ {
			s := &g.State
			switch {
			case s.Phase == sim.PhaseDusk && open(s) >= 3:
				return g, fmt.Sprintf("seed %d, night %d, %d hollows open", seed, s.Day, open(s))
			case s.Phase == sim.PhaseDusk:
				_, err = g.Do(sim.StayHome())
			default:
				err = neglect(g)
			}
		}
	}
	return nil, "no seed gives three open hollows"
}

// fight plays tenures with the scripted wardens until a party stands in the
// first round of a fight that suits, and returns the one with the most
// enemies. With boss it wants a boss in the room; without, it wants none.
func fight(boss bool, want int) (*sim.Game, string) {
	var best *sim.Game
	most, note := 0, "no such fight found"
	scripted := func(p policy.Policy) func(*sim.Game) error {
		return func(g *sim.Game) error {
			_, err := g.Do(p.Next(&g.State))
			return err
		}
	}
	// A third warden lets the city rot for three days, then sends four in and
	// has them fight their way down: deep neglect breeds the fullest rooms.
	rot := func(g *sim.Game) error {
		s := &g.State
		var err error
		switch s.Phase {
		case sim.PhaseDay:
			return neglect(g)
		case sim.PhaseDusk:
			target, night := content.NoDistrict, 1<<30
			for d, h := range s.Hollows {
				if h != nil && h.Night < night {
					target, night = content.DistrictID(d), h.Night
				}
			}
			var party []int
			for i := range s.Citizens {
				if s.Citizens[i].Alive && len(party) < content.T.MaxParty {
					party = append(party, i)
				}
			}
			if s.Day < 3 || !target.Valid() || len(party) == 0 {
				_, err = g.Do(sim.StayHome())
			} else {
				_, err = g.Do(sim.SendParty(target, party...))
			}
		case sim.PhaseNight:
			r := &s.Hollows[s.Expedition.District].Rooms[s.Expedition.Room]
			switch {
			case s.Expedition.Fight != nil:
				for i := range r.Enemies {
					if r.Enemies[i].HP > 0 {
						_, err = g.Do(sim.Act(sim.ActAttack, i))
						break
					}
				}
			case len(r.Exits) > 0:
				_, err = g.Do(sim.Advance(r.Exits[len(r.Exits)-1]))
			default:
				_, err = g.Do(sim.GoHome())
			}
		}
		return err
	}
	for seed := uint64(1); seed <= 120 && most < want; seed++ {
		for _, warden := range []func(*sim.Game) error{scripted(policy.RepairWorst{}), scripted(policy.Farm{Field: content.Market}), rot} {
			g, err := sim.NewGame(seed)
			for steps := 0; err == nil && steps < 4000 && g.State.Phase != sim.PhaseOver && most < want; steps++ {
				s := &g.State
				if s.Phase == sim.PhaseNight && s.Expedition.Fight != nil && s.Expedition.Fight.Round == 1 {
					r := &s.Hollows[s.Expedition.District].Rooms[s.Expedition.Room]
					has := false
					for i := range r.Enemies {
						has = has || r.Enemies[i].Boss
					}
					if has == boss && len(r.Enemies) > most {
						best, most = &sim.Game{State: s.Clone(), Log: append([]sim.Event(nil), g.Log...)}, len(r.Enemies)
						note = fmt.Sprintf("seed %d, night %d, %d enemies", seed, s.Day, most)
						if boss {
							note += ", one of them the boss"
						}
					}
				}
				err = warden(g)
			}
		}
	}
	return best, note
}

// The brief asks for a four-enemy fight with a boss. The rules cannot make
// one: a boss has at most two escorts. And rooms of four ordinary enemies
// need a district starved further than any of these wardens lives to see. So
// two pictures are taken instead: the fullest boss fight and the fullest
// fight of any kind that 120 seeds and three wardens turn up.
func bossFight() (*sim.Game, string) { return fight(true, 1+content.T.BossEscortMax) }

func fourEnemies() (*sim.Game, string) { return fight(false, content.T.MaxEnemiesPerRoom) }

// scarredCity: a warden who posts nobody and sends two citizens a night into
// whatever opened last, to fight until they fall. Before long the city has
// its dead, its scarred and two districts turned.
func scarredCity() (*sim.Game, string) {
	for seed := uint64(1); seed <= 400; seed++ {
		g, err := sim.NewGame(seed)
		for steps := 0; err == nil && steps < 600 && g.State.Phase != sim.PhaseOver; steps++ {
			s := &g.State
			switch s.Phase {
			case sim.PhaseDay:
				dead, scarred := 0, 0
				for i := range s.Citizens {
					switch c := &s.Citizens[i]; {
					case !c.Alive:
						dead++
					case len(c.Scars) > 0:
						scarred++
					}
				}
				if open(s) == 2 && dead >= 1 && scarred >= 1 && (s.Card == nil || !s.Card.Resolved) {
					return g, fmt.Sprintf("seed %d, day %d, %d dead, %d scarred, 2 districts turned", seed, s.Day, dead, scarred)
				}
				err = neglect(g)
			case sim.PhaseDusk:
				target, night := content.NoDistrict, -1
				for d, h := range s.Hollows {
					if h != nil && h.Night > night {
						target, night = content.DistrictID(d), h.Night
					}
				}
				var party []int
				for i := range s.Citizens {
					if s.Citizens[i].Alive && len(party) < 2 {
						party = append(party, i)
					}
				}
				if !target.Valid() || len(party) == 0 {
					_, err = g.Do(sim.StayHome())
				} else {
					_, err = g.Do(sim.SendParty(target, party...))
				}
			case sim.PhaseNight:
				r := &s.Hollows[s.Expedition.District].Rooms[s.Expedition.Room]
				switch {
				case s.Expedition.Fight != nil:
					for i := range r.Enemies {
						if r.Enemies[i].HP > 0 {
							_, err = g.Do(sim.Act(sim.ActAttack, i))
							break
						}
					}
				case len(r.Exits) > 0:
					_, err = g.Do(sim.Advance(r.Exits[0]))
				default:
					_, err = g.Do(sim.GoHome())
				}
			}
		}
	}
	return nil, "no seed gives a city with its dead, its scarred and two districts turned"
}

var lateShots = []lateShot{
	{"late-dusk-three-hollows", threeHollows},
	{"late-boss-fight", bossFight},
	{"late-fullest-fight", fourEnemies},
	{"late-city-dead-scarred-two-turned", scarredCity},
}

// late takes the late-tenure pictures, one state at a time.
func (p *autoplay) late() {
	a := p.app
	if p.lateWait > 0 {
		p.lateWait--
		if p.lateWait == 0 {
			shot := lateShots[p.lateAt]
			if err := a.snap(filepath.Join(a.opts.shots, shot.name+".png")); err != nil {
				p.fail("screenshot: %v", err)
				return
			}
			p.lateAt++
		}
		return
	}
	if p.lateAt >= len(lateShots) {
		p.done = true
		a.quit(0)
		return
	}
	shot := lateShots[p.lateAt]
	g, note := shot.find()
	if g == nil {
		p.fail("%s: %s", shot.name, note)
		return
	}
	fmt.Printf("autoplay: %s: %s\n", shot.name, note)
	a.game, a.report, a.recent, a.message = g, nil, nil, ""
	a.ledger = a.ledger.Record(g.Log) // what this warden would have learned by now
	a.ch = model.NewChoices().After(&g.State, nil)
	a.ch.Read = model.AllRead() // these pictures are of the screens, not of the notes
	for d := range g.State.Districts {
		if g.State.Districts[d].Turned && g.State.Phase == sim.PhaseDay {
			a.ch.Selected = content.DistrictID(d)
		}
	}
	a.dirty = true
	p.lateWait = 6
}
