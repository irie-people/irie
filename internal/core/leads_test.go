package core

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/irie-people/irie/internal/chain"
	"github.com/irie-people/irie/internal/ipc"
	"github.com/irie-people/irie/internal/testutil"
)

func (c *coreEnv) lead(a ipc.LeadArgs) ipc.LeadResult {
	c.t.Helper()
	var r ipc.LeadResult
	if err := c.call(ipc.OpLead, a, &r); err != nil {
		c.t.Fatalf("lead %+v: %v", a, err)
	}
	return r
}

// spawnUnder spawns a session named name as the agent of session lead
// would, with irie ctl spawn.
func (c *coreEnv) spawnUnder(name, lead string) string {
	c.t.Helper()
	return c.spawnArgs(ipc.SpawnArgs{Task: "prompt", Name: name, After: lead, Lead: lead}).ID
}

// leadsOf are the rows' leads by name, as "name<lead's name", in the
// list's order, for those under one.
func leadsOf(rows []ipc.Session) []string {
	name := map[string]string{}
	for _, s := range rows {
		name[s.ID] = s.Name
	}
	out := []string{}
	for _, s := range rows {
		if s.Lead != "" {
			out = append(out, s.Name+"<"+name[s.Lead])
		}
	}
	return out
}

// rowOf is the row named name.
func rowOf(t *testing.T, rows []ipc.Session, name string) ipc.Session {
	t.Helper()
	for _, s := range rows {
		if s.Name == name {
			return s
		}
	}
	t.Fatalf("no row %q", name)
	return ipc.Session{}
}

func TestASessionAnAgentStartsGoesUnderItsSessionAndMovesWithIt(t *testing.T) {
	c := setup(t)
	id := c.spawnNamed("lead", "alpha", "beta")
	c.spawnUnder("w1", id["lead"])
	c.spawnUnder("w2", id["lead"])
	rows := c.list()
	if got := names(rows); !slices.Equal(got, []string{"lead", "w1", "w2", "alpha", "beta"}) {
		t.Errorf("order = %v, want those under lead just after it, the newest last", got)
	}
	if got := leadsOf(rows); !slices.Equal(got, []string{"w1<lead", "w2<lead"}) {
		t.Errorf("leads = %v", got)
	}

	// Pinning the lead pins those under it, which stay just after it; one
	// undo takes all three back.
	c.pin(id["lead"], true)
	rows = c.list()
	if got := names(rows); !slices.Equal(got, []string{"alpha", "beta", "lead", "w1", "w2"}) {
		t.Errorf("pinned, order = %v", got)
	}
	for _, n := range []string{"lead", "w1", "w2"} {
		if !rowOf(t, rows, n).Pinned {
			t.Errorf("%s is not pinned", n)
		}
	}
	if got := leadsOf(rows); !slices.Equal(got, []string{"w1<lead", "w2<lead"}) {
		t.Errorf("pinned, leads = %v", got)
	}
	c.step(dirUndo)
	rows = c.list()
	if got := names(rows); !slices.Equal(got, []string{"lead", "w1", "w2", "alpha", "beta"}) {
		t.Errorf("after undo, order = %v", got)
	}
	if rowOf(t, rows, "w2").Pinned {
		t.Error("after undo, w2 is still pinned")
	}

	// Parked, they go too, and a restart keeps them under it.
	c.park(id["lead"], true)
	c.restartCore()
	rows = c.list()
	if got := names(rows); !slices.Equal(got, []string{"alpha", "beta", "lead", "w1", "w2"}) {
		t.Errorf("parked, order = %v", got)
	}
	if !rowOf(t, rows, "w1").Parked || !rowOf(t, rows, "w2").Parked {
		t.Error("those under the lead are not parked with it")
	}
	if got := leadsOf(rows); !slices.Equal(got, []string{"w1<lead", "w2<lead"}) {
		t.Errorf("after a restart, leads = %v", got)
	}

	// A new one under a parked lead is parked with it.
	c.spawnUnder("w3", id["lead"])
	if w3 := rowOf(t, c.list(), "w3"); !w3.Parked || w3.Lead != id["lead"] {
		t.Errorf("w3 = parked %v, lead %q", w3.Parked, w3.Lead)
	}
	// One sent to the top, or asked into another group, goes under none.
	c.park(id["lead"], false)
	top := c.spawnArgs(ipc.SpawnArgs{Task: "prompt", Name: "top", After: id["lead"], Lead: id["lead"], Top: true})
	other := c.spawnArgs(ipc.SpawnArgs{Task: "prompt", Name: "other", After: id["lead"], Lead: id["lead"], Group: "Elsewhere"})
	rows = c.list()
	if rowOf(t, rows, top.Name).Lead != "" || rowOf(t, rows, other.Name).Lead != "" {
		t.Errorf("leads = %v", leadsOf(rows))
	}
}

