package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"text/tabwriter"
	"time"

	irie "github.com/irie-people/irie/core"
	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/ipc"
	"github.com/irie-people/irie/internal/localmodel"
	"github.com/irie-people/irie/internal/paths"
	"github.com/irie-people/irie/internal/plugins"
	"github.com/irie-people/irie/internal/rebuild"
)

const ctlUsage = `usage: ` + brand.Slug + ` ctl <command>

  ` + brand.Slug + ` ctl list [--json]                 the sessions and their states
  ` + brand.Slug + ` ctl spawn [--wait] [--force] [--top] [--cwd DIR] [--name NAME] [--space NAME] [--group NAME] [--lead SESSION|none] [@REPO[!]] [+PROFILE] TASK...
                                         start a task and print its session id,
                                         starting ` + brand.Name + ` if needed. @REPO runs it in
                                         a new worktree of that repo, @REPO! in the
                                         repo's own checkout; +PROFILE picks the
                                         agent, +ollama:MODEL a local model. TASK -
                                         reads the task from stdin. --wait waits
                                         until the agent is ready, and fails if it
                                         is not; --force spawns a local profile even
                                         when its context or memory falls short;
                                         --space starts it in the space of that
                                         name, made when none has it (else in the
                                         space of the session this runs in, or the
                                         first); --group puts it in the group of
                                         that name or path, Work/Sidebar, in its
                                         space, made when none has it (else it goes
                                         in the group of the session this runs in);
                                         --top sends it to the top, first in
                                         Pinned, and boosts it. Run in a session,
                                         it goes under that session, which the
                                         sidebars draw it under, as its helpers;
                                         --lead puts it under another, by id or
                                         name, and --lead none under none
  ` + brand.Slug + ` ctl input [--json] [--top] [--session SESSION] TEXT...
                                         type to ` + brand.Name + ` as into a task bar, and
                                         print what it says: a task with its @
                                         and + words, a question such as "hows
                                         the parser?", or a : command, which acts
                                         on SESSION, by id or name. TEXT - reads
                                         stdin. --top sends a task to the top, as
                                         the Mac app's Send to Top does
  ` + brand.Slug + ` ctl history [--json] [QUERY...]   the sessions that closed, newest first, whose
                                         name or id has every QUERY word. With
                                         spawn.close_when_done a finished session
                                         closes itself, so the sidebar has no
                                         To verify group: look here instead
  ` + brand.Slug + ` ctl find [--json] [-n N] WORDS...
                                         the sessions, open or closed, most like
                                         WORDS by their names, their tasks and what
                                         their agents said last, by words and by
                                         meaning (route.embed's model): each with
                                         whether reopen can bring it back and the
                                         start of what its agent said
  ` + brand.Slug + ` ctl dog [--json]                  the jots that are not through: those whose
                                         turn is over but whose work is not committed,
                                         or not yet in their repo's land branch
                                         (dog.land), with those that closed on their
                                         own in the last day. A jot you close is
                                         done, listed only for a week after, when
                                         you closed it with commits not landed
` + rebuildsUsage + costsUsage + materializeUsage + chainUsage + `  ` + brand.Slug + ` ctl arch [--json]                 ` + brand.Name + `'s arch agents: each one's icon, name
                                         and work, what he does now, and what you
                                         can do with him
  ` + brand.Slug + ` ctl gabriel [on|off|boost [--for 30m]|boost always|boost off] [--json]
                                         ` + brand.Gabriel + `: whether you are at the computer
                                         and it is busy, what is in your focus,
                                         and the sessions and apps he holds back
                                         for it; on and off turn him on or off
                                         (arch.gabriel.on); boost gives your focus
                                         the machine first for a while (an hour,
                                         arch.gabriel.boost) busy or not, and frees
                                         idle local models; boost always puts it
                                         first whenever you are at the computer
                                         (arch.gabriel.always); boost off ends
                                         either
  ` + brand.Slug + ` ctl raphael [look|fix N [--yes]|mine N|on|off] [--json]
                                         ` + brand.Raffi + `: what ` + brand.His + ` last look over
                                         your Mac found, with ` + brand.His + ` advice: what runs
                                         hot, memory and swap, the disk and the
                                         caches safe to clear, startup items with
                                         warning signs, macOS's protections, and
                                         what he restarted when it stopped
                                         answering. look has him look again; fix N
                                         shows what finding N's fix runs and runs
                                         it on your OK; mine N tells him a startup
                                         item is yours; on and off turn him on or
                                         off (arch.raphael.on)
` + councilUsage + lessonsUsage + sleepHelp + agentsHelp + `  ` + brand.Slug + ` ctl trod [on|off|now [--until HH:MM]|stop] [--json]
                                         the trod bot: whether it works now,
                                         the rules and guidelines it gives each
                                         agent it sends on, and what it did
                                         tonight or last night; on and off turn
                                         it on or off (trod.on); now starts a
                                         run at once, which goes on while you
                                         watch until no session has work left
                                         or the plan is as full as it may get;
                                         stop ends it
  ` + brand.Slug + ` ctl close [SESSION]               close a session, by id or name, or with
                                         none the one this runs in: an agent
                                         closes its own once you approve its
                                         work. It is done: the jot dog lets it
                                         be. history lists it and reopen
                                         brings it back. It never waits: what
                                         of its work has not landed it says
  ` + brand.Slug + ` ctl reopen [--rest] [--lost [--awake] | SESSION]
                                         bring a closed session back, by id or name
                                         (the one closed last with none), carrying
                                         on its conversation; prints its new id.
                                         --rest brings it back resting: its card,
                                         with no agent until it is opened or sent a
                                         message. --lost brings back every session
                                         the last restart lost, in its place,
                                         pinned, parked or frozen as it was: those
                                         at work, or boosted, with their agents,
                                         one at a time, and the rest resting;
                                         --awake starts every one's agent
` + worktreesUsage + `  ` + brand.Slug + ` ctl show [--focus] SESSION        show a session in the slot
  ` + brand.Slug + ` ctl card KIND [SESSION]           show a card of KIND (terminal, browser, code,
                                         or a plugin's: ` + brand.Slug + ` ctl card lists them) beside
                                         SESSION, the one this runs in by default, in
                                         the Mac app's panes; the app alone reads what
                                         it shows. KIND may be a plugin's web pane,
                                         PLUGIN.PANE or PLUGIN, whose page the card shows
  ` + brand.Slug + ` ctl open [--code] FILE[:LINE[:COL]] [SESSION]
                                         show a file in a code card beside SESSION,
                                         the one this runs in by default, in the
                                         Mac app's panes, at LINE and COL: the
                                         user reads and edits it there. A file a
                                         plugin's web pane opens, by its ending,
                                         shows on that pane's card instead, unless
                                         --code
  ` + brand.Slug + ` ctl rename SESSION NAME...        rename a session, by its id or name,
                                         and print the name it got: numbered
                                         when another session has it
  ` + brand.Slug + ` ctl flip                          flip the slot between the shown session's
                                         conversation and its raw terminal
  ` + brand.Slug + ` ctl send SESSION TEXT...          type a message to a session's agent, by
                                         id or name, as a person would; TEXT -
                                         reads stdin
  ` + brand.Slug + ` ctl forward WORDS SESSION|new [+PROFILE] [@REPO[!]] [--space NAME] [--lead SESSION] [--why TEXT...]
                                         hand on the user's words that came
                                         through the front door, by their id,
                                         to a session, by id or name, or to a
                                         new one, as the user's own (DESIGN
                                         §4.25)
  ` + brand.Slug + ` ctl reroute WORDS|SESSION SESSION|new [+PROFILE] [@REPO[!]] [--space NAME] [--lead SESSION]
                                         move a request that came through the
                                         front door, by its words' id or the
                                         session it is in, to another session
                                         or a new one: yours to do, never an
                                         agent's (DESIGN §4.25)
  ` + brand.Slug + ` ctl continue SESSION              send a session's agent on, by id or
                                         name: type "continue" and Enter, only
                                         while its prompt shows with nothing
                                         typed in it
  ` + brand.Slug + ` ctl conversation [--json] [--follow] SESSION
                                         print a session's conversation, read
                                         from its transcript; --follow keeps
                                         printing what changes
  ` + brand.Slug + ` ctl watch [--session SESSION]     print events as NDJSON until interrupted
  ` + brand.Slug + ` ctl move [--wait] [+PROFILE] SESSION
                                         carry an idle Claude Code session that
                                         runs outside ` + brand.Name + ` on in ` + brand.Name + `, and print
                                         its new session id. SESSION is its id or
                                         name, as ctl list shows it under OUTSIDE
  ` + brand.Slug + ` ctl local [--json]                the local Ollama server, the machine's
                                         memory, and each model weighed against it
  ` + brand.Slug + ` ctl preflight [--model MODEL] [--force] [PROFILE]
                                         check a local profile's model (default
                                         +local) as a spawn would, loading it
  ` + brand.Slug + ` ctl route [--json] [--wait D] TASK...
                                         where +auto would run a task, and why:
                                         each profile's accuracy for the task's
                                         class, its cost, its cost per success and
                                         how long it takes to answer; --wait as a
                                         subtask its caller waits D for
  ` + brand.Slug + ` ctl route --label small|medium|hard TASK... | --import FILE
                                         give tasks their classes: a task takes
                                         the class of the nearest of them, by
                                         route.embed's model. FILE has JSON lines,
                                         each with text and class
  ` + brand.Slug + ` ctl delegate [--to PROFILE] [--mode MODE] [--timeout D] TASK...
                                         from an agent: run a subtask in this
                                         directory on the cheapest profile accurate
                                         enough for it that answers within D, wait,
                                         and print its result. One still at work
                                         at D is stopped and handed on to the next.
                                         Exits 3 when it needs a stronger model
                                         than the caller's cheaper ones, 4 when it
                                         is still running at the timeout and no
                                         other profile can take it over
  ` + brand.Slug + ` ctl rate SESSION good|bad         rate a session's work; the router learns
                                         each profile's accuracy from it
  ` + brand.Slug + ` ctl bench [--runs N] [--judge PROFILE] [--wait] [^HOST] [+PROFILE] [@REPO] TASK...
                                         run a task on several sessions of one
                                         profile (default the first local one),
                                         here or on HOST; a judge then scores
                                         each, makes the one result and rewrites
                                         the profile's playbook. With no task,
                                         list the benches
  ` + brand.Slug + ` ctl perf [--json]                 the core's own counters since it started:
                                         each request and how long it took, waits
                                         on its lock, frames sent, ticks, and its
                                         runs of claude agents. go run ./tools/perf
                                         reports one window of them
` + controlUsage + spacesUsage + contextUsage + psUsage + raceUsage + zenUsage + foundingUsage

