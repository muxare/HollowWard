// Command balance runs many tenures per scripted policy in parallel and prints
// the win rate, mean nights survived and how often each district turned.
//
//	balance [-n 1000] [-seed 1] [-policy all] [-workers N] [-check]
//
// With -check it exits non-zero unless the balance targets are met.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"

	"hollowward/internal/content"
	"hollowward/internal/policy"
	"hollowward/internal/sim"
)

func main() {
	ok, err := run(os.Args[1:], os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "balance:", err)
		os.Exit(2)
	}
	if !ok {
		os.Exit(1)
	}
}

// result is one tenure, summed up.
type result struct {
	outcome sim.Outcome
	nights  int
	dreamer int
	dead    int
	turned  [content.NumDistricts]int
	cleared int
	mats    content.Materials
	choices decisions
	err     error
}

// decisions counts what a player has to decide in a tenure, for the estimate
// of playing time.
type decisions struct {
	days, cards, decrees, upgrades, parties, rooms, actions int
}

// Seconds a new player might spend on each kind of decision. These are
// assumptions for an estimate, not rules of the game.
const (
	secDay     = 45 // reading the city and placing three stewards
	secCard    = 15
	secDecree  = 10
	secUpgrade = 10
	secDusk    = 25 // reading the dusk screen, every night
	secParty   = 20 // choosing who goes in
	secRoom    = 8  // go deeper or go home
	secAction  = 7  // one citizen's turn in a fight
	secReport  = 20 // the after-action report, every night
)

func (d decisions) minutes() float64 {
	sec := d.days*(secDay+secDusk+secReport) + d.cards*secCard + d.decrees*secDecree + d.upgrades*secUpgrade +
		d.parties*secParty + d.rooms*secRoom + d.actions*secAction
	return float64(sec) / 60
}

// tally is every tenure of one policy.
type tally struct {
	name    string
	n       int
	wins    int
	lid     int
	nobody  int
	nights  int
	dreamer int
	dead    int
	turned  [content.NumDistricts]int
	cleared int
	mats    content.Materials
	full    int     // tenures that ran all the nights
	minutes float64 // estimated playing time of those, summed
	actions int     // combat actions in those, summed
}

func (t *tally) winRate() float64 { return 100 * float64(t.wins) / float64(max(t.n, 1)) }

// tenure plays one tenure. It owns its state: nothing is shared with any
// other goroutine.
func tenure(name string, seed uint64) result {
	var r result
	p, err := policy.New(name, seed)
	if err != nil {
		r.err = err
		return r
	}
	s, events, err := sim.Apply(sim.State{}, sim.NewTenure(seed))
	if err != nil {
		r.err = err
		return r
	}
	s, more, err := policy.Play(s, p, nil)
	if err != nil {
		r.err = err
		return r
	}
	for _, e := range append(events, more...) {
		switch e.Kind {
		case sim.EvTurned:
			r.turned[e.District]++
		case sim.EvHeartCleared:
			r.cleared++
		case sim.EvDayEnded:
			r.choices.days++
		case sim.EvCardResolved:
			r.choices.cards++
		case sim.EvDecreeIssued:
			r.choices.decrees++
		case sim.EvUpgradeBought:
			r.choices.upgrades++
		case sim.EvPartySent:
			r.choices.parties++
		case sim.EvRoomEntered:
			r.choices.rooms++
		case sim.EvCitizenActed:
			r.choices.actions++
		}
	}
	r.outcome, r.nights, r.dreamer = s.Outcome, s.Nights, s.Dreamer
	r.dead = len(s.Citizens) - s.Living()
	r.mats = s.Materials
	return r
}

func run(args []string, out io.Writer) (bool, error) {
	fs := flag.NewFlagSet("balance", flag.ContinueOnError)
	n := fs.Int("n", 1000, "tenures per policy")
	seed := fs.Uint64("seed", 1, "first seed; tenure i uses seed+i")
	which := fs.String("policy", "all", "policy to run, or all")
	workers := fs.Int("workers", runtime.NumCPU(), "tenures to run at once")
	check := fs.Bool("check", false, "exit non-zero unless the balance targets are met")
	if err := fs.Parse(args); err != nil {
		return false, err
	}
	names, err := selectPolicies(*which)
	if err != nil {
		return false, err
	}

	tallies := map[string]*tally{}
	for _, name := range names {
		t, err := summarize(name, play(name, *n, *seed, *workers))
		if err != nil {
			return false, err
		}
		tallies[name] = &t
	}

	v := judge(tallies, *check)
	io.WriteString(out, report(names, tallies, *n, *seed)+v.String())
	return v.ok, v.err
}

// selectPolicies turns the -policy flag into the policies to run: every one
// for "all", else the one named, which must exist.
func selectPolicies(which string) ([]string, error) {
	if which == "all" {
		return policy.Names(), nil
	}
	if slices.Contains(policy.Names(), which) {
		return []string{which}, nil
	}
	return nil, fmt.Errorf("no policy called %q (have %v)", which, policy.Names())
}

// play runs tenures seed to seed+n-1 of one policy on the given number of
// goroutines. results[i] is the tenure with seed+i, whatever the worker count.
func play(name string, n int, seed uint64, workers int) []result {
	results := make([]result, n)
	var wg sync.WaitGroup
	jobs := make(chan int)
	for w := 0; w < max(workers, 1); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				results[i] = tenure(name, seed+uint64(i)) // each index is written by one goroutine only
			}
		}()
	}
	for i := 0; i < n; i++ {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return results
}

