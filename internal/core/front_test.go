package core

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	irie "github.com/irie-people/irie/core"
	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/config"
	"github.com/irie-people/irie/internal/event"
	"github.com/irie-people/irie/internal/ipc"
	"github.com/irie-people/irie/internal/named"
	"github.com/irie-people/irie/internal/tmux"
)

// frontRig is a core with an orchestrator, enki, whose typing and spawns
// are written down rather than done.
type frontRig struct {
	c       *Core
	home    string
	mu      sync.Mutex
	typed   []string // "ID: TEXT"
	started []ipc.SpawnArgs
}

func newFrontRig(t *testing.T, wait time.Duration) *frontRig {
	t.Helper()
	home := agentHome(t, "enki", "called: Enki\nicon: 🧭\ntitle: sets each to their work\ndescription: Enki routes the user's requests.\nmodel: opus\ncolor: blue\n")
	cfg := config.Default()
	cfg.Agents = map[string]config.Agent{"enki": {Home: home, Front: true, FrontTimeout: wait}}
	cfg.Trod.Start, cfg.Trod.End = "12:00", "12:00" // no night, whatever the hour
	r := &frontRig{c: bareCore(t, cfg), home: home}
	r.c.front.typeTo = func(id, text string) error {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.typed = append(r.typed, id+": "+text)
		return nil
	}
	r.c.front.start = func(a ipc.SpawnArgs) (ipc.Session, error) {
		r.mu.Lock()
		r.started = append(r.started, a)
		id := "s00000000new" + string(rune('0'+len(r.started)))
		r.mu.Unlock()
		x := among(r.c, &session{id: id, name: title(a.Task)})
		return ipc.Session{ID: x.id, Name: x.name}, nil
	}
	return r
}

// enki is a session of the orchestrator's, at its prompt.
func (r *frontRig) enki() *session {
	return among(r.c, &session{id: "s0000000000e1", name: "Enki", profile: "enki", bracket: true, track: track{activity: done, viewed: true}})
}

// night gives the named agents a night from now+from to now+to, and its
// end as the front door says it.
func (r *frontRig) night(from, to time.Duration) string {
	cfg := *r.c.cfg()
	now := time.Now()
	cfg.Trod.Start, cfg.Trod.End = now.Add(from).Format("15:04"), now.Add(to).Format("15:04")
	r.c.conf.Store(&cfg)
	return cfg.Trod.End
}

// take types text in a task bar, as the core reads it, and gives it to the
// front door.
func (r *frontRig) take(t *testing.T, text string) (frontPass, ipc.InputResult, bool) {
	t.Helper()
	in := ipc.InputArgs{Text: text}
	st, err := irie.Read(in, irie.View{})
	if err != nil {
		t.Fatal(err)
	}
	p := r.c.frontOf(in, st.Args.(ipc.SpawnArgs), 0)
	res, took := r.c.frontTake(&p, st)
	return p, res, took
}

// day is the orchestrator's day record, line by line.
func (r *frontRig) day(t *testing.T) []map[string]any {
	t.Helper()
	b, err := os.ReadFile(named.DayFile(r.home, time.Now()))
	if err != nil {
		t.Fatal(err)
	}
	var out []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("%q: %v", l, err)
		}
		out = append(out, m)
	}
	return out
}

func (r *frontRig) routes(t *testing.T) []named.Route {
	t.Helper()
	var out []named.Route
	for _, m := range r.day(t) {
		if m["kind"] == "route" {
			b, _ := json.Marshal(m)
			var l named.Route
			json.Unmarshal(b, &l)
			out = append(out, l)
		}
	}
	return out
}

func (r *frontRig) tells() []ipc.Tell {
	k := &r.c.raph.keep
	k.mu.Lock()
	defer k.mu.Unlock()
	var out []ipc.Tell
	for _, t := range k.tells {
		out = append(out, t.Tell)
	}
	return out
}

