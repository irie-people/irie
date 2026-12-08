package core

// Gabriel's nights (DESIGN §4.11, "Tuning at night"). While the user is at
// the computer, each of his sweeps keeps a record: the machine's load,
// whether he held back, how many sessions out of the focus were at work,
// and how long Irie's window took to answer the freeze dog while it was in
// front, which is how long the user's foreground waited. Once a night,
// while the user is away in the trod bot's hours, he replays the day
// against other busy and calm lines and moves each a step at most toward
// the pair that keeps the foreground within its target at the least cost
// to the others. A night's move is a step of the history, which undo takes
// back; a line the user set by hand is never moved.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/config"
	"github.com/irie-people/irie/internal/filetx"
	"github.com/irie-people/irie/internal/ipc"
	"github.com/irie-people/irie/internal/proc"
	"github.com/irie-people/irie/internal/sysload"
)

const (
	// gabSlow is how long Irie's window may take to answer before its user
	// feels the wait: a tenth of a second.
	gabSlow = 100 * time.Millisecond
	// gabTarget is the most of the window's answers that may come late.
	gabTarget = 0.01
	// gabStep is the most a line moves in a night, in CPUs.
	gabStep = 0.25
	// The lines' bounds, in CPUs free; calm stays at least gabGap above
	// busy, so that nothing flaps.
	gabBusyMin, gabBusyMax = 0.5, 3.0
	gabCalmMin, gabCalmMax = 1.0, 4.0
	gabGap                 = 0.5
	// The lines he starts from: busy with one CPU free or fewer, calm
	// with two.
	gabBusyStart, gabCalmStart = 1.0, 2.0
	// gabPrior is how many answers at the target's rate stand in for what
	// the records have not seen, so a band nobody saw neither wins nor
	// loses by itself.
	gabPrior = 60
	// gabEnough is the fewest answers a day must hold for him to tune on
	// it: ten minutes of Irie in front.
	gabEnough = 600
	// gabKeepDays is how many days of records he keeps and learns from.
	gabKeepDays = 7
	// gabBands is how many bands of free CPUs the records are read in: under
	// none, then half a CPU each, up to five and more.
	gabBands = 12
)

// gabLines are where the machine turns busy and calm again, in CPUs left
// free by the work waiting to run.
type gabLines struct {
	Busy float64 `json:"busy"`
	Calm float64 `json:"calm"`
}

func (l gabLines) String() string {
	return fmt.Sprintf("busy at %s, calm at %s CPUs free", cpus(l.Busy), cpus(l.Calm))
}

// cpus writes a count of CPUs as a person would: 1, 1.25, 0.5.
func cpus(f float64) string { return strings.TrimSuffix(fmt.Sprintf("%.2f", f), ".00") }

// gabTune is what Gabriel's nights keep, in gabriel-tune.json.
type gabTune struct {
	Lines gabLines  `json:"lines"` // his own lines, as he tuned them; zero before his first move
	Night time.Time `json:"night"` // the start of the last night he looked at the day
	Note  string    `json:"note"`  // what moved and why, for his arch row
}

// own is his own lines: as tuned, or the ones he starts from.
func (t gabTune) own() gabLines {
	if t.Lines.Busy <= 0 || t.Lines.Calm <= 0 {
		return gabLines{gabBusyStart, gabCalmStart}
	}
	return t.Lines
}

// linesNow are the lines Gabriel goes by: a line the user set by hand,
// else his own while he tunes, else the one he starts from. The caller
// holds c.mu.
func (c *Core) linesNow(g config.Gabriel) gabLines {
	l := gabLines{gabBusyStart, gabCalmStart}
	if g.Tune {
		l = c.tune.own()
	}
	if g.Busy > 0 {
		l.Busy = g.Busy
	}
	if g.Calm > 0 {
		l.Calm = g.Calm
	}
	if l.Calm < l.Busy+gabGap && (g.Busy <= 0 || g.Calm <= 0) {
		if g.Calm > 0 {
			l.Busy = max(0, l.Calm-gabGap)
		} else {
			l.Calm = l.Busy + gabGap
		}
	}
	return l
}

// gabSample is one of Gabriel's records: a sweep while the user was at
// the computer.
type gabSample struct {
	T     int64   `json:"t"`            // when, in Unix seconds
	CPUs  int     `json:"n"`            // logical CPUs
	RQ    float64 `json:"rq"`           // the work waiting to run, over the last minute
	P     int     `json:"p,omitempty"`  // the kernel's memory pressure
	Hold  bool    `json:"h,omitempty"`  // he held back
	Boost bool    `json:"b,omitempty"`  // a boost was on, or always boost, which holds back busy or not
	Work  int     `json:"w,omitempty"`  // sessions out of the focus at work, which holding back slows
	Pings int     `json:"a,omitempty"`  // Irie's window's answers to the freeze dog while in front
	Slow  int     `json:"s,omitempty"`  // of them, those later than gabSlow
	Worst int     `json:"ms,omitempty"` // the latest, in milliseconds
}

