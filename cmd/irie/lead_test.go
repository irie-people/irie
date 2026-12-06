package main

import (
	"strings"
	"testing"

	"github.com/irie-people/irie/internal/ipc"
)

// A session under a lead comes just after it in the plain list, its name a
// step in for each lead above it, as the sidebars draw it.
func TestListPrintsASessionUnderItsLeadAStepIn(t *testing.T) {
	r := ipc.ListResult{Sessions: []ipc.Session{
		{ID: "s0k3j9x2m4a7q", State: ipc.StateWorking, Name: "lead", Detail: "Planning"},
		{ID: "s1b4c8d2e6f0g", State: ipc.StateWorking, Name: "worker", Detail: "Editing", Lead: "s0k3j9x2m4a7q"},
		{ID: "s2h5j7k9m1n3p", State: ipc.StateIdle, Name: "helper", Detail: "Waiting", Lead: "s1b4c8d2e6f0g"},
		{ID: "s3q5r7t9v1w3x", State: ipc.StateDone, Name: "other", Detail: "Ran the tests"},
	}}
	var b strings.Builder
	if err := printList(&b, r); err != nil {
		t.Fatal(err)
	}
	want := `SESSION        STATE    NAME        DETAIL
s0k3j9x2m4a7q  working  lead        Planning
s1b4c8d2e6f0g  working  └ worker    Editing
s2h5j7k9m1n3p  idle       └ helper  Waiting
s3q5r7t9v1w3x  done     other       Ran the tests
`
	if b.String() != want {
		t.Errorf("printed\n%s\nwant\n%s", b.String(), want)
	}
}

// A spawn goes under the session it runs in, unless --lead names another
// or none.
func TestASpawnGoesUnderTheSessionItRunsIn(t *testing.T) {
	if got, err := spawnLead("", "", "s0k3j9x2m4a7q"); err != nil || got != "s0k3j9x2m4a7q" {
		t.Errorf("with no --lead: %q, %v", got, err)
	}
	if got, err := spawnLead("", " None ", "s0k3j9x2m4a7q"); err != nil || got != "" {
		t.Errorf("--lead none: %q, %v", got, err)
	}
	if got, err := spawnLead("", "", ""); err != nil || got != "" {
		t.Errorf("run in no session: %q, %v", got, err)
	}
}
