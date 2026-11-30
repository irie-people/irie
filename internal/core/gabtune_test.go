package core

import (
	"io"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/config"
	"github.com/irie-people/irie/internal/ipc"
	"github.com/irie-people/irie/internal/paths"
	"github.com/irie-people/irie/internal/proc"
	"github.com/irie-people/irie/internal/sysload"
)

// gabDay is n spells of a load that rises until the machine is busy and
// falls back, on 12 CPUs, held back as the lines Gabriel starts from
// would: each record has five answers of Irie's window, and two sessions
// out of the focus at work. slow says which records' answers came late.
func gabDay(start time.Time, n int, slow func(free float64, rising, hold bool) bool) []gabSample {
	frees := []float64{3, 2.75, 2.5, 2.25, 2, 1.75, 1.5, 1.25, 1, 0.75, 0.5, 0.5, 0.75, 1, 1.25, 1.5, 1.75, 2, 2.25, 2.5, 2.75, 3, 3, 3, 3, 3, 3}
	var out []gabSample
	busy := false
	var since time.Time
	at := start
	for range n {
		for i, f := range frees {
			busy, since = busyNext(sysload.Load{CPUs: 12, RunQueue: 12 - f, Pressure: 1}, busy, since, at, gabLines{gabBusyStart, gabCalmStart})
			s := gabSample{T: at.Unix(), CPUs: 12, RQ: 12 - f, P: 1, Hold: busy, Work: 2, Pings: 5}
			if slow(f, i < 11, busy) {
				s.Slow, s.Worst = 5, 300
			}
			out = append(out, s)
			at = at.Add(5 * time.Second)
		}
	}
	return out
}

// waitsUnheld is a day whose window waits only while the load rises past
// 1.25 CPUs free and nothing is held back yet.
func waitsUnheld(free float64, rising, hold bool) bool { return rising && !hold && free < 1.5 }

func neverSlow(float64, bool, bool) bool { return false }

func TestBusyNextFollowsTheLines(t *testing.T) {
	now := time.Date(2026, 11, 8, 15, 0, 0, 0, time.UTC)
	l := gabLines{1.5, 3}
	at := func(free float64) sysload.Load { return sysload.Load{CPUs: 12, RunQueue: 12 - free, Pressure: 1} }
	if busy, _ := busyNext(at(1.5), false, time.Time{}, now, l); !busy {
		t.Error("1.5 CPUs free is busy by a line of 1.5")
	}
	if busy, _ := busyNext(at(2.5), true, time.Time{}, now, l); !busy {
		t.Error("2.5 CPUs free is not calm by a line of 3")
	}
	if busy, _ := busyNext(at(3), true, now.Add(-gabrielCalm), now, l); busy {
		t.Error("3 CPUs free for 30s is calm by a line of 3")
	}
}

func TestLinesNow(t *testing.T) {
	c := &Core{tune: gabTune{Lines: gabLines{1.25, 2}}}
	g := config.Default().Arch.Gabriel
	if got := c.linesNow(g); got != (gabLines{1.25, 2}) {
		t.Errorf("his own: %v", got)
	}
	g.Tune = false
	if got := c.linesNow(g); got != (gabLines{gabBusyStart, gabCalmStart}) {
		t.Errorf("not tuning: %v, want the lines he starts from", got)
	}
	g.Tune, g.Busy = true, 2
	if got := c.linesNow(g); got != (gabLines{2, 2.5}) {
		t.Errorf("busy by hand: %v, want calm kept above it", got)
	}
	g.Busy, g.Calm = 0, 1
	if got := c.linesNow(g); got != (gabLines{0.5, 1}) {
		t.Errorf("calm by hand: %v, want busy kept below it", got)
	}
	if got := (&Core{}).linesNow(config.Default().Arch.Gabriel); got != (gabLines{gabBusyStart, gabCalmStart}) {
		t.Errorf("before any night: %v", got)
	}
}

