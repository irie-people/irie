package core

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/config"
	"github.com/irie-people/irie/internal/event"
	"github.com/irie-people/irie/internal/harness"
	"github.com/irie-people/irie/internal/ipc"
	"github.com/irie-people/irie/internal/named"
	"github.com/irie-people/irie/internal/sleep"
)

// The user's named agents (DESIGN §4.25) are lasting specialists of their
// own, each with a home that a night tool of theirs works in while it
// sleeps. The core reads what it needs of each home (internal/named). It
// gives +NAME a profile, runs that profile's sessions as the agent, and
// puts the agent on call in its projects. It gives the agent its night
// after the arch agents', rests its cards for the night, and wakes them
// into a new conversation after. It writes down the user's own words to
// the agent, for its night to learn from.

// namedEvery is how often, in seconds, the core reads the agents' homes
// again and sees to their nights.
const namedEvery = 30

// nightHold is how long a card of a named agent's own at work holds back
// the nights after its in the user's order (DESIGN §4.25). A card can work
// for hours: the nights behind one waited all of 10 and 11 Dec 2026 and
// none of the eight agents slept. Its own night still waits for the card,
// however long it takes, and is tried at every look.
const nightHold = 15 * time.Minute

// namedRetry is how long a named agent's night waits after a start that
// came to nothing: its night said not yet, or it could not start.
const namedRetry = 30 * time.Minute

// freshName is the mark a named agent's morning leaves in the folder of
// each card of its that rested through its night: the conversation that
// card must not carry on (wakesFresh).
const freshName = "wake-fresh"

// namedNow is the named agents as the core last read them, by name.
func (c *Core) namedNow() map[string]named.Agent {
	if m := c.named.Load(); m != nil {
		return *m
	}
	return nil
}

// loadNamed reads the named agents the config names.
func loadNamed(agents map[string]config.Agent) map[string]named.Agent {
	out := make(map[string]named.Agent, len(agents))
	hm := home()
	for name, a := range agents {
		out[name] = named.Load(name, a.Home, a.Night, hm)
	}
	return out
}

// storeNamed puts the named agents in effect with raw, the config as
// written: each one whose charge reads gets its profile (config.WithAgents).
// The caller holds c.namedMu.
func (c *Core) storeNamed(raw config.Config, agents map[string]named.Agent) {
	directors := map[string]string{}
	for name, a := range agents {
		if a.OK() {
			directors[name] = a.Charge.Director
		}
	}
	full := raw.WithAgents(directors)
	c.named.Store(&agents)
	c.conf.Store(&full)
}

// sameNamed says whether two readings of the named agents agree, whenever
// each was read.
func sameNamed(a, b map[string]named.Agent) bool {
	if len(a) != len(b) {
		return false
	}
	for name, x := range a {
		y, ok := b[name]
		x.Read, y.Read = time.Time{}, time.Time{}
		if !ok || !reflect.DeepEqual(x, y) {
			return false
		}
	}
	return true
}

// namedSweep reads the named agents' homes again, puts a change in effect,
// and sees to their nights.
func (c *Core) namedSweep() {
	raw := c.rawConf.Load()
	if raw == nil || len(raw.Agents) == 0 && len(c.namedNow()) == 0 {
		return
	}
	agents := loadNamed(raw.Agents)
	changed := false
	c.namedMu.Lock()
	if c.rawConf.Load() == raw && !sameNamed(agents, c.namedNow()) {
		c.storeNamed(*raw, agents)
		changed = true
	}
	c.namedMu.Unlock()
	if changed {
		c.mu.Lock()
		frames := c.changes()
		c.mu.Unlock()
		c.publish(frames)
	}
	c.namedNights(time.Now())
}

// namedOf is the named agent session x runs as, by its profile; "" for
// none. The caller holds c.mu.
func (c *Core) namedOf(x *session) string {
	return c.cfg().Profiles[x.profile].Agent
}

