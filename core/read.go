package core

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/config"
)

// Commands are what a task bar takes after a colon (DESIGN §4.2), as the
// error for an unknown one lists them.
const Commands = ":rename NAME, :move [NAME], :close, :reopen, :undo, :redo, :setup [local|switch|anon|browser|privacy|vpn], :plugins, :models, :vpn [on|off|use VPN|lockdown on|off|time|PLACE], :rate good|bad, :route TASK, :bench [^HOST] [+PROFILE] [@REPO] TASK, :freeze [all], :thaw [all], :prio [REASON], :park, :unpark, :pin, :unpin, :group [NAME], :ungroup, :nest [NAME], :lead NAME, :unlead, :reroute NAME|new, :close others|below|finished, :fork [@TURN] [TASK], :write [TASK], :markets [TASK], :mail, :chat, :yoink [audio|720p] LINK, :jammin [spotify|music|files] [play|pause|next|previous], :open FILE[:LINE]"

// builtCommands are Commands without the commands and :setup guides of
// the plugins this build leaves out (DESIGN §4.17), as the error for an
// unknown command lists them, so that a copy without a plugin never
// offers it. IsCommand still reserves every name.
func builtCommands() string {
	privacy := !config.PrivacyBuilt
	out := map[string]bool{
		"write": !config.WritingBuilt, "markets": !config.MarketsBuilt, "mail": !config.MailBuilt,
		"chat": !config.ChatBuilt, "yoink": !config.YoinkBuilt, "jammin": !config.JamminBuilt,
		"vpn": !config.VPNBuilt,
		// :setup's guides of the privacy plugin, the dead man's switch's
		// among them.
		"switch": privacy, "anon": privacy, "browser": privacy, "privacy": privacy,
	}
	var keep []string
	for _, c := range strings.Split(Commands, ", ") {
		name, rest, _ := strings.Cut(strings.TrimPrefix(c, ":"), " ")
		if out[name] {
			continue
		}
		if name == "setup" {
			var guides []string
			for _, g := range strings.Split(strings.Trim(rest, "[]"), "|") {
				if !out[g] {
					guides = append(guides, g)
				}
			}
			c = ":setup [" + strings.Join(guides, "|") + "]"
		}
		keep = append(keep, c)
	}
	return strings.Join(keep, ", ")
}

// commandName finds each command's name in Commands.
var commandName = regexp.MustCompile(`(?:^|, ):([a-z]+)`)

// IsCommand says whether name, without its colon, is one of Irie's own
// commands, which no word of a plugin's may take.
func IsCommand(name string) bool {
	for _, m := range commandName.FindAllStringSubmatch(Commands, -1) {
		if m[1] == name {
			return true
		}
	}
	return false
}

// A Word is a word of a plugin of yours (DESIGN §4.17): :NAME TASK starts a
// session for the plugin's app, on its skill and in its folder when it has
// them, and :NAME alone one with no task, when it has a skill.
type Word struct {
	Name   string // the word, without its colon
	Plugin string // the plugin it comes with
	Title  string // the name of a session it starts with no task
	Skill  string // the skill its sessions start on; "" = none
	Dir    string // the folder its sessions run in, in place; "" = where the task says
	// Off says why typing it does nothing now, in a sentence, such as its
	// plugin being off; "" = it starts a session.
	Off string
}

// View is what the words are read against: the rows in the list's order,
// the sessions outside Irie, the folder that ~ means and the profiles.
type View struct {
	Sessions []Session
	Outside  []OutsideSession
	Home     string
	// Exists says whether a file is there, so that :open takes a name with
	// a colon in it as it is; nil reads every name as not there.
	Exists func(path string) bool
	// Profiles are the names a + word picks a profile by: the profiles,
	// auto, and, ending in a colon, the prefixes such as ollama: that take
	// a model's name after them. A + word that names none of them, nor
	// +explain, +teach, +anon or +tor, is the task's own text (DESIGN
	// §4.2, "Plus words"). Nil takes every + name for a profile's, as a
	// client that does not know them must, and leaves the core to say
	// which it has.
	Profiles []string
	// Words are the words of your plugins, :NAME [TASK] (DESIGN §4.17).
	Words []Word
}

// A Step is what an input comes to: one op to run with its args, or, for a
// status question, only an answer.
type Step struct {
	Op   string // the op to run, or "" when Answer is all there is
	Args any    // the op's args
	// Answer is a status question's answer.
	Answer string
	// Session is the row the op acts on, or the question asked about.
	Session *Session
	// Outside is the session outside Irie that :move brings in.
	Outside *OutsideSession
	// Lead is the session :lead puts Session under.
	Lead *Session
}

