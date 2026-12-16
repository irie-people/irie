package core

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/irie-people/irie/internal/config"
	"github.com/irie-people/irie/internal/council"
	"github.com/irie-people/irie/internal/ipc"
	"github.com/irie-people/irie/internal/sleep"
)

// The arch agents' sleep (DESIGN §4.11): once a night, while the user is
// away, each arch agent gets better at his job with plain code and the
// local models on this computer, so it costs no tokens. Gabriel replays
// the day and tunes his lines (gabtune.go), Raffi drafts lessons from what
// agents failed at most (lessonsNight), and Ragu holds a council that is
// due with a local model (raguelSweep, arch.raguel.local). A night job of
// the user's, such as Mikael's training, runs in it through `irie ctl
// sleep --turn`, and the jobs take turns on the machine (internal/sleep).
// So that they sleep every night, a night's work that comes to nothing
// for a fault is tried again (tryAgain), and the arch agents sleep first:
// a night job waits while one of them has not slept yet (ipc.Sleeper.Due).

// sleepRetry is how long an arch agent whose night's work came to nothing
// for a fault, such as a local model not there yet, short of memory, an
// answer he could not use or a restart that cut him off, waits before he
// tries again, and sleepTries how many tries he has a night.
const (
	sleepRetry = 30 * time.Minute
	sleepTries = 4
)

// triesLeft says whether an arch agent whose last try, the tries-th of
// its night, began at tried has a try left in night.
func triesLeft(night, tried time.Time, tries int) bool {
	return tried.Before(night) || tries < sleepTries
}

// tryAgain says whether he may try again at now: at once in a later night
// than his last try's, else sleepRetry after it while he has tries left.
func tryAgain(night, now, tried time.Time, tries int) bool {
	return tried.Before(night) || tries < sleepTries && now.Sub(tried) >= sleepRetry
}

// retryNote says, at now, when an arch agent whose last try, the tries-th
// of its night, began at tried and came to nothing tries again: later in
// the night's hours (in) while he has tries left, else in his next sleep.
func retryNote(now, tried time.Time, tries int, in bool) string {
	switch at := tried.Add(sleepRetry); {
	case !in || tries >= sleepTries:
		return "He tries again in his next sleep."
	case at.After(now):
		return "He tries again at " + at.Format("15:04") + "."
	}
	return "He tries again tonight."
}

// sleepNight is the night the arch agents sleep in at now: the trod bot's
// shift that now falls in, or else the last one before it, and whether
// they sleep now. They do in the shift's hours (trod.start to trod.end,
// whether the bot is on or not), once the user has been away trod.away,
// or by the hours alone where Irie can't read the machine's idle time
// (known false). Each agent keeps the night he last slept, so he sleeps
// once a night, and a core started again in the night goes on from there.
func (c *Core) sleepNight(now time.Time, idle time.Duration, known bool) (night time.Time, asleep bool) {
	n := c.cfg().Trod
	night, _, in := n.Shift(now)
	return night, in && (n.Away <= 0 || !known || idle >= n.Away)
}

// idleNow is how long the user has been away from the computer and
// whether Irie could read it: Gabriel's reading while it is fresh, else
// the machine's own. It takes c.mu for a moment: call it without the lock.
func (c *Core) idleNow(now time.Time) (time.Duration, bool) {
	c.mu.Lock()
	st := c.gab
	c.mu.Unlock()
	if !st.idleRead.IsZero() && now.Sub(st.idleRead) < time.Minute {
		return st.idle, st.idleKnown
	}
	return machineIdle()
}

// sleepModel is the local model the arch agents sleep with: the one `irie
// setup local` chose, else +local's own on Ollama, else "" for the best
// one that fits (localmodel.FindChatModel). It runs on this computer, so
// it costs no tokens, and at night, with the user away, it has the
// machine to itself.
func (c *Core) sleepModel() string {
	c.mu.Lock()
	m := c.local.Model
	c.mu.Unlock()
	if m != "" {
		return m
	}
	if p, ok := c.profile("local"); ok && p.Local != nil && (p.Local.Runtime == "" || p.Local.Runtime == "ollama") {
		return p.Model
	}
	return ""
}

// sleepDir is where the night jobs' turn and records are kept.
func (c *Core) sleepDir() string { return sleep.Dir(c.paths.State) }