// namedAs is the named agent a session of profile p runs as, when its
// charge reads.
func (c *Core) namedAs(p config.Profile) (named.Agent, bool) {
	if p.Agent == "" {
		return named.Agent{}, false
	}
	a, ok := c.namedNow()[p.Agent]
	return a, ok && a.OK()
}

// namedMark is how session x's card shows the named agent it runs as, such
// as "⚒️ Wren"; "" for none. The caller holds c.mu.
func (c *Core) namedMark(x *session) string {
	if a, ok := c.namedNow()[c.namedOf(x)]; ok && a.OK() {
		return a.Mark()
	}
	return ""
}

// namedFor are the named agents a session of profile p brings, working in
// x's folder: the one it runs as, and those on call in that folder or in
// the repository it is a worktree of, each as Claude Code's --agents takes
// it; and the name of the one it runs as, "" for none. The caller holds
// c.mu.
func (c *Core) namedFor(p config.Profile, x *session) ([]harness.NamedAgent, string) {
	agents := c.namedNow()
	var out []harness.NamedAgent
	as := ""
	for _, name := range slices.Sorted(maps.Keys(agents)) {
		a := agents[name]
		if !a.OK() {
			continue
		}
		model := a.Charge.Model
		switch {
		case name == p.Agent:
			// The director's own model runs the session.
			as, model = name, ""
		case !a.OnCallIn(x.cwd, x.repo):
			continue
		}
		desc, prompt := a.Definition()
		out = append(out, harness.NamedAgent{Name: name, Description: desc, Prompt: prompt, Tools: a.Charge.Tools, Color: a.Charge.Color, Model: model})
	}
	return out, as
}

// namedAllow are the permission rules a session of profile p takes without
// asking, as the named agent it runs as (agents.NAME.allow).
func (c *Core) namedAllow(p config.Profile) []string {
	if p.Agent == "" {
		return nil
	}
	return slices.Clone(c.cfg().Agents[p.Agent].Allow)
}

// namedWord is what a session hears of the user's named agents as it, or
// one of its subagents, starts (DESIGN §4.25), by what it took
// (harness.ArchFile). A session that runs as one hears who it is, its last
// morning note and what its work taught it. One with agents on call hears
// who they are. A subagent that is one of them hears what the first does.
// "" for any other event. It reads the file, so the caller does not hold
// c.mu.
func (c *Core) namedWord(id string, evs []event.Event) string {
	start, sub, agentType := false, false, ""
	for _, e := range evs {
		switch {
		case e.Kind == event.SessionStarted:
			start = true
		case e.Kind == event.SubagentStarted:
			sub, agentType = true, e.Str("agent_type")
		}
	}
	if !start && !sub {
		return ""
	}
	b, err := os.ReadFile(filepath.Join(c.paths.Session(id), harness.ArchFile))
	if err != nil {
		return ""
	}
	var a harness.Arch
	if err := json.Unmarshal(b, &a); err != nil || len(a.Named) == 0 {
		return ""
	}
	agents := c.namedNow()
	if sub {
		if ag, ok := agents[agentType]; ok && ag.OK() && slices.Contains(a.Named, agentType) {
			return ag.StartNote(brand.Name)
		}
		return ""
	}
	var as string
	var on []named.Agent
	for _, name := range a.Named {
		ag, ok := agents[name]
		switch {
		case !ok || !ag.OK():
		case name == a.NamedAs:
			as = ag.StartNote(brand.Name)
		default:
			on = append(on, ag)
		}
	}
	return joinNotes(as, named.OnCallNote(brand.Name, on))
}

