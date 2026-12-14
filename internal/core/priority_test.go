package core

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/config"
	"github.com/irie-people/irie/internal/event"
	"github.com/irie-people/irie/internal/ipc"
	"github.com/irie-people/irie/internal/proc"
	"github.com/irie-people/irie/internal/team"
	"github.com/irie-people/irie/internal/testutil"
)

// The others step back for the promoted only while those work: in a turn,
// while helpers work on after one, or while their trees work the machine,
// as the work a turn left in the background does. On 2026-12-04 thirteen
// sessions promoted three days before, each done, idle or waiting on the
// user, still kept every other session's tools in the background.
func TestThePromotedPushBackOnlyWhileTheyWork(t *testing.T) {
	now := time.Now()
	over := track{priority: 1, activity: done}
	for _, tc := range []struct {
		name string
		up   session // the promoted session
		sub  session // the subtask it delegated
		want bool
	}{
		{"in a turn", session{track: track{priority: 1, activity: working}}, session{track: track{activity: done}}, true},
		{"one Irie has no events for, taken to be at work", session{track: track{priority: 1}}, session{track: track{activity: done}}, true},
		{"starting", session{track: track{priority: 1, requested: now}}, session{track: track{activity: done}}, true},
		{"done", session{track: over}, session{track: track{activity: done}}, false},
		{"done and looked at", session{track: track{priority: 1, activity: done, viewed: true}}, session{track: track{activity: done}}, false},
		{"done, its helper at work", session{track: track{priority: 1, activity: done, subs: map[string]event.Event{"a1": {}}}}, session{track: track{activity: done}}, true},
		{"done, a teammate at work", session{track: over, team: []team.Teammate{{Working: true}}}, session{track: track{activity: done}}, true},
		{"done, its subtask in a turn", session{track: over}, session{track: track{activity: working}}, true},
		{"waiting on the user", session{track: track{priority: 1, activity: working, needs: map[string]event.Event{event.Main: {}}}}, session{track: track{activity: done}}, false},
		{"stalled", session{track: track{priority: 1, activity: working, stalled: &event.Event{}}}, session{track: track{activity: done}}, false},
		{"done, with a server left running light", session{track: track{priority: 1, activity: done, waiting: 1}, cpu: 3}, session{track: track{activity: done}}, false},
		{"done, with work left in the background that runs", session{track: track{priority: 1, activity: done, waiting: 1}, cpu: 180}, session{track: track{activity: done}}, true},
		{"waiting on the user, its bench running on", session{track: track{priority: 1, activity: done, needs: map[string]event.Event{event.Main: {}}}, cpu: 400}, session{track: track{activity: done}}, true},
		{"done, heavy with its subtask between them", session{track: over, cpu: 30}, session{track: track{activity: done}, cpu: 30}, true},
		{"frozen at work", session{track: track{priority: 1, activity: working, frozen: &event.Event{}}, cpu: 300}, session{track: track{activity: done}}, false},
		{"resting", session{track: track{priority: 1, activity: done, rest: &event.Event{}}, dead: true}, session{track: track{activity: done}}, false},
	} {
		up, sub := tc.up, tc.sub
		up.id, sub.id, sub.out = "s-up", "s-sub", &outcome{parent: "s-up"}
		c := &Core{sessions: map[string]*session{"s-up": &up, "s-sub": &sub}}
		c.useConfig(config.Default())
		if got := c.promotedWork(map[string]bool{"s-up": true, "s-sub": true}, now); got != tc.want || c.push.on != tc.want {
			t.Errorf("%s: the others step back %v (kept %v), want %v", tc.name, got, c.push.on, tc.want)
		}
	}

	// Work left in the background that runs light for a moment still
	// counts, so the others do not flap; light for long enough, it is over.
	up := session{id: "s-up", track: track{priority: 1, activity: done, waiting: 1}, cpu: 180}
	c := &Core{sessions: map[string]*session{"s-up": &up}}
	c.useConfig(config.Default())
	raised := map[string]bool{"s-up": true}
	if !c.promotedWork(raised, now) {
		t.Fatal("work left in the background that runs pushes no one back")
	}
	up.cpu = 1
	if !c.promotedWork(raised, now.Add(5*time.Second)) || !c.promotedWork(raised, now.Add(gabrielCalm)) {
		t.Error("light for a moment, the others came back at once")
	}
	if c.promotedWork(raised, now.Add(5*time.Second+gabrielCalm)) {
		t.Error("light for long enough, the others still step back")
	}
	// No one promoted: nothing is kept for the next one.
	up.cpu = 180
	c.promotedWork(raised, now.Add(time.Minute))
	if c.promotedWork(nil, now.Add(time.Minute)) || c.push != (pushState{}) {
		t.Errorf("no one promoted: %+v", c.push)
	}
}