// sleepReport is the arch agents' sleep, for the arch op: whether they
// sleep now and the night's hours, the job that has the turn, what each
// arch agent, named agent and night job did his last night, whose nights
// may begin tonight, and the user's order of them (DESIGN §4.25), by
// which a night waits for those before it. It holds no lock.
func (c *Core) sleepReport(now time.Time) *ipc.ArchSleep {
	n, a := c.cfg().Trod, c.cfg().Arch
	idle, known := c.idleNow(now)
	night, asleep := c.sleepNight(now, idle, known)
	_, until, in := n.Shift(now)
	r := &ipc.ArchSleep{Asleep: asleep, Night: night, Until: until, Model: c.sleepModel(), Sleepers: []ipc.Sleeper{}}
	if n.Away > 0 {
		r.Away = n.Away.String()
	}
	if known {
		r.Idle = idle.Round(time.Second).String()
	}
	if t, ok := sleep.Holder(c.sleepDir()); ok {
		r.Turn = &ipc.SleepTurn{Name: t.Name, PID: t.PID, Since: t.Since}
	}
	if g := a.Gabriel; g.On && g.Tune {
		c.mu.Lock()
		t := c.tune
		c.mu.Unlock()
		note, _, _ := strings.Cut(t.Note, "\n")
		// His tune is a moment's work: it holds a night back only where the
		// user gave it a place in their order.
		due := in && g.NightOrder > 0 && c.paths.State != "" && tunes(g) && t.Night.Before(night)
		r.Sleepers = append(r.Sleepers, ipc.Sleeper{Name: "gabriel", Night: t.Night, Note: undated(note), Due: due})
	}
	// Raffi and Ragu sleep on a local model, so only where one runs.
	local := len(c.chatServers()) > 0
	if a.Raphael.On && a.Raphael.Lessons {
		r.Sleepers = append(r.Sleepers, c.raffiSleeper(night, now, in, local))
	}
	if g := a.Raguel; g.On && g.Local {
		r.Sleepers = append(r.Sleepers, c.raguSleeper(g.Every, night, now, in, local))
	}
	for _, j := range sleep.Records(c.sleepDir()) {
		r.Sleepers = append(r.Sleepers, ipc.Sleeper{Name: j.Name, Job: true, Night: j.Night, Note: j.Note()})
	}
	// The named agents that sleep, each due while its night may begin.
	agents := c.namedNow()
	r.Order = c.nightOrder(agents)
	for _, t := range c.namedTurns(r, agents, night, now) {
		i := slices.IndexFunc(r.Sleepers, func(s ipc.Sleeper) bool { return s.Job && s.Name == t.a.Name })
		if i < 0 {
			r.Sleepers = append(r.Sleepers, ipc.Sleeper{Name: t.a.Name, Job: true})
			i = len(r.Sleepers) - 1
		}
		r.Sleepers[i].Due = in && t.due
	}
	return r
}

// raffiSleeper is Raffi's line of the sleep report in night, at now, in
// its hours or not: the night he last drafted and what came of it, or
// why tonight's tries came to nothing and when he tries again. It takes
// c.lessons.mu.
func (c *Core) raffiSleeper(night, now time.Time, in, local bool) ipc.Sleeper {
	st := &c.lessons
	st.mu.Lock()
	defer st.mu.Unlock()
	b := &st.book
	tries := b.Tries
	if b.Tried.Before(night) {
		tries = 0
	}
	unspent := b.Night.Before(night)
	s := ipc.Sleeper{Name: "raphael", Night: b.Night, Due: in && local && c.paths.State != "" && unspent && tries < sleepTries}
	switch w := len(b.Waiting()); {
	case st.drafting:
		s.Note = "drafting lessons now"
	case unspent && tries > 0:
		why := b.Problem
		if why == "" {
			why = "His draft was cut off before it was done."
		}
		s.Note = why + " " + retryNote(now, b.Tried, tries, in)
	case w > 0:
		s.Note = counted(w, "lesson") + " waiting for your word"
	case b.Problem != "":
		s.Note = b.Problem
	}
	return s
}