// dayWords writes text, the user's own words to session id, to the day
// record of the named agent the session runs as (DESIGN §4.25), for its
// night to learn from. It takes c.mu.
func (c *Core) dayWords(id, text string) {
	if strings.TrimSpace(text) == "" {
		return
	}
	c.mu.Lock()
	name := ""
	if x := c.sessions[id]; x != nil {
		name = c.namedOf(x)
	}
	c.mu.Unlock()
	a, ok := c.namedNow()[name]
	if name == "" || !ok || !a.OK() {
		return
	}
	now := time.Now()
	if err := named.AppendDay(a.Home, now, named.Words{Kind: "words", At: now.UTC(), Session: id, Text: text}); err != nil {
		c.log.Warn("named: the user's words", "agent", name, "err", err)
	}
}

// namedNights gives each named agent that sleeps its night (DESIGN §4.25),
// as `irie ctl sleep --turn` gives a night job its turn: while the arch
// agents sleep, one at a time, once a night, in the night's order. Those
// with a night_order go first, the lowest first, the arch agents' among
// them; while the night of a named agent among them is held back, those
// after it wait, until a card of its has held it back nightHold, after
// which they go on and it is still tried at every look. Then the arch
// agents with none, then the rest, the agent whose last night is oldest
// first. A card of its at work holds its night back, looked at again at
// each look; a card waiting on the user never does (DESIGN §4.25), and
// its idle cards rest before it. A night that said not yet, or stopped as
// the user came back, is tried again after namedRetry, and one that could
// start, or failed, leaves the turn to the next. The night runs apart from
// the core, so a restart of the core leaves it be. Once a night ended
// well, its morning marks the cards that rested through it to wake into a
// new conversation.
func (c *Core) namedNights(now time.Time) {
	if !c.nights.mu.TryLock() {
		return
	}
	defer c.nights.mu.Unlock()
	agents := c.namedNow()
	dir := c.sleepDir()
	var sleepers []named.Agent
	for _, name := range slices.Sorted(maps.Keys(agents)) {
		a := agents[name]
		if !a.OK() || !a.Charge.Sleep || len(a.Night) == 0 {
			continue
		}
		c.namedMorning(a, dir)
		sleepers = append(sleepers, a)
	}
	if len(sleepers) == 0 {
		return
	}
	r := c.sleepReport(now)
	if !r.Asleep || r.Turn != nil {
		return
	}
	if c.nights.held == nil || !c.nights.night.Equal(r.Night) {
		c.nights.night, c.nights.held = r.Night, map[string]string{}
	}
	for _, t := range c.namedTurns(r, agents, r.Night, now) {
		name := t.a.Name
		if archAhead(r, name) {
			return // an arch agent's night before it in the order may begin
		}
		if t.pass {
			continue // it could not start lately: the turn goes on to the next
		}
		resting := t.why == "" // its own cards rest for it: a moment's work
		why := t.why
		if why == "" {
			why = c.bedtime(name, now)
		}
		if why == "" {
			c.nights.setTried(name, now)
			delete(c.nights.held, name)
			start := c.nights.start
			if start == nil {
				start = c.startNight
			}
			if err := start(t.a); err != nil {
				c.log.Warn("named: its night", "agent", name, "err", err)
				continue
			}
			return
		}
		said := why
		if t.ordered && !t.holds() && !resting {
			said += "; the nights after it go on"
		}
		if c.nights.held[name] != said {
			c.nights.held[name] = said
			c.log.Info("named: its night waits", "agent", name, "why", said, "night_order", c.cfg().Agents[name].NightOrder)
		}
		if t.ordered && (resting || t.holds()) {
			return // in the user's order, the nights after it wait for its own
		}
	}
}

// namedTurn is where the night of a named agent stands in the night under
// way (namedTurns).
type namedTurn struct {
	a       named.Agent
	place   int           // its place in the night's order
	ordered bool          // the user gave it one
	last    time.Time     // the night it last ran in
	why     string        // why it waits now, "" when nothing does
	card    bool          // what holds it back is a card of its own
	waited  time.Duration // how long it has been held back in this night
	pass    bool          // it could not start lately: the turn goes on past it
	due     bool          // it may begin now
}

