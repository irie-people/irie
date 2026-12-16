package core

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/config"
)

// view is a list as a client would show it: a running session, a frozen
// one, a parked one that is promoted, one that has ended, and two outside.
func view() View {
	return View{
		Home: "/home/alice",
		Sessions: []Session{
			{ID: "s1", Name: "fix login", State: StateWorking, Branch: "irie/fix-login"},
			{ID: "s2", Name: "parser", State: StateFrozen, Group: "g1"},
			{ID: "s3", Name: "docs", State: StateIdle, Parked: true, Priority: 1},
			{ID: "s4", Name: "old", State: StateExited},
		},
		Outside: []OutsideSession{
			{VendorID: "v-1", Name: "api", Cwd: "/home/alice/code/api", Movable: true},
			{VendorID: "v-2", ID: "bg02", Cwd: "/home/alice/code/web", Why: "it is busy"},
		},
	}
}

func code(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

// :nest and :ungroup act on a selected group's header, which a client
// names as Group, or :nest on the group of the selected session.
func TestGroupWordsTakeASelectedGroup(t *testing.T) {
	for _, c := range []struct {
		text, session, group string
		args                 GroupArgs
	}{
		{":nest Work/Irie", "", "g1", GroupArgs{Do: GroupMove, Groups: []string{"g1"}, Into: "Work/Irie"}},
		{":nest", "", "g1", GroupArgs{Do: GroupMove, Groups: []string{"g1"}}},
		{":ungroup", "", "g1", GroupArgs{Do: GroupUngroup, Group: "g1"}},
	} {
		st, err := Read(InputArgs{Text: c.text, Session: c.session, Group: c.group}, view())
		if err != nil || st.Op != OpGroup || !reflect.DeepEqual(st.Args, c.args) {
			t.Errorf("%q on %q: %+v, %v; want %+v", c.text, c.group, st, err, c.args)
		}
	}
	// With no group selected, :nest takes the selected session's group.
	v := view()
	v.Sessions[0].Group = "g2"
	st, err := Read(InputArgs{Text: ":nest Home", Session: v.Sessions[0].ID}, v)
	if err != nil || !reflect.DeepEqual(st.Args, GroupArgs{Do: GroupMove, Groups: []string{"g2"}, Into: "Home"}) {
		t.Errorf(":nest Home on a session of g2: %+v, %v", st, err)
	}
	if _, err := Read(InputArgs{Text: ":nest Home"}, view()); code(err) != CodeBadArgs {
		t.Errorf(":nest with nothing selected: %v", err)
	}
}

// Each command comes to the op it names, on the session that was selected.
func TestReadTurnsWordsIntoOps(t *testing.T) {
	for _, c := range []struct {
		text, session, outside string
		op                     string
		args                   any
	}{
		{":rename Login fix", "s1", "", OpRename, RenameArgs{Session: "s1", Name: "Login fix"}},
		{":rate good", "s1", "", OpRate, RateArgs{Session: "s1", Verdict: Good}},
		{":close", "s4", "", OpClose, CloseArgs{Session: "s4"}},
		// Others and below leave the parked s3 alone.
		{":close others", "s1", "", OpClose, CloseArgs{Sessions: []string{"s2", "s4"}}},
		{":close below", "s2", "", OpClose, CloseArgs{Sessions: []string{"s4"}}},
		{":close finished", "", "", OpClose, CloseArgs{Finished: true}},
		{":pin", "s1", "", OpPin, ParkArgs{Session: "s1"}},
		{":group", "s1", "", OpGroup, GroupArgs{Do: GroupNew, Sessions: []string{"s1"}}},
		{":group Steak cards", "s1", "", OpGroup, GroupArgs{Do: GroupAdd, Name: "Steak cards", Sessions: []string{"s1"}}},
		{":ungroup", "s2", "", OpGroup, GroupArgs{Do: GroupRemove, Sessions: []string{"s2"}}},
		{":lead parser", "s1", "", OpLead, LeadArgs{Sessions: []string{"s1"}, Lead: "s2"}},
		{":lead s2", "s1", "", OpLead, LeadArgs{Sessions: []string{"s1"}, Lead: "s2"}},
		{":lead login", "s2", "", OpLead, LeadArgs{Sessions: []string{"s2"}, Lead: "s1"}},
		{":reopen", "", "", OpReopen, ReopenArgs{}},
		{":undo", "", "", OpUndo, UndoArgs{}},
		{"  :redo  ", "", "", OpRedo, UndoArgs{}},
		{":setup", "", "", OpTool, ToolArgs{Name: ToolSetup}},
		{":setup local", "", "", OpTool, ToolArgs{Name: ToolSetup}},
		{":setup switch", "", "", OpTool, ToolArgs{Name: ToolSwitch}},
		{":setup anon", "", "", OpTool, ToolArgs{Name: ToolAnon}},
		{":setup browser", "", "", OpTool, ToolArgs{Name: ToolBrowser}},
		{":setup privacy", "", "", OpTool, ToolArgs{Name: ToolPrivacy}},
		{":plugins", "", "", OpPlugins, PluginsArgs{}},
		{":mail", "", "", OpMail, MailArgs{}},
		{":yoink", "", "", OpYoink, YoinkArgs{}},
		{":yoink https://commons.wikimedia.org/wiki/File:Example.webm", "s1", "", OpYoink, YoinkArgs{Do: YoinkStart, URL: "https://commons.wikimedia.org/wiki/File:Example.webm"}},
		{":yoink audio https://www.example.com/watch?v=abc", "", "", OpYoink, YoinkArgs{Do: YoinkStart, URL: "https://www.example.com/watch?v=abc", Get: "audio"}},
		{":yoink https://www.example.com/watch?v=abc 720p", "", "", OpYoink, YoinkArgs{Do: YoinkStart, URL: "https://www.example.com/watch?v=abc", Get: "720p"}},
		{":yoink   mp3   www.example.com/v/1  ", "", "", OpYoink, YoinkArgs{Do: YoinkStart, URL: "https://www.example.com/v/1", Get: "mp3"}},
		{":jammin", "", "", OpJammin, JamminArgs{}},
		{":jammin pause", "s1", "", OpJammin, JamminArgs{Do: JamPause}},
		{":jammin  Next ", "", "", OpJammin, JamminArgs{Do: JamNext}},
		{":jammin back", "", "", OpJammin, JamminArgs{Do: JamPrevious}},
		{":jammin spotify play", "", "", OpJammin, JamminArgs{Do: JamPlay, Source: JamSpotify}},
		{":jammin apple music next", "", "", OpJammin, JamminArgs{Do: JamNext, Source: JamMusic}},
		{":jammin music", "", "", OpJammin, JamminArgs{Source: JamMusic}},
		{":jammin files next", "", "", OpJammin, JamminArgs{Do: JamNext, Source: JamFiles}},
		{":write", "", "", OpTool, ToolArgs{Name: ToolWrite}},
		{":write notes on Chapter 3\nkeep it short", "s1", "", OpTool, ToolArgs{Name: ToolWrite, Task: "notes on Chapter 3\nkeep it short"}},
		{":markets", "s1", "", OpMarkets, MarketsArgs{}},
		{":markets   ", "", "", OpMarkets, MarketsArgs{}},
		{":vpn", "", "", OpVPN, VPNArgs{}},
		{":vpn on", "s1", "", OpVPN, VPNArgs{Do: VPNOn}},
		{":vpn OFF", "", "", OpVPN, VPNArgs{Do: VPNOff}},
		{":vpn time", "", "", OpVPN, VPNArgs{Do: VPNTime}},
		{":vpn lockdown on", "", "", OpVPN, VPNArgs{Do: VPNLockdown, Args: []string{"on"}}},
		{":vpn se got", "", "", OpVPN, VPNArgs{Do: VPNPlace, Args: []string{"se", "got"}}},
		{":vpn se-got-wg-001", "", "", OpVPN, VPNArgs{Do: VPNPlace, Args: []string{"se-got-wg-001"}}},
		{":vpn use Tailscale", "", "", OpVPN, VPNArgs{Do: VPNUse, Args: []string{"tailscale"}}},
		{":setup vpn", "", "", OpTool, ToolArgs{Name: ToolVPN}},
		{":models", "", "", OpTool, ToolArgs{Name: ToolModels}},
		{":route fix the typo", "", "", OpRoute, RouteArgs{Task: "fix the typo"}},
		{":bench fix the typo", "", "", OpBench, BenchArgs{Task: "fix the typo"}},
		// A bench reads its own ^HOST, besides its @ and + words, and runs
		// on over more lines.
		{":bench ^asahi +dory @web fix the typo\nin the README", "", "", OpBench, BenchArgs{Task: "fix the typo\nin the README", Profile: "dory", Repo: "web", Host: "asahi"}},
		{":freeze", "s1", "", OpFreeze, FreezeArgs{Session: "s1"}},
		{":freeze all", "", "", OpFreeze, FreezeArgs{All: true}},
		{":thaw", "s2", "", OpThaw, FreezeArgs{Session: "s2"}},
		{":thaw all", "s1", "", OpThaw, FreezeArgs{All: true}},
		{":prio a demo at noon", "s1", "", OpPriority, PriorityArgs{Session: "s1", Level: 1, Reason: "a demo at noon"}},
		// A promoted one goes back among the rest.
		{":prio", "s3", "", OpPriority, PriorityArgs{Session: "s3", Level: 0}},
		{":park", "s1", "", OpPark, ParkArgs{Session: "s1"}},
		{":unpark", "s3", "", OpUnpark, ParkArgs{Session: "s3"}},
		{":fork", "s1", "", OpFork, ForkArgs{Session: "s1"}},
		{":fork @3 try a gallery instead", "s1", "", OpFork, ForkArgs{Session: "s1", At: "3", Task: "try a gallery instead"}},
		{":fork @-1", "s2", "", OpFork, ForkArgs{Session: "s2", At: "-1"}},
		{":fork the same, in Rust\nand fast", "s1", "", OpFork, ForkArgs{Session: "s1", Task: "the same, in Rust\nand fast"}},
		{":move api", "", "", OpMove, MoveArgs{VendorID: "v-1"}},
		{":move v-1", "", "", OpMove, MoveArgs{VendorID: "v-1"}},
		{":move", "s1", "v-1", OpMove, MoveArgs{VendorID: "v-1"}},
	} {
		st, err := Read(InputArgs{Text: c.text, Session: c.session, Outside: c.outside}, view())
		if err != nil {
			t.Errorf("%q: %v", c.text, err)
			continue
		}
		if st.Op != c.op || !reflect.DeepEqual(st.Args, c.args) {
			t.Errorf("%q: %s %+v, want %s %+v", c.text, st.Op, st.Args, c.op, c.args)
		}
	}
}

// TestTheCommandsAreThoseOfThisBuild: the error for an unknown command
// lists a plugin's commands and :setup guides only where the build has the
// plugin, so a copy that leaves one out never offers it.
func TestTheCommandsAreThoseOfThisBuild(t *testing.T) {
	_, err := Read(InputArgs{Text: ":bogus"}, view())
	if err == nil {
		t.Fatal(":bogus ran")
	}
	said := err.Error()
	for word, built := range map[string]bool{
		":write [TASK]": config.WritingBuilt, ":markets [TASK]": config.MarketsBuilt, ":mail,": config.MailBuilt,
		":chat,": config.ChatBuilt, ":yoink ": config.YoinkBuilt, ":jammin ": config.JamminBuilt, ":vpn [": config.VPNBuilt,
		"|switch|": config.PrivacyBuilt, "|anon|": config.PrivacyBuilt, "|privacy": config.PrivacyBuilt,
		":rename NAME": true, ":setup [local": true, ":open FILE[:LINE]": true,
	} {
		if strings.Contains(said, word) != built {
			t.Errorf("built %v, but the list says %q: %v", built, word, strings.Contains(said, word))
		}
	}
	if config.PrivacyBuilt && config.VPNBuilt && config.WritingBuilt && config.MarketsBuilt && config.MailBuilt && config.ChatBuilt && config.YoinkBuilt && config.JamminBuilt && !strings.Contains(said, Commands) {
		t.Errorf("a build with every plugin lists them all:\n%s", said)
	}
}

// What a command can't do, it says, in words a person reads, and nothing
// runs.
func TestReadRefusesInWords(t *testing.T) {
	for _, c := range []struct {
		text, session, outside string
		code, says             string
	}{
		{":rename x", "", "", CodeBadArgs, ":rename acts on the selected session"},
		{":rename x", "v-1", "", CodeBadArgs, "select one of " + brand.Name + "'s"},
		{":rate good", "", "", CodeBadArgs, ":rate acts on the selected session"},
		{":rate meh", "s1", "", CodeBadArgs, brand.Name + " has no :rate"},
		{":close", "", "", CodeBadArgs, ":close acts on the selected session"},
		{":freeze", "s2", "", CodeBadArgs, "must be running; or :freeze all"},
		{":thaw", "s1", "", CodeBadArgs, "must be frozen; or :thaw all"},
		{":freeze", "s4", "", CodeBadArgs, "old has ended, so there is nothing to freeze"},
		{":park", "s3", "", CodeBadArgs, "must be not parked"},
		{":unpark", "s1", "", CodeBadArgs, "must be parked"},
		{":group", "", "", CodeBadArgs, ":group takes the selected session"},
		{":ungroup", "s1", "", CodeBadArgs, "must be in a group"},
		{":lead parser", "", "", CodeBadArgs, ":lead takes the selected session"},
		{":lead fix login", "s1", "", CodeNotFound, "No other session of this machine's is \"fix login\""},
		{":unlead", "s1", "", CodeBadArgs, "must be under a lead"},
		{":reroute parser", "", "", CodeBadArgs, ":reroute takes the selected session"},
		{":reroute fix login", "s1", "", CodeNotFound, "No other session of this machine's is \"fix login\", to move the request to"},
		{":prio", "", "", CodeBadArgs, ":prio acts on the selected session"},
		{":move", "s1", "", CodeBadArgs, "the selected session under Outside " + brand.Name + ", or one you name"},
		{":move nothing-here", "", "", CodeNotFound, "No session outside " + brand.Name + " is called “nothing-here”"},
		{":move bg02", "", "", CodeBusy, "web can't move yet: it is busy."},
		{":bogus", "", "", CodeBadArgs, brand.Name + " has no :bogus. The commands are :rename NAME, :move [NAME]"},
		{":pause", "s1", "", CodeBadArgs, ":undo, :redo"},
		{"+a +b fix it", "", "", CodeBadArgs, "Only one +profile per task."},
		{"@web", "", "", CodeBadArgs, "Empty task: type what you want done after the @ or + words."},
		{":bench +dory", "", "", CodeBadArgs, "Empty task"},
		{":bench @web! fix it", "", "", CodeBadArgs, "each need a worktree of their own"},
		{":bench +anon fix it", "", "", CodeBadArgs, "no anonymous research"},
		{":markets @web add the cloud market", "", "", CodeBadArgs, "takes no @repo"},
		{":yoink audio", "", "", CodeBadArgs, ":yoink takes a link, and best, audio or a height"},
		{":jammin louder", "", "", CodeBadArgs, ":jammin takes play, pause, next or previous"},
		{":jammin pause next", "", "", CodeBadArgs, ":jammin takes one control at a time."},
		{":jammin pause spotify", "", "", CodeBadArgs, ":jammin takes play, pause, next or previous"},
		{":jammin spotify music", "", "", CodeBadArgs, ":jammin takes play, pause, next or previous"},
		{":yoink audio 720p https://example.com/v", "", "", CodeBadArgs, ":yoink takes a link, and best, audio or a height"},
		{":yoink https://example.com/a https://example.com/b", "", "", CodeBadArgs, ":yoink takes one link at a time."},
		{":markets +a +b add it", "", "", CodeBadArgs, "Only one +profile per task."},
	} {
		_, err := Read(InputArgs{Text: c.text, Session: c.session, Outside: c.outside}, view())
		if code(err) != c.code || err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%q: %v (%s), want %s saying %q", c.text, err, code(err), c.code, c.says)
		}
	}
	// Two outside sessions with one name: the person picks.
	v := view()
	v.Outside = append(v.Outside, OutsideSession{VendorID: "v-3", Name: "api"})
	if _, err := Read(InputArgs{Text: ":move api"}, v); err == nil || !strings.Contains(err.Error(), "2 sessions outside "+brand.Name+" are called “api”") {
		t.Errorf(":move of a shared name: %v", err)
	}
}

