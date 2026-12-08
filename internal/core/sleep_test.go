package core

import (
	"context"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/config"
	"github.com/irie-people/irie/internal/council"
	"github.com/irie-people/irie/internal/event"
	"github.com/irie-people/irie/internal/ipc"
	"github.com/irie-people/irie/internal/journal"
	"github.com/irie-people/irie/internal/localmodel"
	"github.com/irie-people/irie/internal/sleep"
)

// sleepNow is a time in the night's hours of the tests' config.
var sleepNow = time.Date(2026, 12, 8, 23, 30, 0, 0, time.Local)

// sleepConfig sleeps from 23:00 to 07:00 once the user has been away 15
// minutes, on the local model at url.
func sleepConfig(url string) config.Config {
	cfg := config.Default()
	cfg.Local.URL = url
	cfg.Trod.Start, cfg.Trod.End, cfg.Trod.Away = "23:00", "07:00", 15*time.Minute
	return cfg
}

// away has Gabriel read, at at, that the user has had no input for idle.
func away(c *Core, at time.Time, idle time.Duration) {
	c.mu.Lock()
	c.gab.idle, c.gab.idleKnown, c.gab.idleRead = idle, true, at
	c.mu.Unlock()
}

// waitFor waits up to ten seconds for done to say so.
func waitFor(t *testing.T, what string, done func() bool) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); !done(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("%s: still not done after 10s", what)
		}
	}
}

func TestTheArchAgentsSleepInTheNightsHoursOnceYouAreAway(t *testing.T) {
	c := bareCore(t, sleepConfig(""))
	night := time.Date(2026, 12, 8, 23, 0, 0, 0, time.Local)
	for _, x := range []struct {
		at          time.Time
		idle        time.Duration
		known, want bool
		night       time.Time
	}{
		{sleepNow, 20 * time.Minute, true, true, night},
		{sleepNow, 5 * time.Minute, true, false, night},
		{sleepNow, 0, false, true, night}, // by the hours alone where idle can't be read
		{sleepNow.Add(7 * time.Hour), time.Hour, true, true, night},
		{sleepNow.Add(8 * time.Hour), time.Hour, true, false, night},                // 07:30: the night is over
		{sleepNow.Add(-time.Hour), time.Hour, true, false, night.AddDate(0, 0, -1)}, // 22:30: the last night
	} {
		got, asleep := c.sleepNight(x.at, x.idle, x.known)
		if asleep != x.want || !got.Equal(x.night) {
			t.Errorf("at %s, idle %s (known %v): night %s, asleep %v", x.at.Format("15:04"), x.idle, x.known, got.Format("2 Jan 15:04"), asleep)
		}
	}
	// With trod.away 0 the hours alone say.
	c2 := bareCore(t, func() config.Config { cfg := sleepConfig(""); cfg.Trod.Away = 0; return cfg }())
	if _, asleep := c2.sleepNight(sleepNow, 0, true); !asleep {
		t.Error("with trod.away 0, awake in the night's hours")
	}
	// Gabriel's fresh reading is the idle time; the machine's own else.
	away(c, sleepNow, 42*time.Minute)
	if idle, known := c.idleNow(sleepNow.Add(30 * time.Second)); idle != 42*time.Minute || !known {
		t.Errorf("idle from Gabriel's reading: %s, %v", idle, known)
	}
}