// Gabriel's row in the apps says when the user's own boosts hold the rest
// back, which is no holding back of his: "nothing is held back" once stood
// there alone while every other session's tools ran in the background.
func TestGabrielsRowSaysWhenTheBoostedHoldTheRestBack(t *testing.T) {
	const says = "A boosted session is at work, so the others step back for it."
	// With room to spare where he can hold back, and switched off, as he
	// is where he cannot.
	for _, off := range []bool{false, true} {
		if off {
			t.Setenv(brand.Env("GABRIEL"), "off")
		}
		c := &Core{sessions: map[string]*session{}}
		c.useConfig(config.Default())
		if n := c.gabrielNow(); !strings.Contains(n.status, "nothing is held back") || strings.Contains(n.status, says) {
			t.Errorf("off %v, no boost at work: %q", off, n.status)
		}
		c.push.on = true
		if n := c.gabrielNow(); !strings.Contains(n.status, brand.He+" holds nothing back") || !strings.Contains(n.status, says) || strings.Contains(n.status, "nothing is held back") {
			t.Errorf("off %v, a boost at work: %q", off, n.status)
		}
	}
}

// over waits until a session's turn is over, done or, once looked at,
// idle.
func (c *coreEnv) over(id string) {
	c.t.Helper()
	testutil.Eventually(c.t, 15*time.Second, "the turn of "+id+" never ended", func() bool {
		s, ok := c.row(id)
		return ok && (s.State == ipc.StateDone || s.State == ipc.StateIdle)
	})
}

// A boost holds the others back only while its session works: one that is
// done pushes no one back, a turn puts their tools in the background at
// the core's next tick, and the turn's end takes them out.
func TestABoostHoldsTheOthersBackOnlyWhileItsSessionWorks(t *testing.T) {
	// The turns typed to an agent: the first never stops, the second stops
	// at once. No tree here counts as working the machine, so that only
	// the turns decide.
	c := setupWith(t, agentConfig{env: map[string]string{"IRIE_FAKE_TURNS": "sleep:1ms,stop"}, extra: "[arch.gabriel]\nheavy = 1000000\n"})
	alpha := c.spawnArgs(ipc.SpawnArgs{Task: "prompt,kids", Name: "alpha"})
	agent := c.kids(alpha)
	gamma := c.spawnArgs(ipc.SpawnArgs{Task: "prompt,stop", Name: "gamma"})
	c.over(gamma.ID)
	if err := c.call(ipc.OpPriority, ipc.PriorityArgs{Session: gamma.ID, Level: 1}, nil); err != nil {
		t.Fatal(err)
	}
	if !proc.CanBackground {
		t.Skip("no background state here")
	}
	if pri(t, os.Getpid()) == "4" {
		t.Skip("the test runs in the background, as a session's processes do while another is boosted")
	}
	// Done: the call returns once it has taken effect, and no one stepped
	// back; nor at the ticks that follow.
	for range 3 {
		if agentBack, back, _ := c.backState(alpha, agent); agentBack || len(back) > 0 {
			t.Fatalf("a boosted session that is done put %v in the background (the agent: %v)", back, agentBack)
		}
		time.Sleep(700 * time.Millisecond)
	}
	if err := c.call(ipc.OpSend, ipc.SendArgs{Session: gamma.ID, Text: "go on"}, nil); err != nil {
		t.Fatal(err)
	}
	c.waitState(gamma.ID, ipc.StateWorking)
	testutil.Eventually(t, 15*time.Second, "the others' tools never stepped back for the boosted session's turn", func() bool {
		agentBack, back, up := c.backState(alpha, agent)
		return !agentBack && len(back) > 0 && len(up) == 0
	})
	skipIfDemoted(t)
	if err := c.call(ipc.OpSend, ipc.SendArgs{Session: gamma.ID, Text: "that will do"}, nil); err != nil {
		t.Fatal(err)
	}
	c.over(gamma.ID)
	testutil.Eventually(t, 15*time.Second, "the others' tools stayed in the background after the boosted session's turn", func() bool {
		agentBack, back, _ := c.backState(alpha, agent)
		return !agentBack && len(back) == 0
	})
	if s, _ := c.row(gamma.ID); s.Priority != 1 {
		t.Errorf("the end of its turn ended the boost: level %d", s.Priority)
	}
}