func TestTheFrontDoorTakesOnlyThePlainTasksTheUserTypes(t *testing.T) {
	in := ipc.InputArgs{Text: "fix the footer", Repo: "/home/alice/web", Tutor: "explain"}
	plain := ipc.SpawnArgs{Task: "fix the footer", Repo: "/home/alice/web", Tutor: "explain", Jot: true}
	if ownRouting(in, plain) {
		t.Error("the task bar's place and tutor mode are not a routing")
	}
	for name, change := range map[string]func(*ipc.SpawnArgs){
		"an @ word":      func(a *ipc.SpawnArgs) { a.Repo = "web" },
		"a ! of its own": func(a *ipc.SpawnArgs) { a.InPlace = true },
		"a + word":       func(a *ipc.SpawnArgs) { a.Profile = "local" },
		"+teach":         func(a *ipc.SpawnArgs) { a.Tutor = "teach" },
		"a model":        func(a *ipc.SpawnArgs) { a.Model = "sonnet" },
		"a name":         func(a *ipc.SpawnArgs) { a.Name = "footer" },
		"a skill":        func(a *ipc.SpawnArgs) { a.Skill = "chaos" },
		"+anon":          func(a *ipc.SpawnArgs) { a.Anon = ipc.AnonNew },
		"the top":        func(a *ipc.SpawnArgs) { a.Top = true },
	} {
		a := plain
		change(&a)
		if !ownRouting(in, a) {
			t.Errorf("%s is the user's own routing", name)
		}
	}

	r := newFrontRig(t, time.Minute)
	if p := r.c.frontOf(in, plain, 0); p.kind != frontTake || p.agent.Name != "enki" {
		t.Errorf("a plain task: %+v", p)
	}
	for name, a := range map[string]ipc.SpawnArgs{
		"not typed":   {Task: "x"},
		"apart":       {Task: "x", Jot: true, Apart: "s1"},
		"unattended":  {Task: "x", Jot: true, Unattended: true},
		"from a repo": {Task: "x", Jot: true, From: "/home/alice/web"},
		"delegated":   {Task: "x", Jot: true, Delegate: true},
	} {
		if p := r.c.frontOf(in, a, 0); p.kind != frontNone {
			t.Errorf("%s: %+v", name, p)
		}
	}
	none := bareCore(t, config.Default())
	if p := none.frontOf(in, plain, 0); p.kind != frontNone {
		t.Errorf("with no orchestrator: %+v", p)
	}
}

