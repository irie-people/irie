package core

// A boost (DESIGN §4.3, M7), which the op and `ctl promote` still call
// promoting, gives a session's whole process tree the machine first, at
// once, with a badge on its card. It moves no card: the list's order is the
// user's alone (order.go), and undoing a boost gives back only the level.
// Without root no process can be raised above normal priority, so the
// others step back instead: while a promoted session works (promotedWork),
// every other session's tree runs in macOS's background state
// (proc.SetBackground), with the least CPU priority and throttled disk and
// network I/O, and what those trees start from then on inherits it. One
// that is done, or waits on the user, pushes nothing back: on 2026-12-04
// thirteen sessions boosted three days before, each done, idle or waiting
// on the user, still kept every other session's tools there, by day and
// by night. The
// promoted trees stay as they are, and so does the tab the user is on
// while they are at the computer (Gabriel's top, gabriel.go), which comes
// first of all. A raised nice value would serve CPU alone, and only root
// can lower it again. Putting a session back, closing it, or the end of
// its work takes the others out of the background, and each look takes
// out what one of them started there and let go (letStraysGo).
// What Irie hands out in turn, spawns with their worktrees and messages
// typed to agents, serves a promoted session first (turns.go). Memory
// cannot be set aside: macOS gives a process no way to reserve it for
// another, and the background processes are the ones it slows first.

import (
	"fmt"
	"maps"
	"time"

	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/event"
	"github.com/irie-people/irie/internal/ipc"
	"github.com/irie-people/irie/internal/proc"
)

// bgProc is a process Irie put in the background.
type bgProc struct {
	start   int64  // tells it from a later process with its pid
	session string // whose tree it was in
}

// pushState is whether the promoted sessions work, as the last look found
// it (promotedWork).
type pushState struct {
	on   bool      // they work: every session out of them steps back
	busy bool      // their trees work the machine between them
	calm time.Time // since when those have run light, while busy
}

// strayState is what the looks keep to find the jobs a tree in the
// background started and let go (letStraysGo).
type strayState struct {
	groups map[int]bool // the process groups of what Irie put there
	mark   int64        // the newest start the last look saw: a later one is new
}

// setPriority boosts a session (level 1) or puts it back (level 0), and
// moves no card. It takes effect before it returns. When the level
// changed, step is not nil, for the history (§4.5): undoing it gives back
// the level, and only the level.
func (c *Core) setPriority(a ipc.PriorityArgs) (step map[string]any, err error) {
	if a.Level < 0 || a.Level > 1 {
		return nil, ipc.Errorf(ipc.CodeBadArgs, "priority level %d: it is 0 or 1", a.Level)
	}
	c.mu.Lock()
	x := c.sessions[a.Session]
	if x == nil {
		c.mu.Unlock()
		return nil, ipc.Errorf(ipc.CodeNotFound, "no session %q", a.Session)
	}
	if x.track.priority != a.Level {
		step = map[string]any{}
	}
	c.setLevel(x, a.Level, a.Reason)
	frames := c.changes()
	c.mu.Unlock()
	c.publish(frames)
	return step, nil
}

// setLevel gives session x the priority level where it is in the list, and
// the machine to the promoted sessions. The caller holds c.mu.
func (c *Core) setLevel(x *session, level int, reason string) {
	if x.track.priority != level {
		data := map[string]any{"level": level}
		if reason != "" {
			data["reason"] = reason
		}
		c.record(x, event.Event{Source: event.SourceUser, Kind: event.PrioritySet, Data: data})
	}
	// The tab the user is on, Gabriel's top, stays out: he keeps it known
	// whenever they are at the computer.
	c.background()
}

// Action kinds of priority (undo.go): boosting a session, and putting it
// back. Each undoes the other's level, and only the level, as a boost moves
// no card. A step from before kept where a promotion moved the session from
// and whether it was parked, which undo now leaves be.
const (
	actPromote   = "promote"
	actUnpromote = "unpromote"
)

