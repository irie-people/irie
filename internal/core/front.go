package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	irie "github.com/irie-people/irie/core"
	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/config"
	"github.com/irie-people/irie/internal/filetx"
	"github.com/irie-people/irie/internal/ipc"
	"github.com/irie-people/irie/internal/named"
	"github.com/irie-people/irie/internal/raphael"
)

// The front door (DESIGN §4.25): with an orchestrator, a named agent with
// front = true, each plain task the user types in a task bar goes to a
// ready session of the agent's first, as words with an id. The agent hands
// the words on by that id (irie ctl forward), so what arrives is exactly
// what the user typed, and counts as theirs. A task is never held up: with
// no session of the agent's ready, it starts as it always did, and one the
// agent has not handed on within its front_timeout starts too. Every task
// the user types is written down as a route line in the agent's day
// record, by whoever routed it, for its nights to learn from the user's
// routing alone (named.Route).

// frontEvery is how often, in seconds, the core looks for words whose wait
// is over: their timer is lost when the core restarts.
const frontEvery = 5

// frontKeep is how long words that were dealt with stay on record, so a
// late forward is told what became of them.
const frontKeep = 24 * time.Hour

// frontFile is where the front door keeps its words, in the state folder.
const frontFile = "front.json"

// The states of words at the front door.
const (
	frontWaiting   = "waiting"   // with the orchestrator, not handed on yet
	frontHanding   = "handing"   // being handed on now
	frontForwarded = "forwarded" // the orchestrator handed them on
	frontStarted   = "started"   // Irie started them, as the wait was over
	frontMoved     = "moved"     // the user moved them
)

// What a task typed in a task bar is to the front door.
const (
	frontNone = iota // not the user's typed task, or no orchestrator
	frontOwn         // the user routed it: its own place, agent, model, name, tutor, or the top
	frontTake        // a plain task, for the orchestrator to hand on
)

// frontWords are words that came through the front door.
type frontWords struct {
	ID      string        `json:"id"`
	Text    string        `json:"text"`
	Args    ipc.SpawnArgs `json:"args"` // the task as the task bar sent it, to start as it would have
	At      time.Time     `json:"at"`
	Until   time.Time     `json:"until"`   // when Irie starts it, if the orchestrator has not handed it on
	Agent   string        `json:"agent"`   // the orchestrator, by its name in the config
	Session string        `json:"session"` // the orchestrator's session the words went to
	Roster  []named.Seat  `json:"roster"`
	State   string        `json:"state"`
	To      string        `json:"to,omitempty"` // the session that took them
	Done    time.Time     `json:"done,omitzero"`
	Born    []string      `json:"born,omitempty"` // the sessions started for them
}

// frontDoor is the front door's state.
type frontDoor struct {
	mu     sync.Mutex
	words  map[string]*frontWords // by id; nil until read from frontFile
	timers map[string]*time.Timer
	// handing are the words being handed on in this core: words left
	// handing in frontFile were in the hands of a core that stopped.
	handing map[string]bool
	// typeTo and start stand in for send and spawn in tests: how the door
	// types to a session's agent, and starts a task.
	typeTo func(id, text string) error
	start  func(a ipc.SpawnArgs) (ipc.Session, error)
}

// frontPass is what the front door made of one typed task.
type frontPass struct {
	kind   int
	agent  named.Agent // the orchestrator
	args   ipc.SpawnArgs
	roster []named.Seat
	at     time.Time
	why    string // why the orchestrator did not take a plain task
}

// frontAgent is the orchestrator: the named agent with front = true whose
// charge reads, and its front_timeout.
func (c *Core) frontAgent() (named.Agent, time.Duration, bool) {
	for name, a := range c.cfg().Agents {
		if !a.Front {
			continue
		}
		ag, ok := c.namedNow()[name]
		if !ok || !ag.OK() {
			return named.Agent{}, 0, false
		}
		wait := a.FrontTimeout
		if wait <= 0 {
			wait = config.DefaultFrontTimeout
		}
		return ag, wait, true
	}
	return named.Agent{}, 0, false
}