// raguSleeper is Ragu's line of the sleep report with a local council
// (arch.raguel.local), every that often, in night, at now, in its hours
// or not: when one last sat and what came of it, and when the next sits;
// or why his tries came to nothing and when he tries again. While a
// council sits, of any kind, he is not due, for he holds none beside it
// (raguelSweep). It takes c.ragu.mu.
func (c *Core) raguSleeper(every time.Duration, night, now time.Time, in, local bool) ipc.Sleeper {
	sits := c.councilRunning()
	r := &c.ragu
	r.mu.Lock()
	ln := localNight(c.cfg().Trod, r.councils, night, now, every, r.tried, r.tries)
	var l council.Council
	if k := len(r.councils); k > 0 {
		l = r.councils[k-1]
	}
	plans, waiting := len(l.Plans), len(l.Waiting())
	tried, fault := r.tried, r.fault
	r.mu.Unlock()
	s := ipc.Sleeper{Name: "raguel", Due: in && local && ln.due && !sits}
	if l.By != "" {
		s.Night = l.Started
	}
	switch {
	case sits:
		s.Note = "holding a council now"
	case fault != "" && tried.After(l.Started):
		s.Note = fault + " " + retryNote(now, ln.last, ln.tries, in)
	case l.By == "":
	case l.Failed():
		why := l.Summary
		if why == "" {
			why = "His council was cut off before it was done."
		}
		s.Note = why + " " + retryNote(now, ln.last, ln.tries, in)
	default:
		s.Note = l.Summary
		if plans > 0 {
			s.Note = counted(plans, "plan") + ", " + strconv.Itoa(waiting) + " waiting for your word"
		}
		if !ln.next.IsZero() {
			s.Note = strings.TrimSpace(asSentence(s.Note) + " His next sits in the night of " + ln.next.Format("2 Jan") + ".")
		}
	}
	return s
}

// undated is a sleeper's note without the day it starts with, such as
// "8 Dec: ", which the report gives as his night.
func undated(note string) string {
	if day, rest, ok := strings.Cut(note, ": "); ok {
		if _, err := time.Parse("2 Jan", day); err == nil {
			return rest
		}
	}
	return note
}

// councilNight is where Ragu's local council stands in a night
// (localNight).
type councilNight struct {
	due, sits bool      // due in the night, and may sit now
	last      time.Time // his last try that came to nothing, which the next waits sleepRetry after
	tries     int       // his tries in the night
	next      time.Time // after one that sat, the night the next is due
}

// localNight is where Ragu's local council stands at now, in night (a
// night's hours of trod), after the councils so far, cs, the latest last,
// and his last try in his sleep, tried, the tries-th of its night. One
// that sat is due again in the night every after its own, counted in
// nights, so a week is the same night of the week whatever hour it sat.
// One that failed (council.Council.Failed), or a try that could not sit,
// does not count: he tries again sleepRetry after it, sleepTries times a
// night at most.
func localNight(trod config.Trod, cs []council.Council, night, now time.Time, every time.Duration, tried time.Time, tries int) councilNight {
	var r councilNight
	if every <= 0 {
		return r
	}
	if tried.Before(night) {
		tries = 0
	}
	if k := len(cs); k > 0 {
		switch l := cs[k-1]; {
		case !l.Failed():
			r.next = nextCouncil(trod, l.Started.In(night.Location()), every)
			if r.next.After(night) {
				return r
			}
		case l.Started.After(tried):
			tried = l.Started
		}
	}
	r.last, r.tries = tried, max(tries, localTries(cs, night))
	r.due, r.sits = triesLeft(night, tried, r.tries), tryAgain(night, now, tried, r.tries)
	return r
}

// localTries is how many of the councils cs a local model held in night.
func localTries(cs []council.Council, night time.Time) int {
	n := 0
	for _, l := range cs {
		if l.By != "" && !l.Started.Before(night) {
			n++
		}
	}
	return n
}

// nextCouncil is the night a local council is due after one that sat at
// started: every after its night, in whole nights, one at least.
func nextCouncil(trod config.Trod, started time.Time, every time.Duration) time.Time {
	night, _, _ := trod.Shift(started)
	return night.AddDate(0, 0, max(1, int((every+24*time.Hour-1)/(24*time.Hour))))
}

// takeTurn takes the machine's turn for the arch agent name's night job,
// and says how to give it back; false while another job has it.
func (c *Core) takeTurn(name string, now time.Time) (release func(), ok bool) {
	release, err := sleep.Take(c.sleepDir(), name, now)
	if err != nil {
		c.log.Info("sleep: waiting for the turn", "job", name, "err", err)
		return nil, false
	}
	return release, true
}