func TestPuttingSessionsUnderALeadAndTakingThemOutAreStepsOfTheHistory(t *testing.T) {
	c := setup(t)
	id := c.spawnNamed("lead", "alpha", "beta", "gamma")
	work := c.group(ipc.GroupArgs{Do: ipc.GroupNew, Name: "Work", Sessions: []string{id["lead"]}}).Group
	c.pin(id["gamma"], true)

	// They go under it in the list's order, last among those under it, in
	// its group; gamma comes out of Pinned.
	r := c.lead(ipc.LeadArgs{Sessions: []string{id["gamma"], id["beta"]}, Lead: id["lead"]})
	if r.Steps != 2 || !slices.Equal(r.Sessions, []string{id["beta"], id["gamma"]}) {
		t.Fatalf("lead = %+v", r)
	}
	rows := c.list()
	if got := names(rows); !slices.Equal(got, []string{"lead", "beta", "gamma", "alpha"}) {
		t.Errorf("order = %v", got)
	}
	if got := inGroup(rows, work); !slices.Equal(got, []string{"lead", "beta", "gamma"}) {
		t.Errorf("in Work: %v", got)
	}
	if got := leadsOf(rows); !slices.Equal(got, []string{"beta<lead", "gamma<lead"}) {
		t.Errorf("leads = %v", got)
	}
	if rowOf(t, rows, "gamma").Pinned {
		t.Error("gamma is still pinned")
	}
	if h := c.history(); !slices.Equal(labels(h.Undo)[len(h.Undo)-2:], []string{`put "beta" under "lead"`, `put "gamma" under "lead"`}) {
		t.Errorf("history %v", labels(h.Undo))
	}

	// One undo takes both back: out of the group, gamma pinned again.
	if u := c.step(dirUndo); u.Label != `put "beta" and "gamma" under "lead"` {
		t.Errorf("undo label %q", u.Label)
	}
	rows = c.list()
	if got := names(rows); !slices.Equal(got, []string{"lead", "alpha", "beta", "gamma"}) {
		t.Errorf("after undo, order = %v", got)
	}
	if got := leadsOf(rows); len(got) != 0 {
		t.Errorf("after undo, leads = %v", got)
	}
	if got := inGroup(rows, work); !slices.Equal(got, []string{"lead"}) {
		t.Errorf("after undo, in Work: %v", got)
	}
	if !rowOf(t, rows, "gamma").Pinned {
		t.Error("after undo, gamma is not pinned")
	}
	c.step(dirRedo)
	if got := leadsOf(c.list()); !slices.Equal(got, []string{"beta<lead", "gamma<lead"}) {
		t.Errorf("after redo, leads = %v", got)
	}

	// Taken out, beta stays in lead's group, just after lead and those
	// still under it.
	c.lead(ipc.LeadArgs{Sessions: []string{id["beta"]}})
	rows = c.list()
	if got := names(rows); !slices.Equal(got, []string{"lead", "gamma", "beta", "alpha"}) {
		t.Errorf("taken out, order = %v", got)
	}
	if got := leadsOf(rows); !slices.Equal(got, []string{"gamma<lead"}) {
		t.Errorf("taken out, leads = %v", got)
	}
	if got := inGroup(rows, work); !slices.Equal(got, []string{"lead", "gamma", "beta"}) {
		t.Errorf("taken out, in Work: %v", got)
	}
	if u := c.step(dirUndo); u.Label != `take "beta" out from under "lead"` {
		t.Errorf("undo label %q", u.Label)
	}
	if got := names(c.list()); !slices.Equal(got, []string{"lead", "beta", "gamma", "alpha"}) {
		t.Errorf("after undo, order = %v", got)
	}

	// Dropped just before one under the lead, it goes there.
	c.lead(ipc.LeadArgs{Sessions: []string{id["alpha"]}, Lead: id["lead"], Before: id["gamma"]})
	if got := names(c.list()); !slices.Equal(got, []string{"lead", "beta", "alpha", "gamma"}) {
		t.Errorf("dropped before gamma, order = %v", got)
	}
	// Under it already, it is no step.
	if r := c.lead(ipc.LeadArgs{Sessions: []string{id["alpha"]}, Lead: id["lead"]}); r.Steps != 0 {
		t.Errorf("again = %+v", r)
	}
}