func TestANightHoldsBackSoonerWhenTheWindowWaits(t *testing.T) {
	day := gabDay(time.Unix(1_800_000_000, 0), 10, waitsUnheld)
	has := gabLines{gabBusyStart, gabCalmStart}
	next, before, after, enough := tunePick(day, day, has, config.Default().Arch.Gabriel)
	if !enough || before.within() {
		t.Fatalf("enough %v, late %s: want a day over the target", enough, percent(before.share()))
	}
	if next.Busy != 1.25 || math.Abs(next.Calm-has.Calm) > gabStep {
		t.Errorf("next %v: want busy a step later, at 1.25, and calm a step at most from 2", next)
	}
	if !after.within() {
		t.Errorf("after the step, late %s: want within the target", percent(after.share()))
	}
	note := tuneNote(time.Unix(1_800_000_000, 0), has, next, before, after, enough, false)
	if !strings.Contains(note, "busy at 1.25 CPUs free (was 1)") || !strings.Contains(note, "over the 1%") {
		t.Errorf("note %q", note)
	}
}

func TestANightLetsGoSoonerWhenTheWindowIsFast(t *testing.T) {
	day := gabDay(time.Unix(1_800_000_000, 0), 10, neverSlow)
	has := gabLines{gabBusyStart, gabCalmStart}
	next, before, after, enough := tunePick(day, day, has, config.Default().Arch.Gabriel)
	if !enough || !before.within() {
		t.Fatalf("enough %v, late %s", enough, percent(before.share()))
	}
	if next != (gabLines{0.75, 1.75}) {
		t.Errorf("next %v: want each line a step less", next)
	}
	if after.held >= before.held || !after.within() {
		t.Errorf("held %v → %v, late %s: want less held back, still within", before.held, after.held, percent(after.share()))
	}
	if note := tuneNote(time.Now(), has, next, before, after, enough, false); !strings.Contains(note, "Lets go sooner") || !strings.Contains(note, "less a day") {
		t.Errorf("note %q", note)
	}
}

func TestANightNeedsEnoughOfTheDay(t *testing.T) {
	day := gabDay(time.Unix(1_800_000_000, 0), 2, waitsUnheld)
	has := gabLines{gabBusyStart, gabCalmStart}
	next, before, after, enough := tunePick(day, day, has, config.Default().Arch.Gabriel)
	if enough || next != has {
		t.Errorf("a short day moved the lines: %v", next)
	}
	if note := tuneNote(time.Now(), has, next, before, after, enough, false); !strings.Contains(note, "too little") {
		t.Errorf("note %q", note)
	}
}

func TestANightAfterADayOfAlwaysBoostMovesNothing(t *testing.T) {
	day := gabDay(time.Unix(1_800_000_000, 0), 10, waitsUnheld)
	for i := range day {
		day[i].Boost, day[i].Hold = true, true
	}
	has := gabLines{gabBusyStart, gabCalmStart}
	next, before, after, enough := tunePick(day, day, has, config.Default().Arch.Gabriel)
	if !enough || next != has {
		t.Errorf("enough %v, next %v: want the lines kept, since they decided nothing", enough, next)
	}
	note := tuneNote(time.Now(), has, next, before, after, enough, true)
	if !strings.Contains(note, "always boost held the rest back") || !strings.Contains(note, "decided nothing") || !strings.Contains(note, "against the 1%") {
		t.Errorf("note %q", note)
	}
	// A day boosted only in part still tunes on the rest.
	for i := range day[:len(day)/2] {
		day[i].Boost, day[i].Hold = false, false
	}
	if _, before, _, enough := tunePick(day, day, has, config.Default().Arch.Gabriel); !enough || before.boosted == before.pings {
		t.Errorf("half a day boosted: enough %v, boosted %d of %d", enough, before.boosted, before.pings)
	}
}