// gabAnswers are the Mac app's answers to the freeze dog while it was in
// front, since Gabriel last took them. freezeDog.mu guards them.
type gabAnswers struct {
	n, slow int
	worst   time.Duration
}

func (a *gabAnswers) add(took time.Duration) {
	a.n++
	if took > gabSlow {
		a.slow++
	}
	a.worst = max(a.worst, took)
}

// takeAnswers hands over the answers since the last take.
func (d *freezeDog) takeAnswers() gabAnswers {
	d.mu.Lock()
	defer d.mu.Unlock()
	a := d.answers
	d.answers = gabAnswers{}
	return a
}

func (c *Core) gabDir() string   { return filepath.Join(c.paths.State, "gabriel") }
func (c *Core) tuneFile() string { return filepath.Join(c.paths.State, "gabriel-tune.json") }

// gabNight keeps the sweep's record while the user is at the computer,
// and starts the night's tuning when its time has come. It holds no lock.
func (c *Core) gabNight(now time.Time, st gabState, g config.Gabriel, load sysload.Load, work int) {
	var a gabAnswers
	if c.fdog != nil {
		a = c.fdog.takeAnswers()
	}
	if !g.On || !proc.CanBackground || gabrielOff() || c.paths.State == "" {
		return
	}
	if st.present && load.CPUs > 0 {
		c.gabRecord(gabSample{
			T: now.Unix(), CPUs: load.CPUs, RQ: math.Round(load.RunQueue*100) / 100, P: load.Pressure,
			Hold: st.holding, Boost: now.Before(st.boostUntil) || g.Always, Work: work,
			Pings: a.n, Slow: a.slow, Worst: int(a.worst.Milliseconds()),
		}, now)
	}
	c.maybeTune(now, st, g)
}