// Read reads what a person typed, against what their client showed them,
// and says what it comes to (DESIGN §4.2, docs/CORE.md). Its errors are the
// person's to read: bad_args when the words make no sense, not_found when
// they name nothing.
func Read(in InputArgs, v View) (Step, error) {
	first, _, _ := strings.Cut(in.Text, "\n")
	if line := strings.TrimSpace(first); strings.HasPrefix(line, ":") {
		name, arg, _ := strings.Cut(strings.TrimPrefix(line, ":"), " ")
		return command(name, strings.TrimSpace(arg), in, v)
	}
	// A status question about a session is answered from the rows and
	// starts nothing. One that names no session is a task, typed for an
	// agent to look into, as "hows the plugin pane" is: refused, it never
	// went anywhere (DESIGN §4.2).
	if q, ok := ParseHows(in.Text); ok {
		if s := FindSession(v.Sessions, q); s != nil {
			return Step{Answer: Hows(*s), Session: s}, nil
		}
	}
	a, err := v.parseTask(in.Text)
	if err != nil {
		return Step{}, Errorf(CodeBadArgs, "%s", sentence(err.Error()))
	}
	a.Task = Unpaste(a.Task, in.Pastes)
	if a.Repo == "" && in.Repo != "" {
		a.Repo, a.InPlace = in.Repo, in.InPlace
	}
	if a.Profile == "" {
		a.Profile = in.Profile
	}
	if a.Tutor == "" {
		a.Tutor = in.Tutor
	}
	a.Model, a.Unattended, a.From, a.Top = in.Model, in.Unattended, in.From, in.Top
	// A typed task is a jot: one that reads as more for the jot sent just
	// before goes to that jot's agent instead (DESIGN §4.2). Apart starts
	// one that went there on its own after all. An unattended task, such
	// as a bench's run on a peer, is no one's jot: the bench's next run
	// would read as more for the one before it.
	a.Jot, a.Apart = !in.Unattended, in.Apart
	// It starts in the space the client shows, beside the card selected.
	a.Space, a.After = in.Space, in.Session
	st := Step{Op: OpSpawn, Args: a}
	for i := range v.Sessions {
		if in.Apart != "" && v.Sessions[i].ID == in.Apart {
			st.Session = &v.Sessions[i]
		}
	}
	return st, nil
}