func TestARecordUnderAlwaysBoostSaysSo(t *testing.T) {
	if !proc.CanBackground {
		t.Skip("Gabriel needs the background state")
	}
	t.Setenv(brand.Env("GABRIEL"), "")
	c := tuneCore(t)
	g := c.cfg().Arch.Gabriel
	g.Always = true
	now := time.Date(2026, 11, 9, 15, 0, 0, 0, time.Local) // by day: no night's tuning
	c.gabNight(now, gabState{present: true, holding: true}, g, sysload.Load{CPUs: 12, RunQueue: 2}, 3)
	c.gabNight(now.Add(5*time.Second), gabState{}, g, sysload.Load{CPUs: 12, RunQueue: 2}, 3) // away: no record
	got := readSamples(c.gabDir(), now.Add(-time.Hour), now.Add(time.Hour))
	if len(got) != 1 || !got[0].Boost || !got[0].Hold || got[0].Work != 3 {
		t.Errorf("records %+v: want one, held back by always boost", got)
	}
}

func TestANightLeavesALineSetByHand(t *testing.T) {
	day := gabDay(time.Unix(1_800_000_000, 0), 10, waitsUnheld)
	g := config.Default().Arch.Gabriel
	g.Busy = 1
	next, _, _, _ := tunePick(day, day, gabLines{1, 2}, g)
	if next.Busy != 1 {
		t.Errorf("busy set by hand moved to %v", next.Busy)
	}
	g.Calm = 2
	if next, _, _, enough := tunePick(day, day, gabLines{1, 2}, g); enough || next != (gabLines{1, 2}) {
		t.Errorf("both lines by hand: %v", next)
	}
}

// tuneCore is a core with only what Gabriel's nights need.
func tuneCore(t *testing.T) *Core {
	c := &Core{paths: paths.Paths{State: t.TempDir()}, log: slog.New(slog.NewTextHandler(io.Discard, nil)), sessions: map[string]*session{}}
	c.useConfig(config.Default())
	return c
}

func TestRecordsKeepAWeek(t *testing.T) {
	c := tuneCore(t)
	now := time.Date(2026, 11, 8, 15, 0, 0, 0, time.Local)
	old := now.AddDate(0, 0, -10)
	c.gabRecord(gabSample{T: old.Unix(), CPUs: 12, RQ: 3}, old)
	c.gabRecord(gabSample{T: now.Add(-time.Hour).Unix(), CPUs: 12, RQ: 11.5, Hold: true, Pings: 4, Slow: 1, Worst: 120}, now)
	f, _ := os.OpenFile(filepath.Join(c.gabDir(), now.Format(time.DateOnly)+".jsonl"), os.O_APPEND|os.O_WRONLY, 0)
	f.WriteString(`{"t":17`) // cut short
	f.Close()
	pruneSamples(c.gabDir(), now)
	if _, err := os.Stat(filepath.Join(c.gabDir(), old.Format(time.DateOnly)+".jsonl")); !os.IsNotExist(err) {
		t.Errorf("a record ten days old is kept: %v", err)
	}
	got := readSamples(c.gabDir(), now.AddDate(0, 0, -gabKeepDays), now)
	if len(got) != 1 || !got[0].Hold || got[0].Slow != 1 || got[0].Worst != 120 {
		t.Errorf("read back %+v", got)
	}
}

func TestTheWindowInFrontIsTimed(t *testing.T) {
	c := &Core{fdog: newFreezeDog()}
	out := make(chan ipc.Frame, 1)
	w := &watch{kind: "app", out: out, waiting: true, ping: 7, sent: time.Now().Add(-150 * time.Millisecond)}
	c.fdog.watches[out] = w
	c.Hear(out, []byte(`{"pong":7,"front":true}`))
	w.waiting, w.ping, w.sent = true, 8, time.Now()
	c.Hear(out, []byte(`{"pong":8,"front":false}`)) // behind another app: not the foreground
	a := c.fdog.takeAnswers()
	if a.n != 1 || a.slow != 1 || a.worst < 150*time.Millisecond {
		t.Errorf("answers %+v: want one, late", a)
	}
	if a := c.fdog.takeAnswers(); a.n != 0 {
		t.Errorf("taken twice: %+v", a)
	}
}