// ctl is `irie ctl`: Irie from scripts, through the core's socket.
func ctl(args []string) error {
	if len(args) == 0 {
		return errors.New(ctlUsage)
	}
	switch args[0] {
	case "list":
		return ctlList(args[1:])
	case "spawn":
		return ctlSpawn(args[1:])
	case "input":
		return ctlInput(args[1:])
	case "history":
		return ctlHistory(args[1:])
	case "find":
		return ctlFind(args[1:])
	case "chain":
		return ctlChain(args[1:])
	case "close":
		return ctlClose(args[1:])
	case "reopen":
		return ctlReopen(args[1:])
	case "worktrees":
		return ctlWorktrees(args[1:])
	case "dog":
		return ctlDog(args[1:])
	case "rebuilds":
		return ctlRebuilds(args[1:])
	case "costs":
		return ctlCosts(args[1:])
	case "materialize":
		return ctlMaterialize(args[1:])
	case "zen":
		return ctlZen(args[1:])
	case "charters", "founding":
		return ctlFounding(args[1:])
	case "schools":
		return ctlSchools(args[1:])
	case "trod":
		return ctlTrod(args[1:])
	case "gabriel":
		return ctlGabriel(args[1:])
	case "raphael", "raffi":
		return ctlRaphael(args[1:])
	case "council", "ragu", "raguel":
		return ctlCouncil(args[1:])
	case "lessons", "lesson":
		return ctlLessons(args[1:])
	case "sleep":
		return ctlSleep(args[1:])
	case "agents":
		return ctlAgents(args[1:])
	case "arch":
		return ctlArch(args[1:])
	case "show":
		return ctlShow(args[1:])
	case "rename":
		return ctlRename(args[1:])
	case "conversation":
		return ctlConversation(args[1:])
	case "send":
		return ctlSend(args[1:])
	case "forward":
		return ctlForward(args[1:])
	case "reroute":
		return ctlReroute(args[1:])
	case "continue":
		return ctlContinue(args[1:])
	case "flip":
		return ctlFlip(args[1:])
	case "watch":
		return ctlWatch(args[1:])
	case "move":
		return ctlMove(args[1:])
	case "local":
		return ctlLocal(args[1:])
	case "preflight":
		return ctlPreflight(args[1:])
	case "route":
		return ctlRoute(args[1:])
	case "delegate":
		return ctlDelegate(args[1:])
	case "bench":
		return ctlBench(args[1:])
	case "rate":
		return ctlRate(args[1:])
	case "perf":
		return ctlPerf(args[1:])
	case "freeze", "thaw":
		return ctlFreeze(args[1:], args[0] == "freeze")
	case "rest", "wake":
		return ctlRest(args[1:], args[0] == "rest")
	case "boost", "unboost", "promote", "unpromote":
		return ctlPromote(args[0], args[1:])
	case "reorder":
		return ctlReorder(args[1:])
	case "park", "unpark":
		return ctlPark(args[1:], args[0] == "park")
	case "pin", "unpin":
		return ctlPin(args[1:], args[0] == "pin")
	case "group":
		return ctlGroup(args[1:])
	case "ungroup":
		return ctlUngroup(args[1:])
	case "lead":
		return ctlLead(args[1:])
	case "unlead":
		return ctlUnlead(args[1:])
	case "nest":
		return ctlNest(args[1:])
	case "spaces":
		return ctlSpaces(args[1:])
	case "space":
		return ctlSpace(args[1:])
	case "ctx", "context":
		return ctlContext(args[1:])
	case "fork":
		return ctlFork(args[1:])
	case "card":
		return ctlCard(args[1:])
	case "open":
		return ctlOpen(args[1:])
	case "ps":
		return ctlPs(args[1:])
	case "race":
		return ctlRace(args[1:])
	}
	return fmt.Errorf("unknown ctl command %q\n\n%s", args[0], ctlUsage)
}

