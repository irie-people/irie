package core

import (
	"context"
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
	r := c.lessonsReport()
	b := bookOf(t, r)
	if f.count() != 1 || len(b.Waiting()) != 1 || !b.Night.Equal(sleepNow.Add(-30*time.Minute)) || b.By != "qwen3:4b" {
		t.Fatalf("the night's draft: %d chats, %+v", f.count(), b)
	}
	if _, held := sleep.Holder(c.sleepDir()); held {
		t.Error("the turn is held after the draft")
	}
	// Not twice a night, and not while his lessons wait for the user.
	away(c, sleepNow.Add(time.Hour), time.Hour)
	night(sleepNow.Add(time.Hour))
	away(c, sleepNow.Add(24*time.Hour), time.Hour)
	night(sleepNow.Add(24 * time.Hour))
	if f.count() != 1 {
		t.Fatalf("drafted again: %d chats", f.count())
	}
	// Once the user said no, the next night drafts, told what they turned
	// down.
	if _, err := c.lessonsOp(0, ipc.LessonsArgs{Do: ipc.LessonsNo, Lessons: []int{1}}); err != nil {
		t.Fatal(err)
	}
	f.say(`{"lessons":[{"lesson":"Read the file first, then edit it.","kinds":[1]}]}`)
	night(sleepNow.Add(24 * time.Hour))
	asked := f.lastAsked()
	if f.count() != 2 || len(asked) < 2 || !strings.Contains(asked[1].Content, "Lessons the user turned down:\n- Read a file before you edit it.") {
		t.Errorf("the second night: %d chats, asked %+v", f.count(), asked)
	}
	// While another night job has the turn, he waits.
	c.lessonsOp(0, ipc.LessonsArgs{Do: ipc.LessonsNo, Lessons: []int{1}})
	release, err := sleep.Take(c.sleepDir(), "mikael", sleepNow)
	if err != nil {
		t.Fatal(err)
	}
	away(c, sleepNow.Add(48*time.Hour), time.Hour)
	night(sleepNow.Add(48 * time.Hour))
	release()
	if f.count() != 2 {
		t.Errorf("drafted in another job's turn: %d chats", f.count())
	}
	// arch.raphael.lessons false keeps him from drafting by himself.
	cfg := sleepConfig(srv.URL)
	cfg.Arch.Raphael.Lessons = false
	c.useConfig(cfg)
	night(sleepNow.Add(48 * time.Hour))
	if f.count() != 2 {
		t.Errorf("drafted with arch.raphael.lessons off: %d chats", f.count())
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
	if got.Done.IsZero() || !strings.HasPrefix(got.Summary, "No plans this time: Qwen3:4b: it is not a JSON object") || len(got.Minutes) != 0 || f.count() != 2 {
		t.Errorf("a council whose model failed: %+v after %d chats", got, f.count())
	}
	// Through the op, a council with nothing to name brings no session.
	r, err := c.councilOp(0, ipc.CouncilArgs{Do: ipc.CouncilConvene, OK: true})
	if err != nil || r.Session != nil {
		t.Fatalf("convene: %+v, %v", r, err)
	}
	waitFor(t, "the council", func() bool { return !c.councilDrafting() })
	if got, _ := c.latestCouncil(false); !strings.Contains(got.Summary, "counts no repository") || got.Started.Equal(l.Started) {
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
	want := map[string]string{"gabriel": "8 Dec: held as it was.", "raphael": "Nothing to learn from yet.", "mikael": "done in 41 min"}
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
