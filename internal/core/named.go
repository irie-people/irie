package core

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"math"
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
// agents sleep, one at a time, once a night. Those with a night_order go
// in it, 1 first of all, before the arch agents, and 2 and on once they
// have slept; while the night of one of them is held back, those after
// it wait. Then the rest, the agent whose last night is oldest first. A
// card of its at work, or waiting on the user, holds its night back,
// looked at again at each look; its idle cards rest before it. A night
// that said not yet is tried again after namedRetry, and one that could
// not start, or failed, leaves the turn to the next. The night runs apart
// from the core, so a restart of the core leaves it be. Once a night
// ended well, its morning marks the cards that rested through it to wake
// into a new conversation.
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
	archDue := false
	for _, s := range r.Sleepers {
		archDue = archDue || s.Due && !s.Job
	}
	type turn struct {
		a      named.Agent
		order  int
		last   time.Time // the night it last ran in
		notYet bool      // its night said not yet tonight
	}
	cfg := c.cfg().Agents
	var turns []turn
	for _, a := range sleepers {
		last, ok := sleep.Last(dir, a.Name)
		if ok && last.Spent(r.Night) {
			continue
		}
		turns = append(turns, turn{a, cfg[a.Name].NightOrder, last.Night, ok && !last.Night.Before(r.Night)})
	}
	slices.SortStableFunc(turns, func(x, y turn) int {
		return cmp.Or(cmp.Compare(nightRank(x.order), nightRank(y.order)), x.last.Compare(y.last))
	})
	if c.nights.tried == nil {
		c.nights.tried = map[string]time.Time{}
	}
	if c.nights.held == nil || !c.nights.night.Equal(r.Night) {
		c.nights.night, c.nights.held = r.Night, map[string]string{}
	}
	for _, t := range turns {
		if archDue && t.order != 1 {
			return // the arch agents sleep first, but for night_order 1
		}
		name := t.a.Name
		var why string
		switch tried := c.nights.tried[name]; {
		case now.Sub(tried) >= namedRetry:
			why = c.bedtime(name, now)
		case t.notYet:
			why = "its night said not yet; it is tried again at " + tried.Add(namedRetry).Format("15:04")
		default:
			continue // it could not start: the turn goes on to the next
		}
		if why == "" {
			c.nights.tried[name] = now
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
		if c.nights.held[name] != why {
			c.nights.held[name] = why
			c.log.Info("named: its night waits", "agent", name, "why", why, "night_order", t.order)
		}
		if t.order > 0 {
			return // in the user's order, the nights after it wait for its own
		}
	}
}

// nightRank is where night_order order puts a named agent's night: in it,
// 1 first, and those with none after.
func nightRank(order int) int {
	if order > 0 {
		return order
	}
	return math.MaxInt
}

// firstNight says whether the night of a named agent with night_order 1,
// which sleeps before the arch agents, may begin: one that sleeps, whose
// night is not spent, not started in the last namedRetry, and held back
// by no card of its. The arch agents wait for it then, but not while it
// is held back, so a busy card of its never costs them their night. It
// takes c.nights.mu and c.mu.
func (c *Core) firstNight(night, now time.Time) bool {
	var first []named.Agent
	for name, a := range c.namedNow() {
		if c.cfg().Agents[name].NightOrder == 1 && a.OK() && a.Charge.Sleep && len(a.Night) > 0 {
			first = append(first, a)
		}
	}
	for _, a := range first {
		if last, ok := sleep.Last(c.sleepDir(), a.Name); ok && last.Spent(night) {
			continue
		}
		c.nights.mu.Lock()
		tried := c.nights.tried[a.Name]
		c.nights.mu.Unlock()
		if now.Sub(tried) < namedRetry {
			continue
		}
		c.mu.Lock()
		why, _ := c.sleepless(a.Name, now)
		c.mu.Unlock()
		if why == "" {
			return true
		}
	}
	return false
}

// bedtime rests the idle cards of the named agent name for its night, and
// says why its night must wait while one of them is at work or waits on
// the user; "" when the night may begin. It takes c.mu.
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
// at work or waiting on the user, or else gives the cards to rest for it,
// changing nothing. The caller holds c.mu.
func (c *Core) sleepless(name string, now time.Time) (string, []*session) {
	var rest []*session
	for _, id := range slices.Sorted(maps.Keys(c.sessions)) {
		x := c.sessions[id]
		if x.dead || x.track.rest != nil || c.namedOf(x) != name {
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
	mu    sync.Mutex
	tried map[string]time.Time      // when each agent's night last started, or failed to
	night time.Time                 // the night that held is of
	held  map[string]string         // why each agent's night waits, as last logged
	start func(a named.Agent) error // starts a night; nil = startNight (tests set it)
}