// socket is the core's socket. A core that does not answer is an error
// that says how to start one.
func socket() (string, error) {
	p, err := paths.FromEnv()
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(p.Socket()); err != nil {
		return "", errors.New(brand.Name + " is not running; `" + brand.Slug + " up` starts it")
	}
	return p.Socket(), nil
}

func ctlList(args []string) error {
	fs := flag.NewFlagSet("ctl list", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "print the list as JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	sock, err := socket()
	if err != nil {
		return err
	}
	var r ipc.ListResult
	if err := ipc.Call(sock, 5*time.Second, ipc.OpList, nil, &r); err != nil {
		return err
	}
	if *asJSON {
		return json.NewEncoder(os.Stdout).Encode(r)
	}
	return printList(os.Stdout, r)
}

// printList prints the list as text, in the sidebars' order: the sessions
// that are not parked, then the parked ones, each paired machine's and
// those that run outside Irie, each under a heading of their own. A session
// under a lead comes just after it, its name a step in for each lead above
// it, as the sidebars draw it (DESIGN §4.1, "Under a lead").
func printList(w io.Writer, r ipc.ListResult) error {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	lead := map[string]string{}
	for _, s := range r.Sessions {
		lead[s.ID] = s.Lead
	}
	// depth is how many leads are above id, bounded as the core bounds them.
	depth := func(id string) int {
		n := 0
		for l := lead[id]; l != "" && n < ipc.MaxLeadDepth; l = lead[l] {
			n++
		}
		return n
	}
	rows := func(list []ipc.Session) {
		fmt.Fprintln(tw, "SESSION\tSTATE\tNAME\tDETAIL")
		for _, s := range list {
			detail := s.Detail
			// What its card says of its prompt-cache rebuilds today.
			if r := s.Rebuilds; r != nil && r.Words != "" {
				detail = strings.TrimPrefix(detail+" · "+r.Words, " · ")
			}
			// What its card says of an advisory for its harness or a
			// package its lock names (DESIGN §4.21).
			if l := s.Lock; l != nil && l.Words != "" {
				detail = strings.TrimPrefix(detail+" · "+l.Words, " · ")
			}
			name := s.Name
			if d := depth(s.ID); d > 0 {
				name = strings.Repeat("  ", d-1) + "└ " + name
			}
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", s.ID, s.State, name, detail)
		}
	}
	var rest, parked []ipc.Session
	var hosts []string
	byHost := map[string][]ipc.Session{}
	for _, s := range r.Sessions {
		switch {
		case s.Parked:
			parked = append(parked, s)
		case s.Host != "":
			if _, ok := byHost[s.Host]; !ok {
				hosts = append(hosts, s.Host)
			}
			byHost[s.Host] = append(byHost[s.Host], s)
		default:
			rest = append(rest, s)
		}
	}
	rows(rest)
	if len(parked) > 0 {
		fmt.Fprintln(tw, "\nPARKED")
		rows(parked)
	}
	// A paired machine's sessions (DESIGN §2.8), in the order it keeps.
	for _, h := range hosts {
		fmt.Fprintln(tw, "\nON "+strings.ToUpper(h))
		rows(byHost[h])
	}
	// Claude Code sessions that run outside Irie, under a heading of their
	// own; ctl move takes them by id or name.
	if len(r.Outside) > 0 || r.OutsideProblem != "" {
		fmt.Fprintln(tw, "\nOUTSIDE "+strings.ToUpper(brand.Name))
		if r.OutsideProblem != "" {
			fmt.Fprintln(tw, r.OutsideProblem)
		}
	}
	if len(r.Outside) > 0 {
		fmt.Fprintln(tw, "SESSION\tSTATUS\tKIND\tNAME\tCWD")
		for _, o := range r.Outside {
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", or(o.VendorID, "-"), or(o.Status, "-"), o.Kind, or(o.Name, "-"), o.Cwd)
		}
	}
	return tw.Flush()
}

// ctlRename renames one of Irie's sessions, which it finds by id or name.
// ctlInput types to Irie as a task bar does, and prints what the core
// said: the same words, read the same way, as in every client.
func ctlInput(args []string) error {
	fs := flag.NewFlagSet("ctl input", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "print the core's reply as JSON")
	session := fs.String("session", "", "the session a : command acts on, by id or name")
	top := fs.Bool("top", false, "send a task to the top: first in Pinned, and boosted")
	if err := fs.Parse(args); err != nil {
		return err
	}
	text := strings.Join(fs.Args(), " ")
	if text == "-" {
		b, err := io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}
		text = string(b)
	}
	if strings.TrimSpace(text) == "" {
		return errors.New("usage: " + brand.Slug + " ctl input [--json] [--top] [--session SESSION] TEXT...")
	}
	sock, err := socket()
	if err != nil {
		return err
	}
	in := ipc.InputArgs{Text: text, Session: *session, Top: *top}
	if *session != "" {
		var l ipc.ListResult
		if err := ipc.Call(sock, 5*time.Second, ipc.OpList, nil, &l); err != nil {
			return err
		}
		for _, s := range l.Sessions {
			if s.Name == *session {
				in.Session = s.ID
			}
		}
	}
	// What was typed may start a task, which may make a worktree first.
	var r ipc.InputResult
	if err := ipc.Call(sock, 10*time.Minute, ipc.OpInput, in, &r); err != nil {
		return err
	}
	if *asJSON {
		return json.NewEncoder(os.Stdout).Encode(r)
	}
	fmt.Println(r.Text)
	// A question waits for an answer in the sidebar or the app; nothing
	// changed yet.
	if r.Did == ipc.InputAsked && r.Choice != nil {
		for _, o := range r.Choice.Options {
			fmt.Printf("  %s: %s\n", o.Label, o.Detail)
		}
	}
	return nil
}