func TestAPlainTaskGoesToTheOrchestratorAndOnAsTheUsersOwnWords(t *testing.T) {
	r := newFrontRig(t, time.Minute)
	enki := r.enki()
	web := among(r.c, &session{id: "s0000000000w1", name: "Fix the Footer", bracket: true})
	_, res, took := r.take(t, "the footer overlaps on phones")
	if !took || res.Did != ipc.InputSent || res.Session == nil || res.Session.ID != enki.id || !strings.Contains(res.Text, "Enki has it") {
		t.Fatalf("took %v: %+v", took, res)
	}
	day := r.day(t)
	if len(day) != 1 || day[0]["kind"] != "words" || day[0]["session"] != enki.id || day[0]["text"] != "the footer overlaps on phones" {
		t.Fatalf("the day: %v", day)
	}
	id, _ := day[0]["id"].(string)
	if !strings.HasPrefix(id, "w") || len(id) != 13 {
		t.Fatalf("the words' id %q", id)
	}
	if len(r.typed) != 1 || !strings.HasPrefix(r.typed[0], enki.id+": [front door] Words "+id+", from the task bar.") || !strings.Contains(r.typed[0], brand.Slug+" ctl forward "+id+" SESSION|new") || !strings.HasSuffix(r.typed[0], "\n\nthe footer overlaps on phones") {
		t.Fatalf("typed %q", r.typed)
	}

	for name, a := range map[string]ipc.ForwardArgs{
		"unknown words":        {Words: "w000000000000", To: web.id, From: enki.id},
		"from another session": {Words: id, To: web.id, From: web.id},
		"to the orchestrator":  {Words: id, To: enki.id, From: enki.id},
		"to no session":        {Words: id, To: "s0000000000zz", From: enki.id},
		"to nowhere":           {Words: id, From: enki.id},
	} {
		if _, err := r.c.forwardWords(a); err == nil {
			t.Errorf("%s: handed on", name)
		}
	}
	got, err := r.c.forwardWords(ipc.ForwardArgs{Words: id, To: web.id, From: enki.id, Why: "It owns the footer."})
	if err != nil || got.Session.ID != web.id {
		t.Fatalf("forward: %+v %v", got, err)
	}
	if len(r.typed) != 2 || r.typed[1] != web.id+": the footer overlaps on phones" {
		t.Errorf("the user's words, exactly: %q", r.typed)
	}
	routes := r.routes(t)
	if len(routes) != 1 {
		t.Fatalf("routes %+v", routes)
	}
	l := routes[0]
	if l.By != "enki" || l.How != named.HowForwarded || l.Words != id || l.Text != "the footer overlaps on phones" || l.To != web.id {
		t.Errorf("the route line %+v", l)
	}
	if len(l.Roster) != 1 || l.Roster[0].ID != web.id || l.Roster[0].Label != "Fix the Footer" || l.Roster[0].By == named.ByOwner {
		t.Errorf("the roster leaves the orchestrator out, and never says the user wrote a name it doesn't know they did: %+v", l.Roster)
	}
	if tells := r.tells(); len(tells) != 1 || tells[0].Text != "🧭 Enki sent “The Footer Overlaps on Phones” to Fix the Footer." || len(tells[0].Lines) != 1 || tells[0].Lines[0] != "It owns the footer." {
		t.Errorf("tells %+v", tells)
	}
	if _, err := r.c.forwardWords(ipc.ForwardArgs{Words: id, To: ipc.ForwardTo, From: enki.id}); err == nil || !strings.Contains(err.Error(), "already") {
		t.Errorf("handed on twice: %v", err)
	}
}

func TestWordsHandedOnToANewSessionStartAsTheTaskBarWould(t *testing.T) {
	r := newFrontRig(t, time.Minute)
	enki := r.enki()
	in := ipc.InputArgs{Text: "rename the helpers", Repo: "/home/alice/web", Space: "work", Session: "s0000000000w1"}
	st, err := irie.Read(in, irie.View{})
	if err != nil {
		t.Fatal(err)
	}
	p := r.c.frontOf(in, st.Args.(ipc.SpawnArgs), 0)
	if _, took := r.c.frontTake(&p, st); !took {
		t.Fatal("not taken")
	}
	id, _ := r.day(t)[0]["id"].(string)
	if _, err := r.c.forwardWords(ipc.ForwardArgs{Words: id, To: ipc.ForwardTo, Profile: "+local", From: enki.id}); err != nil {
		t.Fatal(err)
	}
	if len(r.started) != 1 {
		t.Fatalf("started %+v", r.started)
	}
	a := r.started[0]
	if a.Task != "rename the helpers" || a.Profile != "local" || a.Repo != "/home/alice/web" || a.Space != "work" || a.After != "s0000000000w1" || a.Jot {
		t.Errorf("the new session's task %+v", a)
	}
	if routes := r.routes(t); len(routes) != 1 || routes[0].To != named.ToNew || routes[0].By != "enki" {
		t.Errorf("routes %+v", routes)
	}
}