// frontOf says what the front door makes of in, read as the spawn sa, from
// process peer: the user's own routing, a plain task for the
// orchestrator, or nothing of its business. Only the user's typed task is
// its business: never an agent's, a bench's or a jot taken apart.
func (c *Core) frontOf(in ipc.InputArgs, sa ipc.SpawnArgs, peer int) frontPass {
	if !sa.Jot || sa.Apart != "" || sa.Unattended || sa.From != "" || sa.Delegate {
		return frontPass{}
	}
	ag, _, ok := c.frontAgent()
	if !ok || c.fromAgent(peer) {
		return frontPass{}
	}
	p := frontPass{kind: frontTake, agent: ag, args: sa, at: time.Now()}
	if ownRouting(in, sa) {
		p.kind = frontOwn
	}
	p.roster = c.frontRoster(ag.Name)
	return p
}

// ownRouting reports whether the user routed the task themselves: its words
// name a place, an agent, a tutor mode, a skill or a name of its own, the
// client picked an agent or a model for it, or it goes to the top. The
// task bar's menus' place and tutor mode are where a task runs when it
// says nothing, not a routing.
func ownRouting(in ipc.InputArgs, sa ipc.SpawnArgs) bool {
	return sa.Top || sa.Name != "" || sa.Skill != "" || sa.Anon != "" || sa.Model != "" || sa.Profile != "" ||
		sa.Tutor != in.Tutor || sa.Repo != in.Repo || sa.InPlace != in.InPlace
}

// frontRoster is the sessions open now, in the list's order, but the
// orchestrator's own: each with its name and who wrote the name.
func (c *Core) frontRoster(agent string) []named.Seat {
	type row struct {
		id, name, model    string
		pinned, local      bool
		orchestrator, gone bool
	}
	c.mu.Lock()
	var rows []row
	for _, s := range c.list() {
		x := c.sessions[s.ID]
		if x == nil {
			continue
		}
		rows = append(rows, row{id: x.id, name: x.name, model: x.model, pinned: x.named, local: x.local, orchestrator: c.namedOf(x) == agent, gone: x.dead})
	}
	c.mu.Unlock()
	seats := []named.Seat{}
	for _, r := range rows {
		if r.orchestrator || r.gone {
			continue
		}
		seats = append(seats, named.Seat{ID: r.id, Label: r.name, By: c.nameBy(r.id, r.name, r.pinned, r.local, r.model)})
	}
	return seats
}

// nameBy is who wrote a session's name, as far as Irie knows. Irie does
// not yet keep who chose a name, the user or an agent, by rename or at
// spawn, nor who typed the task whose first line names a session: those
// are unknown and task, never the user's, so that nothing an agent wrote
// passes for the user's words. The title Claude Code gave the
// conversation is the model's: claude, or local:MODEL on a local model.
func (c *Core) nameBy(id, name string, pinned, local bool, model string) string {
	if pinned {
		return "unknown"
	}
	if b, err := os.ReadFile(c.paths.TaskFile(id)); err == nil && numberedOf(name, title(string(b))) {
		return "task"
	}
	if local {
		return "local:" + model
	}
	return "claude"
}