// A task runs where its words say, else where the client's menus say.
func TestReadStartsATaskWhereTheWordsSay(t *testing.T) {
	menus := InputArgs{Repo: "/home/alice/scratch", InPlace: true, Profile: "haiku", Model: "sonnet", Tutor: "explain"}
	for _, c := range []struct {
		text string
		want SpawnArgs
	}{
		{"fix the flaky test", SpawnArgs{Task: "fix the flaky test", Repo: "/home/alice/scratch", InPlace: true, Profile: "haiku", Model: "sonnet", Tutor: "explain", Jot: true}},
		{"@web fix it", SpawnArgs{Task: "fix it", Repo: "web", Profile: "haiku", Model: "sonnet", Tutor: "explain", Jot: true}},
		{"+auto @~/code/x! fix it", SpawnArgs{Task: "fix it", Repo: "/home/alice/code/x", InPlace: true, Profile: "auto", Model: "sonnet", Tutor: "explain", Jot: true}},
		// The tutor words win over the menu's tutor mode, as the other words do.
		{"+teach fix it", SpawnArgs{Task: "fix it", Repo: "/home/alice/scratch", InPlace: true, Profile: "haiku", Model: "sonnet", Tutor: "teach", Jot: true}},
	} {
		in := menus
		in.Text = c.text
		st, err := Read(in, view())
		if err != nil || st.Op != OpSpawn || !reflect.DeepEqual(st.Args, c.want) {
			t.Errorf("%q: %s %+v, %v; want spawn %+v", c.text, st.Op, st.Args, err, c.want)
		}
	}
	// A task typed again with Apart is taken back from the session it went
	// to, which the step names for the words.
	st, err := Read(InputArgs{Text: "also check the docs", Apart: "s1"}, view())
	if want := (SpawnArgs{Task: "also check the docs", Jot: true, Apart: "s1"}); err != nil || st.Op != OpSpawn || !reflect.DeepEqual(st.Args, want) || st.Session == nil || st.Session.ID != "s1" {
		t.Errorf("apart: %+v, %v", st, err)
	}
	// A task no one will watch, as a bench's run on a peer, starts as such,
	// and is no one's jot: the bench's next run would read as more for it.
	st, err = Read(InputArgs{Text: "+dory [Irie bench] Run 2 of 3.\n\nThe task:\n\nfix it", Unattended: true}, view())
	if want := (SpawnArgs{Task: "[Irie bench] Run 2 of 3.\n\nThe task:\n\nfix it", Profile: "dory", Unattended: true}); err != nil || st.Op != OpSpawn || !reflect.DeepEqual(st.Args, want) {
		t.Errorf("unattended: %+v, %v", st, err)
	}
	// One that starts from a copy of a repo, as a bench's run with --from
	// on a peer, carries the repo on to the spawn.
	st, err = Read(InputArgs{Text: "Bench 5 run 2.\nfix it", Unattended: true, From: "~/seed"}, view())
	if want := (SpawnArgs{Task: "Bench 5 run 2.\nfix it", Unattended: true, From: "~/seed"}); err != nil || st.Op != OpSpawn || !reflect.DeepEqual(st.Args, want) {
		t.Errorf("from: %+v, %v", st, err)
	}
	// A task sent to the top starts there; a : command takes no notice.
	st, err = Read(InputArgs{Text: "fix the login", Top: true}, view())
	if want := (SpawnArgs{Task: "fix the login", Jot: true, Top: true}); err != nil || st.Op != OpSpawn || !reflect.DeepEqual(st.Args, want) {
		t.Errorf("to the top: %+v, %v", st, err)
	}
	if st, err = Read(InputArgs{Text: ":route fix it", Top: true}, view()); err != nil || st.Op != OpRoute {
		t.Errorf(":route sent to the top: %+v, %v", st, err)
	}
	// :markets TASK takes the menus' agent, model and tutor mode as a task
	// does, and its own + words before them, but never their repo: its
	// task runs in the map's folder, which the core knows. It isn't a jot,
	// so it never goes to the agent of the task before.
	for _, c := range []struct {
		text string
		want SpawnArgs
	}{
		{":markets add the cloud market\nwith shares", SpawnArgs{Task: "add the cloud market\nwith shares", Profile: "haiku", Model: "sonnet", Tutor: "explain", Space: "work", After: "s1"}},
		{":markets +sonnet refresh the shares", SpawnArgs{Task: "refresh the shares", Profile: "sonnet", Model: "sonnet", Tutor: "explain", Space: "work", After: "s1"}},
	} {
		in := menus
		in.Text, in.Session, in.Space = c.text, "s1", "work"
		st, err := Read(in, view())
		a, ok := st.Args.(MarketsArgs)
		if err != nil || st.Op != OpMarkets || !ok || a.Task == nil || !reflect.DeepEqual(*a.Task, c.want) {
			t.Errorf("%q: %s %+v, %v; want markets %+v", c.text, st.Op, st.Args, err, c.want)
		}
	}
	// A question about an agent answers, and starts nothing.
	st, err = Read(InputArgs{Text: "how's the login going?"}, view())
	if err != nil || st.Op != "" || st.Session == nil || st.Session.ID != "s1" || st.Answer != "fix login: working" {
		t.Errorf("hows: %+v, %v", st, err)
	}
	// One that names no agent is a task for a new one, where the menus say,
	// rather than a refusal that sends nothing.
	in := menus
	in.Text = "hows the plugin pane"
	st, err = Read(in, view())
	want := SpawnArgs{Task: "hows the plugin pane", Repo: "/home/alice/scratch", InPlace: true, Profile: "haiku", Model: "sonnet", Tutor: "explain", Jot: true}
	if a, ok := st.Args.(SpawnArgs); err != nil || st.Op != OpSpawn || !ok || !reflect.DeepEqual(a, want) {
		t.Errorf("hows, no agent: %s %+v, %v; want spawn %+v", st.Op, st.Args, err, want)
	}
}