func TestOneMovedWithoutItsLeadComesOutFromUnderIt(t *testing.T) {
	c := setup(t)
	id := c.spawnNamed("lead", "alpha")
	w1 := c.spawnUnder("w1", id["lead"])
	w2 := c.spawnUnder("w2", id["lead"])

	// Moved among those under its lead, it stays under it.
	if err := c.call(ipc.OpReorder, ipc.ReorderArgs{Session: w2, Before: w1}, nil); err != nil {
		t.Fatal(err)
	}
	rows := c.list()
	if got := names(rows); !slices.Equal(got, []string{"lead", "w2", "w1", "alpha"}) {
		t.Errorf("order = %v", got)
	}
	if got := leadsOf(rows); !slices.Equal(got, []string{"w2<lead", "w1<lead"}) {
		t.Errorf("leads = %v", got)
	}
	c.step(dirUndo)

	// Dropped elsewhere it comes out, and undo puts it back under.
	if err := c.call(ipc.OpReorder, ipc.ReorderArgs{Session: w1}, nil); err != nil {
		t.Fatal(err)
	}
	rows = c.list()
	if got := names(rows); !slices.Equal(got, []string{"lead", "w2", "alpha", "w1"}) {
		t.Errorf("dropped last, order = %v", got)
	}
	if got := leadsOf(rows); !slices.Equal(got, []string{"w2<lead"}) {
		t.Errorf("dropped last, leads = %v", got)
	}
	c.step(dirUndo)
	if got := leadsOf(c.list()); !slices.Equal(got, []string{"w1<lead", "w2<lead"}) {
		t.Errorf("after undo, leads = %v", got)
	}
	c.step(dirRedo)
	if got := leadsOf(c.list()); !slices.Equal(got, []string{"w2<lead"}) {
		t.Errorf("after redo, leads = %v", got)
	}
	c.step(dirUndo)

	// Dropped just after those under its lead, where it is, it comes out
	// all the same: a step of its own.
	if err := c.call(ipc.OpReorder, ipc.ReorderArgs{Session: w2, Before: id["alpha"]}, nil); err != nil {
		t.Fatal(err)
	}
	if got := leadsOf(c.list()); !slices.Equal(got, []string{"w1<lead"}) {
		t.Errorf("dropped where it is, leads = %v", got)
	}
	if u := c.step(dirUndo); u.Label != `take "w2" out from under "lead"` {
		t.Errorf("undo label %q", u.Label)
	}

	// Parked on its own, it comes out, and its lead stays.
	c.park(w1, true)
	rows = c.list()
	if rowOf(t, rows, "lead").Parked || rowOf(t, rows, "w1").Lead != "" {
		t.Errorf("parked w1: leads %v", leadsOf(rows))
	}
	c.step(dirUndo)
	if rows = c.list(); rowOf(t, rows, "w1").Parked || rowOf(t, rows, "w1").Lead != id["lead"] {
		t.Errorf("after undo, leads %v", leadsOf(rows))
	}

	// Grouped on its own, likewise; grouped with its lead, it goes along,
	// and so does the one not named.
	g := c.group(ipc.GroupArgs{Do: ipc.GroupNew, Name: "Solo", Sessions: []string{w2}}).Group
	if rows = c.list(); rowOf(t, rows, "w2").Lead != "" || !slices.Equal(inGroup(rows, g), []string{"w2"}) {
		t.Errorf("grouped alone: leads %v", leadsOf(rows))
	}
	c.step(dirUndo)
	g = c.group(ipc.GroupArgs{Do: ipc.GroupNew, Name: "Crew", Sessions: []string{id["lead"], w1}}).Group
	rows = c.list()
	if got := inGroup(rows, g); !slices.Equal(got, []string{"lead", "w1", "w2"}) {
		t.Errorf("grouped with its lead, in the group: %v", got)
	}
	if got := leadsOf(rows); !slices.Equal(got, []string{"w1<lead", "w2<lead"}) {
		t.Errorf("grouped with its lead, leads = %v", got)
	}
	c.step(dirUndo)
	if rows = c.list(); len(inGroup(rows, g)) != 0 || !slices.Equal(leadsOf(rows), []string{"w1<lead", "w2<lead"}) {
		t.Errorf("after undo, in the group %v, leads %v", inGroup(rows, g), leadsOf(rows))
	}

	// To another space on its own, it comes out; with its lead, it goes.
	sp := c.spaces(ipc.SpacesArgs{Do: ipc.SpacesNew, Name: "Work"}).Space
	if err := c.call(ipc.OpSpace, ipc.SpaceArgs{Sessions: []string{id["lead"]}, Space: sp}, nil); err != nil {
		t.Fatal(err)
	}
	rows = c.list()
	if rowOf(t, rows, "w1").Space != sp || rowOf(t, rows, "w2").Space != sp || !slices.Equal(leadsOf(rows), []string{"w1<lead", "w2<lead"}) {
		t.Errorf("lead to another space: leads %v", leadsOf(rows))
	}
	if err := c.call(ipc.OpSpace, ipc.SpaceArgs{Sessions: []string{w1}, Space: ""}, nil); err != nil {
		t.Fatal(err)
	}
	if rows = c.list(); !slices.Equal(leadsOf(rows), []string{"w2<lead"}) {
		t.Errorf("w1 back on its own: leads %v", leadsOf(rows))
	}
	c.step(dirUndo)
	c.step(dirUndo)
	if rows = c.list(); rowOf(t, rows, "w2").Space != "" || !slices.Equal(leadsOf(rows), []string{"w1<lead", "w2<lead"}) {
		t.Errorf("after undo: leads %v", leadsOf(rows))
	}
}