// command reads a : command: its name, without the colon, and the rest of
// its line.
func command(name, arg string, in InputArgs, v View) (Step, error) {
	var sel *Session
	for i := range v.Sessions {
		if in.Session != "" && v.Sessions[i].ID == in.Session {
			sel = &v.Sessions[i]
		}
	}
	// selected is the selected row, which must be one of Irie's.
	selected := func() (*Session, error) {
		if sel == nil {
			return nil, Errorf(CodeBadArgs, ":%s acts on the selected session; select one of "+brand.Name+"'s.", name)
		}
		return sel, nil
	}
	step := func(op string, args any, s *Session) (Step, error) {
		return Step{Op: op, Args: args, Session: s}, nil
	}
	switch {
	case name == "rename" && arg != "":
		s, err := selected()
		if err != nil {
			return Step{}, err
		}
		return step(OpRename, RenameArgs{Session: s.ID, Name: arg}, s)
	case name == "rate" && (arg == Good || arg == Bad):
		s, err := selected()
		if err != nil {
			return Step{}, err
		}
		return step(OpRate, RateArgs{Session: s.ID, Verdict: arg}, s)
	case name == "close" && arg == "":
		s, err := selected()
		if err != nil {
			return Step{}, err
		}
		return step(OpClose, CloseArgs{Session: s.ID}, s)
	case name == "close" && (arg == "others" || arg == "below"):
		s, err := selected()
		if err != nil {
			return Step{}, err
		}
		ids := closeSet(arg, s, v.Sessions)
		if len(ids) == 0 {
			return Step{}, Errorf(CodeBadArgs, ":close %s finds nothing to close: pinned and parked sessions stay.", arg)
		}
		return step(OpClose, CloseArgs{Sessions: ids}, s)
	case name == "close" && arg == "finished":
		return step(OpClose, CloseArgs{Finished: true}, nil)
	case name == "reopen" && arg == "":
		return step(OpReopen, ReopenArgs{}, nil)
	case (name == OpUndo || name == OpRedo) && arg == "":
		return step(name, UndoArgs{}, nil)
	case name == "setup" && (arg == "" || arg == "local"):
		return step(OpTool, ToolArgs{Name: ToolSetup}, nil)
	case name == "setup" && arg == "switch":
		return step(OpTool, ToolArgs{Name: ToolSwitch}, nil)
	case name == "setup" && (arg == ToolAnon || arg == ToolBrowser || arg == ToolPrivacy || arg == ToolVPN || arg == ToolExtension):
		return step(OpTool, ToolArgs{Name: arg}, nil)
	case name == "plugins" && arg == "":
		return step(OpPlugins, PluginsArgs{}, nil)
	case name == "open" && arg != "":
		// :open FILE[:LINE[:COL]] shows a file in a code card beside the
		// selected session (docs/MAC.md, Code cards), as `irie ctl open`
		// does for its agent: a relative FILE is the session's folder's. A
		// file a plugin's web pane opens shows on that pane's card instead.
		s, err := selected()
		if err != nil {
			return Step{}, err
		}
		if s.Host != "" {
			return Step{}, Errorf(CodeBadArgs, ":open shows the files of this machine's sessions, and %s runs on %s.", s.Name, s.Host)
		}
		exists := v.Exists
		if exists == nil {
			exists = func(string) bool { return false }
		}
		file, line, col := SplitFilePos(OpenPath(arg, cmp.Or(s.Worktree, s.Cwd), v.Home), exists)
		return step(OpCard, CardArgs{Session: s.ID, Kind: "code", Path: file, Line: line, Col: col, Pick: true}, s)
	case name == "mail" && arg == "":
		// :mail says how the mail accounts stand; the Mac app also opens
		// its Mail (docs/proposals/mail.md).
		return step(OpMail, MailArgs{}, nil)
	case name == "chat" && arg == "":
		// :chat says how the chat accounts stand and which drafts wait;
		// the Mac app also opens its Chat tab (docs/proposals/chat.md).
		return step(OpChat, ChatArgs{}, nil)
	case name == "yoink":
		// :yoink [audio|720p] LINK downloads a video, or its sound, from a
		// link (DESIGN §4.17); :yoink alone says how the downloads stand,
		// and the Mac app shows its Yoink tab.
		a, err := yoinkArgs(arg)
		if err != nil {
			return Step{}, err
		}
		return step(OpYoink, a, nil)
	case name == "jammin":
		// :jammin says what plays on each source of the jam box; the Mac
		// app opens its Jammin tab. :jammin play, pause, next or previous
		// acts on the source playing, else the one on show, or on the
		// source named first (docs/proposals/jammin.md).
		a, err := jamminArgs(arg)
		if err != nil {
			return Step{}, err
		}
		return step(OpJammin, a, nil)
	case name == "write":
		// :write [TASK] starts a writing session in Variorum
		// (docs/proposals/writers.md). The task may run on over more
		// lines.
		task := arg
		if _, more, ok := strings.Cut(in.Text, "\n"); ok {
			task = strings.TrimSpace(task + "\n" + more)
		}
		return step(OpTool, ToolArgs{Name: ToolWrite, Task: Unpaste(task, in.Pastes)}, nil)
	case name == "markets":
		// :markets shows the market map, and :markets TASK starts the task
		// in the map's folder (DESIGN §4.17). The task may run on over
		// more lines, and takes +agent words as any task does; its folder
		// is the map's, so it takes no @repo.
		task := arg
		if _, more, ok := strings.Cut(in.Text, "\n"); ok {
			task = strings.TrimSpace(task + "\n" + more)
		}
		if task == "" {
			return step(OpMarkets, MarketsArgs{}, nil)
		}
		a, err := v.parseTask(task)
		if err != nil {
			return Step{}, Errorf(CodeBadArgs, "%s", sentence(err.Error()))
		}
		if a.Repo != "" || a.Cwd != "" {
			return Step{}, Errorf(CodeBadArgs, ":markets runs its task in the map's folder, so it takes no @repo.")
		}
		a.Task = Unpaste(a.Task, in.Pastes)
		if a.Profile == "" {
			a.Profile = in.Profile
		}
		if a.Tutor == "" {
			a.Tutor = in.Tutor
		}
		a.Model = in.Model
		a.Space, a.After = in.Space, in.Session
		return step(OpMarkets, MarketsArgs{Task: &a}, nil)
	case name == "models" && arg == "":
		return step(OpTool, ToolArgs{Name: ToolModels}, nil)
	case name == "vpn":
		return step(OpVPN, vpnArgs(arg), nil)
	case name == "route" && arg != "":
		return step(OpRoute, RouteArgs{Task: arg}, nil)
	case name == "bench" && arg != "":
		// :bench [^HOST] [+PROFILE] [@REPO] TASK runs the task on several
		// sessions of one profile, then judges them (DESIGN §6.6). The
		// task may run on over more lines.
		a, err := v.benchTask(arg, in.Text)
		if err != nil {
			return Step{}, Errorf(CodeBadArgs, "%s", sentence(err.Error()))
		}
		a.Task = Unpaste(a.Task, in.Pastes)
		return step(OpBench, a, nil)
	case (name == OpFreeze || name == OpThaw) && arg == "all":
		return step(name, FreezeArgs{All: true}, nil)
	case (name == OpFreeze || name == OpThaw) && arg == "":
		on := name == OpFreeze
		if sel == nil || (sel.State == StateFrozen) == on {
			what := "frozen"
			if on {
				what = "running"
			}
			return Step{}, Errorf(CodeBadArgs, ":%s takes the selected session, which must be %s; or :%s all.", name, what, name)
		}
		if on && !live(*sel) {
			return Step{}, Errorf(CodeBadArgs, "%s has ended, so there is nothing to freeze.", sel.Name)
		}
		return step(name, FreezeArgs{Session: sel.ID}, sel)
	case name == "prio":
		s, err := selected()
		if err != nil {
			return Step{}, err
		}
		level := 1
		if s.Priority > 0 {
			level = 0
		}
		return step(OpPriority, PriorityArgs{Session: s.ID, Level: level, Reason: arg}, s)
	case (name == OpPark || name == OpUnpark) && arg == "":
		on := name == OpPark
		if sel == nil || sel.Parked == on {
			what := "parked"
			if on {
				what = "not parked"
			}
			return Step{}, Errorf(CodeBadArgs, ":%s takes the selected session, which must be %s.", name, what)
		}
		return step(name, ParkArgs{Session: sel.ID}, sel)
	case (name == OpPin || name == OpUnpin) && arg == "":
		on := name == OpPin
		if sel == nil || sel.Pinned == on || sel.Host != "" {
			what := "pinned"
			if on {
				what = "not pinned"
			}
			return Step{}, Errorf(CodeBadArgs, ":%s takes the selected session, which must be one of this machine's and %s.", name, what)
		}
		return step(name, ParkArgs{Session: sel.ID}, sel)
	case name == "group":
		// :group makes a new group of the selected session, and :group
		// NAME puts it in the group of that name, made when none has it.
		if sel == nil || sel.Host != "" {
			return Step{}, Errorf(CodeBadArgs, ":group takes the selected session, which must be one of this machine's.")
		}
		if arg == "" {
			return step(OpGroup, GroupArgs{Do: GroupNew, Sessions: []string{sel.ID}}, sel)
		}
		return step(OpGroup, GroupArgs{Do: GroupAdd, Name: arg, Sessions: []string{sel.ID}}, sel)
	case name == "ungroup" && arg == "":
		// :ungroup takes the selected session one group out: into the
		// group around its group, or none. With a group's header selected,
		// it ungroups that group, whose sessions and groups stay where they
		// are, in the group around it.
		if sel == nil && in.Group != "" {
			return step(OpGroup, GroupArgs{Do: GroupUngroup, Group: in.Group}, nil)
		}
		if sel == nil || sel.Group == "" {
			return Step{}, Errorf(CodeBadArgs, ":ungroup takes the selected session, which must be in a group.")
		}
		return step(OpGroup, GroupArgs{Do: GroupRemove, Sessions: []string{sel.ID}}, sel)
	case name == OpLead && arg != "":
		// :lead NAME puts the selected session under the session of that
		// id or name, its lead (DESIGN §4.1, "Under a lead").
		if sel == nil || sel.Host != "" {
			return Step{}, Errorf(CodeBadArgs, ":lead takes the selected session, which must be one of this machine's.")
		}
		l := leadNamed(v.Sessions, arg, sel.ID)
		if l == nil {
			return Step{}, Errorf(CodeNotFound, "No other session of this machine's is %q, to go under.", arg)
		}
		st, _ := step(OpLead, LeadArgs{Sessions: []string{sel.ID}, Lead: l.ID}, sel)
		st.Lead = l
		return st, nil
	case name == OpReroute && arg != "":
		// :reroute NAME moves the request the selected session holds,
		// one that came through the front door, to the session of that
		// id or name, or to a new one (DESIGN §4.25, "The front door").
		if sel == nil || sel.Host != "" {
			return Step{}, Errorf(CodeBadArgs, ":reroute takes the selected session, one of this machine's that holds a request that came through the front door.")
		}
		to := ForwardTo
		if arg != ForwardTo {
			s := leadNamed(v.Sessions, arg, sel.ID)
			if s == nil {
				return Step{}, Errorf(CodeNotFound, "No other session of this machine's is %q, to move the request to.", arg)
			}
			to = s.ID
		}
		return step(OpReroute, RerouteArgs{Session: sel.ID, To: to}, sel)
	case name == "unlead" && arg == "":
		// :unlead takes the selected session out from under its lead.
		if sel == nil || sel.Lead == "" {
			return Step{}, Errorf(CodeBadArgs, ":unlead takes the selected session, which must be under a lead.")
		}
		return step(OpLead, LeadArgs{Sessions: []string{sel.ID}}, sel)
	case name == "nest":
		// :nest NAME puts the selected group, or the selected session's,
		// with what it holds, inside the group of that name or path,
		// Work/Irie; :nest alone puts it back at the top of the list.
		g := in.Group
		if g == "" && sel != nil && sel.Host == "" {
			g = sel.Group
		}
		if g == "" {
			return Step{}, Errorf(CodeBadArgs, ":nest takes the selected group, or the group of the selected session, which must be in one.")
		}
		return step(OpGroup, GroupArgs{Do: GroupMove, Groups: []string{g}, Into: arg}, sel)
	case name == OpFork:
		// :fork [@AT] [TASK] carries the selected session's context on
		// from a point of it, its newest turn by default (DESIGN §4.13).
		// The task may run on over more lines.
		s, err := selected()
		if err != nil {
			return Step{}, err
		}
		at, task := "", arg
		if strings.HasPrefix(arg, "@") {
			first, rest, _ := strings.Cut(arg, " ")
			at, task = strings.TrimPrefix(first, "@"), strings.TrimSpace(rest)
		}
		if _, more, ok := strings.Cut(in.Text, "\n"); ok {
			task = strings.TrimSpace(task + "\n" + more)
		}
		return step(OpFork, ForkArgs{Session: s.ID, At: at, Task: Unpaste(task, in.Pastes)}, s)
	case name == OpMove:
		o, err := pickOutside(v.Outside, arg, in.Outside)
		if err != nil {
			return Step{}, err
		}
		if !o.Movable {
			return Step{}, Errorf(CodeBusy, "%s can't move yet: %s.", outsideName(*o), strings.TrimSuffix(cmp.Or(o.Why, "it isn't idle"), "."))
		}
		return Step{Op: OpMove, Args: MoveArgs{VendorID: o.VendorID}, Outside: o}, nil
	}
	for _, w := range v.Words {
		if w.Name == name {
			return wordStep(w, arg, in, v)
		}
	}
	all := builtCommands()
	for _, w := range v.Words {
		if w.Off == "" {
			all += ", :" + w.Name + " [TASK]"
		}
	}
	return Step{}, Errorf(CodeBadArgs, brand.Name+" has no :%s. The commands are %s.", name, all)
}