// Said words each step's outcome, and tells the client what to do with it.
func TestSaidWordsWhatHappened(t *testing.T) {
	v := view()
	login, parser := &v.Sessions[0], &v.Sessions[1]
	started := Session{ID: "s9", Name: "flaky test", Branch: "irie/flaky-test", Copied: []string{".env"}, Warnings: []string{"memory is low: 2.1 GB free of 16 GB"}}
	ask := &Choice{ID: "c1", Question: "Close “fix login” while it works?", Options: []ChoiceOption{{Key: "go", Label: "Close it"}}}
	until := time.Date(2026, 10, 31, 12, 0, 8, 0, time.UTC)
	for _, c := range []struct {
		name   string
		st     Step
		result any
		err    error
		want   InputResult
	}{
		{"spawn", Step{Op: OpSpawn, Args: SpawnArgs{Task: "x"}}, SpawnResult{Session: started}, nil,
			InputResult{Did: InputSpawned, Op: OpSpawn, Session: &started,
				Text: "Started flaky test on irie/flaky-test. Memory is low: 2.1 GB free of 16 GB. Copied .env."}},
		{"spawn to the top", Step{Op: OpSpawn, Args: SpawnArgs{Task: "x", Top: true}}, SpawnResult{Session: Session{ID: "s9", Name: "flaky test", Pinned: true, Priority: 1}}, nil,
			InputResult{Did: InputSpawned, Op: OpSpawn, Session: &Session{ID: "s9", Name: "flaky test", Pinned: true, Priority: 1},
				Text: "Started flaky test. It's at the top, first in Pinned, and boosted."}},
		{"added", Step{Op: OpSpawn, Args: SpawnArgs{Task: "also x", Jot: true}}, SpawnResult{Session: *login, Added: true, Until: until}, nil,
			InputResult{Did: InputAdded, Op: OpSpawn, Session: login, Until: until, Text: "Added to fix login, the task sent just before."}},
		{"apart, too late", Step{Op: OpSpawn, Args: SpawnArgs{Task: "also x", Jot: true, Apart: "s1"}, Session: login}, SpawnResult{Session: Session{ID: "s9", Name: "also x"}, Late: true}, nil,
			InputResult{Did: InputSpawned, Op: OpSpawn, Session: &Session{ID: "s9", Name: "also x"}, Text: "Started also x. fix login has it too."}},
		{"tool", Step{Op: OpTool}, &SpawnResult{Session: Session{ID: "s8", Name: "setup"}}, nil,
			InputResult{Did: InputRan, Op: OpTool, Session: &Session{ID: "s8", Name: "setup"}, Show: true, Text: "Started setup."}},
		{"rename", Step{Op: OpRename, Session: login}, RenameResult{Session: Session{ID: "s1", Name: "login-2"}}, nil,
			InputResult{Did: InputRan, Op: OpRename, Session: &Session{ID: "s1", Name: "login-2"}, Text: "Renamed fix login to login-2."}},
		{"rate", Step{Op: OpRate, Args: RateArgs{Session: "s1", Verdict: Bad}, Session: login}, nil, nil,
			InputResult{Did: InputRan, Op: OpRate, Session: login, Text: "Rated fix login bad. The router learns from it."}},
		{"close", Step{Op: OpClose, Session: login}, nil, nil,
			InputResult{Did: InputRan, Op: OpClose, Text: "Closed fix login. :reopen brings it back."}},
		// A close never waits on work that has not landed: it says it after.
		{"close with work not live", Step{Op: OpClose, Args: CloseArgs{Session: "s1"}, Session: login},
			CloseResult{Sessions: []string{"s1"}, NotLive: []NotLive{{Session: "s1", Name: "fix login", Branch: "irie/fix-login", Land: "live", Ahead: 2,
				Commits: []string{"abc1234 Fix it", "def5678 Test it"}}}}, nil,
			InputResult{Did: InputRan, Op: OpClose, Text: "Closed fix login. :reopen brings it back. 2 commits on irie/fix-login not in live: abc1234 Fix it; def5678 Test it."}},
		{"close several, one not live", Step{Op: OpClose, Args: CloseArgs{Sessions: []string{"s1", "s2"}}},
			CloseResult{Sessions: []string{"s1", "s2"}, NotLive: []NotLive{{Session: "s2", Name: "parser", Land: "live", Ahead: 7,
				Commits: []string{"1111111 a", "2222222 b", "3333333 c", "4444444 d", "5555555 e"}}}}, nil,
			InputResult{Did: InputRan, Op: OpClose, Text: "Closed 2 sessions. :undo brings them all back. parser: 7 commits not in live: 1111111 a; 2222222 b; 3333333 c; 4444444 d; 5555555 e and 2 more."}},
		{"reopen", Step{Op: OpReopen}, ReopenResult{Session: *login}, nil,
			InputResult{Did: InputRan, Op: OpReopen, Session: login, Text: "Reopened fix login."}},
		{"undo", Step{Op: OpUndo}, UndoResult{Label: `start "task-002"`, Did: DidUndo}, nil,
			InputResult{Did: InputRan, Op: OpUndo, Text: "Undid Start “task-002”."}},
		{"redo", Step{Op: OpRedo}, UndoResult{Label: `park "say \"hi\""`, Did: DidRedo}, nil,
			InputResult{Did: InputRan, Op: OpRedo, Text: "Redid Park “say \"hi\"”."}},
		{"redo settles", Step{Op: OpRedo}, UndoResult{Label: "park “docs”", Did: DidSettle}, nil,
			InputResult{Did: InputRan, Op: OpRedo, Text: "Park “docs” was that way already, so the history moved on."}},
		{"undo asks", Step{Op: OpUndo}, UndoResult{Label: "Close “fix login”", Did: DidAsk, Choice: ask}, nil,
			InputResult{Did: InputAsked, Op: OpUndo, Choice: ask, Text: "Close “fix login” while it works?"}},
		{"nothing to undo", Step{Op: OpUndo}, nil, Errorf(CodeNotFound, "nothing to undo"),
			InputResult{Did: InputAnswered, Op: OpUndo, Text: "Nothing to undo."}},
		{"route", Step{Op: OpRoute}, RouteChoice{Reason: "small: local is the cheapest per success"}, nil,
			InputResult{Did: InputAnswered, Op: OpRoute, Text: "small: local is the cheapest per success"}},
		{"bench", Step{Op: OpBench}, BenchResult{Bench: &Bench{ID: "b1", Task: "fix it", Profile: "dory", Judge: "claude", Runs: []BenchRun{{}, {}}}}, nil,
			InputResult{Did: InputRan, Op: OpBench, Text: "Started bench b1: 2 runs of +dory on “fix it”. Once they are through, +claude judges them, makes the one result and rewrites +dory's playbook."}},
		// A bench's id shows that bench rather than start one.
		{"bench by its id", Step{Op: OpBench}, BenchResult{Bench: &Bench{ID: "b1", Task: "fix it", Profile: "dory", Class: "small", State: BenchRunning, Runs: []BenchRun{{}, {}}}, Shown: true}, nil,
			InputResult{Did: InputAnswered, Op: OpBench, Text: "b1  running  +dory  small  -/-  fix it"}},
		{"freeze one", Step{Op: OpFreeze, Session: login}, FreezeResult{Sessions: []string{"s1"}}, nil,
			InputResult{Did: InputRan, Op: OpFreeze, Session: login, Text: "Froze fix login."}},
		{"thaw all", Step{Op: OpThaw}, FreezeResult{Sessions: []string{"s2", "s3"}}, nil,
			InputResult{Did: InputRan, Op: OpThaw, Text: "Thawed 2 sessions."}},
		// A thaw of several goes in turn.
		{"thaw all in turn", Step{Op: OpThaw}, FreezeResult{Sessions: []string{"s1"}, Queued: []string{"s2", "s3"}}, nil,
			InputResult{Did: InputRan, Op: OpThaw, Text: "Thawing 3 sessions in turn, one every 30 s, so that each agent finds the sign-in the one before renewed."}},
		{"freeze none", Step{Op: OpFreeze}, FreezeResult{}, nil,
			InputResult{Did: InputRan, Op: OpFreeze, Text: "Nothing to freeze."}},
		{"promote", Step{Op: OpPriority, Args: PriorityArgs{Level: 1}, Session: parser}, nil, nil,
			InputResult{Did: InputRan, Op: OpPriority, Session: parser, Text: "Promoted parser: it has the machine first."}},
		{"demote", Step{Op: OpPriority, Args: PriorityArgs{}, Session: parser}, nil, nil,
			InputResult{Did: InputRan, Op: OpPriority, Session: parser, Text: "parser is back among the rest."}},
		{"park", Step{Op: OpPark, Session: login}, nil, nil,
			InputResult{Did: InputRan, Op: OpPark, Session: login, Text: "Parked fix login."}},
		{"new group", Step{Op: OpGroup, Args: GroupArgs{Do: GroupNew}, Session: login}, GroupResult{Groups: []Group{{ID: "g1", Name: "Group 1"}}, Group: "g1", Sessions: []string{"s1"}}, nil,
			InputResult{Did: InputRan, Op: OpGroup, Session: login, Text: "Made the group Group 1 of fix login. :group NAME puts another session in it."}},
		{"into a group", Step{Op: OpGroup, Args: GroupArgs{Do: GroupAdd, Name: "steak"}, Session: login}, GroupResult{Groups: []Group{{ID: "g1", Name: "Steak"}}, Group: "g1", Sessions: []string{"s1"}}, nil,
			InputResult{Did: InputRan, Op: OpGroup, Session: login, Text: "Put fix login in the group Steak."}},
		{"in it already", Step{Op: OpGroup, Args: GroupArgs{Do: GroupAdd, Name: "steak"}, Session: login}, GroupResult{Groups: []Group{{ID: "g1", Name: "Steak"}}, Group: "g1"}, nil,
			InputResult{Did: InputAnswered, Op: OpGroup, Session: login, Text: "fix login is in Steak already."}},
		{"ungroup", Step{Op: OpGroup, Args: GroupArgs{Do: GroupRemove}, Session: parser}, GroupResult{Sessions: []string{"s2"}}, nil,
			InputResult{Did: InputRan, Op: OpGroup, Session: parser, Text: "Took parser out of its group. :undo puts it back."}},
		{"lead", Step{Op: OpLead, Session: login, Lead: parser}, LeadResult{Sessions: []string{"s1"}, Steps: 1}, nil,
			InputResult{Did: InputRan, Op: OpLead, Session: login, Text: "Put fix login under parser, which it now goes along with. :unlead takes it out."}},
		{"reroute", Step{Op: OpReroute, Session: login}, RerouteResult{Words: "w1", Title: "Fix the Footer", Session: *parser, Left: "fix login"}, nil,
			InputResult{Did: InputRan, Op: OpReroute, Session: login, Text: "Moved “Fix the Footer” to parser."}},
		{"reroute, untold", Step{Op: OpReroute, Session: login}, RerouteResult{Words: "w1", Title: "Fix the Footer", Session: *parser, Left: "fix login", Untold: "it is waiting for you"}, nil,
			InputResult{Did: InputRan, Op: OpReroute, Session: login, Text: "Moved “Fix the Footer” to parser. fix login wasn’t told: it is waiting for you."}},
		{"under it already", Step{Op: OpLead, Session: login, Lead: parser}, LeadResult{}, nil,
			InputResult{Did: InputAnswered, Op: OpLead, Session: login, Text: "fix login is under parser already."}},
		{"unlead", Step{Op: OpLead, Session: login}, LeadResult{Sessions: []string{"s1"}, Steps: 1}, nil,
			InputResult{Did: InputRan, Op: OpLead, Session: login, Text: "Took fix login out from under its lead. :undo puts it back."}},
		{"move", Step{Op: OpMove, Outside: &v.Outside[0]}, MoveResult{Session: Session{ID: "s7", Name: "api"}}, nil,
			InputResult{Did: InputRan, Op: OpMove, Session: &Session{ID: "s7", Name: "api"}, Text: "Moved api into " + brand.Name + "."}},
		{"markets", Step{Op: OpMarkets, Args: MarketsArgs{}}, MarketsResult{State: PartReady, Page: "/home/alice/maps/index.html", Text: "Your market map is ~/maps/index.html."}, nil,
			InputResult{Did: InputAnswered, Op: OpMarkets, Text: "Your market map is ~/maps/index.html."}},
		{"markets task", Step{Op: OpMarkets, Args: MarketsArgs{Task: &SpawnArgs{Task: "add it"}}}, MarketsResult{State: PartReady, Session: &started, Text: "Started flaky test in your market map's folder."}, nil,
			InputResult{Did: InputSpawned, Op: OpMarkets, Session: &started,
				Text: "Started flaky test on irie/flaky-test. Memory is low: 2.1 GB free of 16 GB. Copied .env."}},
		{"yoink", Step{Op: OpYoink, Args: YoinkArgs{}}, YoinkResult{Text: "No downloads yet.\n"}, nil,
			InputResult{Did: InputAnswered, Op: OpYoink, Text: "No downloads yet."}},
		{"yoink a link", Step{Op: OpYoink, Args: YoinkArgs{Do: YoinkStart, URL: "https://example.com/v"}}, YoinkResult{Text: "Yoinking “A clip” into ~/Downloads."}, nil,
			InputResult{Did: InputRan, Op: OpYoink, Text: "Yoinking “A clip” into ~/Downloads."}},
		{"jammin", Step{Op: OpJammin, Args: JamminArgs{}}, JamminResult{Text: "Spotify: nothing plays.\nApple Music: nothing plays.\n"}, nil,
			InputResult{Did: InputAnswered, Op: OpJammin, Text: "Spotify: nothing plays.\nApple Music: nothing plays."}},
		{"jammin pause", Step{Op: OpJammin, Args: JamminArgs{Do: JamPause}}, JamminResult{Text: "Paused Spotify."}, nil,
			InputResult{Did: InputRan, Op: OpJammin, Text: "Paused Spotify."}},
		{"hows", Step{Answer: "fix login: working", Session: login}, nil, nil,
			InputResult{Did: InputAnswered, Session: login, Text: "fix login: working"}},
	} {
		got, err := Said(c.st, c.result, c.err)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v, %v\nwant %+v", c.name, got, err, c.want)
		}
	}
	// Any other failure is the op's own, to show as it is.
	if _, err := Said(Step{Op: OpPark}, nil, Errorf(CodeNotFound, "no session s0")); code(err) != CodeNotFound {
		t.Errorf("a failed park: %v", err)
	}
}