// holds says whether the nights after this one, in the user's order, wait
// for it: something holds it back, and it is not a card that has held it
// back for nightHold, which would cost them their own night. The waits of
// a night's own (not yet, the user came back) are half an hour and keep
// their place in the order.
func (t namedTurn) holds() bool {
	return t.ordered && t.why != "" && (!t.card || t.waited < nightHold)
}

// namedTurns are the nights, unspent in night, of the named agents of
// agents that sleep, in the night's order of r, the agent whose last night
// is oldest first among those of one place. Each says why it waits: a card
// of its at work, or a try in the last namedRetry
// that said not yet or stopped as the user came back. A card waiting on the
// user never holds it back. One that could not
// start in it passes the turn on. One the user ordered that waits holds
// back those after it, which are not due either, while namedTurn.holds
// says it does. It takes c.nights.tmu and c.mu.
func (c *Core) namedTurns(r *ipc.ArchSleep, agents map[string]named.Agent, night, now time.Time) []namedTurn {
	dir := c.sleepDir()
	var turns []namedTurn
	for _, name := range slices.Sorted(maps.Keys(agents)) {
		a := agents[name]
		if !a.OK() || !a.Charge.Sleep || len(a.Night) == 0 {
			continue
		}
		last, ok := sleep.Last(dir, name)
		if ok && last.Spent(night) {
			continue
		}
		t := namedTurn{a: a, place: r.Place(name, false), ordered: slices.Contains(r.Order, name), last: last.Night}
		tonight := ok && !last.Night.Before(night)
		switch tried := c.nights.triedAt(name); {
		case now.Sub(tried) >= namedRetry:
			c.mu.Lock()
			t.why, _ = c.sleepless(name, now)
			c.mu.Unlock()
			t.card = t.why != ""
		case tonight && last.Back:
			t.why = "it stopped as you came back; it is tried again at " + tried.Add(namedRetry).Format("15:04") + ", once you are away"
		case tonight:
			t.why = "its night said not yet; it is tried again at " + tried.Add(namedRetry).Format("15:04")
		default:
			t.pass = true
		}
		turns = append(turns, t)
	}
	slices.SortStableFunc(turns, func(x, y namedTurn) int {
		return cmp.Or(cmp.Compare(x.place, y.place), x.last.Compare(y.last))
	})
	held := false
	for i := range turns {
		t := &turns[i]
		t.due = !held && !t.pass && t.why == ""
		if t.why == "" {
			c.nights.unheld(t.a.Name)
			continue
		}
		t.waited = c.nights.heldFor(t.a.Name, night, now)
		held = held || t.holds()
	}
	return turns
}

// archAhead says whether the night of an arch agent may begin and comes
// before the named agent name's in the night's order of r.
func archAhead(r *ipc.ArchSleep, name string) bool {
	for _, x := range r.Ahead(name, false) {
		if !x.Job {
			return true
		}
	}
	return false
}

// nightOrder is the user's order of the nights (DESIGN §4.25): those of
// the named agents of agents that sleep and of the arch agents that have
// a night_order, by it, then by name.
func (c *Core) nightOrder(agents map[string]named.Agent) []string {
	cfg := c.cfg()
	type placed struct {
		name  string
		order int
	}
	var ps []placed
	for name, x := range agents {
		if o := cfg.Agents[name].NightOrder; o > 0 && x.OK() && x.Charge.Sleep && len(x.Night) > 0 {
			ps = append(ps, placed{name, o})
		}
	}
	for _, name := range []string{"mikael", "gabriel", "raphael", "raguel"} {
		if o := cfg.Arch.NightOrder(name); o > 0 {
			ps = append(ps, placed{name, o})
		}
	}
	slices.SortFunc(ps, func(x, y placed) int {
		return cmp.Or(cmp.Compare(x.order, y.order), strings.Compare(x.name, y.name))
	})
	order := make([]string, len(ps))
	for i, p := range ps {
		order[i] = p.name
	}
	return order
}