func ctlRename(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: " + brand.Slug + " ctl rename SESSION NAME...")
	}
	sock, err := socket()
	if err != nil {
		return err
	}
	var l ipc.ListResult
	if err := ipc.Call(sock, 5*time.Second, ipc.OpList, nil, &l); err != nil {
		return err
	}
	id := args[0]
	for _, s := range l.Sessions {
		if s.Name == args[0] {
			id = s.ID
		}
	}
	var r ipc.RenameResult
	if err := ipc.Call(sock, 5*time.Second, ipc.OpRename, ipc.RenameArgs{Session: id, Name: strings.Join(args[1:], " ")}, &r); err != nil {
		return err
	}
	fmt.Println(r.Session.Name)
	return nil
}

func or(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

// ctlMove moves a session that runs outside Irie in. It finds the session
// by its full id, its short id or its name in the core's list.
func ctlMove(args []string) error {
	const usage = "usage: " + brand.Slug + " ctl move [--wait] [+PROFILE] SESSION"
	fs := flag.NewFlagSet("ctl move", flag.ContinueOnError)
	wait := fs.Bool("wait", false, "wait until the moved session is ready, and fail if it is not")
	if err := fs.Parse(args); err != nil {
		return err
	}
	rest, profile := fs.Args(), ""
	if len(rest) > 0 && strings.HasPrefix(rest[0], "+") {
		profile, rest = rest[0][1:], rest[1:]
	}
	if len(rest) != 1 || rest[0] == "" {
		return errors.New(usage)
	}
	if err := up(nil); err != nil {
		return err
	}
	cfg, p, err := load()
	if err != nil {
		return err
	}
	var r ipc.ListResult
	if err := ipc.Call(p.Socket(), 15*time.Second, ipc.OpList, nil, &r); err != nil {
		return err
	}
	id, err := pickOutside(r, rest[0])
	if err != nil {
		return err
	}
	var res ipc.MoveResult
	if err := ipc.Call(p.Socket(), spawnTimeout, ipc.OpMove, ipc.MoveArgs{VendorID: id, Profile: profile}, &res); err != nil {
		return err
	}
	fmt.Println(res.Session.ID)
	if !*wait {
		return nil
	}
	return waitReady(p.Socket(), res.Session.ID, cfg.Spawn.ReadyTimeout+5*time.Second)
}

// pickOutside returns the vendor id of the outside session that what names:
// its full id, its short id, or its name when only one has it. A full id
// that is not listed goes to the core as it is, which says why it cannot
// move.
func pickOutside(r ipc.ListResult, what string) (string, error) {
	var named []ipc.OutsideSession
	for _, o := range r.Outside {
		switch {
		case o.VendorID == what || o.ID == what && o.VendorID != "":
			return o.VendorID, nil
		case o.Name == what:
			named = append(named, o)
		}
	}
	switch len(named) {
	case 1:
		if named[0].VendorID == "" {
			return "", fmt.Errorf("%s has no session id yet, so it cannot move", what)
		}
		return named[0].VendorID, nil
	case 0:
		if len(what) == 36 && strings.Count(what, "-") == 4 {
			return what, nil
		}
		msg := fmt.Sprintf("no Claude Code session %q runs outside "+brand.Name+"; `"+brand.Slug+" ctl list` shows them", what)
		if r.OutsideProblem != "" {
			msg += " (" + r.OutsideProblem + ")"
		}
		return "", errors.New(msg)
	}
	var ids []string
	for _, o := range named {
		ids = append(ids, or(o.VendorID, "-")+" in "+o.Cwd)
	}
	return "", fmt.Errorf("%d sessions are named %q; give one's id: %s", len(named), what, strings.Join(ids, ", "))
}

// spawnTimeout bounds a spawn, which may make a worktree and check out its
// submodules first.
const spawnTimeout = 10 * time.Minute

func ctlSpawn(args []string) error {
	fs := flag.NewFlagSet("ctl spawn", flag.ContinueOnError)
	cwd := fs.String("cwd", "", "run the task in this directory")
	name := fs.String("name", "", "name the session")
	wait := fs.Bool("wait", false, "wait until the agent is ready, and fail if it is not")
	force := fs.Bool("force", false, "spawn a local profile even when its context or memory falls short")
	space := fs.String("space", "", "start the session in the space of this name, made when none has it")
	group := fs.String("group", "", "put the session in the group of this name, made when none has it")
	top := fs.Bool("top", false, "send the session to the top: first in Pinned, and boosted")
	lead := fs.String("lead", "", "put the session under this session, by id or name (else under the one this runs in), or none")
	if err := fs.Parse(args); err != nil {
		return err
	}
	// The @ and + tokens of the command bar may lead the task.
	home, _ := os.UserHomeDir()
	var a ipc.SpawnArgs
	words, err := irie.SpawnTokens(&a, fs.Args(), home)
	if err != nil {
		return err
	}
	task := strings.Join(words, " ")
	if task == "-" {
		b, err := io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}
		task = string(b)
	}
	if strings.TrimSpace(task) == "" {
		return errors.New("usage: " + brand.Slug + " ctl spawn [--wait] [--force] [--top] [--cwd DIR] [--name NAME] [--space NAME] [--group NAME] [--lead SESSION|none] [@REPO[!]] [+PROFILE] TASK...")
	}
	if *cwd != "" && a.Repo != "" {
		return errors.New("--cwd runs a task in place, so it cannot go with @REPO")
	}
	dir := *cwd
	if dir != "" && dir != "~" && !strings.HasPrefix(dir, "~/") {
		abs, err := filepath.Abs(dir)
		if err != nil {
			return err
		}
		dir = abs
	}
	// A script can spawn with no window open.
	if err := up(nil); err != nil {
		return err
	}
	cfg, p, err := load()
	if err != nil {
		return err
	}
	a.Task, a.Cwd, a.Name, a.Force, a.Group, a.Top = task, dir, *name, *force, strings.TrimSpace(*group), *top
	a.Space = strings.TrimSpace(*space)
	// An agent's spawn goes beside its own session when ui.new_tabs is
	// next, and under it (DESIGN §4.1, "Under a lead").
	a.After = os.Getenv(brand.Env("SESSION"))
	if a.Lead, err = spawnLead(p.Socket(), *lead, a.After); err != nil {
		return err
	}
	var r ipc.SpawnResult
	if err := ipc.Call(p.Socket(), spawnTimeout, ipc.OpSpawn, a, &r); err != nil {
		return err
	}
	fmt.Println(r.Session.ID)
	if !*wait {
		return nil
	}
	// The core marks a spawn stalled at the ready timeout, within a tick.
	return waitReady(p.Socket(), r.Session.ID, cfg.Spawn.ReadyTimeout+5*time.Second)
}