// frontTake gives a plain task to the orchestrator, when a session of its
// is ready for it, and reports whether it took it. When none is, p.why
// says why, and the task goes on as it would without a front door.
func (c *Core) frontTake(p *frontPass, st irie.Step) (ipc.InputResult, bool) {
	if p.kind != frontTake {
		return ipc.InputResult{}, false
	}
	_, wait, _ := c.frontAgent()
	now := time.Now()
	if until, asleep := c.frontAsleep(now, wait); asleep {
		p.why = "it sleeps until " + until.Format("15:04")
		return ipc.InputResult{}, false
	}
	w := &frontWords{ID: "w" + newID(now)[1:], Text: p.args.Task, Args: p.args, At: now, Until: now.Add(wait), Agent: p.agent.Name, Roster: p.roster, State: frontWaiting}
	msg := frontMessage(w.ID, w.Text)
	id, name, why := c.frontSession(p.agent, msg)
	if id == "" {
		p.why = why
		return ipc.InputResult{}, false
	}
	w.Session = id
	c.front.mu.Lock()
	c.frontLoad()
	c.front.words[w.ID] = w
	c.frontSave()
	c.front.mu.Unlock()
	if err := c.frontType(id, msg); err != nil {
		c.front.mu.Lock()
		delete(c.front.words, w.ID)
		c.frontSave()
		c.front.mu.Unlock()
		p.why = plain(err)
		return ipc.InputResult{}, false
	}
	// The user's words to the orchestrator, for its night, with their id.
	if err := named.AppendDay(p.agent.Home, now, named.Words{Kind: "words", ID: w.ID, At: now.UTC(), Session: id, Text: w.Text}); err != nil {
		c.log.Warn("front: the user's words", "agent", p.agent.Name, "err", err)
	}
	c.front.mu.Lock()
	c.frontArm(w)
	c.front.mu.Unlock()
	c.log.Info("front: sent", "words", w.ID, "agent", p.agent.Name, "session", id, "chars", len(w.Text))
	s := ipc.Session{ID: id, Name: name}
	c.mu.Lock()
	if x := c.sessions[id]; x != nil {
		s = x.wire()
	}
	c.mu.Unlock()
	return ipc.InputResult{Did: ipc.InputSent, Op: ipc.OpSend, Session: &s, Text: p.agent.Mark() + " has it, to hand on."}, true
}

// frontMessage is what the orchestrator is typed for words id: a line of
// Irie's, with the command that hands them on, then the words as typed.
func frontMessage(id, text string) string {
	return fmt.Sprintf("[front door] Words %s, from the task bar. Hand them on: %s ctl forward %s SESSION|new [+PROFILE] [@REPO] --why \"…\"\n\n%s", id, brand.Slug, id, text)
}

// frontSession is the orchestrator's session that can take msg now: one
// that runs as the agent, its agent at its prompt rather than at work when
// both are there. With none, why says why.
func (c *Core) frontSession(ag named.Agent, msg string) (id, name, why string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	why = "no session of its is open"
	var busy, resting *session
	for _, s := range c.list() {
		x := c.sessions[s.ID]
		if x == nil || x.dead || c.namedOf(x) != ag.Name {
			continue
		}
		if rests, frozen := c.resting(x.id); rests && !frozen {
			// As after its night: the message wakes it (send, rest.go).
			if resting == nil {
				resting = x
			}
			continue
		}
		if err := c.sendable(x, msg); err != nil {
			why = plain(err)
			continue
		}
		if s.State != ipc.StateWorking {
			return x.id, x.name, ""
		}
		if busy == nil {
			busy = x
		}
	}
	if busy != nil {
		return busy.id, busy.name, ""
	}
	if resting != nil {
		return resting.id, resting.name, ""
	}
	return "", "", why
}

// frontWindDown is how long before its night the front door stands aside,
// beyond the words' wait: the orchestrator's turn may run on a while after
// its words are handed on or started, and a card of its at work holds its
// night back (namedNights).
const frontWindDown = 5 * time.Minute

// frontAsleep says whether the orchestrator's night has its hours now, or
// will before words taken now are done with, their wait and frontWindDown
// later, and when those hours end: the trod shift's, in which the named
// agents sleep. The front door stands aside then, so the agent's cards are
// idle at its bedtime and stay so through its night. A shift around the
// clock has no such hours.
func (c *Core) frontAsleep(now time.Time, wait time.Duration) (until time.Time, asleep bool) {
	n := c.cfg().Trod
	if n.Start == n.End {
		return time.Time{}, false
	}
	for _, t := range []time.Time{now, now.Add(wait + frontWindDown)} {
		if _, to, in := n.Shift(t); in {
			return to, true
		}
	}
	return time.Time{}, false
}

