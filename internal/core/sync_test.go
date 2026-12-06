package core

import (
	"testing"

	"github.com/irie-people/irie/internal/tmux"
)

// A session whose pane is left out of one of tmux's lists stays as it was,
// under its lead, and goes once its pane has been missing for missingGrace.
func TestASessionWhosePaneIsMissingForAMomentKeepsItsPlace(t *testing.T) {
	c := testCore(t)
	x := &session{id: "s000000000001", pane: "%1"}
	x.track.lead = "s000000000002"
	c.sessions[x.id] = x
	with := tmux.Snapshot{Panes: []tmux.Pane{{ID: "%1", Role: tmux.RoleAgent, IrieSession: x.id}}}

	c.sync(tmux.Snapshot{})
	if c.sessions[x.id] != x {
		t.Fatal("a session whose pane was missing from one list went at once")
	}
	c.sync(with)
	if c.sessions[x.id] != x || x.track.lead == "" || !x.missing.IsZero() {
		t.Fatalf("with its pane back, the session is %+v; want it as it was, under its lead", c.sessions[x.id])
	}

	c.sync(tmux.Snapshot{})
	x.missing = x.missing.Add(-missingGrace)
	c.sync(tmux.Snapshot{})
	if c.sessions[x.id] != nil {
		t.Error("a session whose pane has been missing for missingGrace is still in the registry")
	}
}