// spawnLead is the session a spawn goes under: the one flag names, by id
// or name, none for "none", or with no flag own, the session it runs in.
func spawnLead(sock, flag, own string) (string, error) {
	switch flag = strings.TrimSpace(flag); {
	case flag == "":
		return own, nil
	case strings.EqualFold(flag, "none"):
		return "", nil
	}
	var l ipc.ListResult
	if err := ipc.Call(sock, 5*time.Second, ipc.OpList, nil, &l); err != nil {
		return "", err
	}
	return sessionTarget("spawn", []string{flag}, "", l.Sessions)
}

// waitReady waits until a new session leaves starting, and fails unless
// the agent came up.
func waitReady(sock, id string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		var r ipc.ListResult
		if err := ipc.Call(sock, 5*time.Second, ipc.OpList, nil, &r); err != nil {
			return err
		}
		for _, s := range r.Sessions {
			if s.ID != id || s.State == ipc.StateStarting {
				continue
			}
			switch s.State {
			case ipc.StateFailed, ipc.StateStalled, ipc.StateExited:
				msg := fmt.Sprintf("%s %s: %s", s.Name, s.State, s.Detail)
				for _, l := range s.Tail {
					msg += "\n  " + l
				}
				return errors.New(msg)
			}
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("session %s did not start within %v", id, timeout)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func ctlShow(args []string) error {
	fs := flag.NewFlagSet("ctl show", flag.ContinueOnError)
	focus := fs.Bool("focus", false, "also move the focus to the slot")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("usage: " + brand.Slug + " ctl show [--focus] SESSION")
	}
	sock, err := socket()
	if err != nil {
		return err
	}
	return ipc.Call(sock, 10*time.Second, ipc.OpShow, ipc.ShowArgs{Session: fs.Arg(0), Focus: *focus}, nil)
}

func ctlWatch(args []string) error {
	fs := flag.NewFlagSet("ctl watch", flag.ContinueOnError)
	session := fs.String("session", "", "only this session's events")
	if err := fs.Parse(args); err != nil {
		return err
	}
	sock, err := socket()
	if err != nil {
		return err
	}
	c, err := ipc.Dial(sock, time.Second)
	if err != nil {
		return err
	}
	defer c.Close()
	frames, err := c.Subscribe(ipc.SubscribeArgs{Events: true, Session: *session})
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	for f := range frames {
		if f.T == ipc.FrameEvent && f.Event != nil {
			if err := enc.Encode(f.Event); err != nil {
				return err
			}
		}
	}
	return errors.New("the core went away")
}

func ctlConversation(args []string) error {
	fs := flag.NewFlagSet("ctl conversation", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "print each conversation or frame as JSON")
	follow := fs.Bool("follow", false, "keep printing what changes")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("usage: " + brand.Slug + " ctl conversation [--json] [--follow] SESSION")
	}
	sock, err := socket()
	if err != nil {
		return err
	}
	print := func(cv ipc.Conversation) error {
		if *asJSON {
			return json.NewEncoder(os.Stdout).Encode(cv)
		}
		if cv.Reset && len(cv.Items) == 0 && cv.Transcript == "" {
			fmt.Println("(no transcript: this session started before " + brand.Name + " followed transcripts; its terminal has everything)")
		}
		for _, it := range cv.Items {
			fmt.Println(conversationLine(it))
		}
		if cv.Needs != nil {
			fmt.Println(conversationLine(*cv.Needs))
		}
		return nil
	}
	if !*follow {
		var cv ipc.Conversation
		if err := ipc.Call(sock, 10*time.Second, ipc.OpConversation, ipc.ConversationArgs{Session: fs.Arg(0)}, &cv); err != nil {
			return err
		}
		return print(cv)
	}
	c, err := ipc.Dial(sock, time.Second)
	if err != nil {
		return err
	}
	defer c.Close()
	frames, err := c.Subscribe(ipc.SubscribeArgs{Session: fs.Arg(0), Conversation: true})
	if err != nil {
		return err
	}
	for f := range frames {
		if f.T == ipc.FrameConversation && f.Conversation != nil {
			if err := print(*f.Conversation); err != nil {
				return err
			}
		}
	}
	return errors.New("the core went away")
}

// conversationLine is one item of a conversation as a line of text.
func conversationLine(it ipc.Item) string {
	first := func(s string) string {
		line, rest, _ := strings.Cut(strings.TrimSpace(s), "\n")
		if strings.TrimSpace(rest) != "" {
			line += " …"
		}
		return line
	}
	switch it.Kind {
	case ipc.ItemUser:
		return "You: " + first(it.Text)
	case ipc.ItemText:
		return "Claude: " + first(it.Text)
	case ipc.ItemNote:
		return "— " + it.Text
	case ipc.ItemNeeds:
		return "● " + it.Text
	}
	mark := map[string]string{ipc.ItemRunning: "…", ipc.ItemOK: "✓", ipc.ItemError: "✕", ipc.ItemStopped: "·"}[it.State]
	line := "  ▸ " + it.Phrase + "  " + mark
	if it.Ms > 0 {
		line += " " + (time.Duration(it.Ms) * time.Millisecond).Round(time.Second/10).String()
	}
	if it.Added > 0 || it.Removed > 0 {
		line += fmt.Sprintf(" +%d −%d", it.Added, it.Removed)
	}
	return line
}

// ctlForward hands on words that came through the front door (DESIGN
// §4.25), by their id, to a session, named by id or name, or to a new one.
// The session that runs it names itself, as only the one the words went to
// may hand them on.
// wordsID is the shape of the id of words that came through the front
// door: "w" and 12 base32 characters, as a session's id has "s".
var wordsID = regexp.MustCompile(`^w[0-9a-hjkmnp-tv-z]{12}$`)