// frontAfter writes down where a task the user typed went, once it went as
// it would without a front door: the user's own routing, or Irie's when
// the orchestrator could not take it, which the notice then says. A task
// added to the jot before it is Irie's reading, not a routing: it is
// written down only when it came to the orchestrator first.
func (c *Core) frontAfter(p frontPass, r ipc.InputResult, err error) (ipc.InputResult, error) {
	if p.kind == frontNone || err != nil || r.Session == nil {
		return r, err
	}
	to := ""
	switch r.Did {
	case ipc.InputSpawned:
		to = named.ToNew
	case ipc.InputAdded:
		to = r.Session.ID
	}
	line := named.Route{Kind: "route", At: p.at.UTC(), Text: p.args.Task, Roster: p.roster, To: to}
	switch {
	case to == "":
		return r, err
	case p.kind == frontOwn && to == named.ToNew:
		line.By, line.How = named.ByOwner, named.HowPicked
	case p.kind == frontTake:
		line.By, line.How = named.ByIrie, named.HowStarted
		r.Text = strings.TrimSpace(r.Text + " " + fmt.Sprintf("%s didn’t take it: %s.", p.agent.Charge.Called, p.why))
	default:
		return r, err
	}
	c.frontWrite(p.agent, line)
	return r, err
}

// frontWrite appends a route line to the orchestrator's day record.
func (c *Core) frontWrite(ag named.Agent, line named.Route) {
	if line.Roster == nil {
		line.Roster = []named.Seat{}
	}
	if err := named.AppendDay(ag.Home, line.At, line); err != nil {
		c.log.Warn("front: a route line", "agent", ag.Name, "err", err)
	}
}

// forwardWords hands on words that came through the front door (OpForward).
func (c *Core) forwardWords(a ipc.ForwardArgs) (ipc.ForwardResult, error) {
	c.front.mu.Lock()
	c.frontLoad()
	w := c.front.words[a.Words]
	if err := frontRefuses(w, a); err != nil {
		c.front.mu.Unlock()
		return ipc.ForwardResult{}, err
	}
	// Handing, in the record and in this process at once, so a sweep in
	// between never takes it for a hand-on a restart cut short.
	w.State = frontHanding
	if c.front.handing == nil {
		c.front.handing = map[string]bool{}
	}
	c.front.handing[w.ID] = true
	c.frontSave()
	c.front.mu.Unlock()

	s, err := c.frontHandOn(w, a)
	c.front.mu.Lock()
	delete(c.front.handing, w.ID)
	if err != nil {
		// Back to the orchestrator; its wait goes on, or ends at once.
		w.State = frontWaiting
		c.frontSave()
		late := !time.Now().Before(w.Until)
		c.front.mu.Unlock()
		if late {
			go c.frontTimeout(w.ID)
		}
		return ipc.ForwardResult{}, err
	}
	w.State, w.To, w.Done = frontForwarded, s.ID, time.Now()
	if a.To == ipc.ForwardTo {
		w.Born = append(w.Born, s.ID)
	}
	c.frontStop(w.ID)
	c.frontSave()
	c.front.mu.Unlock()
	to := s.ID
	if a.To == ipc.ForwardTo {
		to = named.ToNew
	}
	ag := c.namedNow()[w.Agent]
	c.frontWrite(ag, named.Route{Kind: "route", At: time.Now().UTC(), By: w.Agent, How: named.HowForwarded, Words: w.ID, Text: w.Text, Roster: w.Roster, To: to})
	var lines []string
	if why := strings.TrimSpace(a.Why); why != "" {
		lines = append(lines, cleanText(why, 200))
	}
	c.tell(ipc.Tell{ID: "front:" + w.ID, From: w.Agent, At: time.Now(), Level: raphael.Note, Text: fmt.Sprintf("%s sent “%s” to %s.", frontMark(ag, w.Agent), title(w.Text), s.Name), Lines: lines})
	c.log.Info("front: forwarded", "words", w.ID, "to", s.ID, "new", a.To == ipc.ForwardTo)
	return ipc.ForwardResult{Session: s}, nil
}