// nightAhead names the nights before name's in the night's order (DESIGN
// §4.25) that may begin now, which its own waits for; "" for none. own
// says name is an arch agent's own sleep. An arch agent waits so for a
// named agent's night only while it may begin, never while a card of its
// holds it back, so a busy card never costs him his night. It holds no
// lock.
func (c *Core) nightAhead(name string, own bool, now time.Time) string {
	var who []string
	for _, x := range c.sleepReport(now).Ahead(name, own) {
		who = append(who, x.Name)
	}
	return strings.Join(who, ", ")
}

// bedtime rests the idle cards of the named agent name for its night, and
// says why its night must wait while one of them is at work; a card waiting
// on the user never holds it back; "" when the night may begin. It takes
// c.mu.
func (c *Core) bedtime(name string, now time.Time) string {
	c.mu.Lock()
	why, rest := c.sleepless(name, now)
	if why != "" {
		c.mu.Unlock()
		return why
	}
	for _, x := range rest {
		if err := c.restLocked(x, ipc.RestNight, event.SourceIrie); err != nil {
			why = x.name + ": " + err.Error()
			break
		}
	}
	frames := c.changes()
	c.mu.Unlock()
	c.publish(frames)
	return why
}

// sleepless says why a card of the named agent name holds its night back,
// at work, or else gives the cards to rest for it, changing nothing. A card
// waiting on the user never holds its night back (DESIGN §4.25): it is left
// as it is, neither held against the night nor rested by it, so one
// unanswered question costs the agent neither its night nor those after it.
// The caller holds c.mu.
func (c *Core) sleepless(name string, now time.Time) (string, []*session) {
	var rest []*session
	for _, id := range slices.Sorted(maps.Keys(c.sessions)) {
		x := c.sessions[id]
		if x.dead || x.track.rest != nil || c.namedOf(x) != name {
			continue
		}
		if x.track.waitingOnOwner() {
			continue
		}
		if why := c.restable(x, false, now); why != "" {
			return x.name + ": " + why, nil
		}
		rest = append(rest, x)
	}
	return "", rest
}

// startNight starts named agent a's night apart from the core, as `irie
// ctl sleep --turn NAME -- NIGHT…` in a session of its own, in its home,
// so that a restart of the core leaves it be. What it says goes to
// NAME.log in the sleep folder.
func (c *Core) startNight(a named.Agent) error {
	dir := c.sleepDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(dir, a.Name+".log"), os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	fmt.Fprintf(f, "%s %s's night\n", time.Now().Format(time.RFC3339), a.Charge.Called)
	cmd := exec.Command(c.bin, append([]string{"ctl", "sleep", "--turn", a.Name, "--"}, a.Night...)...)
	cmd.Dir = a.Home
	cmd.Stdout, cmd.Stderr = f, f
	cmd.Env = append(c.agentEnv(config.Profile{}),
		brand.Env("SOCKET")+"="+c.paths.Socket(), brand.Env("BIN")+"="+c.bin,
		brand.Env("AGENT")+"="+a.Name, brand.Env("AGENT_HOME")+"="+a.Home)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	// Reaped here while the core runs; by launchd once it has restarted.
	go cmd.Wait()
	c.log.Info("named: night", "agent", a.Name, "pid", cmd.Process.Pid)
	return nil
}