// The look at what a tree let go, over real processes in a made-up table.
// One of launchd's that is new since the look before comes out, with what
// it runs, when it is in a group Irie put in the background or its
// environment names this core and a session. One looked at before, one in
// a session's tree, one Gabriel slowed himself, a stranger and another
// core's daemon stay as they are.
func TestTheLookAtWhatATreeLetGo(t *testing.T) {
	if !proc.CanBackground {
		t.Skip("no background state here")
	}
	skipIfDemoted(t)
	c := &Core{}
	c.paths.Runtime = t.TempDir()
	us := c.paths.Socket()
	// A sleep in the background, as what a tool there starts is.
	back := func() int {
		cmd, _ := sleeper(t)
		if err := proc.SetBackground(cmd.Process.Pid, true); err != nil {
			t.Fatal(err)
		}
		return cmd.Process.Pid
	}
	// The fake agent as a daemon in a session of its own, there too: its
	// environment names the core at socket, and macOS shows it.
	fake := testutil.BuildFakeAgent(t)
	daemon := func(socket string) int {
		dir := t.TempDir()
		cmd := exec.Command(fake)
		cmd.Env = append(os.Environ(), "IRIE_FAKE_DAEMON="+dir, brand.Env("SOCKET")+"="+socket, brand.Env("SESSION")+"=s1")
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			cmd.Process.Kill()
			cmd.Wait()
		})
		strayFile(t, dir, "daemon")
		if err := proc.SetBackground(cmd.Process.Pid, true); err != nil {
			t.Fatal(err)
		}
		return cmd.Process.Pid
	}
	job, kid, old, inTree, slowed, stranger := back(), back(), back(), back(), back(), back()
	ours, theirs := daemon(us), daemon(filepath.Join(t.TempDir(), "core.sock"))
	all := map[string]int{"job": job, "kid": kid, "old": old, "in a tree": inTree, "slowed": slowed, "stranger": stranger, "ours": ours, "theirs": theirs}
	testutil.Eventually(t, 10*time.Second, "not all went into the background", func() bool {
		for _, pid := range all {
			if pri(t, pid) != "4" {
				return false
			}
		}
		return true
	})
	if !startedHere(ours, us) || startedHere(theirs, us) || startedHere(stranger, us) || startedHere(ours, "") {
		t.Errorf("started here: ours %v, theirs %v, a sleep %v, with no socket %v", startedHere(ours, us), startedHere(theirs, us), startedHere(stranger, us), startedHere(ours, ""))
	}

	const before, since = 50, 200
	table := proc.NewTable([]proc.Proc{
		{PID: job, PPID: 1, PGID: 7001, Start: since},
		{PID: kid, PPID: job, PGID: 7002, Start: since},
		{PID: inTree, PPID: job, PGID: 7001, Start: since},
		{PID: old, PPID: 1, PGID: 7001, Start: before},
		{PID: slowed, PPID: 1, PGID: 7001, Start: since},
		{PID: stranger, PPID: 1, PGID: 7003, Start: since},
		{PID: ours, PPID: 1, PGID: ours, Start: since},
		{PID: theirs, PPID: 1, PGID: theirs, Start: since},
	})
	c.strays = strayState{groups: map[int]bool{7001: true, 7009: true}, mark: 100}
	c.gab.outside = map[int]outProc{slowed: {Start: since}}
	c.letStraysGo(table, map[int]bool{inTree: true})

	testutil.Eventually(t, 10*time.Second, "what a tree let go stayed in the background", func() bool {
		return pri(t, job) != "4" && pri(t, kid) != "4" && pri(t, ours) != "4"
	})
	for _, name := range []string{"old", "in a tree", "slowed", "stranger", "theirs"} {
		if got := pri(t, all[name]); got != "4" {
			t.Errorf("%s came out of the background: priority %s", name, got)
		}
	}
	// The group with no process left is forgotten, and the next look
	// starts where this one ended.
	if len(c.strays.groups) != 1 || !c.strays.groups[7001] || c.strays.mark != since {
		t.Errorf("kept %+v", c.strays)
	}
	// One looked at already is not looked at again.
	if err := proc.SetBackground(job, true); err != nil {
		t.Fatal(err)
	}
	c.letStraysGo(table, map[int]bool{inTree: true})
	if got := pri(t, job); got != "4" {
		t.Errorf("a second look took the job out again: priority %s", got)
	}
}