func init() {
	registerAction(actPromote, actionKind{verb: "boost",
		undo: effect{check: checkLevel(0), do: doLevel(0)},
		redo: effect{check: checkLevel(1), do: doLevel(1)}})
	registerAction(actUnpromote, actionKind{verb: "stop boosting",
		undo: effect{check: checkLevel(1), do: doLevel(1)},
		redo: effect{check: checkLevel(0), do: doLevel(0)}})
}

// checkLevel is what makes giving a's session the priority level uncertain:
// that it is closed or gone, or has that level already.
func checkLevel(level int) func(c *Core, a action) []problem {
	verb, already := "stop boosting", "is not boosted any more"
	if level > 0 {
		verb, already = "boost", "is boosted already"
	}
	return func(c *Core, a action) []problem {
		x := c.sessions[a.Session]
		if x == nil {
			return notOpen(c, a, verb)
		}
		if x.track.priority == level {
			return []problem{alreadyDone(fmt.Sprintf("%q %s.", x.name, already))}
		}
		return nil
	}
}

// doLevel gives a's session the priority level where it is, and changes
// nothing else.
func doLevel(level int) func(c *Core, a action) (action, error) {
	return func(c *Core, a action) (action, error) {
		c.mu.Lock()
		x := c.sessions[a.Session]
		if x == nil {
			c.mu.Unlock()
			return a, ipc.Errorf(ipc.CodeNotFound, "no session %q", a.Session)
		}
		c.setLevel(x, level, "")
		a.Name = x.name
		frames := c.changes()
		c.mu.Unlock()
		c.publish(frames)
		return a, nil
	}
}

// background puts each session's process tree in the background, or takes
// it out, as the promotions and Gabriel want (stepsBack): while a live
// promoted session works (promotedWork), the others' trees are in the
// background; while Gabriel holds back (gabriel.go), so are those of the
// sessions out of the user's focus, and while the tab the user is on works
// the machine, every other but an install's. The tab they are on never is,
// nor a promoted tree but for that tab. A process Irie put there that left
// every tree, such as a daemon, comes out, and so does one that a tree
// started there and let go before a look found it (letStraysGo). The
// caller holds c.mu.
func (c *Core) background() {
	if !proc.CanBackground {
		return
	}
	raised, demoted := map[string]bool{}, len(c.bg) > 0
	for id, x := range c.sessions {
		if x.track.priority > 0 && !x.dead {
			raised[id] = true
		}
		demoted = demoted || x.demoted
	}
	if len(raised) > 0 {
		// A promoted session waits on the subtasks it delegated as on its
		// own work.
		raised = c.withDelegates(raised)
	}
	if !c.promotedWork(raised, time.Now()) {
		// None of them works: nothing steps back for them.
		raised = nil
	}
	if len(raised) == 0 && !demoted && !c.gab.holding {
		return
	}
	t, err := proc.Read()
	if err != nil {
		c.log.Warn("background", "err", err)
		return
	}
	if c.bg == nil {
		c.bg = map[int]bgProc{}
	}
	inTree := map[int]bool{}
	own := c.ownName()
	held := false
	for _, x := range c.sessions {
		p := c.snap.Pane(x.pane)
		if p == nil || p.Dead || p.PID <= 1 {
			// No process to move: what Irie put in the background from its
			// tree is let go below once it ends or leaves. A dead session
			// that kept the flag, as every session has from the core's
			// start, would have each pass read the whole process table.
			x.demoted = false
			continue
		}
		want := c.stepsBack(x.id, raised)
		held = held || want
		for _, q := range t.Tree(p.PID) {
			inTree[q.PID] = true
			b, ok := c.bg[q.PID]
			ok = ok && b.start == q.Start
			// The agent keeps its network, and its own helpers theirs:
			// only the rest of the tree steps back (keepup.go). They come
			// out once, as this core finds the tree, from where a core
			// before it may have left them, and never go in.
			kept := keepsUp(t, p.PID, own, q)
			back := want && !kept
			switch {
			case back && !ok:
				if err := proc.SetBackground(q.PID, true); err == nil {
					c.bg[q.PID] = bgProc{start: q.Start, session: x.id}
					// What it starts from now on starts there too, in
					// its process group unless it asks for its own.
					if c.strays.groups == nil {
						c.strays.groups = map[int]bool{}
					}
					c.strays.groups[q.PGID] = true
				}
			case !back && (ok || x.demoted && (!kept || !x.keptOut)):
				// What it started while in the background inherited that,
				// so every process of a tree that was there comes out.
				proc.SetBackground(q.PID, false)
				delete(c.bg, q.PID)
			}
		}
		x.demoted, x.keptOut = want, true
	}
	for pid, b := range c.bg {
		switch {
		case !t.Alive(proc.Proc{PID: pid, Start: b.start}):
			delete(c.bg, pid)
		case !inTree[pid]:
			c.letOut(t, pid, inTree)
			delete(c.bg, pid)
		}
	}
	c.letStraysGo(t, inTree)
	if !held && len(c.bg) == 0 {
		// Nothing is left there to start another.
		c.strays.groups = nil
	}
}