// rerouteWords moves a request that came through the front door to
// another session, or to a new one, and tells whoever had it (OpReroute).
// A move is the user's own routing, written down by owner; CallFrom and
// input refuse an agent's.
func (c *Core) rerouteWords(a ipc.RerouteArgs) (ipc.RerouteResult, error) {
	c.front.mu.Lock()
	c.frontLoad()
	w, err := c.frontHeld(a)
	if err != nil {
		c.front.mu.Unlock()
		return ipc.RerouteResult{}, err
	}
	was, left := w.State, w.To
	if was == frontWaiting {
		left = w.Session
	}
	w.State = frontHanding
	if c.front.handing == nil {
		c.front.handing = map[string]bool{}
	}
	c.front.handing[w.ID] = true
	c.frontSave()
	c.front.mu.Unlock()

	s, err := c.frontHandOn(w, ipc.ForwardArgs{Words: w.ID, To: a.To, Profile: a.Profile, Repo: a.Repo, InPlace: a.InPlace, Space: a.Space, Lead: a.Lead})
	c.front.mu.Lock()
	delete(c.front.handing, w.ID)
	if err != nil {
		// As they were; words the orchestrator holds may be late now.
		w.State = was
		c.frontSave()
		late := was == frontWaiting && !time.Now().Before(w.Until)
		c.front.mu.Unlock()
		if late {
			go c.frontTimeout(w.ID)
		}
		return ipc.RerouteResult{}, err
	}
	to := s.ID
	if a.To == ipc.ForwardTo || slices.Contains(w.Born, s.ID) {
		// Back to a session started for them is new, too.
		to = named.ToNew
	}
	w.State, w.To, w.Done = frontMoved, s.ID, time.Now()
	if a.To == ipc.ForwardTo {
		w.Born = append(w.Born, s.ID)
	}
	c.frontStop(w.ID)
	c.frontSave()
	roster := w.Roster
	c.front.mu.Unlock()

	ag := c.namedNow()[w.Agent]
	c.frontWrite(ag, named.Route{Kind: "route", At: time.Now().UTC(), By: named.ByOwner, How: named.HowMoved, Words: w.ID, Text: w.Text, Roster: c.frontSeat(roster, w.Agent, to), To: to})
	r := ipc.RerouteResult{Words: w.ID, Title: title(w.Text), Session: s}
	// Whoever had the request hears where it went, in Irie's own line.
	line := fmt.Sprintf("[front door] Your user moved “%s” to %s (%s): leave it to that session.", r.Title, s.Name, s.ID)
	if was == frontWaiting {
		line = fmt.Sprintf("[front door] Your user sent words %s on themselves, to %s (%s): don’t hand them on.", w.ID, s.Name, s.ID)
	}
	c.mu.Lock()
	x := c.sessions[left]
	if x != nil && !x.dead {
		r.Left = x.name
	}
	c.mu.Unlock()
	if _, asleep := c.frontAsleep(time.Now(), 0); r.Left != "" && !(was == frontWaiting && asleep) {
		if err := c.frontType(left, line); err != nil {
			r.Untold = plain(err)
		}
	}
	c.log.Info("front: moved", "words", w.ID, "from", left, "to", s.ID, "new", to == named.ToNew)
	return r, nil
}

// errAgentMoves refuses a move from an agent's process.
var errAgentMoves = ipc.Errorf(ipc.CodeBadArgs, "An agent can't move a request: a move is your user's own routing, which the orchestrator learns from. Hand on words it gave you with `%s ctl forward`.", brand.Slug)