func TestWordsNotHandedOnInTimeStartOnTheirOwn(t *testing.T) {
	r := newFrontRig(t, 20*time.Millisecond)
	enki := r.enki()
	if _, _, took := r.take(t, "check the build"); !took {
		t.Fatal("not taken")
	}
	id, _ := r.day(t)[0]["id"].(string)
	for end := time.Now().Add(5 * time.Second); ; {
		r.mu.Lock()
		n := len(r.typed)
		r.mu.Unlock()
		if n == 2 || time.Now().After(end) {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	r.mu.Lock()
	started, typed := r.started, r.typed
	r.mu.Unlock()
	if len(started) != 1 || started[0].Task != "check the build" || started[0].Jot {
		t.Fatalf("started %+v", started)
	}
	if len(typed) != 2 || !strings.HasPrefix(typed[1], enki.id+": [front door] Words "+id+" waited too long") {
		t.Errorf("the orchestrator is told: %q", typed)
	}
	if routes := r.routes(t); len(routes) != 1 || routes[0].By != named.ByIrie || routes[0].How != named.HowStarted || routes[0].To != named.ToNew {
		t.Errorf("routes %+v", routes)
	}
	if tells := r.tells(); len(tells) != 1 || !strings.Contains(tells[0].Text, "didn’t hand on “Check the Build” in time, so it started on its own") {
		t.Errorf("tells %+v", tells)
	}
	if _, err := r.c.forwardWords(ipc.ForwardArgs{Words: id, To: ipc.ForwardTo, From: enki.id}); err == nil || !strings.Contains(err.Error(), "waited too long") {
		t.Errorf("handed on after Irie started them: %v", err)
	}
}

func TestATaskGoesOnAsBeforeWhenTheOrchestratorCannotTakeIt(t *testing.T) {
	r := newFrontRig(t, time.Minute)
	among(r.c, &session{id: "s0000000000w1", name: "Fix the Footer"})
	p, _, took := r.take(t, "the footer overlaps on phones")
	if took || p.why != "no session of its is open" {
		t.Fatalf("took %v, why %q", took, p.why)
	}
	s := ipc.Session{ID: "s0000000000n1", Name: "The Footer Overlaps on Phones"}
	res, err := r.c.frontAfter(p, ipc.InputResult{Did: ipc.InputSpawned, Session: &s, Text: "Started The Footer Overlaps on Phones."}, nil)
	if err != nil || res.Text != "Started The Footer Overlaps on Phones. Enki didn’t take it: no session of its is open." {
		t.Errorf("the notice: %q %v", res.Text, err)
	}
	own := p
	own.kind = frontOwn
	r.c.frontAfter(own, ipc.InputResult{Did: ipc.InputSpawned, Session: &s}, nil)
	r.c.frontAfter(own, ipc.InputResult{Did: ipc.InputAdded, Session: &s}, nil)
	routes := r.routes(t)
	if len(routes) != 2 || routes[0].By != named.ByIrie || routes[0].How != named.HowStarted || routes[1].By != named.ByOwner || routes[1].How != named.HowPicked || routes[1].To != named.ToNew {
		t.Errorf("routes %+v", routes)
	}
	if len(routes[1].Roster) != 1 || routes[1].Roster[0].ID != "s0000000000w1" {
		t.Errorf("roster %+v", routes[1].Roster)
	}

	// An orchestrator waiting on the user in its terminal takes nothing.
	enki := r.enki()
	enki.track.needs = map[string]event.Event{"": {}}
	if p, _, took := r.take(t, "and the header"); took || !strings.Contains(p.why, "waiting for you") {
		t.Errorf("took %v, why %q", took, p.why)
	}
}

func TestTheFrontDoorKeepsItsWordsThroughARestart(t *testing.T) {
	r := newFrontRig(t, time.Hour)
	r.enki()
	if _, _, took := r.take(t, "check the build"); !took {
		t.Fatal("not taken")
	}
	if _, _, took := r.take(t, "check the docs"); !took {
		t.Fatal("not taken")
	}
	// The core stops; its timers go with it.
	r.c.front.mu.Lock()
	for id := range r.c.front.timers {
		r.c.frontStop(id)
	}
	ws := r.c.front.words
	var first, second *frontWords
	for _, w := range ws {
		if w.Text == "check the build" {
			first = w
		} else {
			second = w
		}
	}
	first.Until = time.Now().Add(-time.Second)
	second.State = frontHanding
	r.c.frontSave()
	r.c.front.words = nil
	r.c.front.mu.Unlock()

	r.c.frontSweep()
	r.mu.Lock()
	started := r.started
	r.mu.Unlock()
	if len(started) != 1 || started[0].Task != "check the build" {
		t.Errorf("the words whose wait is over start: %+v", started)
	}
	if tells := r.tells(); len(tells) != 2 || !strings.Contains(tells[1].Text+tells[0].Text, brand.Name+" restarted while “Check the Docs” was handed on") {
		t.Errorf("tells %+v", tells)
	}
	b, err := os.ReadFile(filepath.Join(r.c.paths.State, frontFile))
	if err != nil || strings.Contains(string(b), `"state":"waiting"`) || strings.Contains(string(b), `"state":"handing"`) {
		t.Errorf("kept %s %v", b, err)
	}
}

func TestOneAgentAtMostTakesTheFrontDoor(t *testing.T) {
	cfg := config.Default()
	cfg.Agents = map[string]config.Agent{"enki": {Home: "~/enki", Front: true}, "nabu": {Home: "~/nabu", Front: true}}
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "front is set on enki and nabu") {
		t.Errorf("two front doors: %v", err)
	}
	cfg.Agents = map[string]config.Agent{"enki": {Home: "~/enki", Front: true, FrontTimeout: time.Hour}}
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "front_timeout") {
		t.Errorf("an hour's wait: %v", err)
	}
}