// A result that came over the wire reads the same as the core's own value.
func TestSaidReadsAResultFromTheWire(t *testing.T) {
	raw := []byte(`{"session":{"id":"s9","name":"flaky test","state":"starting","created":"2026-10-31T12:00:00Z"}}`)
	got, err := Said(Step{Op: OpSpawn}, rawJSON(raw), nil)
	if err != nil || got.Session == nil || got.Session.ID != "s9" || got.Text != "Started flaky test." {
		t.Errorf("from JSON: %+v, %v", got, err)
	}
}

// rawJSON is JSON as a client holds it after a call.
type rawJSON []byte

func (r rawJSON) MarshalJSON() ([]byte, error) { return r, nil }

// A label names each session as Go quotes it, and reads with curly quotes:
// one name or two, after a verb of one word or more.
func TestTitleQuotesEachName(t *testing.T) {
	for label, want := range map[string]string{
		`park "api-fix"`:             "Park “api-fix”",
		`rename "alpha" to "beta"`:   "Rename “alpha” to “beta”",
		`stop promoting "a \"b\" c"`: "Stop promoting “a \"b\" c”",
		`reorder "back\\slash"`:      "Reorder “back\\slash”",
		`start "half`:                `Start "half`,
		"freeze":                     "Freeze",
		`rename "☀ sun" to "moon ☾"`: "Rename “☀ sun” to “moon ☾”",
		// Freezing or thawing them all names its sessions.
		`freeze "a", "b" and "c"`:       "Freeze “a”, “b” and “c”",
		`thaw "a", "b", "c" and 2 more`: "Thaw “a”, “b”, “c” and 2 more",
	} {
		if got := Title(label); got != want {
			t.Errorf("Title(%s) = %s, want %s", label, got, want)
		}
	}
}