// frontHeld finds the request a moves, and says why it may not move, if
// not: the words of a's id, else those last handed to a.Session, or held
// by it while it is the orchestrator's. The caller holds c.front.mu.
func (c *Core) frontHeld(a ipc.RerouteArgs) (*frontWords, error) {
	var w *frontWords
	switch {
	case a.Words != "":
		if w = c.front.words[a.Words]; w == nil {
			return nil, ipc.Errorf(ipc.CodeNotFound, "no words %s came through the front door", a.Words)
		}
	case a.Session == "":
		return nil, ipc.Errorf(ipc.CodeBadArgs, "say which request to move: its words, or the session it is in")
	default:
		for _, x := range c.front.words {
			// Words being handed on count, to be refused below.
			went := x.To == a.Session && x.State != frontWaiting
			held := x.Session == a.Session && x.To == "" && (x.State == frontWaiting || x.State == frontHanding)
			if (went || held) && (w == nil || x.At.After(w.At)) {
				w = x
			}
		}
		if w == nil {
			return nil, ipc.Errorf(ipc.CodeNotFound, "no request that came through the front door is in session %s", a.Session)
		}
	}
	switch {
	case w.State == frontHanding:
		return nil, ipc.Errorf(ipc.CodeBusy, "words %s are being handed on now", w.ID)
	case w.State == frontStarted && w.Done.IsZero():
		return nil, ipc.Errorf(ipc.CodeBusy, "words %s are being started now", w.ID)
	case a.To == "":
		return nil, ipc.Errorf(ipc.CodeBadArgs, "say where the request goes: a session, or new")
	case a.To != ipc.ForwardTo && a.To == w.To && w.State != frontWaiting:
		return nil, ipc.Errorf(ipc.CodeBadArgs, "the request is in %s already", w.To)
	}
	return w, nil
}

// frontSeat is roster with session to's seat, as it is now, when roster
// lacks it: a session opened after the request came.
func (c *Core) frontSeat(roster []named.Seat, agent, to string) []named.Seat {
	if to == named.ToNew || slices.ContainsFunc(roster, func(s named.Seat) bool { return s.ID == to }) {
		return roster
	}
	for _, s := range c.frontRoster(agent) {
		if s.ID == to {
			return append(slices.Clone(roster), s)
		}
	}
	return roster
}

// frontRefuses says why words w may not be handed on as a asks, if not.
// The caller holds c.front.mu.
func frontRefuses(w *frontWords, a ipc.ForwardArgs) error {
	switch {
	case w == nil:
		return ipc.Errorf(ipc.CodeNotFound, "no words %s came through the front door", a.Words)
	case a.From != "" && a.From != w.Session:
		return ipc.Errorf(ipc.CodeBadArgs, "words %s went to %s: only that session may hand them on", w.ID, w.Session)
	case w.State == frontHanding:
		return ipc.Errorf(ipc.CodeBusy, "words %s are being handed on now", w.ID)
	case w.State == frontForwarded:
		return ipc.Errorf(ipc.CodeBadArgs, "words %s went to %s already", w.ID, w.To)
	case w.State == frontStarted:
		return ipc.Errorf(ipc.CodeBadArgs, "words %s waited too long, so %s started them itself, as %s: don’t hand them on", w.ID, brand.Name, w.To)
	case w.State == frontMoved:
		return ipc.Errorf(ipc.CodeBadArgs, "your user moved words %s to %s themselves: don’t hand them on", w.ID, w.To)
	case a.To == "":
		return ipc.Errorf(ipc.CodeBadArgs, "say where the words go: a session, or new")
	case a.To == w.Session:
		return ipc.Errorf(ipc.CodeBadArgs, "words %s are with %s already: hand them on to another session, or new", w.ID, w.Session)
	}
	return nil
}