func TestALeadNeverGoesUnderItsOwnSessionsNorTooDeep(t *testing.T) {
	c := setup(t)
	id := c.spawnNamed("a", "b", "c", "d", "e", "f")
	for _, p := range [][2]string{{"b", "a"}, {"c", "b"}, {"d", "c"}, {"e", "d"}} {
		c.lead(ipc.LeadArgs{Sessions: []string{id[p[0]]}, Lead: id[p[1]]})
	}
	if got := leadsOf(c.list()); !slices.Equal(got, []string{"b<a", "c<b", "d<c", "e<d"}) {
		t.Errorf("leads = %v", got)
	}
	refused := func(a ipc.LeadArgs, want string) {
		t.Helper()
		if err := c.call(ipc.OpLead, a, nil); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("lead %+v = %v, want %q", a, err, want)
		}
	}
	refused(ipc.LeadArgs{Sessions: []string{id["f"]}, Lead: id["e"]}, "more than 4 leads deep")
	refused(ipc.LeadArgs{Sessions: []string{id["a"]}, Lead: id["c"]}, "so \"a\" can't go under it")
	refused(ipc.LeadArgs{Sessions: []string{id["a"]}, Lead: id["a"]}, "can't go under itself")
	refused(ipc.LeadArgs{Sessions: []string{id["a"]}, Lead: "s000000000000"}, "no session")
	refused(ipc.LeadArgs{Sessions: []string{"s000000000000"}, Lead: id["a"]}, "no session of this machine's")
	sp := c.spaces(ipc.SpacesArgs{Do: ipc.SpacesNew, Name: "Work"}).Space
	if err := c.call(ipc.OpSpace, ipc.SpaceArgs{Sessions: []string{id["f"]}, Space: sp}, nil); err != nil {
		t.Fatal(err)
	}
	refused(ipc.LeadArgs{Sessions: []string{id["f"]}, Lead: id["a"]}, "another space")
}