// wordStep reads :NAME [TASK] for a word of a plugin of yours (DESIGN
// §4.17): a session on the word's skill, if it has one, for the task, which
// may run on over more lines and takes +agent words as any task does, in
// the word's folder in place when it has one, where it takes no @repo. The
// task bar's own folder never applies: the word's session is for its
// plugin's app. With no task, a word with a skill starts the skill alone,
// named as the word is.
func wordStep(w Word, arg string, in InputArgs, v View) (Step, error) {
	if w.Off != "" {
		return Step{}, Errorf(CodeBadArgs, "%s", w.Off)
	}
	task := arg
	if _, more, ok := strings.Cut(in.Text, "\n"); ok {
		task = strings.TrimSpace(task + "\n" + more)
	}
	var a SpawnArgs
	if task == "" {
		if w.Skill == "" {
			return Step{}, Errorf(CodeBadArgs, ":%s takes a task: say what its session should do, as :%s and then the task.", w.Name, w.Name)
		}
		a = SpawnArgs{Task: "/" + brand.Slug + ":" + w.Skill, Name: w.Title}
	} else {
		var err error
		if a, err = v.parseTask(task); err != nil {
			return Step{}, Errorf(CodeBadArgs, "%s", sentence(err.Error()))
		}
		a.Task = Unpaste(a.Task, in.Pastes)
	}
	if w.Dir != "" {
		if a.Repo != "" || a.Cwd != "" {
			return Step{}, Errorf(CodeBadArgs, ":%s runs its task in %s, so it takes no @repo.", w.Name, w.Dir)
		}
		a.Repo, a.InPlace = w.Dir, true
	}
	a.Skill = w.Skill
	if a.Profile == "" {
		a.Profile = in.Profile
	}
	if a.Tutor == "" {
		a.Tutor = in.Tutor
	}
	a.Model = in.Model
	a.Space, a.After = in.Space, in.Session
	return Step{Op: OpSpawn, Args: a}, nil
}

