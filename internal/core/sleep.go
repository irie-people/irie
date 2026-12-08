package core

import (
	"strings"
	"time"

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
// sleep now and the night's hours, the job that has the turn, and what
// each arch agent and night job did his last night. It holds no lock.
func (c *Core) sleepReport(now time.Time) *ipc.ArchSleep {
	n, a := c.cfg().Trod, c.cfg().Arch
	idle, known := c.idleNow(now)
	night, asleep := c.sleepNight(now, idle, known)
	_, until, _ := n.Shift(now)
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
		r.Sleepers = append(r.Sleepers, ipc.Sleeper{Name: "gabriel", Night: t.Night, Note: note})
	}
	if a.Raphael.On && a.Raphael.Lessons {
		st := &c.lessons
		st.mu.Lock()
		s := ipc.Sleeper{Name: "raphael", Night: st.book.Night}
		switch w := len(st.book.Waiting()); {
		case st.drafting:
			s.Note = "drafting lessons now"
		case w > 0:
			s.Note = counted(w, "lesson") + " waiting for your word"
		case st.book.Problem != "":
			s.Note = st.book.Problem
		}
		st.mu.Unlock()
		r.Sleepers = append(r.Sleepers, s)
	}
	if a.Raguel.On && a.Raguel.Local {
		s := ipc.Sleeper{Name: "raguel"}
		if l, ok := c.latestCouncil(false); ok && l.By != "" {
			s.Night = l.Started
			switch w := len(l.Waiting()); {
			case l.Done.IsZero() && c.councilDrafting():
				s.Note = "holding a council now"
			case len(l.Plans) == 0:
				s.Note = l.Summary
			default:
				s.Note = counted(len(l.Plans), "plan") + ", " + counted(w, "plan") + " waiting for your word"
			}
		}
		r.Sleepers = append(r.Sleepers, s)
	}
	for _, j := range sleep.Records(c.sleepDir()) {
		r.Sleepers = append(r.Sleepers, ipc.Sleeper{Name: j.Name, Job: true, Night: j.Night, Note: j.Note()})
	}
	return r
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