func TestTheUserMovesARequestAndTheOrchestratorLearnsFromIt(t *testing.T) {
	r := newFrontRig(t, time.Minute)
	enki := r.enki()
	web := among(r.c, &session{id: "s0000000000w1", name: "Fix the Footer", bracket: true})
	if _, _, took := r.take(t, "the footer overlaps on phones"); !took {
		t.Fatal("not taken")
	}
	id, _ := r.day(t)[0]["id"].(string)
	if _, err := r.c.forwardWords(ipc.ForwardArgs{Words: id, To: web.id, From: enki.id}); err != nil {
		t.Fatal(err)
	}
	// A session opened after the request came.
	docs := among(r.c, &session{id: "s0000000000d1", name: "Write the Docs", bracket: true})

	for name, a := range map[string]ipc.RerouteArgs{
		"no request":          {To: docs.id},
		"unknown words":       {Words: "w000000000000", To: docs.id},
		"a session with none": {Session: docs.id, To: web.id},
		"nowhere":             {Session: web.id},
		"where it is":         {Session: web.id, To: web.id},
		"to the orchestrator": {Session: web.id, To: enki.id},
	} {
		if _, err := r.c.rerouteWords(a); err == nil {
			t.Errorf("%s: moved", name)
		}
	}
	got, err := r.c.rerouteWords(ipc.RerouteArgs{Session: web.id, To: docs.id})
	if err != nil {
		t.Fatal(err)
	}
	if got.Words != id || got.Session.ID != docs.id || got.Title != "The Footer Overlaps on Phones" || got.Left != "Fix the Footer" || got.Untold != "" {
		t.Errorf("moved: %+v", got)
	}
	r.mu.Lock()
	typed := slices.Clone(r.typed)
	r.mu.Unlock()
	if len(typed) != 4 || typed[2] != docs.id+": the footer overlaps on phones" || typed[3] != web.id+": [front door] Your user moved “The Footer Overlaps on Phones” to Write the Docs (s0000000000d1): leave it to that session." {
		t.Errorf("typed %q", typed)
	}
	routes := r.routes(t)
	if len(routes) != 2 {
		t.Fatalf("routes %+v", routes)
	}
	if m := routes[1]; m.By != named.ByOwner || m.How != named.HowMoved || m.Words != id || m.To != docs.id || m.Text != "the footer overlaps on phones" {
		t.Errorf("the move %+v", m)
	} else if len(m.Roster) != 2 || m.Roster[0].ID != web.id || m.Roster[1].ID != docs.id {
		t.Errorf("the roster as the request came, with where it went: %+v", m.Roster)
	}
	if _, err := r.c.forwardWords(ipc.ForwardArgs{Words: id, To: web.id, From: enki.id}); err == nil || !strings.Contains(err.Error(), "moved") {
		t.Errorf("handed on after the user moved them: %v", err)
	}

	// To a new session, away, and back to it: new each time it goes there.
	n, err := r.c.rerouteWords(ipc.RerouteArgs{Words: id, To: ipc.ForwardTo, Profile: "+local"})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.started) != 1 || r.started[0].Profile != "local" || r.started[0].Task != "the footer overlaps on phones" || n.Left != "Write the Docs" {
		t.Errorf("started %+v, %+v", r.started, n)
	}
	if _, err := r.c.rerouteWords(ipc.RerouteArgs{Words: id, To: web.id}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.c.rerouteWords(ipc.RerouteArgs{Words: id, To: n.Session.ID}); err != nil {
		t.Fatal(err)
	}
	routes = r.routes(t)
	if len(routes) != 5 || routes[2].To != named.ToNew || routes[3].To != web.id || routes[4].To != named.ToNew {
		t.Errorf("routes %+v", routes)
	}
	for _, l := range routes[2:] {
		if slices.ContainsFunc(l.Roster, func(s named.Seat) bool { return s.ID == n.Session.ID }) {
			t.Errorf("a session started for the request is never in its roster: %+v", l.Roster)
		}
	}
}