// frontHandOn takes w's words to the session a names, as the user's own
// message, or starts a new session with them as its task, as the task bar
// would have, with what a changes.
func (c *Core) frontHandOn(w *frontWords, a ipc.ForwardArgs) (ipc.Session, error) {
	if a.To == ipc.ForwardTo {
		args := w.Args
		if a.Profile != "" {
			args.Profile = strings.TrimPrefix(a.Profile, "+")
		}
		if a.Repo != "" {
			args.Repo, args.InPlace = a.Repo, a.InPlace
		}
		if a.Space != "" {
			args.Space = a.Space
		}
		if a.Lead != "" {
			args.Lead = a.Lead
		}
		return c.frontStart(args)
	}
	c.mu.Lock()
	x := c.sessions[a.To]
	orchestrator := x != nil && c.namedOf(x) == w.Agent
	c.mu.Unlock()
	switch {
	case x == nil:
		return ipc.Session{}, ipc.Errorf(ipc.CodeNotFound, "no session %q", a.To)
	case orchestrator:
		return ipc.Session{}, ipc.Errorf(ipc.CodeBadArgs, "%s runs as the orchestrator: hand the words on to another session, or new", a.To)
	}
	if err := c.frontType(a.To, w.Text); err != nil {
		return ipc.Session{}, err
	}
	// The user's words, where they arrive.
	c.markWord(a.To)
	c.dayWords(a.To, w.Text)
	c.mu.Lock()
	defer c.mu.Unlock()
	if x := c.sessions[a.To]; x != nil {
		return x.wire(), nil
	}
	return ipc.Session{ID: a.To}, nil
}

// frontType types text to session id's agent as the user's message, as
// send does.
func (c *Core) frontType(id, text string) error {
	if f := c.front.typeTo; f != nil {
		return f(id, text)
	}
	return c.send(ipc.SendArgs{Session: id, Text: text})
}

// frontStart starts a task as the user's own, as a task typed in a task
// bar starts, but on its own: never added to the jot before it.
func (c *Core) frontStart(a ipc.SpawnArgs) (ipc.Session, error) {
	a.Jot, a.Apart = false, ""
	if f := c.front.start; f != nil {
		return f(a)
	}
	s, err := c.spawn(a, true)
	if err != nil {
		return s, err
	}
	c.recordAction(actSpawn, s.ID, nil)
	c.markWord(s.ID)
	c.dayWords(s.ID, a.Task)
	return s, nil
}

// frontTimeout starts words the orchestrator has not handed on in time,
// as the task bar would have, says so, and tells the orchestrator.
func (c *Core) frontTimeout(id string) {
	c.front.mu.Lock()
	c.frontLoad()
	w := c.front.words[id]
	if w == nil || w.State != frontWaiting {
		c.front.mu.Unlock()
		return
	}
	w.State = frontStarted
	c.frontStop(id)
	c.frontSave()
	c.front.mu.Unlock()

	ag := c.namedNow()[w.Agent]
	s, err := c.frontStart(w.Args)
	c.front.mu.Lock()
	w.To, w.Done = s.ID, time.Now()
	if err == nil {
		w.Born = append(w.Born, s.ID)
	}
	c.frontSave()
	c.front.mu.Unlock()
	mark := frontMark(ag, w.Agent)
	if err != nil {
		c.log.Warn("front: start", "words", id, "err", err)
		c.tell(ipc.Tell{ID: "front:" + id, From: w.Agent, At: time.Now(), Level: raphael.Warn, Text: fmt.Sprintf("%s didn’t hand on “%s” in time, and it couldn’t start: %s.", mark, title(w.Text), plain(err)), Lines: []string{"Type it again."}})
		return
	}
	c.frontWrite(ag, named.Route{Kind: "route", At: time.Now().UTC(), By: named.ByIrie, How: named.HowStarted, Words: w.ID, Text: w.Text, Roster: w.Roster, To: named.ToNew})
	c.tell(ipc.Tell{ID: "front:" + id, From: w.Agent, At: time.Now(), Level: raphael.Note, Text: fmt.Sprintf("%s didn’t hand on “%s” in time, so it started on its own, as %s.", mark, title(w.Text), s.Name)})
	c.log.Info("front: started", "words", id, "session", s.ID)
	// So that it never hands them on a second time; in its night, forward
	// refuses them without a word typed that would keep its card at work.
	if _, asleep := c.frontAsleep(time.Now(), 0); asleep {
		return
	}
	if err := c.frontType(w.Session, fmt.Sprintf("[front door] Words %s waited too long, so %s started them on their own, as %s (%s). Don’t hand them on.", id, brand.Name, s.Name, s.ID)); err != nil {
		c.log.Info("front: telling the orchestrator", "words", id, "err", err)
	}
}