// promotedWork says whether the promoted sessions, raised, with the
// subtasks they delegated, work now, which is when the others step back
// for them: one of them is in a turn, or its helpers or teammates work on
// after it, or their trees work the machine between them, as the tab on
// top's do (topBusyNext). So the work a turn left in the background, a
// build or a bench, counts while it runs, and a server left there, or a
// wakeup set, does not. One that is done, waits on the user, is frozen or
// rests pushes nothing back. The caller holds c.mu.
func (c *Core) promotedWork(raised map[string]bool, now time.Time) bool {
	if len(raised) == 0 {
		c.push = pushState{}
		return false
	}
	turn, cpu := false, 0.0
	for id := range raised {
		x := c.sessions[id]
		switch x.track.state(x.dead) {
		case ipc.StateWorking, ipc.StateStarting:
			turn = true
		case ipc.StateDone, ipc.StateIdle, ipc.StateNeedsYou, ipc.StateStalled:
			if _, ok := x.subsAtWork(); ok {
				turn = true
			}
		default:
			// Frozen, resting or ended: nothing of it runs.
			continue
		}
		cpu += x.cpu
	}
	c.push.busy, c.push.calm = topBusyNext(cpu, c.cfg().Arch.Gabriel.Heavy, false, c.push.busy, c.push.calm, now)
	c.push.on = turn || c.push.busy
	return c.push.on
}

// letStraysGo takes out of the background the jobs that a tree there
// started and let go before a look found them. A process born in the
// background inherits it, and macOS tells no other process whether one is
// there. One whose parent ends at once, as the shell of `nohup job &`
// does, or the first half of a daemon that forks twice, is launchd's
// before a look can record it, so nothing took it out and it stayed there
// for life: on 2026-12-04 a bench started so took 1651 s, and 221 s at
// full speed. So each look reads the processes launchd has taken since the
// look before, and takes out, with all it runs, each that a tree in the
// background started: one in the process group of a process Irie put
// there, which a job keeps unless it asks for its own, and one whose
// starting environment names this core and a session of its
// (startedHere), which follows a daemon into a session of its own
// (setsid(2)). What one starts from then on starts at full speed. A
// starting core's first look reads every process launchd has, so what a
// core before it left there comes out too. The caller holds c.mu.
func (c *Core) letStraysGo(t proc.Table, inTree map[int]bool) {
	s := &c.strays
	mark := s.mark
	s.mark = t.Newest()
	us := c.paths.Socket()
	live := map[int]bool{}
	for _, p := range t.All() {
		group := s.groups[p.PGID]
		if group {
			live[p.PGID] = true
		}
		if p.PPID != 1 || p.Start <= mark || p.Zombie || inTree[p.PID] {
			continue
		}
		if o, ok := c.gab.outside[p.PID]; ok && o.Start == p.Start {
			// One of the apps outside Irie that Gabriel slowed himself.
			continue
		}
		if !group && !startedHere(p.PID, us) {
			continue
		}
		c.letOut(t, p.PID, inTree)
	}
	// A group with no process left may be another's by the next look.
	maps.DeleteFunc(s.groups, func(g int, _ bool) bool { return !live[g] })
}