func TestTheUserSendsOnARequestTheOrchestratorStillHolds(t *testing.T) {
	r := newFrontRig(t, time.Minute)
	enki := r.enki()
	web := among(r.c, &session{id: "s0000000000w1", name: "Fix the Footer", bracket: true})
	if _, _, took := r.take(t, "and the header"); !took {
		t.Fatal("not taken")
	}
	id, _ := r.day(t)[0]["id"].(string)
	got, err := r.c.rerouteWords(ipc.RerouteArgs{Session: enki.id, To: web.id})
	if err != nil || got.Words != id || got.Session.ID != web.id || got.Left != "Enki" {
		t.Fatalf("moved: %+v %v", got, err)
	}
	r.mu.Lock()
	typed := slices.Clone(r.typed)
	r.mu.Unlock()
	if len(typed) != 3 || typed[1] != web.id+": and the header" || typed[2] != enki.id+": [front door] Your user sent words "+id+" on themselves, to Fix the Footer (s0000000000w1): don’t hand them on." {
		t.Errorf("typed %q", typed)
	}
	r.c.front.mu.Lock()
	timer := r.c.front.timers[id]
	r.c.front.mu.Unlock()
	if timer != nil {
		t.Error("the wait goes on for words the user sent on")
	}
	if routes := r.routes(t); len(routes) != 1 || routes[0].By != named.ByOwner || routes[0].How != named.HowMoved || routes[0].To != web.id {
		t.Errorf("routes %+v", routes)
	}
	if _, err := r.c.forwardWords(ipc.ForwardArgs{Words: id, To: ipc.ForwardTo, From: enki.id}); err == nil {
		t.Error("the orchestrator handed on words the user sent on")
	}
}

func TestOnlyTheUserMovesARequest(t *testing.T) {
	r := newFrontRig(t, time.Minute)
	among(r.c, &session{id: "s0000000000w1", name: "Fix the Footer", bracket: true})
	// This test's own parent stands for an agent's host.
	r.c.snap = tmux.Snapshot{Panes: []tmux.Pane{{ID: "%1", Role: tmux.RoleAgent, PID: os.Getppid()}}}
	raw, err := json.Marshal(ipc.RerouteArgs{Session: "s0000000000w1", To: ipc.ForwardTo})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.c.CallFrom(os.Getpid(), ipc.OpReroute, raw); err == nil || !strings.Contains(err.Error(), "An agent can't move a request") {
		t.Errorf("asked for by an agent: %v", err)
	}
	if _, err := r.c.input(ipc.InputArgs{Text: ":reroute new", Session: "s0000000000w1"}, os.Getpid()); err == nil || !strings.Contains(err.Error(), "An agent can't move a request") {
		t.Errorf("typed by an agent: %v", err)
	}
	// The user's own call gets as far as the request, which there is none of.
	var e *ipc.Error
	if _, err := r.c.CallFrom(0, ipc.OpReroute, raw); !errors.As(err, &e) || e.Code != ipc.CodeNotFound {
		t.Errorf("the user's: %v", err)
	}
}