// TestAPluginsWordStartsASession: a word of a plugin of yours (DESIGN
// §4.17) starts a session on the plugin's skill, in its folder in place
// when it names one, with the menus' agent, model and tutor mode but never
// their repo; alone, it starts the skill with the word's title; off, it
// says why; and the list of commands names it.
func TestAPluginsWordStartsASession(t *testing.T) {
	v := view()
	v.Words = []Word{
		{Name: "grants", Plugin: "grants-app", Title: "Grant work", Skill: "grants"},
		{Name: "invoice", Plugin: "invoices", Title: ":invoice", Dir: "/home/alice/invoices"},
		{Name: "crm", Plugin: "crm", Title: ":crm", Off: ":crm is off, as the crm plugin is: `irie plugins on crm` turns it on."},
	}
	menus := InputArgs{Repo: "/home/alice/scratch", InPlace: true, Profile: "haiku", Model: "sonnet", Tutor: "explain", Session: "s1", Space: "work"}
	for _, c := range []struct {
		text string
		want SpawnArgs
	}{
		{":grants find arts grants\nclosing this winter", SpawnArgs{Task: "find arts grants\nclosing this winter", Skill: "grants", Profile: "haiku", Model: "sonnet", Tutor: "explain", Space: "work", After: "s1"}},
		{":grants +sonnet what's due", SpawnArgs{Task: "what's due", Skill: "grants", Profile: "sonnet", Model: "sonnet", Tutor: "explain", Space: "work", After: "s1"}},
		{":grants @~/Documents draft an outline", SpawnArgs{Task: "draft an outline", Repo: "/home/alice/Documents", Skill: "grants", Profile: "haiku", Model: "sonnet", Tutor: "explain", Space: "work", After: "s1"}},
		{":grants", SpawnArgs{Task: "/" + brand.Slug + ":grants", Name: "Grant work", Skill: "grants", Profile: "haiku", Model: "sonnet", Tutor: "explain", Space: "work", After: "s1"}},
		{":invoice bill the March work", SpawnArgs{Task: "bill the March work", Repo: "/home/alice/invoices", InPlace: true, Profile: "haiku", Model: "sonnet", Tutor: "explain", Space: "work", After: "s1"}},
	} {
		in := menus
		in.Text = c.text
		st, err := Read(in, v)
		if err != nil || st.Op != OpSpawn || !reflect.DeepEqual(st.Args, c.want) {
			t.Errorf("%q: %s %+v, %v\nwant spawn %+v", c.text, st.Op, st.Args, err, c.want)
		}
	}
	for _, c := range []struct{ text, want string }{
		{":invoice", ":invoice takes a task: say what its session should do, as :invoice and then the task."},
		{":invoice @web bill it", ":invoice runs its task in /home/alice/invoices, so it takes no @repo."},
		{":crm add a lead", ":crm is off, as the crm plugin is: `irie plugins on crm` turns it on."},
	} {
		in := menus
		in.Text = c.text
		if _, err := Read(in, v); code(err) != CodeBadArgs || err.Error() != c.want {
			t.Errorf("%q: %v, want %q", c.text, err, c.want)
		}
	}
	_, err := Read(InputArgs{Text: ":grantz find"}, v)
	if err == nil || !strings.HasSuffix(err.Error(), ":open FILE[:LINE], :grants [TASK], :invoice [TASK].") {
		t.Errorf(":grantz: %v", err)
	}
	// Irie's own commands come first, and no word may take their names.
	for _, name := range []string{"close", "write", "markets", "undo", "move", "open", "yoink", "jammin"} {
		if !IsCommand(name) {
			t.Errorf("IsCommand(%q) = false", name)
		}
	}
	for _, name := range []string{"grants", "clos", "writer", ""} {
		if IsCommand(name) {
			t.Errorf("IsCommand(%q) = true", name)
		}
	}
}

