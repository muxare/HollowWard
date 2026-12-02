package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"hollowward/internal/sim"
)

// The harness runs tenures in parallel goroutines. Under -race this test
// proves they share no state.
func TestRunInParallel(t *testing.T) {
	var out bytes.Buffer
	if _, err := run([]string{"-n", "24", "-workers", "8"}, &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"random", "repair-worst", "farm", "wins", "nights", "Market", "Tenements", "Targets:"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("report lacks %q:\n%s", want, out.String())
		}
	}
	// One worker or eight, the numbers are the same.
	var serial bytes.Buffer
	if _, err := run([]string{"-n", "24", "-workers", "1"}, &serial); err != nil || serial.String() != out.String() {
		t.Errorf("the report depends on the number of workers (%v)", err)
	}
}

func TestOnePolicyAndBadFlags(t *testing.T) {
	var out bytes.Buffer
	if ok, err := run([]string{"-n", "4", "-policy", "farm"}, &out); err != nil || !ok || strings.Contains(out.String(), "repair-worst ") {
		t.Errorf("single policy run: ok=%v err=%v", ok, err)
	}
	if _, err := run([]string{"-policy", "pacifist"}, &out); err == nil {
		t.Error("an unknown policy must be an error")
	}
	if _, err := run([]string{"-n", "2", "-policy", "farm", "-check"}, &out); err == nil {
		t.Error("-check with one policy must be an error")
	}
}

func TestTargets(t *testing.T) {
	tests := []struct {
		name                 string
		random, repair, farm float64
		want                 [3]bool
	}{
		{"all met", 4, 40, 36, [3]bool{true, true, true}},
		{"random too good", 10, 40, 36, [3]bool{false, true, true}},
		{"repair too easy", 4, 51, 45, [3]bool{true, false, true}},
		{"repair too hard", 4, 29.9, 29, [3]bool{true, false, true}},
		{"farm not viable", 4, 40, 31.9, [3]bool{true, true, false}},
		{"farm exactly at the line", 0, 50, 40, [3]bool{true, true, true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := targets(tt.random, tt.repair, tt.farm)
			for i := range got {
				if got[i].met != tt.want[i] {
					t.Errorf("target %d: met=%v, want %v (%s)", i, got[i].met, tt.want[i], got[i].text)
				}
			}
		})
	}
}

func TestSummarize(t *testing.T) {
	var won, lid, nobody result
	won.outcome, won.nights, won.choices.actions = sim.Won, 10, 30
	won.turned[0], won.mats[1] = 2, 5
	lid.outcome, lid.nights, lid.dead = sim.LostLid, 4, 3
	lid.turned[0] = 1
	nobody.outcome, nobody.nights = sim.LostNoParty, 6

	got, err := summarize("farm", []result{won, lid, nobody})
	if err != nil {
		t.Fatal(err)
	}
	if got.name != "farm" || got.n != 3 || got.wins != 1 || got.lid != 1 || got.nobody != 1 {
		t.Errorf("outcomes: %+v", got)
	}
	if got.nights != 20 || got.dead != 3 || got.turned[0] != 3 || got.mats[1] != 5 {
		t.Errorf("sums: %+v", got)
	}
	if got.full != 1 || got.actions != 30 || got.minutes != won.choices.minutes() {
		t.Errorf("only won tenures count toward playing time: %+v", got)
	}

	bad := result{err: errors.New("boom")}
	if _, err := summarize("farm", []result{won, bad}); err == nil {
		t.Error("a failed tenure must be an error")
	}
}

func TestJudge(t *testing.T) {
	rates := func(random, repair, farm int) map[string]*tally {
		return map[string]*tally{
			"random":       {n: 100, wins: random},
			"repair-worst": {n: 100, wins: repair},
			"farm":         {n: 100, wins: farm},
		}
	}
	tests := []struct {
		name    string
		tallies map[string]*tally
		check   bool
		ok      bool
		err     bool
		lines   int
	}{
		{"met, check", rates(4, 40, 36), true, true, false, 3},
		{"unmet, check", rates(20, 40, 36), true, false, false, 3},
		{"unmet, no check", rates(20, 40, 36), false, true, false, 3},
		{"one policy, check", map[string]*tally{"farm": {n: 1}}, true, false, true, 0},
		{"one policy, no check", map[string]*tally{"farm": {n: 1}}, false, true, false, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := judge(tt.tallies, tt.check)
			if v.ok != tt.ok || (v.err != nil) != tt.err || len(v.lines) != tt.lines {
				t.Errorf("got ok=%v err=%v lines=%d", v.ok, v.err, len(v.lines))
			}
		})
	}
}

func TestReport(t *testing.T) {
	tl := &tally{name: "farm", n: 2, wins: 1, full: 1, minutes: 90, actions: 40}
	got := report([]string{"farm"}, map[string]*tally{"farm": tl}, 2, 7)
	for _, want := range []string{"2 tenures per policy, seeds 7 to 8", "farm           50.0%", "farm          about 90 minutes (40 combat turns), from 1 full tenures"} {
		if !strings.Contains(got, want) {
			t.Errorf("report lacks %q:\n%s", want, got)
		}
	}
}

func TestVerdictString(t *testing.T) {
	if got := (verdict{ok: true}).String(); got != "" {
		t.Errorf("a verdict without targets renders %q, want nothing", got)
	}
	v := verdict{lines: []target{{"a (met)", true}, {"b (NOT MET)", false}, {"c (met)", true}}}
	want := "\nTargets:\n  a (met)\n  b (NOT MET)\n  c (met)\n"
	if got := v.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSelectPolicies(t *testing.T) {
	if got, err := selectPolicies("all"); err != nil || len(got) != 3 {
		t.Errorf("all: %v %v", got, err)
	}
	if got, err := selectPolicies("farm"); err != nil || len(got) != 1 || got[0] != "farm" {
		t.Errorf("farm: %v %v", got, err)
	}
	if _, err := selectPolicies("pacifist"); err == nil {
		t.Error("an unknown policy must be an error")
	}
}