func TestAClosedLeadLeavesItsSessionsWhereTheyAreUntilItOpens(t *testing.T) {
	c := setup(t)
	id := c.spawnNamed("lead", "alpha")
	c.spawnUnder("w", id["lead"])
	c.closeSession(id["lead"])
	rows := c.list()
	if got := names(rows); !slices.Equal(got, []string{"w", "alpha"}) || len(leadsOf(rows)) != 0 {
		t.Errorf("closed, order %v, leads %v", got, leadsOf(rows))
	}
	if _, err := c.reopen(id["lead"]); err != nil {
		t.Fatal(err)
	}
	rows = c.list()
	if got := names(rows); !slices.Equal(got, []string{"lead", "w", "alpha"}) || !slices.Equal(leadsOf(rows), []string{"w<lead"}) {
		t.Errorf("reopened, order %v, leads %v", got, leadsOf(rows))
	}
}

func TestTheChainKeepsLeadsAndARestoreBringsThemBack(t *testing.T) {
	c := setup(t)
	id := c.spawnNamed("lead", "alpha", "beta")
	c.lead(ipc.LeadArgs{Sessions: []string{id["beta"]}, Lead: id["lead"]})
	r := c.chainLog()
	if r.Versions[0].What != `move "beta"` {
		t.Errorf("version %q", r.Versions[0].What)
	}
	then := r.Head
	show := c.chainDo(ipc.ChainArgs{Do: ipc.ChainShow, Version: chain.Short(then)})
	if !strings.Contains(show.Raw, `"lead":"`+id["lead"]+`"`) {
		t.Errorf("the version keeps no lead: %s", show.Raw)
	}
	c.lead(ipc.LeadArgs{Sessions: []string{id["beta"]}})
	c.lead(ipc.LeadArgs{Sessions: []string{id["lead"]}, Lead: id["alpha"]})
	if got := leadsOf(c.list()); !slices.Equal(got, []string{"lead<alpha"}) {
		t.Fatalf("leads = %v", got)
	}
	c.chainDo(ipc.ChainArgs{Do: ipc.ChainRestore, Version: chain.Short(then)})
	rows := c.list()
	if got := leadsOf(rows); !slices.Equal(got, []string{"beta<lead"}) {
		t.Errorf("restored, leads = %v", got)
	}
	if got := names(rows); !slices.Equal(got, []string{"lead", "beta", "alpha"}) {
		t.Errorf("restored, order = %v", got)
	}
}

func TestOneUnderAPinnedLeadClosesWhenDoneAsInTheList(t *testing.T) {
	c := setupWith(t, agentConfig{spawn: "close_when_done = true\nclose_delay = \"1s\"\n"})
	lead := c.spawnArgs(ipc.SpawnArgs{Task: "prompt", Name: "lead"}).ID
	c.pin(lead, true)
	w := c.spawnArgs(ipc.SpawnArgs{Task: "prompt,stop", Name: "w", Lead: lead}).ID
	if row, _ := c.row(w); !row.Pinned || row.Lead != lead {
		t.Fatalf("w = pinned %v, lead %q", row.Pinned, row.Lead)
	}
	testutil.Eventually(t, 10*time.Second, "the finished session under the pinned lead is still open", func() bool {
		_, open := c.row(w)
		return !open
	})
	if row, ok := c.row(lead); !ok || !row.Pinned {
		t.Error("the lead closed or came unpinned")
	}
}