func TestTheFrontDoorStandsAsideInTheOrchestratorsNight(t *testing.T) {
	r := newFrontRig(t, time.Minute)
	r.enki()
	end := r.night(-time.Hour, time.Hour)
	p, _, took := r.take(t, "check the build")
	if took || p.why != "it sleeps until "+end {
		t.Fatalf("in its night: took %v, why %q", took, p.why)
	}
	s := ipc.Session{ID: "s0000000000n1", Name: "Check the Build"}
	if res, _ := r.c.frontAfter(p, ipc.InputResult{Did: ipc.InputSpawned, Session: &s, Text: "Started Check the Build."}, nil); res.Text != "Started Check the Build. Enki didn’t take it: it sleeps until "+end+"." {
		t.Errorf("the notice: %q", res.Text)
	}

	// Nor does it take words its night would find waiting, or its turn on them.
	end = r.night(3*time.Minute, 2*time.Hour)
	if p, _, took := r.take(t, "and the tests"); took || p.why != "it sleeps until "+end {
		t.Errorf("before its night: took %v, why %q", took, p.why)
	}
	r.mu.Lock()
	typed := len(r.typed)
	r.mu.Unlock()
	if typed != 0 || len(r.c.front.words) != 0 {
		t.Errorf("typed %d, words %d", typed, len(r.c.front.words))
	}

	// Further off, it takes them.
	r.night(time.Hour, 2*time.Hour)
	if _, _, took := r.take(t, "and the docs"); !took {
		t.Error("not taken by day")
	}
}

func TestNothingTypesToTheOrchestratorInItsNight(t *testing.T) {
	r := newFrontRig(t, time.Hour)
	enki := r.enki()
	web := among(r.c, &session{id: "s0000000000w1", name: "Fix the Footer", bracket: true})
	for _, text := range []string{"check the build", "and the header"} {
		if _, _, took := r.take(t, text); !took {
			t.Fatalf("%q not taken", text)
		}
	}
	day := r.day(t)
	late, held := day[0]["id"].(string), day[1]["id"].(string)
	r.night(-time.Hour, time.Hour)

	// Words late in its night start, and it isn't told.
	r.c.frontTimeout(late)
	// Words the user sends on in its night go, and it isn't told.
	if got, err := r.c.rerouteWords(ipc.RerouteArgs{Words: held, To: web.id}); err != nil || got.Untold != "" {
		t.Fatalf("moved: %+v %v", got, err)
	}
	r.mu.Lock()
	typed, started := slices.Clone(r.typed), len(r.started)
	r.mu.Unlock()
	if started != 1 || len(typed) != 3 || typed[2] != web.id+": and the header" {
		t.Errorf("started %d, typed %q", started, typed)
	}
	for _, l := range typed[2:] {
		if strings.HasPrefix(l, enki.id) {
			t.Errorf("typed in its night: %q", l)
		}
	}
}

func TestARestingOrchestratorWakesForAPlainTask(t *testing.T) {
	r := newFrontRig(t, time.Minute)
	frozen := among(r.c, &session{id: "s0000000000e0", name: "Enki", profile: "enki", bracket: true, track: track{activity: done, rest: &event.Event{}, frozen: &event.Event{}}})
	if p, _, took := r.take(t, "check the build"); took {
		t.Fatalf("a frozen card took it: %q", p.why)
	}
	resting := among(r.c, &session{id: "s0000000000e1", name: "Enki", profile: "enki", bracket: true, track: track{activity: done, rest: &event.Event{}}})
	if _, _, took := r.take(t, "and the tests"); !took {
		t.Fatal("a resting card didn’t take it")
	}
	ready := among(r.c, &session{id: "s0000000000e2", name: "Enki", profile: "enki", bracket: true, track: track{activity: done, viewed: true}})
	if _, _, took := r.take(t, "and the docs"); !took {
		t.Fatal("not taken")
	}
	r.mu.Lock()
	typed := slices.Clone(r.typed)
	r.mu.Unlock()
	if len(typed) != 2 || !strings.HasPrefix(typed[0], resting.id+": ") || !strings.HasPrefix(typed[1], ready.id+": ") {
		t.Errorf("typed %q (frozen %s)", typed, frozen.id)
	}
}