func TestANightIsAStepUndoTakesBack(t *testing.T) {
	c := tuneCore(t)
	now := time.Date(2026, 11, 9, 2, 0, 0, 0, time.Local)
	night, _, _ := c.cfg().Trod.Shift(now)
	for _, s := range gabDay(now.Add(-3*time.Hour), 10, waitsUnheld) {
		c.gabRecord(s, time.Unix(s.T, 0))
	}
	c.tuneNight(night, now)
	moved := c.tune.own()
	if moved.Busy != 1.25 || !c.tune.Night.Equal(night) || !strings.Contains(c.tune.Note, "busy at 1.25") {
		t.Fatalf("after the night: %+v", c.tune)
	}
	if h := c.steps.hist.Undo; len(h) != 1 || h[0].Label != label("tune", brand.Gabriel) || h[0].Session != "" {
		t.Fatalf("history %+v", h)
	}
	// A core after this one goes by the same lines.
	c2 := tuneCore(t)
	c2.paths = c.paths
	c2.loadTune()
	if c2.tune.own() != moved {
		t.Errorf("the next core has %v, want %v", c2.tune.own(), moved)
	}
	if r, err := c.undo(dirUndo, ipc.UndoArgs{}); err != nil || r.Did != ipc.DidUndo {
		t.Fatalf("undo %+v, %v", r, err)
	}
	if got := c.tune.own(); got != (gabLines{gabBusyStart, gabCalmStart}) || !strings.Contains(c.tune.Note, "took back") {
		t.Errorf("after undo: %v, %q", got, c.tune.Note)
	}
	if r, err := c.undo(dirRedo, ipc.UndoArgs{}); err != nil || r.Did != ipc.DidRedo || c.tune.own() != moved {
		t.Errorf("redo %+v, %v: lines %v", r, err, c.tune.own())
	}
	// Lines that are that way already ask to move on.
	c.tune.Lines = gabLines{gabBusyStart, gabCalmStart}
	if r, _ := c.undo(dirUndo, ipc.UndoArgs{}); r.Did != ipc.DidAsk || r.Choice == nil {
		t.Errorf("undo to lines already so: %+v", r)
	}
}

func TestATestCoreNeverTunes(t *testing.T) {
	if !proc.CanBackground {
		t.Skip("Gabriel needs the background state")
	}
	c := tuneCore(t)
	now := time.Date(2026, 11, 9, 2, 0, 0, 0, time.Local)
	g := c.cfg().Arch.Gabriel
	away := gabState{idleKnown: true, idle: time.Hour}
	t.Setenv(brand.Env("GABRIEL"), "off")
	c.maybeTune(now, away, g)
	if c.gabTuning.Load() || !c.tune.Night.IsZero() {
		t.Fatal("a test core tuned")
	}
	t.Setenv(brand.Env("GABRIEL"), "")
	c.maybeTune(now, gabState{idleKnown: true, idle: time.Minute}, g) // still up
	c.maybeTune(now.Add(12*time.Hour), away, g)                       // by day
	if c.gabTuning.Load() || !c.tune.Night.IsZero() {
		t.Fatal("tuned while the user was up, or by day")
	}
	c.maybeTune(now, away, g)
	for deadline := time.Now().Add(5 * time.Second); c.gabTuning.Load() && time.Now().Before(deadline); {
		time.Sleep(10 * time.Millisecond)
	}
	c.mu.Lock()
	night, note := c.tune.Night, c.tune.Note
	c.mu.Unlock()
	if want, _, _ := c.cfg().Trod.Shift(now); !night.Equal(want) || !strings.Contains(note, "too little") {
		t.Errorf("the night: %v %q, want %v and nothing moved", night, note, want)
	}
	// Once a night.
	c.mu.Lock()
	c.tune.Note = "kept"
	c.mu.Unlock()
	c.maybeTune(now.Add(time.Hour), away, g)
	if c.gabTuning.Load() || c.tune.Note != "kept" {
		t.Error("tuned twice in a night")
	}
	// The morning note is in his arch row.
	if n := c.gabrielNow(); len(n.items) != 1 || n.items[0].Text != "kept" {
		t.Errorf("arch row items %+v", n.items)
	}
}