// :reroute moves the request the selected session holds, one that came
// through the front door, to the session it names, or to a new one.
func TestReadReroutes(t *testing.T) {
	v := view()
	st, err := Read(InputArgs{Text: ":reroute new", Session: "s1"}, v)
	if err != nil || st.Op != OpReroute || !reflect.DeepEqual(st.Args, RerouteArgs{Session: "s1", To: ForwardTo}) || st.Session == nil || st.Session.ID != "s1" {
		t.Errorf(":reroute new: %+v, %v", st, err)
	}
	st, err = Read(InputArgs{Text: ":reroute parser", Session: "s1"}, v)
	if err != nil || !reflect.DeepEqual(st.Args, RerouteArgs{Session: "s1", To: "s2"}) {
		t.Errorf(":reroute parser: %+v, %v", st, err)
	}
	// Another machine's session holds none of this machine's requests.
	v.Sessions = append(v.Sessions, Session{ID: "Asahi/s9", Name: "kiosk", Host: "Asahi"})
	if _, err := Read(InputArgs{Text: ":reroute parser", Session: "Asahi/s9"}, v); code(err) != CodeBadArgs {
		t.Errorf(":reroute from another machine's: %v", err)
	}
	if !IsCommand("reroute") {
		t.Error("IsCommand(reroute) = false")
	}
}