// frontMark is how the orchestrator shows in a notice.
func frontMark(ag named.Agent, name string) string {
	if m := ag.Mark(); m != "" {
		return m
	}
	return name
}

// frontArm starts w's timer. The caller holds c.front.mu.
func (c *Core) frontArm(w *frontWords) {
	if c.front.timers == nil {
		c.front.timers = map[string]*time.Timer{}
	}
	id := w.ID
	c.frontStop(id)
	c.front.timers[id] = time.AfterFunc(max(0, time.Until(w.Until)), func() { c.frontTimeout(id) })
}

// frontStop stops words id's timer. The caller holds c.front.mu.
func (c *Core) frontStop(id string) {
	if t := c.front.timers[id]; t != nil {
		t.Stop()
		delete(c.front.timers, id)
	}
}

// frontSweep starts the words whose wait is over and that have no timer,
// as after the core restarted, and forgets words dealt with long ago.
func (c *Core) frontSweep() {
	now := time.Now()
	c.front.mu.Lock()
	c.frontLoad()
	var due []string
	var lost []*frontWords
	changed := false
	for id, w := range c.front.words {
		switch {
		case w.State == frontWaiting && c.front.timers[id] == nil:
			if now.Before(w.Until) {
				c.frontArm(w)
			} else {
				due = append(due, id)
			}
		case w.State == frontHanding && !c.front.handing[id]:
			// A hand-on that a core went down in the middle of: it may
			// have gone, so it is not started again, and the user is told.
			w.State, w.Done = frontStarted, now
			lost = append(lost, w)
			changed = true
		case w.State != frontWaiting && w.State != frontHanding && now.Sub(w.At) > frontKeep:
			delete(c.front.words, id)
			changed = true
		}
	}
	if changed {
		c.frontSave()
	}
	c.front.mu.Unlock()
	slices.Sort(due)
	for _, id := range due {
		c.frontTimeout(id)
	}
	for _, w := range lost {
		c.tell(ipc.Tell{ID: "front:" + w.ID, From: w.Agent, At: now, Level: raphael.Warn, Text: fmt.Sprintf("%s restarted while “%s” was handed on, so it may not have gone.", brand.Name, title(w.Text)), Lines: []string{"Look for it, or type it again."}})
	}
}

// plain is err's text to follow a colon: without the full stop it may end
// with.
func plain(err error) string {
	return strings.TrimSuffix(strings.TrimSpace(err.Error()), ".")
}

// frontLoad reads the front door's words, once. The caller holds
// c.front.mu.
func (c *Core) frontLoad() {
	if c.front.words != nil {
		return
	}
	c.front.words = map[string]*frontWords{}
	b, err := os.ReadFile(filepath.Join(c.paths.State, frontFile))
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			c.log.Warn("front: reading", "err", err)
		}
		return
	}
	var ws []*frontWords
	if err := json.Unmarshal(b, &ws); err != nil {
		c.log.Warn("front: reading", "err", err)
		return
	}
	for _, w := range ws {
		if w != nil && w.ID != "" {
			c.front.words[w.ID] = w
		}
	}
}

// frontSave writes the front door's words, oldest first. The caller holds
// c.front.mu.
func (c *Core) frontSave() {
	ws := make([]*frontWords, 0, len(c.front.words))
	for _, w := range c.front.words {
		ws = append(ws, w)
	}
	slices.SortFunc(ws, func(a, b *frontWords) int { return strings.Compare(a.ID, b.ID) })
	b, err := json.Marshal(ws)
	if err == nil {
		err = filetx.Replace(filepath.Join(c.paths.State, frontFile), b, 0o600)
	}
	if err != nil {
		c.log.Warn("front: saving", "err", err)
	}
}