// letOut takes process pid, which is in no session's tree, out of the
// background with all it runs: what it started while it was there, on its
// way out of a tree or since, started there too, where no look found it.
// A session's tree stays as its own look left it, should pid run one, as
// a tmux server started from a session runs its panes.
func (c *Core) letOut(t proc.Table, pid int, inTree map[int]bool) {
	proc.SetBackground(pid, false)
	for _, q := range t.Tree(pid) {
		if !inTree[q.PID] {
			proc.SetBackground(q.PID, false)
		}
	}
}

// startedHere reports whether process pid started in a session of the
// core at socket us: its starting environment names both, as everything
// an agent of that core starts inherits. macOS shows a user the
// environment of their own processes, but not that of its own programs,
// such as /bin/sh and /bin/sleep (proc.Args).
func startedHere(pid int, us string) bool {
	_, env, err := proc.Args(pid)
	return err == nil && us != "" && envValue(env, brand.Env("SOCKET")) == us && envValue(env, brand.Env("SESSION")) != ""
}

// stepsBack says whether session id's tree belongs in the background, by
// the order of the user's focus (gabriel.go): never the tab they are on,
// Gabriel's top; while the top works the machine, every other session but
// an install, the rest of the focus and the promoted ones too; while a
// promoted session works, every one not raised (the promoted, with the
// subtasks they delegated; raised is empty while none of them works); and
// while Gabriel holds back, every one out of the user's focus. The caller
// holds c.mu.
func (c *Core) stepsBack(id string, raised map[string]bool) bool {
	g := &c.gab
	switch {
	case g.top[id]:
		return false
	case g.topBusy:
		// The tab on top decides while it works, a promotion's claim
		// included: everything but an install steps back for it.
		return !g.installs[id]
	case c.boosted(id):
		// Boosted after its API errors (boost.go): with the rest of the
		// focus, whatever is promoted or held back, and pushing back none.
		return false
	case len(raised) > 0:
		return !raised[id]
	}
	return g.holding && !g.focus[id]
}

// letGo takes every tree Irie put in the background out of it, with what
// one started there and let go since the last look, and what Gabriel
// slowed outside Irie, as the core stops. A core that holds no tree back
// has none of the first two to let go, and reads no process table for
// them: a core stops at once, and the look at what a tree let go reads
// the environment of each process launchd took since the look before,
// which for a core that never looked is every one launchd has.
func (c *Core) letGo() {
	c.mu.Lock()
	held := len(c.bg) > 0
	for _, x := range c.sessions {
		held = held || x.demoted
	}
	if held && proc.CanBackground {
		if t, err := proc.Read(); err == nil {
			inTree := map[int]bool{}
			for _, x := range c.sessions {
				p := c.snap.Pane(x.pane)
				if p == nil || p.Dead || p.PID <= 1 {
					continue
				}
				for _, q := range t.Tree(p.PID) {
					inTree[q.PID] = true
					if x.demoted {
						proc.SetBackground(q.PID, false)
					}
				}
			}
			for pid := range c.bg {
				proc.SetBackground(pid, false)
			}
			c.letStraysGo(t, inTree)
		}
	}
	c.bg, c.strays, c.push = nil, strayState{}, pushState{}
	c.mu.Unlock()
	c.releaseOutside()
}