// ctlReroute moves a request that came through the front door: the
// user's own routing, which the core refuses from an agent.
func ctlReroute(args []string) error {
	usage := errors.New("usage: " + brand.Slug + " ctl reroute WORDS|SESSION SESSION|new [+PROFILE] [@REPO[!]] [--space NAME] [--lead SESSION]")
	var a ipc.RerouteArgs
	var rest []string
	for i := 0; i < len(args); i++ {
		switch f := args[i]; {
		case f == "--space" || f == "--lead":
			if i+1 >= len(args) {
				return usage
			}
			if f == "--space" {
				a.Space = args[i+1]
			} else {
				a.Lead = args[i+1]
			}
			i++
		case len(f) > 1 && f[0] == '+':
			a.Profile = f[1:]
		case len(f) > 1 && f[0] == '@':
			a.Repo, a.InPlace = strings.TrimSuffix(f[1:], "!"), strings.HasSuffix(f, "!")
		default:
			rest = append(rest, f)
		}
	}
	if len(rest) != 2 {
		return usage
	}
	sock, err := socket()
	if err != nil {
		return err
	}
	if wordsID.MatchString(rest[0]) {
		a.Words = rest[0]
	} else {
		ids, err := groupTargets(sock, "reroute", rest[:1])
		if err != nil {
			return err
		}
		a.Session = ids[0]
	}
	a.To = rest[1]
	if a.To != ipc.ForwardTo {
		ids, err := groupTargets(sock, "reroute", []string{a.To})
		if err != nil {
			return err
		}
		a.To = ids[0]
	}
	if a.Lead != "" {
		ids, err := groupTargets(sock, "reroute", []string{a.Lead})
		if err != nil {
			return err
		}
		a.Lead = ids[0]
	}
	var r ipc.RerouteResult
	if err := ipc.Call(sock, 10*time.Minute, ipc.OpReroute, a, &r); err != nil {
		return err
	}
	fmt.Printf("Moved “%s” to %s (%s).\n", r.Title, r.Session.Name, r.Session.ID)
	if r.Untold != "" {
		fmt.Printf("%s wasn’t told: %s.\n", r.Left, r.Untold)
	}
	return nil
}

func ctlForward(args []string) error {
	usage := errors.New("usage: " + brand.Slug + " ctl forward WORDS SESSION|new [+PROFILE] [@REPO[!]] [--space NAME] [--lead SESSION] [--why TEXT...]")
	var a ipc.ForwardArgs
	var rest []string
	for i := 0; i < len(args); i++ {
		switch f := args[i]; {
		case f == "--space" || f == "--lead":
			if i+1 >= len(args) {
				return usage
			}
			if f == "--space" {
				a.Space = args[i+1]
			} else {
				a.Lead = args[i+1]
			}
			i++
		case f == "--why":
			a.Why = strings.Join(args[i+1:], " ")
			i = len(args)
		case len(f) > 1 && f[0] == '+':
			a.Profile = f[1:]
		case len(f) > 1 && f[0] == '@':
			a.Repo, a.InPlace = strings.TrimSuffix(f[1:], "!"), strings.HasSuffix(f, "!")
		default:
			rest = append(rest, f)
		}
	}
	if len(rest) != 2 {
		return usage
	}
	a.Words, a.To = rest[0], rest[1]
	sock, err := socket()
	if err != nil {
		return err
	}
	if a.To != ipc.ForwardTo {
		ids, err := groupTargets(sock, "forward", []string{a.To})
		if err != nil {
			return err
		}
		a.To = ids[0]
	}
	if a.Lead != "" {
		ids, err := groupTargets(sock, "forward", []string{a.Lead})
		if err != nil {
			return err
		}
		a.Lead = ids[0]
	}
	a.From = os.Getenv(brand.Env("SESSION"))
	var r ipc.ForwardResult
	if err := ipc.Call(sock, 10*time.Minute, ipc.OpForward, a, &r); err != nil {
		return err
	}
	fmt.Printf("%s: %s\n", r.Session.ID, r.Session.Name)
	return nil
}

// ctlSend types TEXT to the agent of SESSION, named by id or name, as close
// and park take it: an agent that started another names it as it named it.
func ctlSend(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: " + brand.Slug + " ctl send SESSION TEXT...")
	}
	text := strings.Join(args[1:], " ")
	if text == "-" {
		b, err := io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}
		text = string(b)
	}
	sock, err := socket()
	if err != nil {
		return err
	}
	ids, err := groupTargets(sock, "send", args[:1])
	if err != nil {
		return err
	}
	// An agent's message is its own, not the user's (DESIGN §4.25).
	return ipc.Call(sock, 10*time.Second, ipc.OpSend, ipc.SendArgs{Session: ids[0], Text: text, From: os.Getenv(brand.Env("SESSION"))}, nil)
}

// ctlContinue sends the agent of SESSION, by id or name, on.
func ctlContinue(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: " + brand.Slug + " ctl continue SESSION")
	}
	sock, err := socket()
	if err != nil {
		return err
	}
	ids, err := groupTargets(sock, "continue", args)
	if err != nil {
		return err
	}
	return ipc.Call(sock, 10*time.Second, ipc.OpContinue, ipc.ContinueArgs{Session: ids[0]}, nil)
}

// matchClosed are the closed sessions whose name or id holds every word of
// query, case folded, in the order given (newest first).
func matchClosed(closed []ipc.ClosedSession, query []string) []ipc.ClosedSession {
	var out []ipc.ClosedSession
	for _, c := range closed {
		hay := strings.ToLower(c.Name + " " + c.ID)
		ok := true
		for _, w := range query {
			ok = ok && strings.Contains(hay, strings.ToLower(w))
		}
		if ok {
			out = append(out, c)
		}
	}
	return out
}