// A stopping core lets go what a tree it holds back let go since its last
// look. One that holds no tree back has none to let go and looks at
// nothing: a core stops at once, and the look reads the environment of
// each process launchd took since the look before, which for a core that
// never looked is every one launchd has.
func TestAStoppingCoreLooksOnlyWhileItHoldsATreeBack(t *testing.T) {
	if !proc.CanBackground {
		t.Skip("no background state here")
	}
	skipIfDemoted(t)
	c := &Core{sessions: map[string]*session{}}
	c.paths.Runtime, c.paths.State = t.TempDir(), t.TempDir()
	// A daemon launchd has taken, in the background: the fake agent in a
	// session of its own, let go by the shell that started it, with an
	// environment that names this core and a session.
	dir := t.TempDir()
	start := exec.Command("/bin/sh", "-c", `"$0" &`, testutil.BuildFakeAgent(t))
	start.Env = append(os.Environ(), "IRIE_FAKE_DAEMON="+dir, brand.Env("SOCKET")+"="+c.paths.Socket(), brand.Env("SESSION")+"=s1")
	if err := start.Run(); err != nil {
		t.Fatal(err)
	}
	stray, err := strconv.Atoi(strayFile(t, dir, "daemon")[0])
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { syscall.Kill(stray, syscall.SIGKILL) })
	testutil.Eventually(t, 10*time.Second, "launchd never took the daemon", func() bool {
		out, _ := exec.Command("ps", "-o", "ppid=", "-p", strconv.Itoa(stray)).Output()
		return strings.TrimSpace(string(out)) == "1"
	})
	if err := proc.SetBackground(stray, true); err != nil {
		t.Fatal(err)
	}
	testutil.Eventually(t, 10*time.Second, "the daemon never went into the background", func() bool { return pri(t, stray) == "4" })

	// No tree held back: nothing is looked at.
	c.letGo()
	for range 3 {
		if got := pri(t, stray); got != "4" {
			t.Fatalf("a core that held no tree back took the daemon out: priority %s", got)
		}
		time.Sleep(100 * time.Millisecond)
	}

	// A process of a tree the core put in the background: both come out.
	tool, _ := sleeper(t)
	if err := proc.SetBackground(tool.Process.Pid, true); err != nil {
		t.Fatal(err)
	}
	testutil.Eventually(t, 10*time.Second, "the tool never went into the background", func() bool { return pri(t, tool.Process.Pid) == "4" })
	c.bg = map[int]bgProc{tool.Process.Pid: {}}
	c.strays.groups = map[int]bool{tool.Process.Pid: true}
	c.push.on = true
	c.letGo()
	testutil.Eventually(t, 10*time.Second, "a stopping core left in the background what it put there, or what that let go", func() bool {
		return pri(t, tool.Process.Pid) != "4" && pri(t, stray) != "4"
	})
	if c.bg != nil || c.strays.groups != nil || c.strays.mark != 0 || c.push.on {
		t.Errorf("a stopped core kept %v, %+v, %+v", c.bg, c.strays, c.push)
	}
}