// gabRecord appends a record to the day's file, gabriel/YYYY-MM-DD.jsonl.
func (c *Core) gabRecord(s gabSample, now time.Time) {
	b, err := json.Marshal(s)
	if err == nil {
		err = os.MkdirAll(c.gabDir(), 0o700)
	}
	var f *os.File
	if err == nil {
		f, err = os.OpenFile(filepath.Join(c.gabDir(), now.Format(time.DateOnly)+".jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	}
	if err == nil {
		_, err = f.Write(append(b, '\n'))
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}
	if err != nil && c.gabWarned.CompareAndSwap(false, true) {
		c.log.Warn("gabriel: records", "err", err)
	}
}

// readSamples reads the records from from to to, oldest first. A line
// that does not read, such as one cut short, is passed over.
func readSamples(dir string, from, to time.Time) []gabSample {
	names, _ := filepath.Glob(filepath.Join(dir, "*.jsonl"))
	first, last := from.AddDate(0, 0, -1).Format(time.DateOnly), to.AddDate(0, 0, 1).Format(time.DateOnly)
	var out []gabSample
	for _, name := range names {
		day := strings.TrimSuffix(filepath.Base(name), ".jsonl")
		if day < first || day > last {
			continue
		}
		b, err := os.ReadFile(name)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(b), "\n") {
			var s gabSample
			if json.Unmarshal([]byte(line), &s) == nil && s.T >= from.Unix() && s.T < to.Unix() && s.CPUs > 0 {
				out = append(out, s)
			}
		}
	}
	slices.SortStableFunc(out, func(a, b gabSample) int { return int(a.T - b.T) })
	return out
}

// pruneSamples removes the days of records past gabKeepDays.
func pruneSamples(dir string, now time.Time) {
	names, _ := filepath.Glob(filepath.Join(dir, "*.jsonl"))
	oldest := now.AddDate(0, 0, -gabKeepDays-1).Format(time.DateOnly)
	for _, name := range names {
		if strings.TrimSuffix(filepath.Base(name), ".jsonl") < oldest {
			os.Remove(name)
		}
	}
}

// band is a record's band of free CPUs: 0 for none or fewer, then half a
// CPU each, the last for five and more.
func band(s gabSample) int {
	free := float64(s.CPUs) - s.RQ
	return min(max(int(math.Floor(free*2)), -1), gabBands-2) + 1
}

// gabRates are how often Irie's window answered late in each band of
// free CPUs, held back or not, over the days he keeps.
type gabRates [gabBands][2]struct{ n, slow int }

// ratesOf reads the bands from the records. Memory under pressure is busy
// for every line, so those records teach nothing about the lines and
// would blame the paging on them.
func ratesOf(week []gabSample) *gabRates {
	var r gabRates
	for _, s := range week {
		if s.Pings == 0 || s.P >= sysload.PressureWarn {
			continue
		}
		h := 0
		if s.Hold {
			h = 1
		}
		r[band(s)][h].n += s.Pings
		r[band(s)][h].slow += s.Slow
	}
	return &r
}

// rate is how often an answer comes late in band b, held back or not: what
// the records saw there, with gabPrior answers at the target's rate.
func (r *gabRates) rate(b int, hold bool) float64 {
	h := 0
	if hold {
		h = 1
	}
	x := r[b][h]
	return (float64(x.slow) + gabTarget*gabPrior) / float64(x.n+gabPrior)
}

// gabScore is how a pair of lines would have done over the day, in the
// time Irie's window was in front.
type gabScore struct {
	pings   int     // the window's answers
	slow    float64 // of them, those that would have come late
	held    float64 // seconds of sessions at work held back
	boosted int     // of the answers, those while a boost held back whatever the lines
}

func (s gabScore) share() float64 {
	if s.pings == 0 {
		return 0
	}
	return s.slow / float64(s.pings)
}

func (s gabScore) within() bool { return s.share() <= gabTarget+1e-12 }

// replay runs lines over the day's records as his sweeps would have:
// whether each would have held back, by busyNext, with a stretch of no
// records, while the user was away or no core ran, letting go. Where the
// lines do as the day did, the answers are as they came; where they
// differ, they come late at the band's rate for what the lines would do.
func replay(day []gabSample, l gabLines, r *gabRates) gabScore {
	var sc gabScore
	busy := false
	var calmSince time.Time
	var last int64
	for _, s := range day {
		dt := float64(sampleEvery)
		if last != 0 {
			dt = float64(min(max(s.T-last, 0), sampleEvery))
			if s.T-last > 3*sampleEvery {
				busy, calmSince = false, time.Time{}
			}
		}
		last = s.T
		busy, calmSince = busyNext(sysload.Load{CPUs: s.CPUs, RunQueue: s.RQ, Pressure: s.P}, busy, calmSince, time.Unix(s.T, 0), l)
		hold := busy || s.Boost
		if s.Pings == 0 {
			continue
		}
		sc.pings += s.Pings
		if s.Boost {
			sc.boosted += s.Pings
		}
		if hold == s.Hold {
			sc.slow += float64(s.Slow)
		} else {
			sc.slow += float64(s.Pings) * r.rate(band(s), hold)
		}
		if hold {
			sc.held += float64(s.Work) * dt
		}
	}
	return sc
}

// better says whether lines a did better over the day than lines b: a
// foreground within its target first, then the least held back; with
// neither within it, the faster foreground. A tie goes to the lines nearer
// the ones he has.
func better(a gabScore, la gabLines, b gabScore, lb gabLines, has gabLines) bool {
	switch {
	case a.within() != b.within():
		return a.within()
	case !a.within() && math.Abs(a.share()-b.share()) > 1e-9:
		return a.share() < b.share()
	case math.Abs(a.held-b.held) > 1e-6:
		return a.held < b.held
	}
	return linesApart(la, has) < linesApart(lb, has)
}

func linesApart(a, b gabLines) float64 { return math.Abs(a.Busy-b.Busy) + math.Abs(a.Calm-b.Calm) }

// grid is the values a line may take, a step apart within its bounds; a
// line set by hand takes only its own.
func grid(lo, hi, hand float64) []float64 {
	if hand > 0 {
		return []float64{hand}
	}
	var out []float64
	for v := lo; v <= hi+1e-9; v += gabStep {
		out = append(out, math.Round(v*100)/100)
	}
	return out
}

// tunePick replays the day against every pair of lines within the bounds,
// with the bands read from the week, and moves each of the lines he has a
// step at most toward the best pair. enough is false when the day was too
// short to tune on, and nothing moves. Nor does anything move after a day
// a boost held back from start to end, such as always boost: the lines
// decided nothing then, and it teaches nothing about them.
func tunePick(day, week []gabSample, has gabLines, g config.Gabriel) (next gabLines, before, after gabScore, enough bool) {
	r := ratesOf(week)
	before = replay(day, has, r)
	switch {
	case before.pings < gabEnough || g.Busy > 0 && g.Calm > 0:
		return has, before, before, false
	case before.boosted == before.pings:
		return has, before, before, true
	}
	best, bestScore := has, before
	for _, busy := range grid(gabBusyMin, gabBusyMax, g.Busy) {
		for _, calm := range grid(gabCalmMin, gabCalmMax, g.Calm) {
			if calm < busy+gabGap-1e-9 {
				continue
			}
			l := gabLines{busy, calm}
			if sc := replay(day, l, r); better(sc, l, bestScore, best, has) {
				best, bestScore = l, sc
			}
		}
	}
	step := func(from, to float64) float64 {
		return math.Round((from+max(-gabStep, min(gabStep, to-from)))*100) / 100
	}
	next = gabLines{step(has.Busy, best.Busy), step(has.Calm, best.Calm)}
	if next.Calm < next.Busy+gabGap && g.Calm <= 0 {
		next.Calm = next.Busy + gabGap
	}
	return next, before, replay(day, next, r), true
}

// percent writes a share as a person reads it: 0.4%, 2%.
func percent(f float64) string {
	return strings.TrimSuffix(strings.TrimSuffix(fmt.Sprintf("%.1f", f*100), "0"), ".") + "%"
}

// tuneNote is the night's line for his arch row: what moved and why.
// always says always boost is on, which names the boost of a day a boost
// held back all along.
func tuneNote(at time.Time, has, next gabLines, before, after gabScore, enough, always bool) string {
	day := at.Local().Format("2 Jan")
	if !enough {
		return fmt.Sprintf("%s: kept his lines (%s): the day had too little of %s in front to go on.", day, has, brand.Name)
	}
	late := fmt.Sprintf("%s's window answered late %s of its time in front", brand.Name, percent(before.share()))
	if before.boosted == before.pings {
		boost := "a boost"
		if always {
			boost = "always boost"
		}
		return fmt.Sprintf("%s: kept his lines (%s): %s held the rest back whenever you were here, so they decided nothing. %s, against the %s he allows.", day, has, boost, late, percent(gabTarget))
	}
	if next == has {
		return fmt.Sprintf("%s: kept his lines (%s). %s, against the %s he allows.", day, has, late, percent(gabTarget))
	}
	var moved []string
	if next.Busy != has.Busy {
		moved = append(moved, fmt.Sprintf("busy at %s CPUs free (was %s)", cpus(next.Busy), cpus(has.Busy)))
	}
	if next.Calm != has.Calm {
		moved = append(moved, fmt.Sprintf("calm at %s (was %s)", cpus(next.Calm), cpus(has.Calm)))
	}
	how := "Holds back sooner"
	if next.Busy <= has.Busy && next.Calm <= has.Calm {
		how = "Lets go sooner"
	} else if next.Busy < has.Busy || next.Calm < has.Calm {
		how = "Moved his lines"
	}
	why := late + ", over the " + percent(gabTarget) + " he allows."
	if before.within() {
		why = late + ", within the " + percent(gabTarget) + " he allows"
		if saved := (before.held - after.held) / 60; saved >= 1 {
			why += fmt.Sprintf(", so the others are held back %d min less a day.", int(math.Round(saved)))
		} else {
			why += "."
		}
	}
	return fmt.Sprintf("%s: %s: %s. %s", day, how, strings.Join(moved, ", "), why)
}

// maybeTune starts the night's tuning once a night: in the trod bot's
// hours (trod.start to trod.end), once the user has been away for
// trod.away, or by the hours alone where Irie cannot read the machine's
// idle time, with Gabriel on and tuning, and no night before his in the
// night's order that may begin (tuneWaits). A test core never tunes. It
// holds no lock.
func (c *Core) maybeTune(now time.Time, st gabState, g config.Gabriel) {
	if !tunes(g) {
		return
	}
	night, asleep := c.sleepNight(now, st.idle, st.idleKnown)
	if !asleep {
		return
	}
	c.mu.Lock()
	done := !c.tune.Night.Before(night)
	c.mu.Unlock()
	if done || c.tuneWaits(now) || !c.gabTuning.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer c.gabTuning.Store(false)
		c.tuneNight(night, now)
	}()
}

// tunes says whether Gabriel tunes his lines at night with g: on, tuning,
// and with a line of his own to move.
func tunes(g config.Gabriel) bool {
	return g.On && g.Tune && !gabrielOff() && proc.CanBackground && !(g.Busy > 0 && g.Calm > 0)
}

// tuneLook is how long Gabriel's tune, once it found a night before his
// in the night's order that may begin, waits before it looks again: his
// loop comes round far more often than that.
const tuneLook = 30 * time.Second

// tuneWaits says whether Gabriel's tune waits at now for a night before
// his in the night's order (nightAhead, DESIGN §4.25). It holds no lock.
func (c *Core) tuneWaits(now time.Time) bool {
	if t := c.tuneHeld.Load(); t != 0 {
		if d := now.Sub(time.Unix(0, t)); d >= 0 && d < tuneLook {
			return true
		}
	}
	if c.nightAhead("gabriel", true, now) == "" {
		return false
	}
	c.tuneHeld.Store(now.UnixNano())
	return true
}

// tuneNight replays the day before now against his lines, moves them a
// step at most, and records the move as a step of the history. It holds
// no lock.
func (c *Core) tuneNight(night, now time.Time) {
	g := c.cfg().Arch.Gabriel
	c.mu.Lock()
	has := c.linesNow(g)
	own := c.tune.own()
	c.mu.Unlock()
	pruneSamples(c.gabDir(), now)
	week := readSamples(c.gabDir(), now.AddDate(0, 0, -gabKeepDays), now)
	from := now.Add(-24 * time.Hour).Unix()
	day := week[slices.IndexFunc(append(week, gabSample{T: from}), func(s gabSample) bool { return s.T >= from }):]
	next, before, after, enough := tunePick(day, week, has, g)
	note := tuneNote(now, has, next, before, after, enough, g.Always)
	// What moves is his own lines; one set by hand stays the user's.
	moved := own
	if g.Busy <= 0 {
		moved.Busy = next.Busy
	}
	if g.Calm <= 0 {
		moved.Calm = next.Calm
	}
	c.mu.Lock()
	c.tune.Night, c.tune.Note = night, note
	if moved != own {
		c.tune.Lines = moved
	}
	err := c.saveTune()
	c.mu.Unlock()
	if err != nil {
		c.log.Warn("gabriel: tune", "err", err)
		return
	}
	c.log.Info("gabriel: tuned", "before", has.String(), "after", next.String(), "late", percent(before.share()), "held_s", int(before.held), "note", note)
	if moved != own {
		c.recordAction(actTune, "", map[string]any{"before": linesData(own), "after": linesData(moved)})
	}
}

func (c *Core) loadTune() {
	b, err := os.ReadFile(c.tuneFile())
	if errors.Is(err, fs.ErrNotExist) {
		return
	}
	var t gabTune
	if err == nil {
		err = json.Unmarshal(b, &t)
	}
	if err != nil {
		c.log.Warn("gabriel: tune", "err", err)
		return
	}
	c.mu.Lock()
	c.tune = t
	c.mu.Unlock()
}

// saveTune keeps the nights' state. The caller holds c.mu.
func (c *Core) saveTune() error {
	b, err := json.Marshal(c.tune)
	if err != nil {
		return err
	}
	return filetx.WriteFile(c.tuneFile(), b, 0o600)
}

// actTune is a night's move of Gabriel's lines, which names no session.
const actTune = "tune"

func linesData(l gabLines) map[string]any { return map[string]any{"busy": l.Busy, "calm": l.Calm} }

// linesIn reads the lines of a tune step, kept in memory or read back
// from state.json.
func linesIn(a action, k string) (gabLines, bool) {
	m, ok := a.Data[k].(map[string]any)
	if !ok {
		return gabLines{}, false
	}
	busy, ok1 := m["busy"].(float64)
	calm, ok2 := m["calm"].(float64)
	return gabLines{busy, calm}, ok1 && ok2 && busy > 0 && calm > 0
}

func init() {
	eff := func(k, done string) effect {
		return effect{
			check: func(c *Core, a action) []problem {
				l, ok := linesIn(a, k)
				switch {
				case !ok:
					return []problem{{code: "gone", question: "This step no longer says which lines " + brand.Gabriel + " had.", recommend: ipc.ChoiceSkip}}
				case c.tune.own() == l:
					return []problem{alreadyDone(brand.Gabriel + "'s lines are that way already.")}
				}
				return nil
			},
			do: func(c *Core, a action) (action, error) {
				l, _ := linesIn(a, k)
				c.mu.Lock()
				defer c.mu.Unlock()
				was := c.tune
				c.tune.Lines = l
				c.tune.Note = fmt.Sprintf("%s: %s (%s).", time.Now().Local().Format("2 Jan"), done, l)
				if err := c.saveTune(); err != nil {
					c.tune = was
					return a, err
				}
				return a, nil
			},
		}
	}
	// It reads nothing tmux holds, so undo need not ask tmux first.
	registerAction(actTune, actionKind{verb: "tune", label: func(action) string { return label("tune", brand.Gabriel) }, noPoll: true,
		undo: eff("before", "you took back his night's tuning"), redo: eff("after", "you put his night's tuning back")})
}