// failTwice writes two sessions' failed Edits into c's journal: a kind
// of failure two sessions share, for lessons to come from.
func failTwice(t *testing.T, c *Core) {
	t.Helper()
	j, err := journal.Open(c.paths.Journal(), journal.Options{KeepDays: 30})
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	for i, s := range []string{"s0000000000a1", "s0000000000a2"} {
		id := string(rune('a'+i)) + "1"
		for _, e := range []event.Event{
			{Session: s, Agent: event.Main, Source: event.SourceHook, Harness: "claude-code", Kind: event.ToolStarted, Vendor: &event.Vendor{ToolUseID: id}, Data: map[string]any{"tool": "Edit"}},
			{Session: s, Agent: event.Main, Source: event.SourceHook, Harness: "claude-code", Kind: event.ToolFailed, Vendor: &event.Vendor{ToolUseID: id}, Data: map[string]any{"tool": "Edit", "error": "File has not been read yet. Read it first before writing to it."}},
		} {
			if _, err := j.Append(e); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestRaffiDraftsLessonsOnceANightInHisSleep(t *testing.T) {
	f := &cardOllama{reply: `{"lessons":[{"lesson":"Read a file before you edit it.","kinds":[1]}]}`}
	srv := httptest.NewServer(f)
	defer srv.Close()
	c := bareCore(t, sleepConfig(srv.URL))
	c.lessons.room = func(context.Context, localmodel.ChatModel) error { return nil }
	failTwice(t, c)
	night := func(at time.Time) {
		t.Helper()
		c.lessonsNight(at)
		waitFor(t, "the draft", func() bool { return !c.lessonsDrafting() })
	}

	// Awake, by day or at the computer, he drafts nothing.
	away(c, sleepNow.Add(-2*time.Hour), time.Hour)
	night(sleepNow.Add(-2 * time.Hour))
	away(c, sleepNow, time.Minute)
	night(sleepNow)
	if f.count() != 0 {
		t.Fatalf("drafted while awake: %d chats", f.count())
	}
	// Asleep, once.
	away(c, sleepNow, time.Hour)
	night(sleepNow)
	b := bookOf(t, c.lessonsReport())
	if f.count() != 1 || len(b.Waiting()) != 1 || !b.Night.Equal(sleepNow.Add(-30*time.Minute)) || b.By != "qwen3:4b" || b.Tries != 1 {
		t.Fatalf("the night's draft: %d chats, %+v", f.count(), b)
	}
	if _, held := sleep.Holder(c.sleepDir()); held {
		t.Error("the turn is held after the draft")
	}
	// Not twice a night.
	away(c, sleepNow.Add(time.Hour), time.Hour)
	night(sleepNow.Add(time.Hour))
	if f.count() != 1 {
		t.Fatalf("drafted twice a night: %d chats", f.count())
	}
	// Every night, though his lesson still waits for the user: the new
	// draft takes its place.
	f.say(`{"lessons":[{"lesson":"Read a file whole before you edit it.","kinds":[1]}]}`)
	away(c, sleepNow.Add(24*time.Hour), time.Hour)
	night(sleepNow.Add(24 * time.Hour))
	if b := bookOf(t, c.lessonsReport()); f.count() != 2 || len(b.Waiting()) != 1 || b.Waiting()[0].Text != "Read a file whole before you edit it." {
		t.Fatalf("the next night: %d chats, %+v", f.count(), b)
	}
	// Once the user said no, the next night is told what they turned down.
	if _, err := c.lessonsOp(0, ipc.LessonsArgs{Do: ipc.LessonsNo, Lessons: []int{1}}); err != nil {
		t.Fatal(err)
	}
	f.say(`{"lessons":[{"lesson":"Read the file first, then edit it.","kinds":[1]}]}`)
	away(c, sleepNow.Add(48*time.Hour), time.Hour)
	night(sleepNow.Add(48 * time.Hour))
	asked := f.lastAsked()
	if f.count() != 3 || len(asked) < 2 || !strings.Contains(asked[1].Content, "Lessons the user turned down:\n- Read a file whole before you edit it.") {
		t.Errorf("the third night: %d chats, asked %+v", f.count(), asked)
	}
	// While another night job has the turn, he waits.
	release, err := sleep.Take(c.sleepDir(), "mikael", sleepNow)
	if err != nil {
		t.Fatal(err)
	}
	away(c, sleepNow.Add(72*time.Hour), time.Hour)
	night(sleepNow.Add(72 * time.Hour))
	release()
	if f.count() != 3 {
		t.Errorf("drafted in another job's turn: %d chats", f.count())
	}
	// arch.raphael.lessons false keeps him from drafting by himself.
	cfg := sleepConfig(srv.URL)
	cfg.Arch.Raphael.Lessons = false
	c.useConfig(cfg)
	night(sleepNow.Add(72 * time.Hour))
	if f.count() != 3 {
		t.Errorf("drafted with arch.raphael.lessons off: %d chats", f.count())
	}
}

// sleeperNamed is the sleeper of that name in r.
func sleeperNamed(t *testing.T, r *ipc.ArchSleep, name string) ipc.Sleeper {
	t.Helper()
	for _, s := range r.Sleepers {
		if s.Name == name {
			return s
		}
	}
	t.Fatalf("no %s in %+v", name, r.Sleepers)
	return ipc.Sleeper{}
}

func TestRaffiTriesAgainWhenANightComesToNothing(t *testing.T) {
	f := &cardOllama{reply: "I can't."}
	srv := httptest.NewServer(f)
	defer srv.Close()
	c := bareCore(t, sleepConfig(srv.URL))
	c.lessons.room = func(context.Context, localmodel.ChatModel) error { return nil }
	failTwice(t, c)
	try := func(at time.Time) {
		t.Helper()
		away(c, at, time.Hour)
		c.lessonsNight(at)
		waitFor(t, "the draft", func() bool { return !c.lessonsDrafting() })
	}
	raffi := func(at time.Time) ipc.Sleeper {
		t.Helper()
		away(c, at, time.Hour)
		return sleeperNamed(t, c.sleepReport(at), "raphael")
	}
	// A draft that comes to nothing for a fault leaves his night unspent,
	// and his line says when he tries again.
	try(sleepNow)
	per := f.count()
	b := bookOf(t, c.lessonsReport())
	if per == 0 || !b.Night.IsZero() || b.Tries != 1 || !b.Tried.Equal(sleepNow) || b.Problem == "" {
		t.Fatalf("a night's draft that failed: %d chats, %+v", per, b)
	}
	if s := raffi(sleepNow.Add(time.Minute)); !s.Due || s.Note != b.Problem+" He tries again at 00:00." {
		t.Errorf("his line: %+v", s)
	}
	// Not again for half an hour, then again, four tries a night at most.
	try(sleepNow.Add(sleepRetry - time.Minute))
	if f.count() != per {
		t.Fatalf("tried again within %v: %d chats", sleepRetry, f.count())
	}
	for i := 1; i <= sleepTries; i++ {
		try(sleepNow.Add(time.Duration(i) * sleepRetry))
	}
	if f.count() != sleepTries*per {
		t.Fatalf("not %d tries a night: %d chats, %d a try", sleepTries, f.count(), per)
	}
	if s := raffi(sleepNow.Add(3 * time.Hour)); s.Due || !strings.HasSuffix(s.Note, " He tries again in his next sleep.") {
		t.Errorf("his line once his tries are spent: %+v", s)
	}
	// A draft the core's restart cut off counts as a try too.
	c.lessons.mu.Lock()
	c.lessons.book.Problem = ""
	c.lessons.mu.Unlock()
	if s := raffi(sleepNow.Add(3 * time.Hour)); s.Note != "His draft was cut off before it was done. He tries again in his next sleep." {
		t.Errorf("his line after a restart: %+v", s)
	}
	// The next night he tries afresh, and a draft that comes to an end
	// spends it.
	f.say(`{"lessons":[{"lesson":"Read a file before you edit it.","kinds":[1]}]}`)
	try(sleepNow.Add(24 * time.Hour))
	b = bookOf(t, c.lessonsReport())
	if !b.Night.Equal(sleepNow.Add(24*time.Hour-30*time.Minute)) || b.Tries != 1 || b.Problem != "" || len(b.Waiting()) != 1 {
		t.Fatalf("the next night: %+v", b)
	}
	if s := raffi(sleepNow.Add(24*time.Hour + time.Minute)); s.Due || s.Note != "1 lesson waiting for your word" {
		t.Errorf("his line once he slept: %+v", s)
	}
}

func TestALocalCouncilIsDueOnItsNightAndSitsAgainAfterAFault(t *testing.T) {
	trod := sleepConfig("").Trod
	night := sleepNow.Add(-30 * time.Minute) // 23:00 on 8 Dec
	week := 7 * 24 * time.Hour
	sat := func(at time.Time) council.Council {
		return council.Council{Started: at, By: "qwen3:4b", Done: at.Add(time.Minute), Summary: "A quiet week."}
	}
	failed := func(at time.Time) council.Council {
		l := sat(at)
		l.Fault = true
		return l
	}
	for _, x := range []struct {
		what      string
		cs        []council.Council
		tried     time.Time
		tries     int
		now       time.Time
		due, sits bool
	}{
		{what: "the first", now: sleepNow, due: true, sits: true},
		{what: "a week of nights after one that sat late", cs: []council.Council{sat(night.AddDate(0, 0, -7).Add(7*time.Hour + 50*time.Minute))}, now: sleepNow, due: true, sits: true},
		{what: "six nights after", cs: []council.Council{sat(night.AddDate(0, 0, -6))}, now: sleepNow},
		{what: "one that sat tonight", cs: []council.Council{sat(night.Add(10 * time.Minute))}, now: sleepNow},
		{what: "a session's council a week ago", cs: []council.Council{{Started: night.AddDate(0, 0, -7), Session: "s0000000000a1", Done: night.AddDate(0, 0, -7)}}, now: sleepNow, due: true, sits: true},
		{what: "a fault ten minutes ago", cs: []council.Council{failed(sleepNow.Add(-10 * time.Minute))}, now: sleepNow, due: true},
		{what: "a fault half an hour ago", cs: []council.Council{failed(night)}, now: sleepNow, due: true, sits: true},
		{what: "one a restart cut off", cs: []council.Council{{Started: night.Add(5 * time.Minute), By: "qwen3:4b"}}, now: night.Add(40 * time.Minute), due: true, sits: true},
		{what: "a try that could not sit, ten minutes ago", tried: sleepNow.Add(-10 * time.Minute), tries: 1, now: sleepNow, due: true},
		{what: "four tries tonight", cs: []council.Council{failed(night), failed(night.Add(30 * time.Minute)), failed(night.Add(time.Hour))}, tried: night.Add(90 * time.Minute), tries: 4, now: night.Add(3 * time.Hour)},
		{what: "four tries last night", cs: []council.Council{failed(night.Add(-24 * time.Hour)), failed(night.Add(-23 * time.Hour)), failed(night.Add(-22 * time.Hour)), failed(night.Add(-21 * time.Hour))}, tried: night.Add(-21 * time.Hour), tries: 4, now: sleepNow, due: true, sits: true},
	} {
		if got := localNight(trod, x.cs, night, x.now, week, x.tried, x.tries); got.due != x.due || got.sits != x.sits {
			t.Errorf("%s: due %v and sits %v, not %v and %v", x.what, got.due, got.sits, x.due, x.sits)
		}
	}
	// Every night with arch.raguel.every 24h, and never with 0.
	if got := localNight(trod, []council.Council{sat(night.Add(-23 * time.Hour))}, night, sleepNow, 24*time.Hour, time.Time{}, 0); !got.sits || !got.next.Equal(night) {
		t.Errorf("a nightly council the night after: %+v", got)
	}
	if got := localNight(trod, nil, night, sleepNow, 0, time.Time{}, 0); got.due {
		t.Error("due with arch.raguel.every 0")
	}
}

func TestRaguHoldsHisCouncilInHisSleepAndAgainAfterAFault(t *testing.T) {
	f := &cardOllama{}
	srv := httptest.NewServer(f)
	defer srv.Close()
	c, _ := localCouncilCore(t, srv.URL)
	week := 7 * 24 * time.Hour
	cfg := *c.cfg()
	cfg.Arch.Raguel.Every = week
	c.useConfig(cfg)
	c.ragu.room = func(context.Context, localmodel.ChatModel) error { return errors.New("not enough memory for qwen3:4b") }
	sweep := func(at time.Time) {
		t.Helper()
		c.localSweep(at, time.Hour, true, week)
		waitFor(t, "the council", func() bool { return !c.councilDrafting() })
	}
	councils := func() int {
		c.ragu.mu.Lock()
		defer c.ragu.mu.Unlock()
		return len(c.ragu.councils)
	}
	// While you are here, none sits.
	c.localSweep(sleepNow, time.Minute, true, week)
	if councils() != 0 {
		t.Fatal("a council sat while you were here")
	}
	// Asleep, his first sits; short of memory, it brings nothing for a
	// fault, and he holds it again half an hour later.
	sweep(sleepNow)
	if got, _ := c.latestCouncil(false); councils() != 1 || !got.Failed() || !strings.Contains(got.Summary, "enough memory") {
		t.Fatalf("a council short of memory: %+v", got)
	}
	sweep(sleepNow.Add(10 * time.Minute))
	if councils() != 1 {
		t.Fatalf("sat again within %v", sleepRetry)
	}
	c.ragu.room = func(context.Context, localmodel.ChatModel) error { return nil }
	sweep(sleepNow.Add(sleepRetry))
	if got, _ := c.latestCouncil(false); councils() != 2 || got.Failed() || !got.Started.Equal(sleepNow.Add(sleepRetry)) {
		t.Fatalf("the second try: %+v", got)
	}
	// Once one sat, not again that night, nor before its night of the next
	// week.
	sweep(sleepNow.Add(2 * time.Hour))
	sweep(sleepNow.Add(6 * 24 * time.Hour))
	if councils() != 2 {
		t.Fatalf("sat again before its night: %d councils", councils())
	}
	// A try with no local model to hold it counts as a try, and says why.
	c.mu.Lock()
	c.local.Model = "nosuch:1b"
	c.mu.Unlock()
	at := sleepNow.Add(week)
	sweep(at)
	away(c, at.Add(time.Minute), time.Hour)
	s := sleeperNamed(t, c.sleepReport(at.Add(time.Minute)), "raguel")
	if councils() != 2 || !s.Due || !strings.Contains(s.Note, "none is here to") || !strings.HasSuffix(s.Note, " He tries again at 00:00.") {
		t.Errorf("a try with no model: %d councils, %+v", councils(), s)
	}
	c.ragu.mu.Lock()
	tries := c.ragu.tries
	c.ragu.mu.Unlock()
	if tries != 1 {
		t.Errorf("tries tonight: %d", tries)
	}
}

func TestANightJobWaitsForTheArchAgentsWhoSleepYetTonight(t *testing.T) {
	srv := httptest.NewServer(&cardOllama{})
	defer srv.Close()
	cfg := sleepConfig(srv.URL)
	cfg.Arch.Raguel.Local, cfg.Arch.Raguel.Every = true, 7*24*time.Hour
	c := bareCore(t, cfg)
	night := sleepNow.Add(-30 * time.Minute)
	due := func(at time.Time) (raffi, ragu, gabriel bool) {
		t.Helper()
		away(c, at, time.Hour)
		r := c.sleepReport(at)
		return sleeperNamed(t, r, "raphael").Due, sleeperNamed(t, r, "raguel").Due, sleeperNamed(t, r, "gabriel").Due
	}
	// In the night's hours, before they slept: Raffi and Ragu, not
	// Gabriel, who takes no turn.
	if raffi, ragu, gab := due(sleepNow); !raffi || !ragu || gab {
		t.Errorf("before they slept: Raffi %v, Ragu %v, Gabriel %v", raffi, ragu, gab)
	}
	// Nor Ragu while a council sits, which he holds none beside.
	c.ragu.mu.Lock()
	c.ragu.convening = true
	c.ragu.mu.Unlock()
	if _, ragu, _ := due(sleepNow); ragu {
		t.Error("Ragu due while a council sits")
	}
	if s := sleeperNamed(t, c.sleepReport(sleepNow), "raguel"); s.Note != "holding a council now" {
		t.Errorf("Ragu's line while a council sits: %q", s.Note)
	}
	c.ragu.mu.Lock()
	c.ragu.convening = false
	c.ragu.mu.Unlock()
	// Not by day.
	if raffi, ragu, _ := due(sleepNow.Add(12 * time.Hour)); raffi || ragu {
		t.Errorf("by day: Raffi %v, Ragu %v", raffi, ragu)
	}
	// Not once they slept, and Ragu says when his next sits.
	c.lessons.mu.Lock()
	c.lessons.book.Night = night
	c.lessons.mu.Unlock()
	c.ragu.mu.Lock()
	c.ragu.councils = []council.Council{{Date: "2026-12-08", Started: night.Add(10 * time.Minute), By: "qwen3:4b", Done: night.Add(12 * time.Minute),
		Plans: []council.Plan{{N: 1, Said: council.Waiting}, {N: 2, Said: council.No}}}}
	c.ragu.mu.Unlock()
	if raffi, ragu, _ := due(sleepNow); raffi || ragu {
		t.Errorf("once they slept: Raffi %v, Ragu %v", raffi, ragu)
	}
	if s := sleeperNamed(t, c.sleepReport(sleepNow), "raguel"); s.Note != "2 plans, 1 waiting for your word. His next sits in the night of 15 Dec." {
		t.Errorf("Ragu's line: %q", s.Note)
	}
	// A council a restart cut off sits again.
	c.ragu.mu.Lock()
	c.ragu.councils = append(c.ragu.councils, council.Council{Date: "2026-12-15", Started: night.AddDate(0, 0, 7).Add(5 * time.Minute), By: "qwen3:4b"})
	c.ragu.mu.Unlock()
	at := sleepNow.AddDate(0, 0, 7)
	if _, ragu, _ := due(at); !ragu {
		t.Error("a council cut off is not due again")
	}
	if s := sleeperNamed(t, c.sleepReport(at), "raguel"); s.Note != "His council was cut off before it was done. He tries again at 23:35." {
		t.Errorf("Ragu's line after a restart: %q", s.Note)
	}
}

// localCouncilCore is a core that holds councils with the local model at
// url, with a tally that counts one repository on this computer.
func localCouncilCore(t *testing.T, url string) (*Core, council.Council) {
	t.Helper()
	cfg := sleepConfig(url)
	cfg.Arch.Raguel.Local, cfg.Arch.Raguel.Plans = true, 3
	cfg.Arch.Raguel.Folder = filepath.Join(t.TempDir(), "Council")
	c := bareCore(t, cfg)
	c.ragu.room = func(context.Context, localmodel.ChatModel) error { return nil }
	repoDir := t.TempDir()
	tally := council.Tally{Days: 7, Now: council.Stretch{From: sleepNow.AddDate(0, 0, -7), To: sleepNow, Sessions: 4, Calls: 300,
		ByRepo: []council.Row{{Name: "(no repository)", N: 1}, {Name: repoDir, N: 3, USD: 12}, {Name: "/no/such/folder", N: 1}}}}
	l := council.Council{Date: "2026-12-08", Started: sleepNow, Days: 7, Name: "council-2026-12-08", Folder: cfg.Arch.Raguel.Folder, Most: 3, Plans: []council.Plan{}, Tally: &tally}
	return c, l
}

func TestALocalModelHoldsACouncilWithNoSession(t *testing.T) {
	f := &cardOllama{}
	srv := httptest.NewServer(f)
	defer srv.Close()
	c, l := localCouncilCore(t, srv.URL)
	repoDir := l.Tally.Now.ByRepo[1].Name
	if got := planFolders(*l.Tally); len(got) != 1 || got[0] != repoDir {
		t.Fatalf("the folders a plan may name: %q", got)
	}
	f.say(`{"summary":"A costly week in one repository.","plans":[{"seat":"raguel","title":"One call for a grep and its read","evidence":"300 calls","change":"a tool","saves":"100 calls a week","effort":"small","risk":"none","watch":"Tool calls","where":"` + repoDir + `","brief":"Build it."}]}`)
	if err := c.conveneLocal(l); err != nil {
		t.Fatal(err)
	}
	if !c.councilRunning() {
		t.Error("no council sits while the model drafts")
	}
	waitFor(t, "the council", func() bool { return !c.councilDrafting() })
	got, _ := c.latestCouncil(false)
	if got.Session != "" || got.By != "qwen3:4b" || got.Done.IsZero() || got.Summary != "A costly week in one repository." || len(got.Plans) != 1 || len(got.Minutes) != 2 {
		t.Fatalf("the council: %+v", got)
	}
	if p := got.Plans[0]; p.N != 1 || p.Where != repoDir || p.Said != council.Waiting || p.Then == "" {
		t.Errorf("its plan: %+v", p)
	}
	md, err := os.ReadFile(got.Minutes[1])
	if err != nil || !strings.Contains(string(md), "Nothing: qwen3:4b, a local model on this computer, held it in one call") {
		t.Errorf("the minutes: %v\n%s", err, md)
	}
	if asked := f.lastAsked(); len(asked) != 2 || !strings.Contains(asked[0].Content, "You are "+brand.Raguel) || !strings.Contains(asked[1].Content, "\n- "+repoDir+"\n") {
		t.Errorf("the model was asked: %+v", asked)
	}
	if c.councilRunning() {
		t.Error("the council still sits once it is done")
	}
	// The user answers its plans as a session's.
	if _, err := c.councilOp(0, ipc.CouncilArgs{Do: ipc.CouncilNo, Plans: []int{1}, Why: "not now"}); err != nil {
		t.Fatal(err)
	}
	if got, _ := c.latestCouncil(false); got.Plans[0].Said != council.No {
		t.Errorf("after no: %+v", got.Plans[0])
	}
	// The arch row says who held it and offers the next.
	if n := c.raguelNow(); !strings.Contains(n.status, "Last council 2026-12-08: 1 plan, 0 waiting") || len(n.actions) != 1 || !strings.Contains(n.actions[0].Ask, "no session and no tokens") {
		t.Errorf("the row: %q, %+v", n.status, n.actions)
	}
}

func TestALocalCouncilThatFailsSaysWhy(t *testing.T) {
	f := &cardOllama{reply: "I can't."}
	srv := httptest.NewServer(f)
	defer srv.Close()
	c, l := localCouncilCore(t, srv.URL)
	// While another night job has the turn, no council sits.
	release, err := sleep.Take(c.sleepDir(), "mikael", sleepNow)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.conveneLocal(l); err == nil || !strings.Contains(err.Error(), "mikael") {
		t.Errorf("a council in another job's turn: %v", err)
	}
	release()
	if _, ok := c.latestCouncil(false); ok {
		t.Fatal("a council sat in another job's turn")
	}
	if err := c.conveneLocal(l); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the council", func() bool { return !c.councilDrafting() })
	got, _ := c.latestCouncil(false)
	if got.Done.IsZero() || !strings.HasPrefix(got.Summary, "No plans this time: Qwen3:4b: it is not a JSON object") || len(got.Minutes) != 0 || f.count() != 2 || !got.Failed() {
		t.Errorf("a council whose model failed: %+v after %d chats", got, f.count())
	}
	// Through the op, a council with nothing to name brings no session.
	r, err := c.councilOp(0, ipc.CouncilArgs{Do: ipc.CouncilConvene, OK: true})
	if err != nil || r.Session != nil {
		t.Fatalf("convene: %+v, %v", r, err)
	}
	waitFor(t, "the council", func() bool { return !c.councilDrafting() })
	if got, _ := c.latestCouncil(false); !strings.Contains(got.Summary, "counts no repository") || got.Started.Equal(l.Started) || got.Failed() {
		t.Errorf("a council with no repository: %+v", got)
	}
}

func TestTheSleepReportSaysWhoSleptAndWhoHasTheTurn(t *testing.T) {
	c := bareCore(t, sleepConfig(""))
	away(c, sleepNow, time.Hour)
	night := sleepNow.Add(-30 * time.Minute)
	c.mu.Lock()
	c.tune = gabTune{Night: night, Note: "8 Dec: held as it was.\nmore"}
	c.mu.Unlock()
	c.lessons.book.Night = night
	c.lessons.book.Problem = "Nothing to learn from yet."
	if err := sleep.Save(c.sleepDir(), sleep.Record{Name: "mikael", Night: night, Started: night, Ended: night.Add(41 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	release, err := sleep.Take(c.sleepDir(), "game-architect", sleepNow)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	r := c.sleepReport(sleepNow)
	if !r.Asleep || !r.Night.Equal(night) || r.Until.Hour() != 7 || r.Away != "15m0s" || r.Idle != "1h0m0s" || r.Turn == nil || r.Turn.Name != "game-architect" {
		t.Fatalf("the report: %+v", r)
	}
	want := map[string]string{"gabriel": "held as it was.", "raphael": "Nothing to learn from yet.", "mikael": "done in 41 min"}
	for _, s := range r.Sleepers {
		if w, ok := want[s.Name]; !ok || s.Note != w || !s.Night.Equal(night) || s.Job != (s.Name == "mikael") {
			t.Errorf("sleeper %+v", s)
		}
		delete(want, s.Name)
	}
	if len(want) != 0 {
		t.Errorf("not in the report: %v", want)
	}
	// Ragu sleeps only with a local council; the arch op carries it all.
	cfg := sleepConfig("")
	cfg.Arch.Raguel.Local = true
	c.useConfig(cfg)
	if a := c.archList(); a.Sleep == nil || len(a.Sleep.Sleepers) != 4 || a.Sleep.Sleepers[2].Name != "raguel" || !a.Sleep.Sleepers[2].Night.IsZero() {
		t.Errorf("the arch op's sleep: %+v", a.Sleep)
	}
}