// strayFile waits for a file the strays step writes and returns its fields.
func strayFile(t *testing.T, dir, name string) []string {
	t.Helper()
	var f []string
	testutil.Eventually(t, 15*time.Second, "the strays step never wrote "+name, func() bool {
		b, err := os.ReadFile(filepath.Join(dir, name))
		f = strings.Fields(string(b))
		return err == nil && len(f) > 0
	})
	return f
}

// A job that a tool in the background starts and lets go at once is
// launchd's before the core's next look, so no look ever recorded it, and
// it stayed in the background for life: on 2026-12-04 a bench started so
// took 1651 s, and 221 s at full speed. It comes out: by its process
// group, which Irie put in the background, as the job of `nohup job &`
// does, or by the session its environment names, as a daemon in a session
// of its own does.
func TestWhatAToolInTheBackgroundLetsGoComesOut(t *testing.T) {
	if !proc.CanBackground {
		t.Skip("no background state here")
	}
	dir := t.TempDir()
	c := setupWith(t, agentConfig{env: map[string]string{"IRIE_FAKE_STRAYS": dir}})
	alpha := c.spawnArgs(ipc.SpawnArgs{Task: "prompt,strays", Name: "alpha"})
	beta := c.spawnArgs(ipc.SpawnArgs{Task: "prompt", Name: "beta"})
	tool := 0
	testutil.Eventually(t, 10*time.Second, "the agent started no tool", func() bool {
		for _, r := range c.agentLog(alpha.ID) {
			if r["t"] == "strays" && r["pid"] != nil {
				tool = int(r["pid"].(float64))
			}
		}
		return tool > 0
	})
	if pri(t, os.Getpid()) == "4" {
		t.Skip("the test runs in the background, as a session's processes do while another is boosted")
	}
	// beta, at work, is boosted: alpha's tool steps back, and waits there.
	if err := c.call(ipc.OpPriority, ipc.PriorityArgs{Session: beta.ID, Level: 1}, nil); err != nil {
		t.Fatal(err)
	}
	testutil.Eventually(t, 10*time.Second, "the tool never stepped back", func() bool { return pri(t, tool) == "4" })
	if err := os.WriteFile(filepath.Join(dir, "go"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	pids := map[string]int{}
	for _, name := range []string{"job", "daemon"} {
		pid, err := strconv.Atoi(strayFile(t, dir, name)[0])
		if err != nil || pid <= 1 {
			t.Fatalf("the %s's pid: %q", name, strayFile(t, dir, name))
		}
		pids[name] = pid
		t.Cleanup(func() { syscall.Kill(pid, syscall.SIGKILL) })
	}
	// Both started in the background, as what a tool there starts does.
	if at := strayFile(t, dir, "tool")[0]; at != "4" {
		t.Fatalf("the tool let its jobs go at priority %s, out of the background", at)
	}
	if f := strayFile(t, dir, "daemon"); len(f) != 2 || f[1] != "4" {
		t.Fatalf("the daemon started as %q, out of the background", f)
	}
	// launchd took both as the tool ended, the daemon in a group of its
	// own, which Irie put nothing of in the background.
	testutil.Eventually(t, 10*time.Second, "launchd never took what the tool let go", func() bool {
		for _, pid := range pids {
			if p, err := proc.One(pid); err != nil || p.PPID != 1 {
				return false
			}
		}
		return true
	})
	if p, err := proc.One(pids["daemon"]); err != nil || p.PGID != pids["daemon"] {
		t.Fatalf("the daemon is in group %d, not its own (%v)", p.PGID, err)
	}
	if p, err := proc.One(pids["job"]); err != nil || p.PGID == pids["job"] {
		t.Fatalf("the job leads a group of its own, %d (%v)", p.PGID, err)
	}
	skipIfDemoted(t)
	testutil.Eventually(t, 15*time.Second, "what the tool let go stayed in the background", func() bool {
		return pri(t, pids["job"]) != "4" && pri(t, pids["daemon"]) != "4"
	})
	// The session they came from is in the background still.
	if s, _ := c.row(beta.ID); s.Priority != 1 || s.State != ipc.StateWorking {
		t.Errorf("beta is %q at level %d, no longer boosted at work", s.State, s.Priority)
	}
}
