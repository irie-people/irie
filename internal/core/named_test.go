package core

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/config"
	"github.com/irie-people/irie/internal/event"
	"github.com/irie-people/irie/internal/harness"
	"github.com/irie-people/irie/internal/ipc"
	"github.com/irie-people/irie/internal/localmodel"
	"github.com/irie-people/irie/internal/named"
	"github.com/irie-people/irie/internal/proc"
	"github.com/irie-people/irie/internal/sleep"
	"github.com/irie-people/irie/internal/testutil"
)

// agentHome makes a home for the named agent name (DESIGN §4.25), whose
// charge has the fields more besides its name, and says where it is.
func agentHome(t *testing.T, name, more string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	writeCharge(t, dir, fmt.Sprintf("---\nname: %s\n%s---\n\nYou are %s.\n", name, more, name))
	return dir
}

func writeCharge(t *testing.T, home, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(home, named.File), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

// wrenFields are the fields of wren's charge: a game engineer on call in
// proj, who sleeps.
func wrenFields(proj string) string {
	return "called: Wren\nicon: ⚒️\ntitle: forges the games\ndescription: Wren builds games.\nmodel: opus\ncolor: orange\nprojects: " + proj + "\nsleep: on\n"
}

// among puts x among the core's sessions.
func among(c *Core, x *session) *session {
	c.mu.Lock()
	c.sessions[x.id] = x
	c.mu.Unlock()
	return x
}

func TestANamedAgentHasAProfileAndAMarkOfItsOwn(t *testing.T) {
	home := agentHome(t, "wren", wrenFields(t.TempDir()))
	cfg := config.Default()
	cfg.Agents = map[string]config.Agent{"wren": {Home: home}}
	c := bareCore(t, cfg)
	p, ok := c.cfg().Profiles["wren"]
	if !ok || p.Agent != "wren" || p.Folder != home || p.Harness != "claude-code" {
		t.Fatalf("+wren: %+v, %v", p, ok)
	}
	if _, ok := c.rawConf.Load().Profiles["wren"]; ok {
		t.Error("the config as written has +wren")
	}
	x := among(c, &session{id: "s0000000000w1", name: "jump", profile: "wren"})
	y := among(c, &session{id: "s0000000000w2", name: "site", profile: "claude"})
	mark := func(x *session) string {
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.namedMark(x)
	}
	if mark(x) != "⚒️ Wren" || mark(y) != "" {
		t.Errorf("marks %q and %q", mark(x), mark(y))
	}
	// A change to its charge is in effect at the core's next look.
	writeCharge(t, home, "---\nname: wren\ncalled: Wren\nicon: 🔨\nsleep: off\n---\nYou are Wren.\n")
	c.namedSweep()
	if mark(x) != "🔨 Wren" {
		t.Errorf("after a change: %q", mark(x))
	}
	// One that no longer reads takes its profile away, and says why.
	writeCharge(t, home, "You are Wren.")
	c.namedSweep()
	if _, ok := c.cfg().Profiles["wren"]; ok || mark(x) != "" || c.namedNow()["wren"].Err == "" {
		t.Errorf("a charge that does not read: %v, %q, %q", ok, mark(x), c.namedNow()["wren"].Err)
	}
	// A config with none any more has none.
	c.useConfig(config.Default())
	if len(c.namedNow()) != 0 {
		t.Errorf("agents left: %v", c.namedNow())
	}
}

func TestANamedAgentIsOnCallInItsProjects(t *testing.T) {
	proj := t.TempDir()
	cfg := config.Default()
	cfg.Agents = map[string]config.Agent{"wren": {Home: agentHome(t, "wren", wrenFields(proj)), Allow: []string{"Bash(irie ctl list:*)"}}}
	c := bareCore(t, cfg)
	claude, wren := c.cfg().Profiles["claude"], c.cfg().Profiles["wren"]
	for _, tc := range []struct {
		name      string
		p         config.Profile
		x         *session
		as, model string
		n         int
	}{
		{"in its project", claude, &session{cwd: filepath.Join(proj, "src")}, "", "opus", 1},
		{"in a worktree of it", claude, &session{cwd: "/home/alice/.worktrees/x", repo: proj}, "", "opus", 1},
		{"elsewhere", claude, &session{cwd: "/home/alice/site"}, "", "", 0},
		{"as it, on the director's model", wren, &session{cwd: "/home/alice/site"}, "wren", "", 1},
	} {
		c.mu.Lock()
		got, as := c.namedFor(tc.p, tc.x)
		c.mu.Unlock()
		if len(got) != tc.n || as != tc.as {
			t.Errorf("%s: %+v, as %q", tc.name, got, as)
			continue
		}
		if tc.n == 1 && (got[0].Name != "wren" || got[0].Model != tc.model || got[0].Description != "Wren builds games." || got[0].Color != "orange" || !strings.HasPrefix(got[0].Prompt, "You are wren.")) {
			t.Errorf("%s: %+v", tc.name, got[0])
		}
	}
	if a := c.namedAllow(wren); !slices.Equal(a, []string{"Bash(irie ctl list:*)"}) {
		t.Errorf("wren's grants: %q", a)
	}
	if a := c.namedAllow(claude); a != nil {
		t.Errorf("claude's grants: %q", a)
	}
}

func TestANamedAgentHearsWhoItIsAsItStarts(t *testing.T) {
	home := agentHome(t, "wren", wrenFields(t.TempDir()))
	for p, text := range map[string]string{"memory/INDEX.md": "- Godot ticks at 60 Hz.\n", "nights/2026-12-08.md": "Kept a better adapter.\n"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(home, p)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(home, p), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cfg := config.Default()
	cfg.Agents = map[string]config.Agent{"wren": {Home: home}}
	c := bareCore(t, cfg)
	took := func(id string, a harness.Arch) {
		t.Helper()
		if err := os.MkdirAll(c.paths.Session(id), 0o700); err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(a)
		if err := os.WriteFile(filepath.Join(c.paths.Session(id), harness.ArchFile), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	start := []event.Event{{Kind: event.SessionStarted}}
	took("s0000000000w1", harness.Arch{Named: []string{"wren"}, NamedAs: "wren"})
	w := c.namedWord("s0000000000w1", start)
	for _, want := range []string{"You are ⚒️ Wren", "Your home is " + home, "Your last night (2026-12-08): Kept a better adapter.", "- Godot ticks at 60 Hz."} {
		if !strings.Contains(w, want) {
			t.Errorf("as wren, the word lacks %q:\n%s", want, w)
		}
	}
	took("s0000000000w2", harness.Arch{Named: []string{"wren", "gone"}})
	if w := c.namedWord("s0000000000w2", start); !strings.Contains(w, "On call in this folder") || !strings.Contains(w, "⚒️ Wren (forges the games)") || strings.Contains(w, "gone") {
		t.Errorf("on call: %s", w)
	}
	sub := func(agentType string) []event.Event {
		return []event.Event{{Kind: event.SubagentStarted, Data: map[string]any{"agent_type": agentType}}}
	}
	if w := c.namedWord("s0000000000w2", sub("wren")); !strings.Contains(w, "You are ⚒️ Wren") {
		t.Errorf("wren as a subagent: %s", w)
	}
	for name, w := range map[string]string{
		"another subagent": c.namedWord("s0000000000w2", sub("Explore")),
		"another event":    c.namedWord("s0000000000w2", []event.Event{{Kind: event.PromptSubmitted}}),
		"no arch file":     c.namedWord("s0000000000w3", start),
	} {
		if w != "" {
			t.Errorf("%s: %s", name, w)
		}
	}
}

func TestTheUsersWordsToANamedAgentAreKeptForItsNight(t *testing.T) {
	home := agentHome(t, "wren", wrenFields(t.TempDir()))
	cfg := config.Default()
	cfg.Agents = map[string]config.Agent{"wren": {Home: home}}
	c := bareCore(t, cfg)
	x := among(c, &session{id: "s0000000000w1", name: "jump", profile: "wren"})
	y := among(c, &session{id: "s0000000000w2", name: "site", profile: "claude"})
	c.dayWords(x.id, "Make the jump feel lighter.")
	c.dayWords(x.id, " \n")
	c.dayWords(y.id, "Not to wren.")
	c.dayWords("s0000000000zz", "To no one.")
	days, _ := filepath.Glob(filepath.Join(home, "day", "*.jsonl"))
	if len(days) != 1 {
		t.Fatalf("days %q", days)
	}
	b, err := os.ReadFile(days[0])
	if err != nil {
		t.Fatal(err)
	}
	var w named.Words
	if lines := strings.Split(strings.TrimSpace(string(b)), "\n"); len(lines) != 1 || json.Unmarshal([]byte(lines[0]), &w) != nil {
		t.Fatalf("the day: %s", b)
	}
	if w.Kind != "words" || w.Session != x.id || w.Text != "Make the jump feel lighter." || time.Since(w.At) > time.Minute {
		t.Errorf("words %+v", w)
	}
}

func TestNamedAgentsSleepInTurnOnceTheArchAgentsHave(t *testing.T) {
	srv := httptest.NewServer(&cardOllama{})
	defer srv.Close()
	cfg := sleepConfig(srv.URL)
	night := sleepNow.Add(-30 * time.Minute)
	cfg.Agents = map[string]config.Agent{
		"robin": {Home: agentHome(t, "robin", "sleep: on\n"), Night: []string{"/bin/true"}},
		"wren":  {Home: agentHome(t, "wren", "sleep: on\n"), Night: []string{"/bin/true"}},
		"lark":  {Home: agentHome(t, "lark", "sleep: off\n"), Night: []string{"/bin/true"}},
		"owl":   {Home: agentHome(t, "owl", "sleep: on\n")},
	}
	c := bareCore(t, cfg)
	var started []string
	c.nights.start = func(a named.Agent) error {
		started = append(started, a.Name)
		return nil
	}
	dir := c.sleepDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	slept := func(name string, n time.Time, exit int) {
		t.Helper()
		if err := sleep.Save(dir, sleep.Record{Name: name, Night: n, Started: n, Ended: n.Add(time.Hour), Exit: exit}); err != nil {
			t.Fatal(err)
		}
	}
	// Robin slept two nights ago; wren never has.
	slept("robin", night.Add(-48*time.Hour), 0)
	look := func(at time.Time) []string {
		t.Helper()
		away(c, at, time.Hour)
		started = nil
		c.namedNights(at)
		return started
	}
	// Not by day, nor while Raffi has yet to sleep.
	if s := look(sleepNow.Add(12 * time.Hour)); len(s) != 0 {
		t.Errorf("by day: %v", s)
	}
	if s := look(sleepNow); len(s) != 0 {
		t.Errorf("before Raffi slept: %v", s)
	}
	c.lessons.mu.Lock()
	c.lessons.book.Night = night
	c.lessons.mu.Unlock()
	// Then the one whose last night is oldest, one at a time.
	if s := look(sleepNow); !slices.Equal(s, []string{"wren"}) {
		t.Fatalf("first: %v", s)
	}
	release, err := sleep.Take(dir, "wren", sleepNow)
	if err != nil {
		t.Fatal(err)
	}
	if s := look(sleepNow.Add(time.Minute)); len(s) != 0 {
		t.Errorf("while wren has the turn: %v", s)
	}
	release()
	slept("wren", night, 0)
	if s := look(sleepNow.Add(2 * time.Minute)); !slices.Equal(s, []string{"robin"}) {
		t.Errorf("second: %v", s)
	}
	// A night that said not yet is tried again, after half an hour.
	slept("robin", night, sleep.NotYet)
	if s := look(sleepNow.Add(3 * time.Minute)); len(s) != 0 {
		t.Errorf("robin at once: %v", s)
	}
	if s := look(sleepNow.Add(33 * time.Minute)); !slices.Equal(s, []string{"robin"}) {
		t.Errorf("robin again: %v", s)
	}
	slept("robin", night, 0)
	if s := look(sleepNow.Add(70 * time.Minute)); len(s) != 0 {
		t.Errorf("once each has slept: %v", s)
	}
	// A card of its at work holds its night back, and the next goes first.
	next := night.Add(24 * time.Hour)
	x := among(c, &session{id: "s0000000000w1", name: "jump", profile: "wren"})
	x.track.activity = working
	c.lessons.mu.Lock()
	c.lessons.book.Night = next
	c.lessons.mu.Unlock()
	if s := look(sleepNow.Add(24 * time.Hour)); !slices.Equal(s, []string{"robin"}) {
		t.Errorf("with wren at work: %v", s)
	}
	if why := c.bedtime("wren", sleepNow); why != "jump: it is working" {
		t.Errorf("bedtime: %q", why)
	}
	// One that cannot start leaves the turn to the next.
	c.nights.tried = nil
	x.dead = true
	slept("wren", night.Add(-24*time.Hour), 0)
	c.nights.start = func(a named.Agent) error {
		started = append(started, a.Name)
		if a.Name == "wren" {
			return fmt.Errorf("no night tool")
		}
		return nil
	}
	if s := look(sleepNow.Add(25 * time.Hour)); !slices.Equal(s, []string{"wren", "robin"}) {
		t.Errorf("after a failed start: %v", s)
	}
}

func TestACardAtWorkStopsHoldingBackTheNightsAfterItsOwn(t *testing.T) {
	srv := httptest.NewServer(&cardOllama{})
	defer srv.Close()
	cfg := sleepConfig(srv.URL)
	night := sleepNow.Add(-30 * time.Minute)
	cfg.Agents = map[string]config.Agent{
		"wren":  {Home: agentHome(t, "wren", "sleep: on\n"), Night: []string{"/bin/true"}, NightOrder: 1},
		"robin": {Home: agentHome(t, "robin", "sleep: on\n"), Night: []string{"/bin/true"}, NightOrder: 2},
		"owl":   {Home: agentHome(t, "owl", "sleep: on\n"), Night: []string{"/bin/true"}, NightOrder: 3},
	}
	c := bareCore(t, cfg)
	var started []string
	c.nights.start = func(a named.Agent) error {
		started = append(started, a.Name)
		return nil
	}
	dir := c.sleepDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	slept := func(name string, n time.Time) {
		t.Helper()
		if err := sleep.Save(dir, sleep.Record{Name: name, Night: n, Started: n, Ended: n.Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	// Raffi has slept, so the named agents' nights may begin.
	c.lessons.mu.Lock()
	c.lessons.book.Night = night
	c.lessons.mu.Unlock()
	look := func(at time.Time) []string {
		t.Helper()
		away(c, at, time.Hour)
		started = nil
		c.namedNights(at)
		return started
	}
	due := func(at time.Time, name string) bool {
		t.Helper()
		away(c, at, time.Hour)
		return sleeperNamed(t, c.sleepReport(at), name).Due
	}
	// A card of wren's is at work, and wren is first in the user's order,
	// so the nights after it wait for it: the order comes first.
	x := among(c, &session{id: "s0000000000w1", name: "jump", profile: "wren"})
	x.track.activity = working
	if s := look(sleepNow); len(s) != 0 {
		t.Fatalf("with wren's card at work: %v", s)
	}
	if s := look(sleepNow.Add(nightHold - time.Minute)); len(s) != 0 {
		t.Fatalf("a minute before nightHold: %v", s)
	}
	if due(sleepNow.Add(nightHold-time.Minute), "robin") {
		t.Error("robin was due while wren's card had held it back under nightHold")
	}
	// A card can work for hours: once it has held them nightHold, they go
	// on, in their own order, rather than lose the night (10 Dec 2026).
	if !due(sleepNow.Add(nightHold+time.Minute), "robin") {
		t.Error("robin was not due once wren's card had held it back nightHold")
	}
	if s := look(sleepNow.Add(nightHold + time.Minute)); !slices.Equal(s, []string{"robin"}) {
		t.Fatalf("after nightHold: %v", s)
	}
	slept("robin", night)
	if s := look(sleepNow.Add(nightHold + 2*time.Minute)); !slices.Equal(s, []string{"owl"}) {
		t.Fatalf("after robin: %v", s)
	}
	slept("owl", night)
	// Wren's own night waits for its card however long it takes, and
	// begins the moment the card is done.
	if s := look(sleepNow.Add(nightHold + 3*time.Minute)); len(s) != 0 {
		t.Fatalf("while wren's card is still at work: %v", s)
	}
	x.dead = true
	if s := look(sleepNow.Add(nightHold + 4*time.Minute)); !slices.Equal(s, []string{"wren"}) {
		t.Fatalf("once wren's card is done: %v", s)
	}
}

func TestTheNightsGoInTheUsersOrderNamedAndArchAgentsAlike(t *testing.T) {
	f := &cardOllama{reply: `{"lessons":[{"lesson":"Read a file before you edit it.","kinds":[1]}]}`}
	srv := httptest.NewServer(f)
	defer srv.Close()
	t.Setenv(brand.Env("GABRIEL"), "")
	cfg := sleepConfig(srv.URL)
	cfg.Arch.Gabriel.NightOrder = 4
	night := sleepNow.Add(-30 * time.Minute)
	cfg.Agents = map[string]config.Agent{
		"wren":  {Home: agentHome(t, "wren", "sleep: on\n"), Night: []string{"/bin/true"}, NightOrder: 1},
		"robin": {Home: agentHome(t, "robin", "sleep: on\n"), Night: []string{"/bin/true"}, NightOrder: 2},
		"owl":   {Home: agentHome(t, "owl", "sleep: on\n"), Night: []string{"/bin/true"}, NightOrder: 3},
		"finch": {Home: agentHome(t, "finch", "sleep: on\n"), Night: []string{"/bin/true"}},
	}
	c := bareCore(t, cfg)
	c.lessons.room = func(context.Context, localmodel.ChatModel) error { return nil }
	failTwice(t, c)
	var started []string
	c.nights.start = func(a named.Agent) error {
		started = append(started, a.Name)
		return nil
	}
	dir := c.sleepDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	slept := func(name string, n time.Time, exit int) {
		t.Helper()
		if err := sleep.Save(dir, sleep.Record{Name: name, Night: n, Started: n, Ended: n.Add(time.Hour), Exit: exit}); err != nil {
			t.Fatal(err)
		}
	}
	look := func(at time.Time) []string {
		t.Helper()
		away(c, at, time.Hour)
		started = nil
		c.namedNights(at)
		return started
	}
	tuned := func(n time.Time) {
		c.mu.Lock()
		c.tune.Night = n
		c.mu.Unlock()
	}
	drafted := func(n time.Time) {
		c.lessons.mu.Lock()
		c.lessons.book.Night = n
		c.lessons.mu.Unlock()
	}
	gabriel := proc.CanBackground // he holds nights back only where he tunes
	// The user's order: wren, robin, owl and Gabriel, though wren's last
	// night is the newest; then Raffi, an arch agent with none; then finch.
	slept("wren", night.Add(-24*time.Hour), 0)
	slept("robin", night.Add(-48*time.Hour), 0)
	away(c, sleepNow, time.Hour)
	r := c.sleepReport(sleepNow)
	if !slices.Equal(r.Order, []string{"wren", "robin", "owl", "gabriel"}) || !sleeperNamed(t, r, "raphael").Due || !sleeperNamed(t, r, "wren").Due || !sleeperNamed(t, r, "owl").Due || sleeperNamed(t, r, "gabriel").Due != gabriel {
		t.Fatalf("the report: order %v, %+v", r.Order, r.Sleepers)
	}
	if c.nightAhead("raphael", true, sleepNow) == "" || !c.tuneWaits(sleepNow) {
		t.Fatal("Raffi or Gabriel would sleep before wren")
	}
	c.lessonsNight(sleepNow)
	if c.lessonsDrafting() || f.count() != 0 {
		t.Fatal("Raffi drafted before wren slept")
	}
	for i, want := range []string{"wren", "robin", "owl"} {
		if s := look(sleepNow.Add(time.Duration(i) * time.Minute)); !slices.Equal(s, []string{want}) {
			t.Fatalf("turn %d: %v, not %s", i+1, s, want)
		}
		slept(want, night, 0)
	}
	// Then Gabriel, while Raffi and finch wait for him.
	at := sleepNow.Add(3 * time.Minute)
	if c.tuneWaits(at) {
		t.Fatal("Gabriel waits once the nights before his are spent")
	}
	if gabriel {
		if s := look(at); len(s) != 0 {
			t.Fatalf("before Gabriel tuned: %v", s)
		}
		if ahead := c.nightAhead("raphael", true, at); ahead != "gabriel" {
			t.Fatalf("Raffi waits for %q, not Gabriel", ahead)
		}
		tuned(night)
	}
	// Then Raffi, then finch.
	away(c, at, time.Hour)
	c.lessonsNight(at)
	waitFor(t, "Raffi's draft", func() bool { return !c.lessonsDrafting() })
	if f.count() == 0 {
		t.Fatal("Raffi did not draft once Gabriel had tuned")
	}
	if s := look(at.Add(time.Minute)); !slices.Equal(s, []string{"finch"}) {
		t.Fatalf("last: %v", s)
	}
	slept("finch", night, 0)
	// The next night, while a card of wren's is at work, robin and owl
	// wait for it, and Gabriel and Raffi do not.
	next, night1 := sleepNow.Add(24*time.Hour), night.Add(24*time.Hour)
	x := among(c, &session{id: "s0000000000w1", name: "jump", profile: "wren"})
	x.track.activity = working
	if s := look(next); len(s) != 0 {
		t.Fatalf("with wren at work: %v", s)
	}
	if c.tuneWaits(next) {
		t.Error("Gabriel waits for wren while its card is at work")
	}
	tuned(night1)
	if ahead := c.nightAhead("raphael", true, next); ahead != "" {
		t.Errorf("Raffi waits for %s while wren's card is at work", ahead)
	}
	drafted(night1)
	// Wren sleeps the moment its card is done.
	x.dead = true
	if s := look(next.Add(time.Minute)); !slices.Equal(s, []string{"wren"}) {
		t.Fatalf("once its card is done: %v", s)
	}
	// A night stopped as the user came back holds the others back for half
	// an hour, and sleeps again; so does one that said not yet.
	if err := sleep.Save(dir, sleep.Record{Name: "wren", Night: night1, Started: next.Add(time.Minute), Ended: next.Add(10 * time.Minute), Exit: -1, Stopped: "you came back to the computer", Back: true}); err != nil {
		t.Fatal(err)
	}
	if s := look(next.Add(12 * time.Minute)); len(s) != 0 {
		t.Fatalf("after wren stopped as the user came back: %v", s)
	}
	if s := look(next.Add(31 * time.Minute)); !slices.Equal(s, []string{"wren"}) {
		t.Fatalf("wren after it stopped: %v", s)
	}
	slept("wren", night1, sleep.NotYet)
	if s := look(next.Add(32 * time.Minute)); len(s) != 0 {
		t.Fatalf("after wren's not yet: %v", s)
	}
	if s := look(next.Add(61 * time.Minute)); !slices.Equal(s, []string{"wren"}) {
		t.Fatalf("wren after its not yet: %v", s)
	}
	// A night that failed counts as its turn, and so does one that could
	// not start.
	slept("wren", night1, 1)
	if s := look(next.Add(62 * time.Minute)); !slices.Equal(s, []string{"robin"}) {
		t.Fatalf("after wren's night failed: %v", s)
	}
	tuned(night.Add(48 * time.Hour))
	drafted(night.Add(48 * time.Hour))
	c.nights.start = func(a named.Agent) error {
		started = append(started, a.Name)
		if a.Name == "wren" {
			return fmt.Errorf("no night tool")
		}
		return nil
	}
	if s := look(sleepNow.Add(48 * time.Hour)); !slices.Equal(s, []string{"wren", "robin"}) {
		t.Errorf("after a start that failed: %v", s)
	}
}

// A card waiting on the owner never holds its agent's night back, nor the
// nights after it in the user's order (the owner's call, 2026-12-12). From
// the 9th to the 12th of December one card waiting on the owner held the
// orchestrator's night, and the game and chain agents queued behind it, and
// three nights went missed. A card at work still holds its night back.
func TestACardWaitingOnTheOwnerNeverHoldsItsNight(t *testing.T) {
	srv := httptest.NewServer(&cardOllama{})
	defer srv.Close()
	cfg := sleepConfig(srv.URL)
	// No arch agent to sleep before the named ones, so the nights turn on
	// the named agents alone.
	cfg.Arch.Gabriel.On, cfg.Arch.Raphael.On, cfg.Arch.Raguel.On = false, false, false
	night := sleepNow.Add(-30 * time.Minute)
	cfg.Agents = map[string]config.Agent{
		"wren":  {Home: agentHome(t, "wren", "sleep: on\n"), Night: []string{"/bin/true"}, NightOrder: 1},
		"robin": {Home: agentHome(t, "robin", "sleep: on\n"), Night: []string{"/bin/true"}, NightOrder: 2},
	}
	c := bareCore(t, cfg)
	var started []string
	c.nights.start = func(a named.Agent) error {
		started = append(started, a.Name)
		return nil
	}
	dir := c.sleepDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	// Wren's card waits on the user for an answer; robin has none.
	x := among(c, &session{id: "s0000000000w1", name: "ask", profile: "wren"})
	x.track.needs = map[string]event.Event{event.Main: {Kind: event.TurnFailed}}

	away(c, sleepNow, time.Hour)
	// Wren's night is not held by a card that only waits on the user.
	if why := c.bedtime("wren", sleepNow); why != "" {
		t.Errorf("bedtime held by a card waiting on the user: %q", why)
	}
	c.namedNights(sleepNow)
	if !slices.Equal(started, []string{"wren"}) {
		t.Fatalf("wren's night while its card waits on the user: %v", started)
	}
	// With wren spent, robin sleeps too: the waiting card held neither.
	if err := sleep.Save(dir, sleep.Record{Name: "wren", Night: night, Started: night, Ended: night.Add(time.Hour), Exit: 0}); err != nil {
		t.Fatal(err)
	}
	started = nil
	away(c, sleepNow.Add(time.Minute), time.Hour)
	c.namedNights(sleepNow.Add(time.Minute))
	if !slices.Equal(started, []string{"robin"}) {
		t.Errorf("robin's night after wren: %v", started)
	}
	// A card at work still holds its night back.
	y := among(c, &session{id: "s0000000000w2", name: "busy", profile: "robin"})
	y.track.activity = working
	if why := c.bedtime("robin", sleepNow); why == "" {
		t.Error("a card at work no longer holds its night back")
	}
}

func TestAMorningWakesTheCardsThatRestedThroughTheNightAfresh(t *testing.T) {
	home := agentHome(t, "wren", wrenFields(t.TempDir()))
	cfg := sleepConfig("")
	cfg.Agents = map[string]config.Agent{"wren": {Home: home, Night: []string{"/bin/true"}}}
	c := bareCore(t, cfg)
	dir := c.sleepDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	night := sleepNow.Add(-30 * time.Minute)
	ended := sleepNow.Add(time.Hour)
	rested := func(id, profile string, at time.Time, conversation string) *session {
		t.Helper()
		x := &session{id: id, name: id, profile: profile, harness: "claude-code", vendorID: conversation, cwd: home}
		x.track.rest = &event.Event{Kind: event.RestOn, TS: at.UTC().Format(time.RFC3339Nano)}
		if err := os.MkdirAll(c.paths.Session(id), 0o700); err != nil {
			t.Fatal(err)
		}
		return among(c, x)
	}
	const before, since = "11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222"
	x := rested("s0000000000m1", "wren", night.Add(-time.Hour), before)
	y := rested("s0000000000m2", "wren", ended.Add(time.Minute), since)
	z := rested("s0000000000m3", "claude", night.Add(-time.Hour), before)
	marked := func(x *session) string {
		b, _ := os.ReadFile(filepath.Join(c.paths.Session(x.id), freshName))
		return strings.TrimSpace(string(b))
	}
	morning := func() {
		c.namedMorning(c.namedNow()["wren"], dir)
	}
	morning()
	if err := sleep.Save(dir, sleep.Record{Name: "wren", Night: night, Started: sleepNow, Ended: ended, Exit: 1}); err != nil {
		t.Fatal(err)
	}
	morning()
	if marked(x) != "" {
		t.Fatalf("marked with no night, or one that failed: %q", marked(x))
	}
	if err := sleep.Save(dir, sleep.Record{Name: "wren", Night: night, Started: sleepNow, Ended: ended}); err != nil {
		t.Fatal(err)
	}
	morning()
	if marked(x) != before || marked(y) != "" || marked(z) != "" {
		t.Errorf("marks %q, %q, %q", marked(x), marked(y), marked(z))
	}
	// Each night marks once, though the core looks again.
	os.Remove(filepath.Join(c.paths.Session(x.id), freshName))
	morning()
	if marked(x) != "" {
		t.Error("marked twice for one night")
	}
	// It wakes into a new conversation until the new one is written to.
	os.WriteFile(filepath.Join(c.paths.Session(x.id), freshName), []byte(before+"\n"), 0o600)
	claudeDir := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", claudeDir)
	fresh := func(x *session, conversation string) bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		r := c.reopenable(x)
		r.VendorID = conversation
		return c.wakesFresh(x, r)
	}
	const woke = "33333333-3333-4333-8333-333333333333"
	if !fresh(x, before) || !fresh(x, woke) || !fresh(x, "") {
		t.Error("not fresh after its night")
	}
	transcript := filepath.Join(claudeDir, "projects", notAlphanumeric.ReplaceAllString(home, "-"), woke+".jsonl")
	if err := os.MkdirAll(filepath.Dir(transcript), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(transcript, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if fresh(x, woke) || fresh(y, since) {
		t.Error("fresh again once its new conversation went on, or with no mark")
	}
}

func TestASessionRunsAsANamedAgentAndWakesAfreshAfterItsNight(t *testing.T) {
	home := agentHome(t, "wren", wrenFields(t.TempDir())+"director: fake\n")
	a := restConfig()
	a.extra = fmt.Sprintf("[agents.wren]\nhome = %q\n", home)
	c := setupWith(t, a)
	var r ipc.SpawnResult
	if err := c.call(ipc.OpSpawn, ipc.SpawnArgs{Task: "prompt,stop", Profile: "wren"}, &r); err != nil {
		t.Fatal(err)
	}
	id := r.Session.ID
	c.waitState(id, ipc.StateDone)
	c.show(id, false)
	s := c.waitState(id, ipc.StateIdle)
	if s.As != "⚒️ Wren" || filepath.Base(s.Cwd) != "wren" {
		t.Errorf("the card: as %q, in %s", s.As, s.Cwd)
	}
	first := c.runs(id)
	if len(first) != 1 {
		t.Fatalf("runs %+v", first)
	}
	if i := slices.Index(first[0].argv, "--agent"); i < 0 || first[0].argv[i+1] != "wren" || !slices.Contains(first[0].argv, "--agents") {
		t.Errorf("argv %q", first[0].argv)
	}
	if names, _ := c.agentLog(id)[0]["env_names"].([]any); !slices.Contains(names, any(brand.Env("AGENT"))) {
		t.Errorf("its env lacks %s: %v", brand.Env("AGENT"), names)
	}
	turns := func() (n int) {
		for _, e := range c.events(id) {
			if e.Kind == event.TurnEnded {
				n++
			}
		}
		return n
	}
	say := func(text, from string) {
		t.Helper()
		n := turns()
		if err := c.call(ipc.OpSend, ipc.SendArgs{Session: id, Text: text, From: from}, nil); err != nil {
			t.Fatal(err)
		}
		testutil.Eventually(t, 15*time.Second, "the turn never ended", func() bool { return turns() > n })
	}
	// The user's words go to its day; another agent's do not.
	say("Make the jump feel lighter.", "")
	say("The build is green.", "s0000000000zz")
	if _, err := c.rest(ipc.RestArgs{Session: id}); err != nil {
		t.Fatal(err)
	}
	c.waitState(id, ipc.StateResting)
	testutil.Eventually(t, 10*time.Second, "the resting pane is not dead", func() bool { return c.paneDead(s.Pane) })
	// Its night ended well: the morning marks the card, and a word wakes
	// it into a new conversation.
	if err := os.WriteFile(filepath.Join(c.paths.Session(id), freshName), []byte(first[0].sessionID+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	say("Good morning.", "")
	runs := c.runs(id)
	if len(runs) != 2 || slices.Contains(runs[1].argv, "--resume") || runs[1].sessionID == first[0].sessionID || runs[1].argv[len(runs[1].argv)-1] == "prompt,stop" {
		t.Errorf("the wake: %+v", runs)
	}
	fresh := false
	for _, e := range c.events(id) {
		fresh = fresh || e.Kind == event.RestOff && e.Data["fresh"] == true
	}
	if !fresh {
		t.Error("the wake's rest.off does not say fresh")
	}
	days, _ := filepath.Glob(filepath.Join(home, "day", "*.jsonl"))
	var said []string
	for _, d := range days {
		b, _ := os.ReadFile(d)
		for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			var w named.Words
			if json.Unmarshal([]byte(l), &w) == nil && w.Session == id {
				said = append(said, w.Text)
			}
		}
	}
	if want := []string{"prompt,stop", "Make the jump feel lighter.", "Good morning."}; !slices.Equal(said, want) {
		t.Errorf("its day: %q, want %q", said, want)
	}
}