// vpnArgs reads the words after :vpn (DESIGN §4.18): nothing for the
// state, on, off, time, use and a VPN, lockdown on or off, or else a place
// such as se, se got or se-got-wg-001, which the core checks.
func vpnArgs(arg string) VPNArgs {
	words := strings.Fields(strings.ToLower(arg))
	switch {
	case len(words) == 0:
		return VPNArgs{}
	case len(words) == 1 && (words[0] == VPNOn || words[0] == VPNOff || words[0] == VPNTime):
		return VPNArgs{Do: words[0]}
	case words[0] == VPNUse:
		return VPNArgs{Do: VPNUse, Args: words[1:]}
	case words[0] == VPNLockdown:
		return VPNArgs{Do: VPNLockdown, Args: words[1:]}
	}
	return VPNArgs{Do: VPNPlace, Args: words}
}

// live reports whether a session's agent has not ended.
func live(s Session) bool { return s.State != StateExited && s.State != StateFailed }

// pickOutside finds the session outside Irie that :move names: by its
// vendor id, short id or name, or the selected one when it names none.
func pickOutside(outside []OutsideSession, what, selected string) (*OutsideSession, error) {
	if what == "" {
		for i, o := range outside {
			if selected != "" && (o.Key() == selected || o.VendorID == selected) {
				return &outside[i], nil
			}
		}
		return nil, Errorf(CodeBadArgs, ":move brings in the selected session under Outside "+brand.Name+", or one you name.")
	}
	var named []int
	for i, o := range outside {
		switch {
		case o.VendorID == what || o.ID == what:
			return &outside[i], nil
		case o.Name == what:
			named = append(named, i)
		}
	}
	switch len(named) {
	case 0:
		return nil, Errorf(CodeNotFound, "No session outside "+brand.Name+" is called “%s”.", what)
	case 1:
		return &outside[named[0]], nil
	}
	return nil, Errorf(CodeBadArgs, "%d sessions outside "+brand.Name+" are called “%s”; select one and :move it.", len(named), what)
}

// outsideName is how a session outside Irie is called in words: its name,
// else its folder's.
func outsideName(o OutsideSession) string {
	switch {
	case o.Name != "":
		return printable(o.Name)
	case o.Cwd != "":
		return printable(filepath.Base(o.Cwd))
	}
	return o.Key()
}

// Said words what a step did, given what its op returned, or the error it
// failed with. A client shows Text as it is.
// closeSet is what :close others or :close below closes, as the List view
// draws it: this machine's sessions that are neither pinned nor parked, in
// the list's order, but for s; for below, only those after s.
func closeSet(which string, s *Session, rows []Session) []string {
	list := slices.Clone(rows)
	slices.SortStableFunc(list, func(a, b Session) int { return cmp.Compare(a.Order, b.Order) })
	var ids []string
	after := false
	for _, r := range list {
		switch {
		case r.ID == s.ID:
			after = true
		case r.Pinned || r.Parked || r.Host != "":
		case which == "below" && !after:
		default:
			ids = append(ids, r.ID)
		}
	}
	return ids
}

