package main

import (
	"strings"
	"testing"
	"time"

	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/ipc"
)

func TestGabrielSaysWhenHeBoostsAlways(t *testing.T) {
	report := func(r ipc.GabrielResult) string {
		var b strings.Builder
		if err := printGabriel(&b, r); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	calm := ipc.GabrielResult{On: true, Present: true, CPUs: 12, RunQueue: 3}
	if got := report(calm); !strings.Contains(got, "room to spare") || strings.Contains(got, "Boost:") {
		t.Errorf("calm, no boost:\n%s", got)
	}
	always := calm
	always.Always, always.Holding = true, true
	got := report(always)
	for _, want := range []string{"boosting, so what is out of your focus steps back", "Boost: always", "arch.gabriel.always", "boost off` ends it"} {
		if !strings.Contains(got, want) {
			t.Errorf("always: no %q in\n%s", want, got)
		}
	}
	// Always says it once, over a boost of an hour on as well.
	until := time.Now().Add(time.Hour)
	always.BoostUntil = &until
	if got := report(always); strings.Count(got, "Boost:") != 1 || !strings.Contains(got, "Boost: always") {
		t.Errorf("always, with a boost on too:\n%s", got)
	}
}

func TestGabrielNamesTheTabOnTop(t *testing.T) {
	report := func(r ipc.GabrielResult) string {
		var b strings.Builder
		if err := printGabriel(&b, r); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	tab := ipc.GabrielSession{ID: "s1", Name: "the tab"}
	told := ipc.GabrielSession{ID: "s2", Name: "told"}
	r := ipc.GabrielResult{On: true, Present: true, Busy: true, Holding: true, CPUs: 12, RunQueue: 20,
		Top: []ipc.GabrielSession{tab}, Focus: []ipc.GabrielSession{tab, told}}
	got := report(r)
	for _, want := range []string{"On top: the tab, the tab you are on; it never steps back", "In your focus: told\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("light: no %q in\n%s", want, got)
		}
	}
	// Holding nothing back, the tab is on top for a promotion.
	calm := r
	calm.Busy, calm.Holding = false, false
	if got := report(calm); !strings.Contains(got, "it never steps back, not even for a promotion") {
		t.Errorf("a promotion: no top line in\n%s", got)
	}
	r.TopBusy, r.TopCPU, r.Back = true, 230, []ipc.GabrielSession{told}
	got = report(r)
	for _, want := range []string{"it is at work (230% of a CPU now), so every other session but an install steps back for it", "Stepping back for the tab you are on: told"} {
		if !strings.Contains(got, want) {
			t.Errorf("at work: no %q in\n%s", want, got)
		}
	}
}

// The user's own boosts hold the rest back while they work, at the
// computer or away: the report says so, where "nothing is held back" once
// stood alone while every other session's tools ran in the background.
func TestGabrielSaysWhetherTheBoostedHoldTheRestBack(t *testing.T) {
	report := func(r ipc.GabrielResult) string {
		var b strings.Builder
		if err := printGabriel(&b, r); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	away := ipc.GabrielResult{On: true, Idle: "15m27s", CPUs: 12}
	if got := report(away); strings.Contains(got, "Boosted") {
		t.Errorf("no one boosted:\n%s", got)
	}
	away.Boosted = []ipc.GabrielSession{{ID: "s1", Name: "the bench"}}
	got := report(away)
	for _, want := range []string{"you are away (no keyboard or mouse for 15m27s), so nothing is held back.", "Boosted: the bench; not at work, so nothing steps back for it.", "ctl unboost SESSION` ends a boost"} {
		if !strings.Contains(got, want) {
			t.Errorf("done: no %q in\n%s", want, got)
		}
	}
	away.Boosted = append(away.Boosted, ipc.GabrielSession{ID: "s2", Name: "the build"})
	away.BoostedWork = true
	here := away
	here.Present = true
	for _, r := range []ipc.GabrielResult{away, here} {
		got := report(r)
		// What he holds back is his alone while a boost works: the first
		// line no longer says that nothing is.
		for _, want := range []string{", so " + brand.He + " holds nothing back; the boosted do (below).", "Boosted: the bench, the build; at work, so every other session's tools step back for them, whether you are at the computer or away."} {
			if !strings.Contains(got, want) {
				t.Errorf("at work, at the computer %v: no %q in\n%s", r.Present, want, got)
			}
		}
		if strings.Contains(got, "nothing is held back") {
			t.Errorf("at work, at the computer %v: nothing is held back, it says:\n%s", r.Present, got)
		}
	}
}