// :unlead takes the selected session out from under its lead, and :lead
// puts it under the session it names, never itself.
func TestReadLeadsAndUnleads(t *testing.T) {
	v := view()
	v.Sessions[1].Lead = "s1"
	st, err := Read(InputArgs{Text: ":unlead", Session: "s2"}, v)
	if err != nil || st.Op != OpLead || !reflect.DeepEqual(st.Args, LeadArgs{Sessions: []string{"s2"}}) || st.Lead != nil {
		t.Errorf(":unlead: %+v, %v", st, err)
	}
	st, err = Read(InputArgs{Text: ":lead fix login", Session: "s2"}, v)
	if err != nil || st.Lead == nil || st.Lead.ID != "s1" {
		t.Errorf(":lead fix login: %+v, %v", st, err)
	}
	// Another machine's session neither goes under one nor leads one.
	v.Sessions = append(v.Sessions, Session{ID: "Asahi/s9", Name: "kiosk", Host: "Asahi"})
	if _, err := Read(InputArgs{Text: ":lead kiosk", Session: "s1"}, v); code(err) != CodeNotFound {
		t.Errorf(":lead kiosk: %v", err)
	}
	if _, err := Read(InputArgs{Text: ":lead parser", Session: "Asahi/s9"}, v); code(err) != CodeBadArgs {
		t.Errorf(":lead from another machine's session: %v", err)
	}
}