func Said(st Step, result any, err error) (InputResult, error) {
	if err != nil {
		// Nothing to undo is news, not a failure.
		var e *Error
		if (st.Op == OpUndo || st.Op == OpRedo) && errors.As(err, &e) && e.Code == CodeNotFound {
			return InputResult{Did: InputAnswered, Op: st.Op, Text: "Nothing to " + st.Op + "."}, nil
		}
		return InputResult{}, err
	}
	r := InputResult{Did: InputRan, Op: st.Op, Session: st.Session}
	name := ""
	if st.Session != nil {
		name = st.Session.Name
	}
	switch st.Op {
	case "":
		r.Did, r.Text = InputAnswered, st.Answer
	case OpSpawn:
		sr := as[SpawnResult](result)
		s := sr.Session
		r.Did, r.Session, r.Text = InputSpawned, &s, started(s)
		switch {
		case sr.Added:
			r.Did, r.Until, r.Text = InputAdded, sr.Until, "Added to "+s.Name+", the task sent just before."
		case sr.Late && name != "":
			// Taken back too late: that agent has it as well.
			r.Text += " " + name + " has it too."
		}
	case OpTool:
		s := as[SpawnResult](result).Session
		r.Session, r.Show, r.Text = &s, true, "Started "+s.Name+"."
		// A guide runs in a folder of Irie's, which Claude Code asks to
		// trust the first time.
		if n := as[ToolArgs](st.Args).Name; n == ToolSwitch || n == ToolWrite {
			r.Text += " The first time, Claude Code asks whether to trust the guide's folder, which is " + brand.Name + "'s own: choose Yes, I trust this folder."
		}
	case OpRename:
		s := as[RenameResult](result).Session
		r.Session, r.Text = &s, "Renamed "+name+" to "+s.Name+"."
	case OpRate:
		r.Text = fmt.Sprintf("Rated %s %s. The router learns from it.", name, as[RateArgs](st.Args).Verdict)
	case OpClose:
		a, cr := as[CloseArgs](st.Args), as[CloseResult](result)
		n := len(cr.Sessions)
		switch {
		case len(a.Sessions) == 0 && !a.Finished:
			r.Session, r.Text = nil, "Closed "+name+". :reopen brings it back."
		case n == 0:
			r.Did, r.Session, r.Text = InputAnswered, nil, "Nothing has finished to close. Pinned and parked sessions stay."
		case n == 1:
			r.Session, r.Text = nil, "Closed 1 session. :undo brings it back."
		default:
			r.Session, r.Text = nil, fmt.Sprintf("Closed %d sessions. :undo brings them all back.", n)
		}
		// A close never waits for a word on work that has not landed, so it
		// says what it was (DESIGN §4.5): "2 commits on irie/fix not in
		// live: …", each closed card's named when it closed several.
		for _, nl := range cr.NotLive {
			who := ""
			if len(a.Sessions) > 0 || a.Finished {
				who = nl.Name + ": "
			}
			r.Text += " " + who + nl.Words() + "."
		}
	case OpReopen:
		s := as[ReopenResult](result).Session
		r.Session, r.Text = &s, "Reopened "+s.Name+"."
	case OpMove:
		s := as[MoveResult](result).Session
		r.Session, r.Text = &s, "Moved "+outsideName(*st.Outside)+" into "+brand.Name+"."
	case OpFork:
		f := as[ForkResult](result)
		s := f.Session
		r.Did, r.Session, r.Text = InputSpawned, &s, fmt.Sprintf("Forked %s from turn %d as %s", name, f.Turn, s.Name)
		if s.Worktree != "" {
			r.Text += ", in a worktree of its own on " + s.Branch
		}
		r.Text += "."
	case OpRoute:
		r.Did, r.Text = InputAnswered, as[RouteChoice](result).Reason
	case OpBench:
		if br := as[BenchResult](result); br.Shown && br.Bench != nil {
			r.Did, r.Text = InputAnswered, BenchLine(*br.Bench)
		} else {
			r.Text = BenchStarted(br.Bench)
		}
	case OpVPN:
		r.Text = as[VPNResult](result).Text
		if d := as[VPNArgs](st.Args).Do; d == "" || d == VPNTime {
			r.Did = InputAnswered
		}
	case OpPlugins:
		r.Did, r.Text = InputAnswered, strings.TrimRight(as[PluginsResult](result).Text, "\n")
	case OpMarkets:
		// The Mac app opens its Markets window for the answer; a client
		// without one says it.
		m := as[MarketsResult](result)
		if m.Session != nil {
			r.Did, r.Session, r.Text = InputSpawned, m.Session, started(*m.Session)
			break
		}
		r.Did, r.Text = InputAnswered, m.Text
	case OpMail:
		r.Did, r.Text = InputAnswered, strings.TrimRight(as[MailResult](result).Text, "\n")
	case OpChat:
		r.Did, r.Text = InputAnswered, strings.TrimRight(as[ChatResult](result).Text, "\n")
	case OpJammin:
		// A look answers; a control ran. The Mac app shows its Jammin tab
		// for either.
		r.Text = strings.TrimRight(as[JamminResult](result).Text, "\n")
		if as[JamminArgs](st.Args).Do == JamLook {
			r.Did = InputAnswered
		}
	case OpYoink:
		// A download started ran; the rest answer. The Mac app shows its
		// Yoink tab for either.
		r.Text = strings.TrimRight(as[YoinkResult](result).Text, "\n")
		if as[YoinkArgs](st.Args).Do != YoinkStart {
			r.Did = InputAnswered
		}
	case OpUndo, OpRedo:
		u := as[UndoResult](result)
		r.Text = undone(st.Op, u)
		if u.Did == DidAsk {
			r.Did, r.Choice = InputAsked, u.Choice
		}
	case OpFreeze, OpThaw:
		r.Text = froze(st, as[FreezeResult](result))
	case OpPriority:
		if as[PriorityArgs](st.Args).Level > 0 {
			r.Text = "Promoted " + name + ": it has the machine first."
		} else {
			r.Text = name + " is back among the rest."
		}
	case OpPark:
		r.Text = "Parked " + name + "."
	case OpUnpark:
		r.Text = "Unparked " + name + "."
	case OpCard:
		a := as[CardArgs](st.Args)
		r.Text = "Opened " + filepath.Base(a.Path) + " beside " + name + "."
		if a.Line > 0 {
			r.Text = fmt.Sprintf("Opened %s at line %d beside %s.", filepath.Base(a.Path), a.Line, name)
		}
	case OpPin:
		r.Text = "Pinned " + name + ": no close but yours of it reaches it."
	case OpUnpin:
		r.Text = "Unpinned " + name + "."
	case OpGroup:
		g := as[GroupResult](result)
		in := GroupTitle(g.Groups, g.Group, " / ")
		switch a := as[GroupArgs](st.Args); {
		case a.Do == GroupMove && len(a.Groups) > 0 && g.Steps == 0:
			r.Did, r.Text = InputAnswered, "That group is there already."
		case a.Do == GroupMove && len(a.Groups) > 0:
			moved := g.Groups[max(0, FindGroup(g.Groups, a.Groups[0]))].ID
			if in == "" {
				r.Text = "Put the group " + GroupTitle(g.Groups, moved, " / ") + " at the top of the list. :undo puts it back."
			} else {
				r.Text = "Put the group " + GroupTitle(g.Groups, moved, " / ") + ". :undo puts it back."
			}
		case a.Do == GroupUngroup:
			r.Text = "Ungrouped it: what it held stays where it is. :undo groups it again."
		case a.Do == GroupRemove:
			r.Text = "Took " + name + " out of its group. :undo puts it back."
		case len(g.Sessions) == 0:
			r.Did, r.Text = InputAnswered, name+" is in "+in+" already."
		case as[GroupArgs](st.Args).Do == GroupNew:
			r.Text = "Made the group " + in + " of " + name + ". :group NAME puts another session in it."
		default:
			r.Text = "Put " + name + " in the group " + in + "."
		}
	case OpLead:
		switch {
		case st.Lead == nil:
			r.Text = "Took " + name + " out from under its lead. :undo puts it back."
		case as[LeadResult](result).Steps == 0:
			r.Did, r.Text = InputAnswered, name+" is under "+st.Lead.Name+" already."
		default:
			r.Text = "Put " + name + " under " + st.Lead.Name + ", which it now goes along with. :unlead takes it out."
		}
	case OpReroute:
		rr := as[RerouteResult](result)
		r.Text = "Moved “" + rr.Title + "” to " + rr.Session.Name + "."
		if rr.Untold != "" {
			r.Text += " " + rr.Left + " wasn’t told: " + rr.Untold + "."
		}
	default:
		r.Text = "Done."
	}
	return r, nil
}