// summarize folds the tenures of one policy into a tally. It returns the
// first tenure's error, in seed order, if any failed.
func summarize(name string, results []result) (tally, error) {
	t := tally{name: name, n: len(results)}
	for _, r := range results {
		if r.err != nil {
			return tally{}, r.err
		}
		switch r.outcome {
		case sim.Won:
			t.wins++
		case sim.LostLid:
			t.lid++
		case sim.LostNoParty:
			t.nobody++
		}
		t.nights += r.nights
		t.dreamer += r.dreamer
		t.dead += r.dead
		t.cleared += r.cleared
		for d := range r.turned {
			t.turned[d] += r.turned[d]
		}
		for f := range r.mats {
			t.mats[f] += r.mats[f]
		}
		if r.outcome == sim.Won {
			t.full++
			t.minutes += r.choices.minutes()
			t.actions += r.choices.actions
		}
	}
	return t, nil
}

// report renders the four tables, without the targets, as text.
func report(names []string, tallies map[string]*tally, n int, seed uint64) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d tenures per policy, seeds %d to %d, %d nights each\n\n", n, seed, seed+uint64(n)-1, content.T.Nights)
	fmt.Fprintf(&b, "%-13s %6s %7s %8s %8s %6s %8s\n", "policy", "wins", "nights", "lid", "nobody", "dead", "dreamer")
	for _, name := range names {
		t := tallies[name]
		fn := float64(t.n)
		fmt.Fprintf(&b, "%-13s %5.1f%% %7.2f %7.1f%% %7.1f%% %6.2f %8.1f\n", t.name, t.winRate(), float64(t.nights)/fn,
			100*float64(t.lid)/fn, 100*float64(t.nobody)/fn, float64(t.dead)/fn, float64(t.dreamer)/fn/10)
	}
	fmt.Fprintf(&b, "\nwins: share of tenures that survived every night. nights: mean nights survived.\nlid, nobody: share lost to the Dreamer, or to having no citizen left. dead: mean citizens lost. dreamer: mean final meter.\n")

	fmt.Fprintf(&b, "\nHow often each district turned, per tenure:\n%-13s", "policy")
	for d := content.DistrictID(0); d < content.NumDistricts; d++ {
		fmt.Fprintf(&b, " %9s", d)
	}
	fmt.Fprintf(&b, " %9s %8s\n", "all", "cleared")
	for _, name := range names {
		t := tallies[name]
		fn, all := float64(t.n), 0
		fmt.Fprintf(&b, "%-13s", t.name)
		for d := range t.turned {
			fmt.Fprintf(&b, " %9.2f", float64(t.turned[d])/fn)
			all += t.turned[d]
		}
		fmt.Fprintf(&b, " %9.2f %8.2f\n", float64(all)/fn, float64(t.cleared)/fn)
	}
	fmt.Fprintf(&b, "\nMaterials in hand at the end, per tenure:\n%-13s %10s %10s %10s\n", "policy", content.Hunger.Material(), content.Riot.Material(), content.Rot.Material())
	for _, name := range names {
		t := tallies[name]
		fmt.Fprintf(&b, "%-13s %10.1f %10.1f %10.1f\n", t.name, float64(t.mats[0])/float64(t.n), float64(t.mats[1])/float64(t.n), float64(t.mats[2])/float64(t.n))
	}

	fmt.Fprintf(&b, "\nEstimated playing time of a full %d-night tenure, at a new player's pace:\n", content.T.Nights)
	for _, name := range names {
		if t := tallies[name]; t.full > 0 {
			fmt.Fprintf(&b, "%-13s about %.0f minutes (%d combat turns), from %d full tenures\n", t.name, t.minutes/float64(t.full), t.actions/t.full, t.full)
		}
	}
	fmt.Fprintf(&b, "An estimate from counted decisions (%ds a day in the city, %ds a combat turn, and so on). Only a person can measure it.\n", secDay, secAction)
	return b.String()
}

// verdict is what the targets say: the lines to print, whether the run
// passes, and an error when -check cannot be answered.
type verdict struct {
	lines []target
	ok    bool
	err   error
}

// String renders the targets section, or nothing when there are no targets.
func (v verdict) String() string {
	if len(v.lines) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\nTargets:\n")
	for _, line := range v.lines {
		fmt.Fprintf(&b, "  %s\n", line.text)
	}
	return b.String()
}

// judge decides the run's result from the tallies. Without -check the run
// always passes; the targets are still reported when every policy ran.
func judge(tallies map[string]*tally, check bool) verdict {
	rnd, rep, farm := tallies["random"], tallies["repair-worst"], tallies["farm"]
	if rnd == nil || rep == nil || farm == nil {
		if check {
			return verdict{err: fmt.Errorf("-check needs every policy; run with -policy all")}
		}
		return verdict{ok: true}
	}
	v := verdict{lines: targets(rnd.winRate(), rep.winRate(), farm.winRate()), ok: true}
	for _, line := range v.lines {
		v.ok = v.ok && line.met
	}
	if !check {
		v.ok = true
	}
	return v
}

type target struct {
	text string
	met  bool
}

// targets holds the three win rates to the spec.
func targets(random, repair, farm float64) []target {
	mark := func(ok bool) string {
		if ok {
			return "met"
		}
		return strings.ToUpper("not met")
	}
	t1 := random < 10
	t2 := repair >= 30 && repair <= 50
	t3 := farm >= 0.8*repair
	return []target{
		{fmt.Sprintf("random wins under 10%%: %.1f%% (%s)", random, mark(t1)), t1},
		{fmt.Sprintf("repair-worst wins 30 to 50%%: %.1f%% (%s)", repair, mark(t2)), t2},
		{fmt.Sprintf("farm wins at least 80%% of repair-worst (%.1f%%): %.1f%% (%s)", 0.8*repair, farm, mark(t3)), t3},
	}
}