// namedMorning marks, once a night of named agent a ended well, each card
// of its that rested through it to wake into a new conversation
// (wakesFresh). A file beside the night's record says which night it
// marked for, so a core that restarts marks each night once.
func (c *Core) namedMorning(a named.Agent, dir string) {
	last, ok := sleep.Last(dir, a.Name)
	if !ok || last.Ended.IsZero() || last.Exit != 0 || last.Stopped != "" {
		return
	}
	stamp := last.Started.UTC().Format(time.RFC3339Nano)
	file := filepath.Join(dir, a.Name+".morning")
	if b, err := os.ReadFile(file); err == nil && strings.TrimSpace(string(b)) == stamp {
		return
	}
	type mark struct{ id, conversation string }
	var marks []mark
	c.mu.Lock()
	for _, id := range slices.Sorted(maps.Keys(c.sessions)) {
		x := c.sessions[id]
		if x.track.rest == nil || c.namedOf(x) != a.Name {
			continue
		}
		// Only a card that rested before the night ended: one rested
		// since has talked since.
		if since, err := time.Parse(time.RFC3339Nano, x.track.rest.TS); err != nil || since.After(last.Ended) {
			continue
		}
		marks = append(marks, mark{id, c.reopenable(x).VendorID})
	}
	c.mu.Unlock()
	for _, m := range marks {
		if err := os.WriteFile(filepath.Join(c.paths.Session(m.id), freshName), []byte(m.conversation+"\n"), 0o600); err != nil {
			c.log.Warn("named: morning", "agent", a.Name, "session", m.id, "err", err)
		}
	}
	if err := os.WriteFile(file, []byte(stamp+"\n"), 0o600); err != nil {
		c.log.Warn("named: morning", "agent", a.Name, "err", err)
	}
	if len(marks) > 0 {
		c.log.Info("named: morning", "agent", a.Name, "cards", len(marks))
	}
}

// wakesFresh says whether resting session x wakes into a new conversation,
// with no task, rather than carry r's on: a named agent's morning marked
// it (namedMorning), and r's conversation is the one from before that
// night, or one never written to. The caller holds c.mu.
func (c *Core) wakesFresh(x *session, r closedRecord) bool {
	b, err := os.ReadFile(filepath.Join(c.paths.Session(x.id), freshName))
	if err != nil {
		return false
	}
	if old := strings.TrimSpace(string(b)); r.VendorID == "" || r.VendorID == old {
		return true
	}
	return claudeTranscript(c.claudeConfig(x.profile), x.cwd, r.VendorID) == ""
}

// nightsState is what namedNights keeps between its looks.
type nightsState struct {
	mu         sync.Mutex                // one look at a time (namedNights)
	night      time.Time                 // the night that held is of
	held       map[string]string         // why each agent's night waits, as last logged
	start      func(a named.Agent) error // starts a night; nil = startNight (tests set it)
	tmu        sync.Mutex                // guards tried, since and sinceNight, which the sleep report reads too
	tried      map[string]time.Time      // when each agent's night last started, or failed to
	since      map[string]time.Time      // when each agent's night was first held back in sinceNight
	sinceNight time.Time                 // the night since is of
}

// heldFor is how long the night of the named agent name has been held back
// in night, counting from the first look that found it held; the first
// such look is now, and gives nothing. It takes n.tmu.
func (n *nightsState) heldFor(name string, night, now time.Time) time.Duration {
	n.tmu.Lock()
	defer n.tmu.Unlock()
	if n.since == nil || !n.sinceNight.Equal(night) {
		n.since, n.sinceNight = map[string]time.Time{}, night
	}
	if t, ok := n.since[name]; ok {
		return now.Sub(t)
	}
	n.since[name] = now
	return 0
}

// unheld forgets how long the night of the named agent name was held back,
// nothing holding it now. It takes n.tmu.
func (n *nightsState) unheld(name string) {
	n.tmu.Lock()
	defer n.tmu.Unlock()
	delete(n.since, name)
}

// triedAt is when the night of the named agent name last started, or
// failed to. It takes n.tmu.
func (n *nightsState) triedAt(name string) time.Time {
	n.tmu.Lock()
	defer n.tmu.Unlock()
	return n.tried[name]
}

// setTried records that the night of the named agent name started, or
// failed to, at t. It takes n.tmu.
func (n *nightsState) setTried(name string, t time.Time) {
	n.tmu.Lock()
	defer n.tmu.Unlock()
	if n.tried == nil {
		n.tried = map[string]time.Time{}
	}
	n.tried[name] = t
}