// jamminArgs reads :jammin's words: a control, play, pause, next or
// previous, perhaps after the source it is for, spotify or music.
func jamminArgs(arg string) (JamminArgs, error) {
	var a JamminArgs
	usage := ":jammin takes play, pause, next or previous, perhaps after spotify, music or files: :jammin pause, :jammin music next."
	for _, w := range strings.Fields(strings.ToLower(arg)) {
		src, do := "", ""
		switch w {
		case "spotify":
			src = JamSpotify
		case "music", "apple":
			src = JamMusic
		case "files":
			src = JamFiles
		case "play", "resume":
			do = JamPlay
		case "pause", "stop":
			do = JamPause
		case "next", "skip":
			do = JamNext
		case "previous", "prev", "back":
			do = JamPrevious
		default:
			return JamminArgs{}, Errorf(CodeBadArgs, "%s", usage)
		}
		switch {
		case src != "" && (a.Do != "" || (a.Source != "" && a.Source != src)):
			return JamminArgs{}, Errorf(CodeBadArgs, "%s", usage)
		case src != "":
			a.Source = src
		case a.Do != "":
			return JamminArgs{}, Errorf(CodeBadArgs, ":jammin takes one control at a time.")
		default:
			a.Do = do
		}
	}
	return a, nil
}

// yoinkArgs reads :yoink's words: a link, and what to download of it,
// best, audio or a height, in either order. A link may come without its
// https://. The core checks both, as the yoink op takes them from any
// client.
func yoinkArgs(arg string) (YoinkArgs, error) {
	words := strings.Fields(arg)
	if len(words) == 0 {
		return YoinkArgs{}, nil
	}
	usage := ":yoink takes a link, and best, audio or a height such as 720p: :yoink audio https://example.com/video."
	a := YoinkArgs{Do: YoinkStart}
	for _, w := range words {
		switch {
		case strings.Contains(w, "://") || strings.Contains(w, "."):
			if a.URL != "" {
				return YoinkArgs{}, Errorf(CodeBadArgs, ":yoink takes one link at a time.")
			}
			a.URL = w
			if !strings.Contains(w, "://") {
				a.URL = "https://" + w
			}
		case a.Get == "":
			a.Get = w
		default:
			return YoinkArgs{}, Errorf(CodeBadArgs, "%s", usage)
		}
	}
	if a.URL == "" {
		return YoinkArgs{}, Errorf(CodeBadArgs, "%s", usage)
	}
	return a, nil
}