// ctlHistory lists the sessions that closed, which reopen can bring back.
func ctlHistory(args []string) error {
	fs := flag.NewFlagSet("ctl history", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "print the closed sessions as JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	sock, err := socket()
	if err != nil {
		return err
	}
	var r ipc.ListResult
	if err := ipc.Call(sock, 5*time.Second, ipc.OpList, nil, &r); err != nil {
		return err
	}
	got := matchClosed(r.Closed, fs.Args())
	if *asJSON {
		if got == nil {
			got = []ipc.ClosedSession{}
		}
		return json.NewEncoder(os.Stdout).Encode(got)
	}
	if len(got) == 0 {
		fmt.Println("no closed sessions match")
		return nil
	}
	tw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "SESSION\tCLOSED\tNAME")
	for _, c := range got {
		closed := c.Closed.Local().Format("Jan 2 15:04")
		if c.Lost {
			// Its agent ended with Irie's tmux server, as in a restart.
			closed += " lost"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\n", c.ID, closed, c.Name)
	}
	return tw.Flush()
}

// ctlReopen brings a closed session back, found by id or name; with none
// named, the one closed last. --lost brings back what the last restart
// lost.
func ctlReopen(args []string) error {
	fs := flag.NewFlagSet("ctl reopen", flag.ContinueOnError)
	lost := fs.Bool("lost", false, "bring back every session the last restart lost: those at work with their agents, one at a time, the rest resting")
	awake := fs.Bool("awake", false, "with --lost, start every lost session's agent, not only those that were at work")
	rest := fs.Bool("rest", false, "bring it back resting, with no agent until it is opened or sent a message")
	if err := fs.Parse(args); err != nil {
		return err
	}
	args = fs.Args()
	if len(args) > 1 || *lost && (len(args) > 0 || *rest) || *awake && !*lost {
		return errors.New("usage: " + brand.Slug + " ctl reopen [--rest] [--lost [--awake] | SESSION]")
	}
	sock, err := socket()
	if err != nil {
		return err
	}
	if *lost {
		return reopenLost(sock, *awake)
	}
	// The closed list finds a session by name, and says what its next turn
	// will cost; with none named, reopen needs it only for the price.
	var l ipc.ListResult
	if err := ipc.Call(sock, 5*time.Second, ipc.OpList, nil, &l); err != nil && len(args) == 1 {
		return err
	}
	// With none named, the core reopens the session closed last, which the
	// closed list has first.
	id := ""
	var cold *ipc.Cold
	if len(args) == 0 && len(l.Closed) > 0 {
		cold = l.Closed[0].Cold
	}
	if len(args) == 1 {
		id = args[0]
		for _, c := range l.Closed {
			if c.ID == args[0] || strings.EqualFold(c.Name, args[0]) {
				id, cold = c.ID, c.Cold
				break
			}
		}
	}
	var r ipc.ReopenResult
	if err := ipc.Call(sock, 10*time.Minute, ipc.OpReopen, ipc.ReopenArgs{Session: id, Rest: *rest}, &r); err != nil {
		return err
	}
	fmt.Println(r.Session.ID)
	// What its next turn costs: its prompt cache has run out (DESIGN §6.3).
	if cold != nil {
		fmt.Fprintf(os.Stderr, "%s: its prompt cache has run out, so its next turn writes %s tokens into it again, ~%s\n",
			r.Session.Name, rebuild.Tokens(cold.Tokens), rebuild.Dollars(cold.USD))
	}
	return nil
}

// lostGap is how long reopenLost waits after one agent has started before
// it brings back the next.
var lostGap = 5 * time.Second

// reopenLost brings back the sessions the last restart lost, the one that
// started first first, each in its place. Those that were at work when
// they were lost, or boosted, come back with their agents, or all with
// awake: one at a time, each agent started before the next comes back,
// so that if their sign-in to Claude Code needs renewing, the first renews
// it and the rest find it renewed (DESIGN §4.5, §4.10), and only while a
// quarter of the memory is free. The rest come back resting, with no
// agent until they are opened or sent a message (§4.3): on 2026-11-23, 53
// cards started at once would have taken about 20 GB of an 18 GB Mac.
func reopenLost(sock string, awake bool) error {
	var l ipc.ListResult
	if err := ipc.Call(sock, 5*time.Second, ipc.OpList, nil, &l); err != nil {
		return err
	}
	batch := lastLost(l.Closed)
	if len(batch) == 0 {
		fmt.Println("no lost sessions to bring back")
		return nil
	}
	failed, resting, started := 0, 0, 0
	for i, c := range batch {
		rest := !awake && !c.Working
		if !rest && !roomForOne(os.Stderr) {
			return fmt.Errorf("%d of %d lost sessions wait for memory: run `%s ctl reopen --lost` again once there is more", len(batch)-i, len(batch), brand.Slug)
		}
		var r ipc.ReopenResult
		if err := ipc.Call(sock, 10*time.Minute, ipc.OpReopen, ipc.ReopenArgs{Session: c.ID, Rest: rest}, &r); err != nil {
			fmt.Fprintf(os.Stderr, brand.Slug+": %s did not come back: %v\n", c.Name, err)
			failed++
			continue
		}
		how := "started"
		if r.Session.State == ipc.StateResting {
			how = "resting"
			resting++
		} else {
			started++
		}
		fmt.Printf("%s\t%s\t%s\n", r.Session.ID, how, r.Session.Name)
		if how == "started" && i < len(batch)-1 {
			waitStarted(sock, r.Session.ID, time.Minute)
			time.Sleep(lostGap)
		}
	}
	if resting > 0 {
		fmt.Fprintf(os.Stderr, "%d came back with their agents and %d resting: a resting card starts its agent when you open it or send it a message\n", started, resting)
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d lost sessions did not come back", failed, len(batch))
	}
	return nil
}

// lostFreeFloor is the share of the machine's memory, in percent, that
// must be free before reopenLost brings back another session: each agent
// takes some, and a machine short of it swaps, which slows every agent and
// the person's own work. lostMemoryWait is the longest it waits for that
// memory, looking every lostMemoryPoll, before it stops.
const lostFreeFloor = 25

var (
	lostMemoryWait = 10 * time.Minute
	lostMemoryPoll = 5 * time.Second
	readMemory     = localmodel.ReadMachine
)

// roomForOne waits while less than lostFreeFloor percent of the machine's
// memory is free, saying so to w once, and says whether there is room now.
// A machine whose memory can't be read has room.
func roomForOne(w io.Writer) bool {
	said := false
	for end := time.Now().Add(lostMemoryWait); ; {
		m, err := readMemory()
		if err != nil || m.Total <= 0 {
			return true
		}
		free := int(m.Available * 100 / m.Total)
		if free >= lostFreeFloor {
			return true
		}
		if !time.Now().Before(end) {
			return false
		}
		if !said {
			fmt.Fprintf(w, "%s: waiting for memory: %d%% is free, and the next session comes back at %d%%\n", brand.Slug, free, lostFreeFloor)
			said = true
		}
		time.Sleep(lostMemoryPoll)
	}
}

// lastLost are the closed sessions the last restart lost, the one that
// started first first: those lost within a minute of the one lost last.
// The closed list is newest first, and the core records the sessions a
// restart lost the newest last, so they come back the other way round.
func lastLost(closed []ipc.ClosedSession) []ipc.ClosedSession {
	var last time.Time
	for _, c := range closed {
		if c.Lost && c.Closed.After(last) {
			last = c.Closed
		}
	}
	var out []ipc.ClosedSession
	for _, c := range closed {
		if c.Lost && last.Sub(c.Closed) < time.Minute {
			out = append(out, c)
		}
	}
	slices.Reverse(out)
	return out
}

// waitStarted waits until session id has started, or is gone, for at most
// d.
func waitStarted(sock, id string, d time.Duration) {
	for end := time.Now().Add(d); time.Now().Before(end); time.Sleep(time.Second) {
		var l ipc.ListResult
		if ipc.Call(sock, 5*time.Second, ipc.OpList, nil, &l) != nil {
			continue
		}
		i := slices.IndexFunc(l.Sessions, func(s ipc.Session) bool { return s.ID == id })
		if i < 0 || l.Sessions[i].State != ipc.StateStarting {
			return
		}
	}
}

// ctlClose closes a session, found by id or name; with none named, the one
// it runs in, which is how an agent closes its own once the user approves
// its work (DESIGN §4.5). It never waits for a word on it: when commits of
// the session's work had not landed, it closes it and says so on stderr.
func ctlClose(args []string) error {
	if len(args) > 1 {
		return errors.New("usage: " + brand.Slug + " ctl close [SESSION]")
	}
	sock, err := socket()
	if err != nil {
		return err
	}
	var l ipc.ListResult
	if err := ipc.Call(sock, 5*time.Second, ipc.OpList, nil, &l); err != nil {
		return err
	}
	id, err := sessionTarget("close", args, os.Getenv(brand.Env("SESSION")), l.Sessions)
	if err != nil {
		return err
	}
	var r ipc.CloseResult
	if err := ipc.Call(sock, 30*time.Second, ipc.OpClose, ipc.CloseArgs{Session: id}, &r); err != nil {
		return err
	}
	for _, n := range r.NotLive {
		fmt.Fprintln(os.Stderr, notLiveWarning(n))
	}
	return nil
}

// notLiveWarning is ctl close's line for a session closed with commits of
// its work not landed.
func notLiveWarning(n ipc.NotLive) string {
	return fmt.Sprintf("%s: closed %q with %s. Its branch keeps them, and %s ctl dog lists it for a week.", brand.Slug, n.Name, n.Words(), brand.Slug)
}

// sessionTarget is the id of the session ctl close, park, unpark, send or
// continue, the command verb, acts on: the one args names, by id or name,
// or else own, the session the command runs in. A name that fits no
// session goes to the core as it is, which says so.
func sessionTarget(verb string, args []string, own string, sessions []ipc.Session) (string, error) {
	if len(args) == 0 {
		if own == "" {
			return "", fmt.Errorf("usage: "+brand.Slug+" ctl %s [SESSION]: with no SESSION it %ss the session it runs in, and it runs in none", verb, verb)
		}
		return own, nil
	}
	for _, s := range sessions {
		if s.ID == args[0] || strings.EqualFold(s.Name, args[0]) {
			return s.ID, nil
		}
	}
	return args[0], nil
}

func ctlFlip(args []string) error {
	if len(args) > 0 {
		return errors.New("usage: " + brand.Slug + " ctl flip")
	}
	sock, err := socket()
	if err != nil {
		return err
	}
	var r ipc.FlipResult
	return ipc.Call(sock, 10*time.Second, ipc.OpFlip, nil, &r)
}

// ctlCard asks the Mac app to show a card of a kind beside a session, the
// one it runs in unless named: an agent asked to open its person's mail
// beside it runs `irie ctl card mail`. A kind that is none of the app's own
// names a plugin's web pane, whose page the card shows.
func ctlCard(args []string) error {
	if len(args) < 1 || len(args) > 2 {
		return errors.New("usage: " + brand.Slug + " ctl card KIND [SESSION]: KIND is " + strings.Join(plugins.CardKinds(), ", ") + ", or a plugin's web pane, PLUGIN.PANE or PLUGIN")
	}
	sock, err := socket()
	if err != nil {
		return err
	}
	var l ipc.ListResult
	if err := ipc.Call(sock, 5*time.Second, ipc.OpList, nil, &l); err != nil {
		return err
	}
	id, err := sessionTarget("card", args[1:], os.Getenv(brand.Env("SESSION")), l.Sessions)
	if err != nil {
		return err
	}
	return ipc.Call(sock, 10*time.Second, ipc.OpCard, cardArgs(id, args[0]), nil)
}

// cardArgs ask for a card of kind beside the session id: a kind of the
// app's own, or else a plugin's web pane by its name.
func cardArgs(id, kind string) ipc.CardArgs {
	if slices.Contains(plugins.CardKinds(), kind) {
		return ipc.CardArgs{Session: id, Kind: kind}
	}
	return ipc.CardArgs{Session: id, Kind: ipc.CardPlugin, Pane: kind}
}

// ctlOpen asks the Mac app to show a file in a code card beside a session,
// the one it runs in unless named: an agent asked to pull up a file for its
// person runs `irie ctl open FILE:LINE`. A relative FILE is the current
// directory's, as the agent's is. The core picks the card: a plugin's web
// pane that opens files with the file's ending shows it on its card, as a
// drawing, unless --code asks for the code card.
func ctlOpen(args []string) error {
	code := slices.Contains(args, "--code")
	args = slices.DeleteFunc(slices.Clone(args), func(a string) bool { return a == "--code" })
	if len(args) < 1 || len(args) > 2 {
		return errors.New("usage: " + brand.Slug + " ctl open [--code] FILE[:LINE[:COL]] [SESSION]")
	}
	name := args[0]
	if strings.HasPrefix(name, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		name = filepath.Join(home, name[2:])
	}
	if !filepath.IsAbs(name) {
		wd, err := os.Getwd()
		if err != nil {
			return err
		}
		name = filepath.Join(wd, name)
	}
	file, line, col := irie.SplitFilePos(name, func(p string) bool { _, err := os.Stat(p); return err == nil })
	sock, err := socket()
	if err != nil {
		return err
	}
	var l ipc.ListResult
	if err := ipc.Call(sock, 5*time.Second, ipc.OpList, nil, &l); err != nil {
		return err
	}
	id, err := sessionTarget("open", args[1:], os.Getenv(brand.Env("SESSION")), l.Sessions)
	if err != nil {
		return err
	}
	return ipc.Call(sock, 10*time.Second, ipc.OpCard, ipc.CardArgs{Session: id, Kind: "code", Path: filepath.Clean(file), Line: line, Col: col, Pick: !code}, nil)
}