// started says that s started, where, and what it could not carry over.
func started(s Session) string {
	out := "Started " + s.Name
	if s.Branch != "" {
		out += " on " + s.Branch
	}
	out += "."
	// What did not go as asked comes first, while a short strip shows it.
	for _, w := range s.Warnings {
		out += " " + sentence(w)
	}
	// Only a task sent to the top starts pinned and boosted, and the row
	// says so only where the core did it (SpawnArgs.Top).
	if s.Pinned && s.Priority > 0 {
		out += " It's at the top, first in Pinned, and boosted."
	}
	if len(s.Copied) > 0 {
		out += " Copied " + strings.Join(s.Copied, ", ") + "."
	}
	return out
}

// undone says what an undo or redo did.
func undone(op string, u UndoResult) string {
	what := Title(u.Label)
	switch u.Did {
	case DidAsk:
		if u.Choice != nil {
			return u.Choice.Question
		}
		return brand.Name + " asks about " + what + "."
	case DidUndo:
		return "Undid " + what + "."
	case DidRedo:
		return "Redid " + what + "."
	case DidSettle:
		return what + " was that way already, so the history moved on."
	case DidSkip:
		return "Took " + what + " out of the history; nothing else changed."
	}
	return "Nothing changed."
}

// Title is a step of the history as a person reads it: the core's label
// `park "api-fix"` is Park “api-fix”, and `rename "a" to "b"` is Rename
// “a” to “b”, as the Mac app's Edit menu says them. Each name is quoted as
// Go's %q quotes it.
func Title(label string) string {
	var b strings.Builder
	for rest := label; rest != ""; {
		i := strings.IndexByte(rest, '"')
		if i < 0 {
			b.WriteString(rest)
			break
		}
		b.WriteString(rest[:i])
		q, err := strconv.QuotedPrefix(rest[i:])
		if err != nil {
			b.WriteString(rest[i:])
			break
		}
		name, _ := strconv.Unquote(q)
		b.WriteString("“" + name + "”")
		rest = rest[i+len(q):]
	}
	return capital(b.String())
}

// froze says what a freeze or thaw did.
func froze(st Step, r FreezeResult) string {
	verb := "Froze"
	if st.Op == OpThaw {
		verb = "Thawed"
	}
	if st.Session != nil {
		return verb + " " + st.Session.Name + "."
	}
	// A thaw of several goes in turn (DESIGN §4.3).
	if len(r.Queued) > 0 {
		return fmt.Sprintf("Thawing %d sessions in turn, one every 30 s, so that each agent finds the sign-in the one before renewed.", len(r.Sessions)+len(r.Queued))
	}
	switch n := len(r.Sessions); n {
	case 0:
		return "Nothing to " + st.Op + "."
	case 1:
		return verb + " 1 session."
	default:
		return fmt.Sprintf("%s %d sessions.", verb, n)
	}
}

// as reads a result as a T: the value itself, a pointer to one, or its
// JSON, as a client that ran the op over the socket holds it.
func as[T any](v any) T {
	switch x := v.(type) {
	case T:
		return x
	case *T:
		if x != nil {
			return *x
		}
	}
	var t T
	if b, err := json.Marshal(v); err == nil {
		_ = json.Unmarshal(b, &t)
	}
	return t
}

// sentence starts s with a capital and ends it with a full stop, unless it
// ends in punctuation already.
func sentence(s string) string {
	s = capital(strings.TrimSpace(s))
	if last, _ := utf8.DecodeLastRuneInString(s); s != "" && !strings.ContainsRune(".!?…:", last) {
		s += "."
	}
	return s
}

// capital starts s with a capital letter.
func capital(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	if n == 0 {
		return s
	}
	return string(unicode.ToUpper(r)) + s[n:]
}

// printable replaces control characters, which would steer a terminal.
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return '?'
		}
		return r
	}, s)
}

// OpenPath is the file a name means beside a session: ~/ is the home
// folder, and a relative name the session's folder's, or the home folder's
// when it has none.
func OpenPath(name, folder, home string) string {
	switch {
	case name == "~" || strings.HasPrefix(name, "~/"):
		return filepath.Join(home, strings.TrimPrefix(name, "~"))
	case filepath.IsAbs(name):
		return filepath.Clean(name)
	case folder != "":
		return filepath.Join(folder, name)
	default:
		return filepath.Join(home, name)
	}
}

// SplitFilePos splits a trailing :LINE or :LINE:COL (numbers from 1) off a
// file name, unless the name as given exists, as a file may have a colon
// in its name.
func SplitFilePos(name string, exists func(string) bool) (file string, line, col int) {
	if exists(name) {
		return name, 0, 0
	}
	num := func(s string) (int, bool) {
		n, err := strconv.Atoi(s)
		return n, err == nil && n >= 1 && s[0] != '+'
	}
	if i := strings.LastIndex(name, ":"); i >= 0 {
		if n, ok := num(name[i+1:]); ok {
			if j := strings.LastIndex(name[:i], ":"); j >= 0 {
				if m, ok := num(name[j+1 : i]); ok {
					return name[:j], m, n
				}
			}
			return name[:i], n, 0
		}
	}
	return name, 0, 0
}

// leadNamed is the session :lead NAME goes under: this machine's session
// with id or name q, else the best match of q's words (FindSession), never
// self.
func leadNamed(sessions []Session, q, self string) *Session {
	var ours []Session
	for _, s := range sessions {
		if s.Host == "" && s.ID != self {
			ours = append(ours, s)
		}
	}
	for i, s := range ours {
		if s.ID == q || strings.EqualFold(s.Name, q) {
			return &ours[i]
		}
	}
	return FindSession(ours, q)
}
