package ipc

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/irie-people/irie/internal/event"
	"github.com/irie-people/irie/internal/learn"
)

// API is the protocol version. Additions keep backwards compatibility.
const API = 1

// Ops this version serves.
const (
	OpHello     = "hello"
	OpList      = "list"
	OpSubscribe = "subscribe"
	OpSpawn     = "spawn"
	OpShow      = "show"
	OpHook      = "hook"
	// OpComplete is an addition to the ops of DESIGN §2.4: the candidates
	// Tab offers for an @ or + token of the command bar (M3).
	OpComplete = "complete"
	// OpAttachInfo is the planned op of DESIGN §2.4, here for the Mac app:
	// how a terminal outside Irie attaches to the slot (docs/MAC.md).
	OpAttachInfo = "attach-info"
	// OpMove is an addition to the ops of DESIGN §2.4: it carries an idle
	// Claude Code session that runs outside Irie on in an Irie pane (§4.6).
	OpMove = "move"
	// OpRename gives a session a new name, which a restarted core keeps
	// and Claude Code's titles leave be (DESIGN §2.4, M4).
	OpRename = "rename"
	// OpPreflight checks a local profile's model before a spawn (M10).
	OpPreflight = "preflight"
	// OpLocal and OpStatus are additions for local models and cost
	// (DESIGN §6.3): what the local server and the machine's memory give,
	// and one status update of a Claude Code session.
	OpLocal  = "local"
	OpStatus = "status"
	// Routing (DESIGN §6.4): a rating of a session, a dry run of the
	// router, the result of a session's last turn, and a tool session such
	// as local setup.
	OpRate   = "rate"
	OpRoute  = "route"
	OpResult = "result"
	OpTool   = "tool"
	// OpLabel gives tasks their classes, which the router sorts new tasks
	// by (DESIGN §6.4).
	OpLabel = "label"
	// OpFind looks sessions up by what they did: their names, their tasks
	// and what their agents said (DESIGN §4.5).
	OpFind = "find"
	// OpClose ends a session's agent and removes its row; OpReopen, its
	// undo, carries the session on again (DESIGN §2.4, §4.5).
	OpClose  = "close"
	OpReopen = "reopen"
	// OpUnlanded says what of the work of the sessions a close would close
	// has not landed, and closes nothing: a client asks before it closes,
	// to say so first (DESIGN §4.5, "Work that is not live").
	OpUnlanded = "unlanded"
	// OpUndo and OpRedo step back and forth through the history of what
	// the user did (DESIGN §2.4, §4.5).
	OpUndo = "undo"
	OpRedo = "redo"
	// OpTheme gives the core the Mac app's palette, which the agents'
	// colours on Irie's status line follow (DESIGN §6.3).
	OpTheme = "theme"
	// OpDog lists the jots that are not through: what each left that has
	// not landed, by the jot dog's last look (DESIGN §4.8).
	OpDog = "dog"
	// OpConfig reads the config in effect, or edits the config file in
	// place and runs on the result at once: the Mac app's Settings window
	// (DESIGN §5.5).
	OpConfig = "config"
	// OpTrod is the trod bot's report: whether it works now, the
	// rules and guidelines it gives, and what it did (DESIGN §4.10).
	OpTrod = "trod"
	// OpGabriel is Gabriel's report: whether the user is at the computer
	// and the machine busy, what is in their focus, and what he holds back
	// (DESIGN §4.11). It answers a GabrielResult.
	OpGabriel = "gabriel"
	// OpArch lists Irie's arch agents for any client to draw (DESIGN
	// §4.11): each one's name and work, whether he is on, what he does now,
	// what a person can do with him, and his settings. It answers an
	// ArchResult.
	OpArch = "arch"
	// OpRaphael is Raphael's report (DESIGN §4.11): what his last look at
	// the computer found, with his advice, and what he restarted; it starts
	// a look, runs a fix the person said OK to, or marks a startup item as
	// theirs. A fix from inside an agent is refused. It answers a
	// RaphaelResult.
	OpRaphael = "raphael"
	// OpReady checks that the computer has what Irie needs, as its agents
	// see it: tmux, Claude Code, signed in, git (DESIGN §2.7). It answers
	// a ready.Report, for the Mac app's welcome.
	OpReady = "ready"
	// OpVPN reads or changes the VPN that vpn.provider names through its
	// own command line, while vpn.on (DESIGN §4.18). A change from inside
	// an agent is refused.
	OpVPN = "vpn"
	// OpAnon says how anonymous research stands, and starts Irie's own
	// Tor and SearXNG (DESIGN §4.16).
	OpAnon = "anon"
	// OpPlugins lists Irie's plugins, each with its parts and how far each
	// is set up on this computer (DESIGN §4.17).
	OpPlugins = "plugins"
	// OpHelpers lists your helpers, the programs of yours that Irie keeps
	// running from your plugins' manifests, each with whether it runs and
	// what its status file says (DESIGN §4.17); it starts one again when
	// asked.
	OpHelpers = "helpers"
	// OpMarkets is the markets plugin's map (DESIGN §4.17): where the page
	// in markets.folder is, for :markets and the Mac app's Markets window,
	// or with a task, a session that works on the map in its folder.
	OpMarkets = "markets"
	// OpLearn gives what the Help menu shows: the learning resources, the
	// user's own links and the glossary (docs/proposals/learning.md).
	OpLearn = "learn"
	// OpVariorum is the writing plugin's Variorum tab
	// (docs/proposals/writers.md): where Irie's part of Variorum stands,
	// Variorum's two setups kept or forgotten, and the notes shared with
	// Irie read through Variorum's door. It answers a VariorumResult.
	OpVariorum = "variorum"
	// OpRebuilds is the prompt-cache meter's report (DESIGN §6.3): the
	// sessions and the causes that rebuilt their caches most today and in
	// the last seven days, and what that cost. It answers a RebuildsResult.
	OpRebuilds = "rebuilds"
	// OpCosts is the ledger's report (DESIGN §6.3): what the model calls of
	// Irie's sessions and of Irie itself cost at the list price of their
	// day, today, in the last seven days and in the last 30, by purpose and
	// model, with the calls that have no price counted apart. It answers a
	// CostsResult.
	OpCosts = "costs"
)

// FeatureTutor is in hello's features when spawn takes SpawnArgs.Tutor.
const FeatureTutor = "spawn-tutor"

// FeatureSpawnModel is in hello's features when spawn takes SpawnArgs.Model.
const FeatureSpawnModel = "spawn-model"

// FeatureSpawnTop is in hello's features when spawn takes SpawnArgs.Top
// and input InputArgs.Top: a task sent to the top.
const FeatureSpawnTop = "spawn-top"

// FeatureBoostAlways is in hello's features when the core boosts the
// user's focus always with arch.gabriel.always, and its header says how
// Gabriel boosts (Header.Boost).
const FeatureBoostAlways = "boost-always"

// FeatureWatch is in hello's features when subscribe takes ViewWatch: the
// freeze dog watches the window that asks (DESIGN §2.4).
const FeatureWatch = "watch"

// FeatureExplain is in hello's features when materialize takes
// MaterializeArgs.Explain: a card that explains, as the Teach tile shows.
const FeatureExplain = "materialize-explain"

// FeatureUndoConfirm is in hello's features when undo and redo take
// UndoArgs.Confirm.
const FeatureUndoConfirm = "undo-confirm"

// ViewApp is the SubscribeArgs.View of the Mac app. While one subscribes
// with it, the slot fills irie:0 (docs/MAC.md).
const ViewApp = "app"

// ViewWatch is the SubscribeArgs.View of a window that asks the freeze dog
// to watch it (DESIGN §2.4): the stream carries only pings, which the
// window answers with a Pong from its main loop. A ping left unanswered
// for ui.freeze_dog has its process force quit and, for the Mac app,
// opened again.
const ViewWatch = "watch"

// Error codes.
const (
	CodeBadRequest = "bad_request"
	CodeBadArgs    = "bad_args"
	CodeUnknownOp  = "unknown_op"
	CodeNotFound   = "not_found"
	CodeAmbiguous  = "ambiguous" // a name that fits more than one thing; the message lists them
	CodeBusy       = "busy"      // the session is busy or still running, so this cannot happen now
	CodeInternal   = "internal"
	CodeStale      = "stale" // an answer to a question whose situation has moved on; nothing was done
	// CodeNeedsStronger refuses a delegated task that no profile cheaper
	// than its delegator is accurate enough for.
	CodeNeedsStronger = "needs_stronger"
)

// Session states (DESIGN §5.3), derived from the session's events. Frozen is
// in control.go. The core derives paused and pausing once it can pause (M5);
// the sidebar already draws them.
const (
	StateFailed   = "failed"
	StateExited   = "exited"
	StateNeedsYou = "needs_you"
	StateStalled  = "stalled"
	StateWorking  = "working"
	StateStarting = "starting"
	StateDone     = "done"
	StateIdle     = "idle"
	StatePaused   = "paused"
	StatePausing  = "pausing"
	// StateResting is a session whose agent ended to free memory while its
	// card stays, conversation and all: opening it or sending it a message
	// starts its agent again (DESIGN §4.3). It comes after failed and
	// before exited.
	StateResting = "resting"
)

// Session is one row of the session list.
type Session struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Agent    string    `json:"agent,omitempty"` // "main"
	State    string    `json:"state"`
	Reason   string    `json:"reason,omitempty"`   // why it needs you, stalled or failed
	Detail   string    `json:"detail,omitempty"`   // what it is doing or needs, in plain words, for its row
	Command  string    `json:"command,omitempty"`  // the tool call the detail is about, as "Bash · go test ./...", for its details
	Tail     []string  `json:"tail,omitempty"`     // the last screen lines of a stalled or failed spawn
	Warnings []string  `json:"warnings,omitempty"` // what Irie cannot do for this session
	ExitCode *int      `json:"exit_code,omitempty"`
	Created  time.Time `json:"created"`
	Cwd      string    `json:"cwd,omitempty"`
	Repo     string    `json:"repo,omitempty"`     // the main checkout of the repo the task runs in
	Worktree string    `json:"worktree,omitempty"` // the worktree Irie made for the task
	Branch   string    `json:"branch,omitempty"`   // the worktree's branch
	Copied   []string  `json:"copied,omitempty"`   // the local files copied into the worktree
	Profile  string    `json:"profile,omitempty"`
	// As is the named agent of the user's the session runs as, as its
	// card shows it: its icon and called name, such as "⚒️ Wren"
	// (DESIGN §4.25); "" for none.
	As       string `json:"as,omitempty"`
	VendorID string `json:"vendor_id,omitempty"`
	Pane     string `json:"pane,omitempty"`
	Shown    bool   `json:"shown,omitempty"`
	// Subagents are the session's running subagents, oldest first.
	Subagents []Subagent `json:"subagents,omitempty"`
	// Team is the session's teammates, each in a terminal pane of its own
	// on the team server, in the order they started (DESIGN §2.3).
	Team []Teammate `json:"team,omitempty"`
	// Subs is set while its own turn is over (done or idle) and its helpers
	// or teammates still work: it waits on them, which its row says in
	// place of to verify (DESIGN §5.3).
	Subs *Subs `json:"subs,omitempty"`
	// Tokens is what the session's model calls have used, from its
	// transcripts; nil until Irie has read any usage.
	Tokens *Tokens `json:"tokens,omitempty"`

	// What the session runs on and costs (DESIGN §6.3).
	Tutor   string   `json:"tutor,omitempty"`    // its tutor mode, explain or teach; empty when off (learn.tutor)
	Anon    string   `json:"anon,omitempty"`     // the compartment it researches in, anonymously (DESIGN §4.16)
	Model   string   `json:"model,omitempty"`    // the model the agent runs
	Local   bool     `json:"local,omitempty"`    // a local model, which costs memory rather than tokens
	CostUSD *float64 `json:"cost_usd,omitempty"` // what it has cost at list price, from its status line
	Context *float64 `json:"context,omitempty"`  // how full its context is, in percent
	Memory  int64    `json:"memory,omitempty"`   // what its processes take in memory, in bytes

	// How it was routed and how it went (DESIGN §6.4).
	Class  string `json:"class,omitempty"`  // small, medium or hard
	Routed bool   `json:"routed,omitempty"` // auto chose its profile
	Parent string `json:"parent,omitempty"` // the session that delegated it
	Rated  string `json:"rated,omitempty"`  // good or bad, as the user said

	// Where the user put it and what they did to it (control.go).
	Order    int        `json:"order"`              // its place in the list, from 0 at the top
	Parked   bool       `json:"parked,omitempty"`   // in the Parked group at the end of the list
	Pinned   bool       `json:"pinned,omitempty"`   // in the Pinned group at the top of the list
	Space    string     `json:"space,omitempty"`    // the space it is in (spaces.go); "" for the first
	Group    string     `json:"group,omitempty"`    // the group it is in (groups.go); "" for none
	Lead     string     `json:"lead,omitempty"`     // the session it is under, while that is open and in its place (leads.go)
	Priority int        `json:"priority,omitempty"` // 1 while it is promoted
	Frozen   *time.Time `json:"frozen,omitempty"`   // when it was frozen, while it is
	Freezing bool       `json:"freezing,omitempty"` // frozen, but its agent runs until its next tool call
	// Rest is set while it rests: its agent ended to free memory, and its
	// card stays, with its conversation (DESIGN §4.3).
	Rest *Rest `json:"rest,omitempty"`
	// Shell is set while its agent has ended (exited or failed) and its
	// terminal goes on as the user's shell, in its folder: what is typed
	// there runs (spawn.shell_after_exit, DESIGN §2.3).
	Shell bool `json:"shell,omitempty"`

	// Hue is which of the agents' colours it takes while it works, from 1
	// to ui.AgentColors, the same for as long as it lives (internal/core,
	// hue.go); 0 until the core gives it one.
	Hue int `json:"hue,omitempty"`

	// Host is the machine it runs on when that is another machine, a core
	// this one is paired with (docs/proposals/multi-host.md §4.5). Its id
	// is then the host's name, a slash and that core's own id, which a
	// client sends back as it is: this core passes the call on.
	Host string `json:"host,omitempty"`
	// HostDown is since when its host has not answered, while it does not.
	HostDown *time.Time `json:"host_down,omitempty"`

	// Loose is what its jot left that has not landed, by the jot dog's
	// last look, while its turn is over (DESIGN §4.8); nil when the jot is
	// through or the dog does not watch it.
	Loose *Loose `json:"loose,omitempty"`
	// Trod is what the trod bot did for it in this night's shift or
	// the last (DESIGN §4.10); nil when it did nothing.
	Trod *TrodRow `json:"trod,omitempty"`

	// Rebuilds is how often its prompt cache was written again in the
	// last seven days, and what that cost (DESIGN §6.3); nil when it was
	// not.
	Rebuilds *Rebuilds `json:"rebuilds,omitempty"`
	// Cold is what waking it costs now that its prompt cache has run out:
	// its next turn writes its whole context into the cache again; nil
	// while the cache is warm, while it works, or when Irie cannot tell.
	Cold *Cold `json:"cold,omitempty"`

	// Lock is what its agent lock names that a check asks OSV.dev about,
	// with what the last check found and, while an advisory affects one,
	// the card's words (DESIGN §4.21); nil when its lock names none.
	Lock *LockRow `json:"lock,omitempty"`
}

// Rebuilds is the prompt-cache meter's count for one session (DESIGN §6.3):
// the requests that wrote most of its context into the cache again instead
// of reading it, today since midnight and in the last seven days, today's
// among them, with what they cost at list price.
type Rebuilds struct {
	Today    int       `json:"today"`
	TodayUSD float64   `json:"today_usd"`
	Week     int       `json:"week"`
	WeekUSD  float64   `json:"week_usd"`
	Last     time.Time `json:"last"`            // when the latest was
	Cause    string    `json:"cause,omitempty"` // what woke it for the latest, RebuildYou and the rest; "" when Irie cannot tell
	// Words say it for its card, in plain words, once today's rebuilds cost
	// usage.rebuild_card: "$4.10 today: woke cold 3 times". "" until then.
	Words string `json:"words,omitempty"`
}

// What woke a session for a rebuild of its prompt cache (DESIGN §6.3), as
// a rebuild's cause.
const (
	RebuildYou        = "you"        // your message, or your answer at a prompt, after a long idle
	RebuildTrod       = "trod"       // a message the trod bot typed
	RebuildDog        = "dog"        // the jot dog sent its turn on
	RebuildThaw       = "thaw"       // a thaw, in the middle of its work
	RebuildReopen     = "reopen"     // a reopen
	RebuildBackground = "background" // work of its own in the background, or a wakeup
	RebuildLimit      = "limit"      // Claude Code carried it on at a usage limit's reset
	RebuildBoost      = "boost"      // Irie's carry-on after its turns failed on API errors (boost.on)
	RebuildTool       = "tool"       // one of its tool calls ran longer than the cache lives
	RebuildChanged    = "changed"    // not cold: the start of its prompt changed, as for another model or other tools
)

// Cold is what waking a session costs once its prompt cache has run out
// (DESIGN §6.3): its next turn writes the whole context into the cache
// again.
type Cold struct {
	Since  time.Time `json:"since"`  // when its cache ran out
	Tokens int64     `json:"tokens"` // its context, which the next turn writes again
	USD    float64   `json:"usd"`    // what that costs at list price
	Words  string    `json:"words"`  // the price in a few words, for where you wake it: "~$2.40 to wake"
}

// RebuildsResult is the prompt-cache meter's report (irie ctl rebuilds):
// today since midnight and the last seven days, today included.
type RebuildsResult struct {
	On    bool         `json:"on"` // usage.rebuilds
	Today RebuildsSpan `json:"today"`
	Week  RebuildsSpan `json:"week"`
}

// RebuildsSpan is the rebuilds of one span of time, with the sessions and
// the causes ranked by what their rebuilds cost, the most first.
type RebuildsSpan struct {
	From     time.Time      `json:"from"`
	Count    int            `json:"count"`
	Tokens   int64          `json:"tokens"`
	USD      float64        `json:"usd"`
	Sessions []RebuildsPart `json:"sessions"`
	Causes   []RebuildsPart `json:"causes"`
}

// CostsResult is the ledger's report (irie ctl costs).
type CostsResult struct {
	Spans []CostsSpan `json:"spans"` // today since midnight, the last seven days and the last 30, today included
	// Sessions are those with calls in the last 30 days, what they cost
	// first, then those with calls that have no price.
	Sessions []CostsSession `json:"sessions"`
}

// CostsSpan is what the calls of a span of days came to.
type CostsSpan struct {
	Name     string      `json:"name"` // today, week or month
	From     string      `json:"from"` // its first day, 2006-01-02
	Total    CostsTally  `json:"total"`
	Purposes []CostsPart `json:"purposes"` // what cost most first
	Models   []CostsPart `json:"models"`
}

// CostsTally is what some calls came to.
type CostsTally struct {
	Calls    int     `json:"calls"`
	USD      float64 `json:"usd"`                // what those with a price cost
	Unpriced int     `json:"unpriced,omitempty"` // calls to a model with no price, whose cost is not known
	Free     int     `json:"free,omitempty"`     // calls on this computer or a server of the owner's
	Searches int64   `json:"searches,omitempty"` // web searches among them
	Words    string  `json:"words"`              // "$12.40, plus 3 calls with no price"
}

// CostsPart is one purpose's or one model's share of a span.
type CostsPart struct {
	Name string `json:"name"`
	CostsTally
}

// CostsSession is one session's calls since it began, and Claude Code's
// own figure for it from its last status line, which a reopen starts
// again at $0.
type CostsSession struct {
	ID      string     `json:"id"`
	Name    string     `json:"name"`
	Open    bool       `json:"open,omitempty"`
	Profile string     `json:"profile,omitempty"`
	Class   string     `json:"class,omitempty"`
	Ledger  CostsTally `json:"ledger"`
	Claude  *float64   `json:"claude_usd,omitempty"`
}

// RebuildsPart is one session's or one cause's share of a span's rebuilds.
// A cause's Name is one of RebuildYou and the rest, "trod-thaw" for the
// trod bot's thaws, or "" when Irie could not tell; Words say it in plain
// words.
type RebuildsPart struct {
	ID     string  `json:"id,omitempty"` // the session's id, for a session
	Name   string  `json:"name"`
	Words  string  `json:"words,omitempty"`
	Open   bool    `json:"open,omitempty"` // the session is open
	Count  int     `json:"count"`
	Tokens int64   `json:"tokens"`
	USD    float64 `json:"usd"`
}

// TrodRow is what the trod bot did for a session in one shift.
type TrodRow struct {
	Sent   int       `json:"sent"`   // how often it sent the session on
	Last   time.Time `json:"last"`   // when it last did
	Reason string    `json:"reason"` // why it last did: question, error, limit or loose
}

// TrodShift is the trod bot while it is in its hours, for the
// sidebars' header (DESIGN §4.10).
type TrodShift struct {
	Until *time.Time `json:"until,omitempty"` // when its hours end; nil for a shift around the clock
	Away  bool       `json:"away,omitempty"`  // you are away, so it steps in
	Awake bool       `json:"awake,omitempty"` // it keeps the Mac awake
	// Capped: the plan is past trod.max_plan_use, or with trod.pace past
	// today's line, so it sends nothing on.
	Capped bool `json:"capped,omitempty"`
	// Hand: you started it by hand, so it works while you are at the Mac,
	// until nothing is left or the plan is as full as it may get.
	Hand bool `json:"hand,omitempty"`
}

// TrodArgs start a run of the trod bot by hand, which works at once, until
// Until if given, until no session has work left, or until the plan is as
// full as trod.max_plan_use; or stop one. With neither, the op only
// reports.
type TrodArgs struct {
	Start bool       `json:"start,omitempty"`
	Stop  bool       `json:"stop,omitempty"`
	Until *time.Time `json:"until,omitempty"`
}

// TrodHand is the run of the trod bot you started by hand last.
type TrodHand struct {
	From  time.Time  `json:"from"`
	Until *time.Time `json:"until,omitempty"`
	On    bool       `json:"on"`              // it still works
	Ended *time.Time `json:"ended,omitempty"` // when it ended
	Why   string     `json:"why,omitempty"`   // why it ended: nothing was left, the plan, its time, or you
}

// TrodResult is the trod bot's report (DESIGN §4.10).
// ArchResult is every arch agent, by rank (OpArch). A client draws each
// one as it comes, so a new arch agent needs no change to any client.
type ArchResult struct {
	Agents []ArchAgent `json:"agents"`
	Sleep  *ArchSleep  `json:"sleep,omitempty"` // their sleep, `irie ctl sleep`
}

// ArchSleep is the arch agents' sleep (DESIGN §4.11): once a night, in the
// trod bot's hours (trod.start to trod.end) once the user has been away
// trod.away, each gets better at his job with plain code and the local
// models on this computer, at no tokens. A night job, such as Mikael's
// training, runs in it through `irie ctl sleep --turn`.
type ArchSleep struct {
	Asleep bool      `json:"asleep"`          // they sleep now
	Night  time.Time `json:"night"`           // the night it is, or the last one: when its hours start
	Until  time.Time `json:"until"`           // when that night's hours end
	Away   string    `json:"away,omitempty"`  // how long the user must have been away first, such as "15m"
	Idle   string    `json:"idle,omitempty"`  // since the user's last keyboard or mouse input, when read
	Model  string    `json:"model,omitempty"` // the local model they sleep with, "" for the best that fits
	// Turn is the night job that has the machine now, when one has: one at
	// a time, so two never load models at once.
	Turn     *SleepTurn `json:"turn,omitempty"`
	Sleepers []Sleeper  `json:"sleepers"` // each arch agent and night job, and his last night
	// Order is the user's order of the nights (night_order, DESIGN §4.25),
	// the first first: the named agents' and the arch agents' that have
	// one. The rest sleep after them, the arch agents first (Place).
	Order []string `json:"order,omitempty"`
}

// SleepTurn is the night job that has the turn on the machine.
type SleepTurn struct {
	Name  string    `json:"name"`
	PID   int       `json:"pid,omitempty"`
	Since time.Time `json:"since"`
}

// Sleeper is an arch agent, or a night job, in their sleep.
type Sleeper struct {
	Name  string    `json:"name"`           // gabriel, raphael and raguel, or a night job's name
	Job   bool      `json:"job,omitempty"`  // a night job run by `irie ctl sleep --turn`, not the core
	Night time.Time `json:"night,omitzero"` // the night he last slept
	Note  string    `json:"note,omitempty"` // what came of it, in a line
	// Due says the sleeper's night may begin in the night under way: an
	// arch agent who sleeps in it and has not yet, or a named agent whose
	// night is not spent and not held back. A night after it in the order
	// waits for it (ArchSleep.Ahead).
	Due bool `json:"due,omitempty"`
}

// Place is name's place in the night's order (DESIGN §4.25): its place in
// Order, the user's; after those, an arch agent's own sleep, own; then the
// rest. A night waits while one with a lower place may begin.
func (s ArchSleep) Place(name string, own bool) int {
	if i := slices.Index(s.Order, name); i >= 0 {
		return i
	}
	if own {
		return len(s.Order)
	}
	return len(s.Order) + 1
}

// Ahead are the sleepers whose nights may begin and come before name's in
// the night's order, whom its night waits for; own says name is an arch
// agent's own sleep, as a sleeper that is no Job is.
func (s ArchSleep) Ahead(name string, own bool) []Sleeper {
	me := s.Place(name, own)
	var ahead []Sleeper
	for _, x := range s.Sleepers {
		if x.Due && x.Name != name && s.Place(x.Name, !x.Job) < me {
			ahead = append(ahead, x)
		}
	}
	return ahead
}

// ArchAgent is one arch agent as a client shows him.
type ArchAgent struct {
	Name     string        `json:"name"`               // such as gabriel: its key, the same in every copy
	Called   string        `json:"called,omitempty"`   // its name as a person reads it, such as Gabriel; a copy's own
	Nickname string        `json:"nickname,omitempty"` // what people may call him for short, such as Raffi
	Icon     string        `json:"icon,omitempty"`     // his mark, one or two emoji
	Title    string        `json:"title"`              // his work in a few words
	About    string        `json:"about"`              // his work in a sentence or two
	On       bool          `json:"on"`                 // he works now
	Status   string        `json:"status,omitempty"`   // what he does now, in a line
	Actions  []ArchAction  `json:"actions,omitempty"`  // what a person can do with him now
	Items    []ArchItem    `json:"items,omitempty"`    // what he found or holds, a line each, under his status
	Settings []ArchSetting `json:"settings,omitempty"` // his settings, in the order to show them
}

// ArchAction is something a person can do with an arch agent: a client
// shows Label and, when it is used, calls Op with Args as they are.
//
// An action with Ask is one the person must say OK to, having read what
// it will do: a client shows Ask first, such as the commands a fix runs,
// and only on their OK calls Op, with Args and "ok": true. An op that
// offers such an action refuses it without "ok", so a client that does not
// know Ask never runs one unasked.
type ArchAction struct {
	Label string          `json:"label"` // such as "Boost for 1 hour"
	Op    string          `json:"op"`    // such as gabriel
	Args  json.RawMessage `json:"args,omitempty"`
	Done  string          `json:"done,omitempty"` // what the client says once it worked
	Ask   string          `json:"ask,omitempty"`  // what the person reads, and says OK to, before it runs
}

// ArchItem is one thing an arch agent found or holds, such as a disk
// nearly full or a cache to clear: a line a client lists under his status,
// with what a person can do about it.
type ArchItem struct {
	Text    string       `json:"text"`              // what it is, in a line
	Detail  string       `json:"detail,omitempty"`  // his advice and evidence, a few lines
	Level   string       `json:"level,omitempty"`   // ArchOK, ArchNote or ArchWarn: how a client marks it
	Actions []ArchAction `json:"actions,omitempty"` // what a person can do about it
}

// The levels of an ArchItem.
const (
	ArchOK   = "ok"   // well
	ArchNote = "note" // worth a look
	ArchWarn = "warn" // needs care
)

// ArchSetting is one of an arch agent's settings: a config key (the config
// op reads and writes it), how a client edits it, and what to call it.
type ArchSetting struct {
	Key   string `json:"key"`            // such as arch.gabriel.away
	Kind  string `json:"kind"`           // ArchBool, ArchDuration, ArchNumber or ArchLines
	Label string `json:"label"`          // such as "You're away after"
	Help  string `json:"help,omitempty"` // a line on what it does
	// Value is the setting's value now, as the config op has it: a
	// duration as a string such as "5m".
	Value json.RawMessage `json:"value,omitempty"`
}

// The kinds of ArchSetting.
const (
	ArchBool     = "bool"     // a switch
	ArchDuration = "duration" // a duration such as "5m"
	ArchNumber   = "number"   // a number
	ArchLines    = "lines"    // a list of one-line texts
)

// RaphaelArgs asks for Raphael's report (OpRaphael). With Check he looks
// at the computer again first; with Fix and OK he runs that finding's fix,
// which the person has read and said OK to; with Mine he no longer flags
// that startup item, which the person knows. Wait answers once the look or
// the fix is done, rather than as it starts. Told says the person was shown
// that tell (Header.Tells), so that no header carries it again.
type RaphaelArgs struct {
	Check bool   `json:"check,omitempty"`
	Fix   string `json:"fix,omitempty"` // a finding's id
	OK    bool   `json:"ok,omitempty"`  // the person said OK to the fix, having read what it runs
	Mine  string `json:"mine,omitempty"`
	Wait  bool   `json:"wait,omitempty"`
	Told  string `json:"told,omitempty"` // a tell's id
}

// Tell is news an arch agent tells the person once, such as Raffi's after
// a kernel panic, or when the disk falls short of the room he keeps for
// swap (DESIGN §4.11). Every header carries it until a client the person
// reads says it showed it (RaphaelArgs.Told), for a day at most: the Mac
// app shows it as a notice, which its Notices tab keeps, and a sidebar says
// it in its status line.
type Tell struct {
	ID    string    `json:"id"`              // the same for the same news, such as panic:<report>
	From  string    `json:"from"`            // the arch agent, such as raphael
	At    time.Time `json:"at"`              // when he told it
	Level string    `json:"level"`           // note, or warn for what needs care
	Text  string    `json:"text"`            // the point, in one plain sentence
	Lines []string  `json:"lines,omitempty"` // up to three short lines after it
}

// RaphaelCleared is a cache Raphael cleared by himself, to keep the room
// the swap needs free (DESIGN §4.11).
type RaphaelCleared struct {
	At    time.Time `json:"at"`
	ID    string    `json:"id"`              // which cache, such as go-build
	What  string    `json:"what"`            // what he cleared, in words
	Path  string    `json:"path"`            // where, with ~ for the home folder
	Size  int64     `json:"size"`            // what it took on the disk, in bytes
	Freed int64     `json:"freed"`           // what the disk's free space gained, which other programs move too
	Free  int64     `json:"free"`            // the free disk after it
	Error string    `json:"error,omitempty"` // why it stopped short, when it did
}

// RaphaelResult is Raphael's report (OpRaphael).
type RaphaelResult struct {
	On       bool             `json:"on"`                // arch.raphael.on: he restarts what stops answering and looks over the computer
	Checking bool             `json:"checking"`          // a look is under way
	Checked  *time.Time       `json:"checked,omitempty"` // when he last looked at the caches, startup items and protections; nil before his first look
	Took     string           `json:"took,omitempty"`    // how long that took, such as "48s"
	Next     *time.Time       `json:"next,omitempty"`    // when he looks next by himself
	Findings []RaphaelFinding `json:"findings"`          // what needs care first, then what is worth a look
	Fine     []string         `json:"fine"`              // what is well, a line each
	Fixing   string           `json:"fixing,omitempty"`  // the finding whose fix runs now
	Did      string           `json:"did,omitempty"`     // what the fix asked for did, with Wait
	Fixes    []RaphaelDone    `json:"fixes,omitempty"`   // the fixes he ran lately, newest first
	Restarts []RaphaelRestart `json:"restarts,omitempty"`
	// Room is the free disk against the room he keeps for swap, in words.
	Room string `json:"room,omitempty"`
	// Cleared are the caches he cleared by himself lately, newest first.
	Cleared []RaphaelCleared `json:"cleared,omitempty"`
	// Told is what he told the person lately, newest first.
	Told []Tell `json:"told,omitempty"`
}

// RaphaelFinding is one thing Raphael found.
type RaphaelFinding struct {
	ID       string      `json:"id"`
	Area     string      `json:"area"`  // processes, memory, disk, caches, startup, protection or alerts
	Level    string      `json:"level"` // ok, note or warn
	Text     string      `json:"text"`
	Advice   string      `json:"advice,omitempty"`
	Evidence []string    `json:"evidence,omitempty"` // what he saw, for what may have got in
	Sure     string      `json:"sure,omitempty"`     // how sure he is of it, in words; never certain
	Size     int64       `json:"size,omitempty"`     // bytes it takes, or a fix frees
	Fix      *RaphaelFix `json:"fix,omitempty"`
	Mine     bool        `json:"mine,omitempty"` // the person can mark it as theirs
}

// RaphaelFix is what Raphael can do about a finding, on the person's OK.
type RaphaelFix struct {
	Label string   `json:"label"`
	Run   []string `json:"run"` // what he will run, a command a line
	About string   `json:"about"`
	Undo  string   `json:"undo,omitempty"`
}

// RaphaelDone is a fix Raphael ran.
type RaphaelDone struct {
	At    time.Time `json:"at"`
	Label string    `json:"label"`
	Said  string    `json:"said"`            // what came of it, in words
	Error bool      `json:"error,omitempty"` // it failed, and Said says why
}

// RaphaelRestart is a part of Irie that stopped answering and Raphael
// restarted: the Mac app, a sidebar or the core.
type RaphaelRestart struct {
	At     time.Time `json:"at"`
	What   string    `json:"what"`             // app, sidebar or core
	Report string    `json:"report,omitempty"` // where it was stuck, in the freezes folder
}

// GabrielArgs starts or stops a boost (OpGabriel): for its time, the user's
// focus gets the machine first whether it is busy or not. No args asks for
// the report alone.
type GabrielArgs struct {
	Boost bool   `json:"boost,omitempty"` // start a boost, or make the one on go on for For from now
	Stop  bool   `json:"stop,omitempty"`  // end the boost
	For   string `json:"for,omitempty"`   // how long, such as "30m"; "" = arch.gabriel.boost
}

// GabrielResult is Gabriel's report (OpGabriel).
type GabrielResult struct {
	On      bool   `json:"on"`      // he works in this core
	Outside bool   `json:"outside"` // he slows apps outside Irie too
	Present bool   `json:"present"` // the user is at the computer
	Idle    string `json:"idle"`    // since their last keyboard or mouse input, such as "4s"
	Busy    bool   `json:"busy"`    // the machine is busy
	Holding bool   `json:"holding"` // he holds back what is out of the user's focus
	// BoostUntil is when the boost ends, while one is on: the user's focus
	// gets the machine first then whether it is busy or not.
	BoostUntil *time.Time       `json:"boost_until,omitempty"`
	Always     bool             `json:"always,omitempty"`    // arch.gabriel.always: a boost that never ends, while the user is at the computer
	LowPower   bool             `json:"low_power,omitempty"` // macOS's Low Power Mode is on, which slows the whole machine
	Freed      []string         `json:"freed,omitempty"`     // the idle local models the boost unloaded
	CPUs       int              `json:"cpus"`
	RunQueue   float64          `json:"run_queue"`
	Pressure   int              `json:"pressure"`        // the kernel's memory pressure: 1 normal, 2 warn, 4 critical
	Front      string           `json:"front,omitempty"` // the app in front, when he read it
	Focus      []GabrielSession `json:"focus,omitempty"` // the sessions in the user's focus, the top among them
	// Top is the tab the user is on, first, with the subtasks it delegated:
	// it never steps back, and while it works the machine (TopBusy) every
	// other session but an install steps back for it, the rest of the focus
	// too (Back).
	Top     []GabrielSession `json:"top,omitempty"`
	TopBusy bool             `json:"top_busy,omitempty"`
	TopCPU  float64          `json:"top_cpu,omitempty"` // the top's share of the CPUs, in percent of one
	Back    []GabrielSession `json:"back,omitempty"`    // the sessions of the focus that step back for the top now
	Held    []GabrielSession `json:"held,omitempty"`    // the sessions he holds back, out of the focus
	Apps    []GabrielApp     `json:"apps,omitempty"`    // the apps outside Irie he slowed
	// Boosted are the sessions the user boosted (§4.3). While they work
	// (BoostedWork) every other session steps back for them, whether the
	// user is at the computer or away, which is no holding back of his.
	Boosted     []GabrielSession `json:"boosted,omitempty"`
	BoostedWork bool             `json:"boosted_work,omitempty"`
}

// GabrielSession is a session in Gabriel's report.
type GabrielSession struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// GabrielApp is an app outside Irie that Gabriel slowed.
type GabrielApp struct {
	PID  int     `json:"pid"`
	Name string  `json:"name"`
	CPU  float64 `json:"cpu"` // its share of a CPU when he slowed it, in percent
}

type TrodResult struct {
	On          bool          `json:"on"`                     // trod.on
	In          bool          `json:"in"`                     // on, and in its hours now
	Away        bool          `json:"away"`                   // you are away, by trod.away
	Works       bool          `json:"works"`                  // in its hours and you are away: it steps in
	Awake       bool          `json:"awake"`                  // it keeps the Mac awake
	IdleSeconds *int64        `json:"idle_seconds,omitempty"` // how long the Mac has had no keyboard or mouse input, when Irie can tell
	Start       string        `json:"start"`                  // trod.start and trod.end
	End         string        `json:"end"`
	From        time.Time     `json:"from"` // this night's shift, or the last
	To          time.Time     `json:"to"`
	MaxPlanUse  float64       `json:"max_plan_use"`         // trod.max_plan_use, in percent
	Line        *float64      `json:"line,omitempty"`       // with trod.pace, the day line: the most of the week it may use by now, in percent
	FiveHours   *float64      `json:"five_hours,omitempty"` // how full the plan's five hours and week are, in percent, when the status line said
	Week        *float64      `json:"week,omitempty"`
	Capped      bool          `json:"capped,omitempty"` // past max_plan_use, or the day line, so it sends nothing on
	Hand        *TrodHand     `json:"hand,omitempty"`   // the run you started by hand last
	Rules       []string      `json:"rules"`
	Guidelines  []string      `json:"guidelines"`
	Sessions    []TrodSession `json:"sessions"` // in the list's order
}

// TrodSession is what the trod bot did for one session in that shift,
// and why it leaves the session for you, if it does.
type TrodSession struct {
	ID    string     `json:"id"`
	Name  string     `json:"name"`
	State string     `json:"state"`
	Sent  []TrodSend `json:"sent,omitempty"`
	Left  string     `json:"left,omitempty"`
}

// TrodSend is one time the trod bot sent a session on.
type TrodSend struct {
	At     time.Time `json:"at"`
	Reason string    `json:"reason"` // question, error, limit or loose
	How    string    `json:"how"`    // stop (it sent the turn on), ask (it turned a question away) or typed
}

// Loose is what a jot left that has not landed (DESIGN §4.8).
type Loose struct {
	Dirty  int          `json:"dirty,omitempty"`  // files not committed
	Ahead  int          `json:"ahead,omitempty"`  // its own commits not in the land branch
	Land   string       `json:"land,omitempty"`   // that branch, when its repo has one (dog.land)
	Where  []LoosePlace `json:"where"`            // the worktrees that hold them
	Nudged int          `json:"nudged,omitempty"` // how often the dog sent it back to finish since your last prompt
	// Unproven is what its last message says that its own record
	// contradicts: UnprovenTests, that the tests pass while its latest
	// test run failed; UnprovenFaster or UnprovenSame, that it made
	// something faster, or left its output the same, while its latest
	// `irie ab` run said otherwise.
	Unproven string `json:"unproven,omitempty"`
}

// UnprovenTests is a jot whose last message says the tests pass while its
// latest test run failed (Loose.Unproven).
const UnprovenTests = "tests"

// UnprovenFaster is a jot whose last message says it made something faster
// while its latest `irie ab` run said new is slower, and UnprovenSame one
// that says the output is the same while that run said it differs
// (Loose.Unproven, DESIGN §4.24).
const (
	UnprovenFaster = "faster"
	UnprovenSame   = "same"
)

// Words says what is left in plain words, such as "3 files not committed ·
// 2 commits not in live".
func (l Loose) Words() string {
	var parts []string
	if l.Dirty > 0 {
		parts = append(parts, counted(l.Dirty, "file")+" not committed")
	}
	if l.Ahead > 0 {
		parts = append(parts, counted(l.Ahead, "commit")+" not in "+l.Land)
	}
	switch l.Unproven {
	case UnprovenTests:
		parts = append(parts, "says the tests pass, but the last run failed")
	case UnprovenFaster:
		parts = append(parts, "says it's faster, but its last A/B was slower")
	case UnprovenSame:
		parts = append(parts, "says the output is the same, but its last A/B differed")
	}
	return strings.Join(parts, " · ")
}

func counted(n int, thing string) string {
	if n == 1 {
		return "1 " + thing
	}
	return strconv.Itoa(n) + " " + thing + "s"
}

// LoosePlace is a worktree that holds work of a jot that has not landed.
type LoosePlace struct {
	Path   string `json:"path"`
	Branch string `json:"branch,omitempty"`
	Dirty  int    `json:"dirty,omitempty"`
	Ahead  int    `json:"ahead,omitempty"`
}

// DogResult lists the jots that are not through: the open ones in the
// list's order, then the closed ones, the last closed first: those that
// closed on their own in the last day, and the cards you closed in the last
// week whose commits had not landed as they closed and still have not. A
// jot you closed is done and listed for nothing else.
type DogResult struct {
	Jots []Jot `json:"jots"`
}

// Jot is a jot that is not through.
type Jot struct {
	ID     string     `json:"id"`
	Name   string     `json:"name"`
	State  string     `json:"state"`            // its row's state, or closed
	Closed *time.Time `json:"closed,omitempty"` // when it was closed
	// NotLive says you closed it with commits of its work not landed,
	// which Loose counts, its files not looked at (DESIGN §4.5).
	NotLive bool  `json:"not_live,omitempty"`
	Loose   Loose `json:"loose"`
}

// Tokens counts a session's model usage: each reply once, from the usage
// Claude Code records in the session's transcript and its finished
// subagents' transcripts.
type Tokens struct {
	Input      int64 `json:"input"`
	Output     int64 `json:"output"`
	CacheRead  int64 `json:"cache_read"`
	CacheWrite int64 `json:"cache_write"`
}

// Subagent is a subagent at work in a session (DESIGN §4.4): its hooks
// reported it started and not yet that it stopped.
type Subagent struct {
	Agent    string    `json:"agent"`          // sub:<vendor agent id>
	Type     string    `json:"type,omitempty"` // its kind, such as Explore
	Started  time.Time `json:"started"`
	Detail   string    `json:"detail,omitempty"`  // what it needs, or else what its newest running tool does, in plain words
	Command  string    `json:"command,omitempty"` // the tool call the detail is about
	NeedsYou bool      `json:"needs_you,omitempty"`
}

// Subs counts what a session whose own turn is over still waits on: its
// running helpers and its teammates at work.
type Subs struct {
	Helpers   int `json:"helpers,omitempty"`
	Teammates int `json:"teammates,omitempty"`
}

// Words says it in plain words, such as "2 helpers and 1 teammate".
func (s Subs) Words() string {
	var parts []string
	if s.Helpers > 0 {
		parts = append(parts, counted(s.Helpers, "helper"))
	}
	if s.Teammates > 0 {
		parts = append(parts, counted(s.Teammates, "teammate"))
	}
	return strings.Join(parts, " and ")
}

// Teammate is one of a session's agent-team teammates: a Claude Code
// session of its own, in a terminal pane on the team server.
type Teammate struct {
	Session  string `json:"session"`         // its tmux session on the team server, which a view attaches to
	Name     string `json:"name"`            // the name its team knows it by
	Color    string `json:"color,omitempty"` // the colour Claude Code gave it, such as blue
	Type     string `json:"type,omitempty"`  // the agent definition it runs
	Title    string `json:"title,omitempty"` // its terminal's title
	Working  bool   `json:"working,omitempty"`
	Dead     bool   `json:"dead,omitempty"`
	ExitCode *int   `json:"exit_code,omitempty"` // once it is dead
}

// Header is what the sidebar shows that is not a row.
type Header struct {
	Version string `json:"version,omitempty"`
	// RedOnDone is ui.red_on_done: a done session is drawn red, not green
	// (DESIGN §5.3), in every sidebar.
	RedOnDone bool `json:"red_on_done,omitempty"`
	// CloseWhenDone is spawn.close_when_done: a finished session closes
	// itself, so no sidebar keeps a Done group; closed ones are in history.
	CloseWhenDone bool `json:"close_when_done,omitempty"`
	// HelperStyle is ui.helper_style: how a view draws a helper beside its
	// session, as cards ("browser") or as a terminal ("terminal").
	HelperStyle string `json:"helper_style,omitempty"`
	// TerminalLinks is ui.terminal_links: where a link clicked in a
	// terminal opens, "rolodex" (the session's panes) or "browser" (the
	// computer's own apps). The link op applies it; a settings window
	// shows it while it can't read the config.
	TerminalLinks string  `json:"terminal_links,omitempty"`
	Plan          *Plan   `json:"plan,omitempty"`   // the Claude plan's use, from the newest status line
	Memory        *Memory `json:"memory,omitempty"` // the machine's memory
	Load          *Load   `json:"load,omitempty"`   // how busy the machine is
	// Machine is what another core needs to know of this machine before
	// it starts a task here.
	Machine *Machine `json:"machine,omitempty"`
	// Peers are the cores this one is paired with, and how each is.
	Peers []PeerInfo `json:"peers,omitempty"`
	// Trod is the trod bot while it is in its hours (DESIGN §4.10).
	Trod *TrodShift `json:"trod,omitempty"`
	// VPN is the VPN, while vpn.on (DESIGN §4.18).
	VPN *VPN `json:"vpn,omitempty"`
	// Boost is Gabriel's boost while one is on (DESIGN §4.11), however it
	// was started, so every client can say so.
	Boost *Boost `json:"boost,omitempty"`
	// Spaces are the spaces, in their order, the first first (spaces.go).
	Spaces []Space `json:"spaces,omitempty"`
	// Groups are your groups (groups.go), in the order they were made: a
	// sidebar draws each where the first of its sessions is.
	Groups []Group `json:"groups,omitempty"`
	// Theme is the palette the Mac app draws in, once it has said (the
	// theme op), so the terminal sidebar, the slot and the phone app draw
	// in it too; until then each keeps its own (ui.theme, Evergreen).
	Theme *Theme `json:"theme,omitempty"`
	// Zen is your zen, whether an app shows it, and what it offers now
	// (docs/proposals/zen.md), so every client draws zen's calm alike.
	Zen *Zen `json:"zen,omitempty"`
	// Tells is the news the arch agents tell the person once, which no
	// client has shown yet, oldest first (Tell).
	Tells []Tell `json:"tells,omitempty"`
	// Link is remote.link: a page of the person's own that the phone app's
	// home screen links to from its header.
	Link *Link `json:"link,omitempty"`
}

// Link is a page for a client to link to: the words on the link, and the
// page's http or https address.
type Link struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// Boost is Gabriel's boost as the header gives it: the user's focus gets
// the machine first, busy or not.
type Boost struct {
	Until  *time.Time `json:"until,omitempty"`  // when a boost started by hand ends
	Always bool       `json:"always,omitempty"` // arch.gabriel.always: whenever the user is at the computer
}

// Load is how busy the machine is, which a core also advertises to the
// cores it is paired with (docs/proposals/multi-host.md §4.2).
type Load struct {
	CPUs int `json:"cpus"`
	// RunQueue is the work waiting to run, averaged over the last minute
	// and rounded to a whole CPU: how many CPUs it would keep busy.
	RunQueue float64 `json:"run_queue"`
	// Pressure is the kernel's memory pressure: 1 normal, 2 a warning, 4
	// critical; none where the system does not say.
	Pressure int `json:"pressure,omitempty"`
	PTYs     int `json:"ptys"`              // ptys in use, to 8: every pane takes one
	PTYMax   int `json:"pty_max,omitempty"` // the most there can be
}

// Window is one window of a plan's use, such as the five hours.
type Window struct {
	Used     float64   `json:"used"` // percent, 0 to 100
	ResetsAt time.Time `json:"resets_at"`
}

// Plan is the use of a Claude Pro or Max plan's windows.
type Plan struct {
	FiveHour *Window `json:"five_hour,omitempty"`
	SevenDay *Window `json:"seven_day,omitempty"`
}

// Memory is the machine's memory and what Irie's work takes of it.
type Memory struct {
	Total     int64 `json:"total"`
	Available int64 `json:"available"`     // free now
	Agents    int64 `json:"agents"`        // what the sessions' processes take
	Local     int64 `json:"local"`         // what the models of Irie's own Ollama server take
	Budget    int64 `json:"budget"`        // the most local models may take
	Low       bool  `json:"low,omitempty"` // less is free than a model load must leave
}

type HelloArgs struct {
	Client  string `json:"client"`
	API     int    `json:"api"`
	Version string `json:"version,omitempty"`
}

type HelloResult struct {
	Version  string   `json:"version"`
	API      int      `json:"api"`
	Features []string `json:"features"`
}

type ListResult struct {
	Sessions []Session `json:"sessions"`
	// Outside lists the Claude Code sessions that run outside Irie, oldest
	// first (DESIGN §4.6). OutsideProblem says why that list may be old.
	Outside        []OutsideSession `json:"outside"`
	OutsideProblem string           `json:"outside_problem,omitempty"`
	// Closed lists the sessions reopen can carry on, the last closed first.
	Closed []ClosedSession `json:"closed"`
}

// ClosedSession is a closed session that reopen can carry on. Auto says
// that it closed on its own, by spawn.close_when_done; one closed by you,
// or by an agent at your word, is done (DESIGN §4.5). Lost says that its
// agent ended with Irie's tmux server, as when the Mac restarted, so it
// closed on its own as the core started again, and reopen brings it back
// as it was.
type ClosedSession struct {
	ID     string    `json:"id"`
	Name   string    `json:"name"`
	Closed time.Time `json:"closed"`
	Auto   bool      `json:"auto,omitempty"`
	Lost   bool      `json:"lost,omitempty"`
	// Working says a lost session was at work when it was lost, or was
	// boosted: a restore starts its agent again, and brings back the rest
	// resting (DESIGN §4.5).
	Working bool `json:"working,omitempty"`
	// Cold is what its next turn would cost once reopened, now that its
	// prompt cache has run out (DESIGN §6.3); nil while the cache is warm
	// or when Irie cannot tell.
	Cold *Cold `json:"cold,omitempty"`
}

// CloseArgs name the session to close, or several: Sessions close together,
// as one step of the history, which one undo takes back (DESIGN §4.5).
// Finished adds every session whose work is through, as close_when_done
// would close it, but for the pinned ones, the parked ones and another
// machine's: the sidebars' Close All Finished.
type CloseArgs struct {
	Session  string   `json:"session,omitempty"`
	Sessions []string `json:"sessions,omitempty"`
	Finished bool     `json:"finished,omitempty"`
	// Space keeps Finished to the sessions of one space ("" for the
	// first); without it, every space's.
	Space *string `json:"space,omitempty"`
}

// CloseResult lists the sessions a close closed, and those of them whose
// work had not landed, which a close never waits on: a script hears it
// here, and irie ctl dog lists them for a week (DESIGN §4.5, §4.8).
type CloseResult struct {
	Sessions []string  `json:"sessions"`
	NotLive  []NotLive `json:"not_live,omitempty"`
}

// UnlandedResult is what of the work of the sessions a close of its
// args would close has not landed: those sessions, in the list's order,
// and the cards among them whose work has not landed.
type UnlandedResult struct {
	Sessions []string  `json:"sessions"`
	NotLive  []NotLive `json:"not_live"`
}

// NotLive is a card whose work has not landed: the commits on the branch
// of the worktree Irie made for it whose work its repo's land branch
// lacks, dog.land or else live. A merge is not counted, nor a commit the
// land branch has in another form, as a cherry-pick (DESIGN §4.5).
type NotLive struct {
	Session string   `json:"session"`
	Name    string   `json:"name"`
	Path    string   `json:"path"`             // its worktree
	Branch  string   `json:"branch,omitempty"` // that worktree's branch
	Land    string   `json:"land"`             // the branch its work has not reached
	Ahead   int      `json:"ahead"`            // how many of its commits
	Commits []string `json:"commits"`          // the first of them, as "abc1234 subject", newest first
}

// Words says it in a line: "2 commits on irie/fix not in live: abc1234
// Fix it; def5678 Test it".
func (n NotLive) Words() string {
	s := counted(n.Ahead, "commit")
	if n.Branch != "" {
		s += " on " + n.Branch
	}
	s += " not in " + n.Land
	if len(n.Commits) > 0 {
		s += ": " + strings.Join(n.Commits, "; ")
		if n.Ahead > len(n.Commits) {
			s += fmt.Sprintf(" and %d more", n.Ahead-len(n.Commits))
		}
	}
	return s
}

// ReopenArgs name the closed session to reopen: the one closed last when
// Session is empty.
type ReopenArgs struct {
	Session string `json:"session,omitempty"`
	// Rest brings it back resting: its card in its place, with no agent
	// until it is opened or sent a message (DESIGN §4.3), as a restore
	// brings back the sessions that were not at work.
	Rest bool `json:"rest,omitempty"`
}

type ReopenResult struct {
	Session Session `json:"session"`
}

// UndoArgs ask to undo or redo the latest step of the history. On their
// own they undo it, unless that is uncertain: then nothing changes and the
// result asks a Choice. ChoiceID and Choice answer it: the question's id,
// which the core checks against the history's head, and the key picked.
//
// Confirm asks first even when the step is certain: a Choice with Confirm
// set that names the step and says when it was taken, so that a key that
// shows nothing of what it would take, as the Mac app's ⌘Z, takes only the
// step the person saw. An uncertain step asks its own question instead,
// which asks as much.
type UndoArgs struct {
	ChoiceID string `json:"choice_id,omitempty"`
	Choice   string `json:"choice,omitempty"`
	Confirm  bool   `json:"confirm,omitempty"`
}

// What an undo or redo did (UndoResult.Did).
const (
	DidUndo   = "undone"
	DidRedo   = "redone"
	DidSettle = "settled"   // things were already that way: the step moved to the other stack
	DidSkip   = "skipped"   // the step left the history; nothing else changed
	DidCancel = "cancelled" // nothing changed
	DidAsk    = "asked"     // nothing changed: Choice asks what to do
)

// The keys every Choice offers, and those its other options use.
const (
	ChoiceApply  = "apply"  // go ahead anyway
	ChoiceSettle = "settle" // count the step done as things stand
	ChoiceSkip   = "skip"
	ChoiceCancel = "cancel"
)

// UndoResult is what an undo or redo did, to the step labelled Label.
type UndoResult struct {
	Label  string  `json:"label"`
	Did    string  `json:"did"`
	Choice *Choice `json:"choice,omitempty"` // when Did is DidAsk
}

// Choice is a question the core asks before an uncertain undo or redo:
// two to four options in plain words, the recommended one first, and always
// skip and cancel among them. With Confirm it is the question
// UndoArgs.Confirm asks of a certain step: apply, which takes it and is
// recommended, and cancel.
type Choice struct {
	ID       string         `json:"id"`
	Question string         `json:"question"`
	Options  []ChoiceOption `json:"options"`
	Confirm  bool           `json:"confirm,omitempty"`
}

// ChoiceOption is one answer to a Choice: its key, what it says, and what
// it will do.
type ChoiceOption struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Detail      string `json:"detail"`
	Recommended bool   `json:"recommended,omitempty"`
}

type SubscribeArgs struct {
	Events  bool   `json:"events,omitempty"`
	Session string `json:"session,omitempty"`
	// Agent keeps event frames to one agent of the session, main or
	// sub:<id>. With Conversation, sub:<id> follows that helper's own
	// conversation instead of the session's.
	Agent string `json:"agent,omitempty"`
	View  string `json:"view,omitempty"` // "", ViewApp or ViewWatch
	// Conversation adds the session's conversation frames; it needs Session.
	Conversation bool `json:"conversation,omitempty"`
	// Screen adds frames of what the session's terminal shows, as it
	// changes (FrameScreen); it needs Session.
	Screen bool `json:"screen,omitempty"`
	// With ViewWatch: the window's process, which the freeze dog force
	// quits, and the Mac app it then opens again, if any.
	PID    int    `json:"pid,omitempty"`
	Bundle string `json:"bundle,omitempty"`
}

// Pong answers a FramePing on the same connection. A watched window sends
// it from its main loop, so it says the window still answers its user, and
// with how the window stands, so that one opened again stands the same way.
type Pong struct {
	Pong   uint64 `json:"pong"`
	Front  bool   `json:"front,omitempty"`  // the window's app is the active one
	Hidden bool   `json:"hidden,omitempty"` // its app is hidden
}

// AttachInfoResult is how to attach a tmux client to the session that holds
// the slot: tmux -S Socket attach-session -t Target.
type AttachInfoResult struct {
	Tmux   string `json:"tmux"`   // the tmux binary Irie runs
	Socket string `json:"socket"` // the server's socket path
	Target string `json:"target"` // the session to attach to
	// View is the session of the same server that shows the session the
	// app splits, beside its teammates: tmux -S Socket attach-session -t
	// View. Teams is the team server's socket path, where each teammate is
	// a session of its own (Teammate.Session); "" before any session has
	// teams.
	View  string `json:"view,omitempty"`
	Teams string `json:"teams,omitempty"`
}

// SpawnArgs start a task. Cwd runs it in place in a directory. Repo is the
// name or path of an @ token: a git repo gets a new worktree, or with InPlace
// runs in its own checkout; any other directory runs in place. Profile picks
// the profile instead of spawn.default_profile.
type SpawnArgs struct {
	Task    string `json:"task"`
	Cwd     string `json:"cwd,omitempty"`
	Repo    string `json:"repo,omitempty"`
	InPlace bool   `json:"in_place,omitempty"`
	Profile string `json:"profile,omitempty"`
	// Name names the session as the user chose: shown as given, kept from
	// Claude Code's titles and passed to it with --name. Without one the
	// task's first line names the session until Claude Code titles it.
	Name string `json:"name,omitempty"`
	// Skill is a skill the session starts on, as a profile's skill starts
	// +chaos (DESIGN §4.19): one of Irie's or a plugin's of yours, which a
	// word of the plugin's names, as :grants does (DESIGN §4.17). The task
	// goes to the skill, and names the session.
	Skill string `json:"skill,omitempty"`
	// Force spawns a local profile even when its model's context or the
	// machine's memory falls short, with a warning (M10).
	Force bool `json:"force,omitempty"`
	// Delegate is a subtask that the session Parent hands on (DESIGN
	// §6.4): auto picks only profiles cheaper than the parent's, and refuses
	// the task when none is accurate enough. PermissionMode overrides the
	// profile's.
	Delegate       bool   `json:"delegate,omitempty"`
	Parent         string `json:"parent,omitempty"`
	PermissionMode string `json:"permission_mode,omitempty"`
	// Model runs this task on a model other than its profile's: an alias
	// such as opus or sonnet, or a model's full name. Only a Claude Code
	// profile takes it; a local model has its own +ollama: profile. The
	// Mac app's new-task sheet sends it (docs/MAC.md).
	Model string `json:"model,omitempty"`
	// Continues is the session a failover carries the task on from.
	Continues string `json:"continues,omitempty"`
	// After is the session that started this one: the session whose agent
	// ran irie ctl spawn, or the one selected where the task was typed.
	// With ui.new_tabs = "next" the new session goes just after it in the
	// list, as a browser opens a tab beside the one it came from.
	After string `json:"after,omitempty"`
	// Space is the space the new session goes in: a space's id, or a name
	// in any case, which makes a space of that name, last, when none has
	// it. An id never makes one: a space that is gone takes the first.
	// "" takes the space of the session that started it (After, Parent or
	// Continues), else the first.
	Space string `json:"space,omitempty"`
	// Group is the group the new session goes in: a group's id, or a name,
	// which makes a group of that name when none has it. "" puts it in the
	// group of the session whose agent started it (After, Parent or
	// Continues), or, for a jot with ui.new_tabs = "next", the group of the
	// session it goes beside; else in none.
	Group string `json:"group,omitempty"`
	// Lead is the session the new one goes under (DESIGN §4.1, "Under a
	// lead"): the session whose agent started it, which irie ctl spawn
	// sends; a Delegate goes under its Parent without one. It goes under
	// it, last among those under it, while it starts in the lead's space
	// and group; a Space or Group other than the lead's, or Top, starts it
	// on its own. A task the user types never has one.
	Lead string `json:"lead,omitempty"`
	// Top sends the new session to the top (DESIGN §4.1, "Pinned"): first
	// in Pinned, over every card, and boosted (§4.3), as the user's own pin
	// and boost would, wherever ui.new_tabs puts the rest. A jot sent to the
	// top is a task of its own: it never adds to the jot before it.
	Top bool `json:"top,omitempty"`
	// Jot is a task the user typed in a task bar or the command bar. One
	// that reads as more for the jot sent just before it, in the same place
	// and for the same agent, within spawn.follow_up_window, goes to that
	// jot's agent instead of starting a session (DESIGN §4.2), and the
	// result says Added.
	Jot bool `json:"jot,omitempty"`
	// Apart takes a jot that was added to session Apart back, if its agent
	// has not had it yet, and starts it as a task of its own.
	Apart string `json:"apart,omitempty"`
	// Tutor is how the agent works with the user (learn.tutor): off,
	// explain or teach; "" takes learn.tutor. A delegated subtask runs off
	// unless it says otherwise (docs/proposals/learning.md).
	Tutor string `json:"tutor,omitempty"`
	// Anon runs the task as anonymous research (DESIGN §4.16), in the
	// compartment of that name, which tasks share, or with AnonNew in one
	// of its own. AnonRoute is the route it leaves by, mullvad or tor; ""
	// takes the compartment's own, or anon.route for a new one. A subtask
	// that an anonymous session hands on stays in its compartment.
	Anon      string `json:"anon,omitempty"`
	AnonRoute string `json:"anon_route,omitempty"`
	// Unattended is a session that no one watches, such as a bench's run
	// or its judge (DESIGN §6.6): a tool call that would wait on a
	// permission prompt is refused instead, and its turn goes on.
	Unattended bool `json:"unattended,omitempty"`
	// Wait is how long the caller waits for a delegated subtask's answer
	// (irie ctl delegate --timeout): auto passes over a profile that takes
	// longer than that to answer such a task (DESIGN §6.4).
	Wait time.Duration `json:"wait,omitempty"`
	// Instead is a routed delegated session of Parent's still at work after
	// Wait, which this spawn takes the subtask over from: Irie stops it,
	// and auto passes over its profile.
	Instead string `json:"instead,omitempty"`
	// From is a git repo the task starts from: it runs in a new scratch
	// folder that holds a copy of the files of its last commit, with no
	// git history of its own, as a bench's runs do with --from (DESIGN
	// §6.6), so that each starts from the same files. It takes no Cwd or
	// Repo.
	From string `json:"from,omitempty"`
	// Folder names the session's scratch folder or worktree in its name's
	// place, as a bench names its runs' (DESIGN §6.6). Only the core sets
	// it, so it is not on the wire.
	Folder string `json:"-"`
}

// AnonNew is SpawnArgs.Anon for a compartment of the task's own.
const AnonNew = "+"

type SpawnResult struct {
	Session Session `json:"session"`
	// Added says the task went to Session's agent, as more for its jot,
	// rather than starting Session. It is typed to the agent once the
	// agent can take it, and not before Until, so that a spawn with Apart
	// can still take it back.
	Added bool      `json:"added,omitempty"`
	Until time.Time `json:"until,omitzero"`
	// Late says, for a spawn with Apart, that the agent of the session the
	// task had been added to has it already.
	Late bool `json:"late,omitempty"`
}

// CompleteArgs carry the command bar token to complete, such as "@web" or
// "+fa".
type CompleteArgs struct {
	Text string `json:"text"`
}

// CompleteResult lists the whole tokens that complete it, sorted, and for
// a + token what each profile runs and costs.
type CompleteResult struct {
	Items []string `json:"items"`
	Notes []string `json:"notes,omitempty"` // one per item
	// Unrunnable are the local models a + token names that no task can run
	// on, each with why, so that a list can show every model: apart from
	// Items, since Tab never completes to one and a task that names one is
	// refused.
	Unrunnable []Unrunnable `json:"unrunnable,omitempty"`
}

// Unrunnable is a local model no task can run on, and why.
type Unrunnable struct {
	Item string `json:"item"` // as a + word names it, such as +ollama:embed:latest
	Note string `json:"note"` // why it cannot run, then what it takes in memory
}

// PreflightArgs check a local profile's model before a spawn (DESIGN §6.1).
type PreflightArgs struct {
	Profile  string `json:"profile"`
	Model    string `json:"model,omitempty"`    // this model instead of the profile's
	Remember bool   `json:"remember,omitempty"` // when it passes, local profiles with no model of their own run it
	Force    bool   `json:"force,omitempty"`    // load it even when the memory free now is short
}

// PreflightResult is what the check found. Problems say why a spawn would
// be refused; with none it may go ahead.
type PreflightResult struct {
	OK       bool     `json:"ok"`
	URL      string   `json:"url,omitempty"`
	Model    string   `json:"model,omitempty"`
	Context  int      `json:"context,omitempty"` // the context the model was loaded with
	Need     int64    `json:"need,omitempty"`    // what it takes in memory
	VRAM     int64    `json:"vram,omitempty"`    // the part of it in GPU memory
	Problems []string `json:"problems,omitempty"`
	Warnings []string `json:"warnings,omitempty"`
}

// LocalArgs ask about the local server. Start starts Irie's own when it is
// not running.
type LocalArgs struct {
	Start bool `json:"start,omitempty"`
	Llama bool `json:"llama,omitempty"` // also say what Irie's llama-server runs and may run
}

// LocalResult is the local server and the models it can run, weighed
// against the machine's memory.
type LocalResult struct {
	URL     string       `json:"url"`
	Own     bool         `json:"own"`     // Irie runs this server
	Running bool         `json:"running"` // it answers
	Version string       `json:"version,omitempty"`
	Error   string       `json:"error,omitempty"`  // why it cannot be used
	Chosen  string       `json:"chosen,omitempty"` // the model `irie setup local` chose for local profiles with no model of their own
	Pick    string       `json:"pick,omitempty"`   // the model those profiles run: Chosen, else the best one here that fits
	Context int          `json:"context"`          // the context it loads models with, when Irie runs it
	KVCache string       `json:"kv_cache"`
	Memory  Memory       `json:"memory"`
	Disk    int64        `json:"disk,omitempty"` // the disk space free where the server keeps its models; 0 = unknown
	Models  []LocalModel `json:"models"`         // the cheapest in memory first
	Llama   *LlamaStatus `json:"llama,omitempty"`
}

// LlamaStatus is Irie's own llama-server, for profiles with runtime =
// "llama-server" (DESIGN §6.5).
type LlamaStatus struct {
	URL     string       `json:"url"`
	Bin     string       `json:"bin,omitempty"`     // the llama-server binary
	Build   string       `json:"build,omitempty"`   // which build it is, such as "build 10180"
	Error   string       `json:"error,omitempty"`   // why it cannot run, such as none being installed
	Running string       `json:"running,omitempty"` // the model it runs now
	Pick    string       `json:"pick,omitempty"`    // the model +big runs
	Dir     string       `json:"dir"`               // the folder of GGUF files it may run besides Ollama's
	Models  []LocalModel `json:"models"`            // the cheapest in memory first
}

// LocalModel is one model of the local server.
type LocalModel struct {
	Name     string `json:"name"`
	Size     int64  `json:"size"`               // its weights
	Need     int64  `json:"need"`               // what it takes in memory at the server's context
	Measured bool   `json:"measured,omitempty"` // Need is what it took when it was loaded, not an estimate
	Loaded   bool   `json:"loaded,omitempty"`
	Fits     bool   `json:"fits"`             // Need is within the budget
	Why      string `json:"why,omitempty"`    // why a coding agent cannot run on it, such as no tools
	Remote   bool   `json:"remote,omitempty"` // a cloud model
	// Uncapped: it runs on Ollama's MLX engine, whose memory Irie cannot
	// cap. Irie never picks it on its own, and a task that names it runs
	// with a warning.
	Uncapped bool   `json:"uncapped,omitempty"`
	About    string `json:"about,omitempty"` // what it is, for a model Irie suggests, such as "Qwen3.8-27B, ternary"
}

// RateArgs rate a session's work, which teaches the router (DESIGN §6.4).
type RateArgs struct {
	Session string `json:"session"`
	Verdict string `json:"verdict"` // good or bad
}

// Verdicts of a rating.
const (
	Good = "good"
	Bad  = "bad"
)

// RouteArgs ask the router where a task would run, without running it.
type RouteArgs struct {
	Task   string        `json:"task"`
	Parent string        `json:"parent,omitempty"` // as a subtask of this session
	Wait   time.Duration `json:"wait,omitempty"`   // as a subtask its caller waits this long for
}

// LabelArgs give tasks their classes, which the router sorts new tasks by
// (DESIGN §6.4): a task takes the class of the nearest of them.
type LabelArgs struct {
	Labels []Label `json:"labels"`
}

// Label is one task and its class: small, medium or hard.
type Label struct {
	Text  string `json:"text"`
	Class string `json:"class"`
}

// LabelResult says how many tasks have a class now, how many of them the
// embedding model has read, and whether the router sorts by them.
type LabelResult struct {
	Added    int    `json:"added"`
	Labels   int    `json:"labels"`
	Embedded int    `json:"embedded"`
	Sorting  bool   `json:"sorting"`
	Model    string `json:"model,omitempty"`
	Note     string `json:"note,omitempty"` // why it does not sort by them yet
}

// FindArgs look sessions up by what they did (DESIGN §4.5).
type FindArgs struct {
	Query string `json:"query"`
	Limit int    `json:"limit,omitempty"` // how many to show; 5 when 0
	// From is the session that asks, which is left out: its own task has
	// the words it looks up.
	From string `json:"from,omitempty"`
}

// FindResult is the sessions most like what was looked up, the likeliest
// first.
type FindResult struct {
	Found []Found `json:"found"`
	// Close says some session is close to what was looked up; else Found
	// holds the nearest few.
	Close bool `json:"close"`
	// Meaning says they were ranked by their meaning, by route.embed's
	// model, as well as by their words.
	Meaning bool `json:"meaning"`
	// Reading counts the sessions the model has yet to read, which rank by
	// their words alone until it has.
	Reading int    `json:"reading,omitempty"`
	Note    string `json:"note,omitempty"` // why meaning did not rank them, when it did not, and words alone did
}

// Found is a session find found.
type Found struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// State is open, closed, lost (closed with Irie's tmux server, as in
	// a restart), or old: closed past what reopen reaches.
	State  string    `json:"state"`
	Closed time.Time `json:"closed,omitzero"`
	Reopen bool      `json:"reopen"` // irie ctl reopen can bring it back
	// Close says it is near what was looked up: by meaning, or by having
	// every word.
	Close  bool    `json:"close"`
	Cosine float64 `json:"cosine,omitempty"` // that of its nearer text, its task or what its agent said
	Words  int     `json:"words"`            // the words looked up that it has
	Task   string  `json:"task"`             // its task, cut
	Said   string  `json:"said,omitempty"`   // the start of what its agent said at the end of its last turn
	File   string  `json:"file,omitempty"`   // where all of that is kept
}

// ResultArgs ask for what a session's agent said at the end of its last
// turn.
type ResultArgs struct {
	Session string `json:"session"`
}

type ResultResult struct {
	Text string `json:"text"`
}

// ToolArgs start a tool session: setup (`irie setup local`), models
// (`irie ctl local`), ready (`irie setup`, which fixes what the ready op
// finds missing), switch, the dead man's switch guide: a Claude Code
// session that runs one of Irie's own skills (docs/proposals/extensions.md
// §2.2), or write, a writing session in Variorum, which takes a task
// (docs/proposals/writers.md).
type ToolArgs struct {
	Name string `json:"name"`
	Task string `json:"task,omitempty"` // write's: what the writer wants done, if they said
}

// Tools. Anon, browser and privacy run `irie setup NAME`, which sets up
// that part of the privacy plugin, or each part of it in turn, vpn
// `irie setup vpn`, which sets up the VPN plugin, and extension `irie setup
// extension`, which sets up the browser extension plugin (DESIGN §4.17).
const (
	ToolSetup     = "setup"
	ToolModels    = "models"
	ToolReady     = "ready"
	ToolSwitch    = "switch"
	ToolAnon      = "anon"
	ToolBrowser   = "browser"
	ToolPrivacy   = "privacy"
	ToolVPN       = "vpn"
	ToolWrite     = "write"
	ToolExtension = "extension"
)

// PluginsArgs ask the plugins op for Irie's plugins, after turning a
// plugin, or one part of it, on or off when On is set. The core knows which
// key in config.toml each takes, and the value. Bundle, in place of Plugin,
// turns each plugin a bundle names on or off at once.
type PluginsArgs struct {
	Plugin string `json:"plugin,omitempty"` // such as privacy
	Part   string `json:"part,omitempty"`   // such as vpn; "" = the plugin itself
	Bundle string `json:"bundle,omitempty"` // such as small-business
	On     *bool  `json:"on,omitempty"`
}

// PluginsResult are Irie's plugins (DESIGN §4.17), then those of your own
// from the manifests in the plugins folder, and the bundles there.
type PluginsResult struct {
	Plugins []Plugin       `json:"plugins"`
	Bundles []PluginBundle `json:"bundles,omitempty"`
	Text    string         `json:"text"` // them in words, a line for each part, as :plugins answers
}

// HelpersArgs asks for your helpers; with Restart, it first starts the one
// named by ID again.
type HelpersArgs struct {
	ID      string `json:"id,omitempty"`
	Restart bool   `json:"restart,omitempty"`
}

// HelpersResult is your helpers, in the order of their manifests.
type HelpersResult struct {
	Helpers []HelperInfo `json:"helpers"`
}

// HelperInfo is one helper of yours: a program of yours that Irie keeps
// running while its plugin is on, from a manifest's [helpers.<id>] table,
// and what its status file says.
type HelperInfo struct {
	ID     string `json:"id"`             // its plugin's name, a dot and its own, such as inbox.listen
	Plugin string `json:"plugin"`         // the plugin it comes with, whose switch turns it on
	Title  string `json:"title"`          // its name
	Icon   string `json:"icon,omitempty"` // an SF Symbols name; "" = the client's own
	On     bool   `json:"on"`             // its plugin is on
	// Runs is set when it has a program for Irie to keep running, and
	// Running while that program runs now, Since when Irie last started it.
	Runs    bool   `json:"runs"`
	Running bool   `json:"running"`
	Since   string `json:"since,omitempty"`
	// Problem says why it doesn't run while its plugin is on, or why its
	// table or status file doesn't read, in a sentence.
	Problem string `json:"problem,omitempty"`
	// What its status file says: State is ok, working, needs_you or
	// error; Line is the one line that says how it does; Items are what
	// it works on, at most HelperItemsMax; Updated is when the file was
	// last written.
	State   string       `json:"state,omitempty"`
	Line    string       `json:"line,omitempty"`
	Items   []HelperItem `json:"items"`
	Updated string       `json:"updated,omitempty"`
	// Open is the file or folder its Open button opens, on this computer.
	Open     string `json:"open,omitempty"`
	Manifest string `json:"manifest"` // the manifest it comes from
}

// HelperItem is one thing a helper works on, as its status file lists it.
type HelperItem struct {
	Title  string `json:"title"`
	Detail string `json:"detail,omitempty"`
	State  string `json:"state,omitempty"` // working, waiting, needs_you, done or error
	// Session is a session of Irie's it is about, which a click shows.
	Session string `json:"session,omitempty"`
	// Open is a file on this computer that a click opens.
	Open string `json:"open,omitempty"`
}

// HelperItemsMax is the most items a helper's status shows.
const HelperItemsMax = 20

// Plugin is one of Irie's plugins: features that go on and off together.
type Plugin struct {
	Name    string `json:"name"`            // its key under [plugins], such as privacy
	Title   string `json:"title"`           // Privacy
	Summary string `json:"summary"`         // what it is for, in a sentence
	On      bool   `json:"on"`              // plugins.<name>, or plugins.manifests.<name> for one of your own
	Setup   string `json:"setup,omitempty"` // the words that set up each of its parts in turn, such as :setup privacy
	// Manifest is the file a plugin of your own comes from, in the plugins
	// folder; "" = one of Irie's.
	Manifest string       `json:"manifest,omitempty"`
	Parts    []PluginPart `json:"parts"`
	// Problem says why its manifest doesn't read, when it doesn't: it has
	// no switch and no parts until it does.
	Problem string `json:"problem,omitempty"`
}

// PluginPart is one feature of a plugin, and how far it is set up here.
type PluginPart struct {
	Name    string   `json:"name"`             // vpn
	Title   string   `json:"title"`            // Mullvad VPN
	Summary string   `json:"summary"`          // what it lets you do, in a sentence
	Switch  string   `json:"switch,omitempty"` // the config key that turns it on, such as vpn.on; "" = it has none of its own
	On      bool     `json:"on"`               // its own switch, as config.toml has it
	State   string   `json:"state"`            // ready, off, needs, plugin_off or held
	Detail  string   `json:"detail"`           // what it has and lacks, in a sentence
	Setup   string   `json:"setup,omitempty"`  // the words that set it up, such as :setup anon
	Brings  []string `json:"brings,omitempty"` // what it adds to Irie: commands, words, skills and agents' tools
	// Pane is the tab it brings to a client's right sidebar, which shows
	// while the part is on: ready, or needing something.
	Pane *PluginPane `json:"pane,omitempty"`
}

// PluginPane is a tab a plugin's part brings to the Mac app's right
// sidebar (docs/proposals/plugin-panes.md).
type PluginPane struct {
	ID    string `json:"id"`             // the plugin's name, a dot and the part's, such as invoices.invoices
	Title string `json:"title"`          // the tab's name
	Icon  string `json:"icon,omitempty"` // an SF Symbols name; "" = the client's own
	// Kind is web, Address's page in a web view, or the name of a view of
	// the client's own, such as variorum.
	Kind string `json:"kind"`
	// A web pane's page, and the one origin it may load from: Address's
	// scheme, host and port.
	Address string `json:"address,omitempty"`
	Origin  string `json:"origin,omitempty"`
	// Remote is set when Origin is off this computer, as the manifest's
	// remote = true allows.
	Remote bool `json:"remote,omitempty"`
	// Start says what starts the app behind a web pane, for when nothing
	// answers: words to show, never run.
	Start string `json:"start,omitempty"`
	// Store names the website data a web pane keeps, such as its logins:
	// its plugin's, which no other plugin's panes share.
	Store string `json:"store,omitempty"`
}

// PaneWeb is a pane that shows a web page.
const PaneWeb = "web"

// PluginBundle is a bundle: plugins, or parts of them, that go on and off
// together under one switch, named one a line in a manifest of the
// plugins folder.
type PluginBundle struct {
	Name     string `json:"name"`     // the manifest's name, such as small-business
	Title    string `json:"title"`    // Small business
	Summary  string `json:"summary"`  // what it is for, in a sentence
	Manifest string `json:"manifest"` // its file
	// State is on when each of its plugins is on, off when none is, and
	// some in between.
	State   string         `json:"state"`
	Plugins []BundlePlugin `json:"plugins"`
	// Problem says why the manifest doesn't read, when it doesn't.
	Problem string `json:"problem,omitempty"`
}

// A bundle's states.
const (
	BundleOn   = "on"
	BundleOff  = "off"
	BundleSome = "some"
)

// BundlePlugin is a plugin or part a bundle names, and how it stands.
type BundlePlugin struct {
	Name   string `json:"name"`           // as the bundle names it: a plugin, such as invoices, or a part, such as writing.tab
	Plugin string `json:"plugin"`         // the plugin's name
	Part   string `json:"part,omitempty"` // the part's, for a part
	Title  string `json:"title"`
	On     bool   `json:"on"` // on, as far as the bundle's switch goes: its plugin, and the part's own switch
	// State is a part's state, as PluginPart has it, or missing when
	// there is no such plugin or part here.
	State  string `json:"state"`
	Detail string `json:"detail"` // how it stands, in a sentence
}

// PartMissing is a bundle's plugin or part that isn't here.
const PartMissing = "missing"

// A plugin part's states.
const (
	PartReady     = "ready"      // on, with what it needs
	PartOff       = "off"        // its own switch is off
	PartNeeds     = "needs"      // on, and it lacks something: the detail says what
	PartPluginOff = "plugin_off" // its plugin is off, so it is too
	PartHeld      = "held"       // not in this build: the detail says why
)

// MarketsArgs ask the markets op where the market map is (DESIGN §4.17).
// With Task, it starts that task in the map's folder instead: the core sets
// its Repo to markets.folder and InPlace, so each rebuild of the page shows
// in the Markets window.
type MarketsArgs struct {
	Task *SpawnArgs `json:"task,omitempty"`
}

// MarketsResult is the markets op's answer.
type MarketsResult struct {
	// State is the map's: ready, needs (Text says what it lacks) or
	// plugin_off.
	State   string    `json:"state"`
	Folder  string    `json:"folder,omitempty"`  // markets.folder, ~ expanded
	Page    string    `json:"page,omitempty"`    // the map: index.html in Folder
	Changed time.Time `json:"changed,omitzero"`  // when the page last changed, while it is there
	Text    string    `json:"text"`              // the answer in words, as :markets says it
	Session *Session  `json:"session,omitempty"` // the session a task started
}

// AnonArgs ask the anon op for the state of anonymous research (DESIGN
// §4.16); with Up, it first starts Irie's own Tor and SearXNG as the
// compartments need them.
type AnonArgs struct {
	Up bool `json:"up,omitempty"`
}

// AnonResult is the anon op's answer.
type AnonResult struct {
	Search   string   `json:"search,omitempty"`   // the address of Irie's SearXNG, while it runs
	Tor      bool     `json:"tor,omitempty"`      // Irie's Tor runs
	Problems []string `json:"problems,omitempty"` // what keeps a part from running, in words
}

// VPNArgs ask the vpn op for the VPN's state, or for a change.
type VPNArgs struct {
	Do   string   `json:"do,omitempty"`   // "" for the state; on, off, use, lockdown, place or time
	Args []string `json:"args,omitempty"` // use's VPN; lockdown's on or off; place's country, city, server or exit node
}

// What the vpn op does.
const (
	VPNOn       = "on"
	VPNOff      = "off"
	VPNUse      = "use"
	VPNLockdown = "lockdown"
	VPNPlace    = "place"
	VPNTime     = "time"
)

// VPNResult is the vpn op's answer: what to tell the person, and the VPN as
// it is now.
type VPNResult struct {
	Text string `json:"text"`
	VPN  *VPN   `json:"vpn,omitempty"`
}

// VPN is the VPN as the header carries it, while vpn.on: never an
// address, a place on the map or an account's number.
type VPN struct {
	Kind     string     `json:"kind,omitempty"`     // which VPN, as vpn.provider names it, such as mullvad
	Title    string     `json:"title,omitempty"`    // its name, such as Mullvad VPN
	Can      []string   `json:"can,omitempty"`      // what its words do beyond on and off: place, lockdown, time
	State    string     `json:"state"`              // connected, connecting, disconnected, disconnecting or error; "" while unread
	City     string     `json:"city,omitempty"`     // the relay's, while connected or connecting
	Country  string     `json:"country,omitempty"`  // the relay's
	Host     string     `json:"host,omitempty"`     // where it goes: a relay such as se-got-wg-001, a gateway, a portal or a network
	Lockdown bool       `json:"lockdown,omitempty"` // lockdown mode is on: the network is blocked while the VPN is off
	Blocked  bool       `json:"blocked,omitempty"`  // off, and lockdown blocks the network now
	Expires  *time.Time `json:"expires,omitempty"`  // when the account's time runs out
	Text     string     `json:"text"`               // the state in one line
	Problem  string     `json:"problem,omitempty"`  // why Irie can't read the VPN, such as its command missing
}

// StatusArgs carry one status line update of a Claude Code session: its
// JSON, as Claude Code gave it (DESIGN §6.3).
type StatusArgs struct {
	Session string          `json:"session"`
	Payload json.RawMessage `json:"payload"`
}

// StatusReply is the session's state and running subagents, which Irie's
// own status line shows.
type StatusReply struct {
	State     string     `json:"state"`
	Subagents []Subagent `json:"subagents,omitempty"`
	// Subs is what its turn that is over waits on, as on its row.
	Subs *Subs `json:"subs,omitempty"`
	// Color is the session's own colour while it works, as "#rrggbb": its
	// card's mark in the Mac app's dark mode, which reads on its terminal.
	Color string `json:"color,omitempty"`
	// Parked is whether the session is in the Parked group, out of the
	// way: a turn of it that is over is not to verify.
	Parked bool `json:"parked,omitempty"`
}

// ThemeArgs name the Mac app's palette: one of config.Themes, or a
// palette of the user's own (Make a Theme), which brings its colours.
type ThemeArgs struct {
	Theme string `json:"theme"`
	// Light and Dark are the sets of a palette of the user's own: each
	// colour "#RRGGBB" by its name in a theme file (sidebar, ground, card,
	// panel, field, edge, hover, selection, needs_tint, ink, muted, accent,
	// accent_ink, accent_fill, on_accent, needs, done, paused, frozen, sun
	// and waves). The status line is drawn on the app's dark terminal and
	// needs only Dark; the other clients draw in both (Header.Theme). A
	// set left out is rosewater's.
	Light map[string]string `json:"light,omitempty"`
	Dark  map[string]string `json:"dark,omitempty"`
}

// Theme is a palette: its name, and its light and dark colours, each
// "#RRGGBB" by its role's name in a theme file.
type Theme struct {
	Name  string            `json:"name"`
	Light map[string]string `json:"light"`
	Dark  map[string]string `json:"dark"`
}

// ConfigArgs are changes to make to the config file, in order. With none,
// config only reads.
type ConfigArgs struct {
	Set []ConfigSet `json:"set,omitempty"`
}

// ConfigSet gives a dotted key, such as spawn.default_profile, a value of
// the type the key takes; a duration is a string such as "30s". A null or
// missing value takes the key out of the file, so its default applies.
type ConfigSet struct {
	Key   string          `json:"key"`
	Value json.RawMessage `json:"value,omitempty"`
}

// ConfigResult is the config in effect, by the file's keys.
type ConfigResult struct {
	Path   string         `json:"path"`   // the config file
	Config map[string]any `json:"config"` // every key, defaults too; durations as strings such as "30s"
	// Problem says why the file would not load as it stands, when it would
	// not, as after a hand edit gone wrong; the core runs on the config it
	// loaded last.
	Problem string `json:"problem,omitempty"`
}

// LearnArgs ask what the Help menu shows; with Session, the tutorials of the
// languages its project is written in come first.
type LearnArgs struct {
	Session string `json:"session,omitempty"`
}

// LearnResult is what the Help menu shows (docs/proposals/learning.md): the
// user's own links (learn.links), then the learning resources, and the
// glossary of the words Irie and its agents use.
type LearnResult struct {
	Resources []learn.Resource `json:"resources"`
	Glossary  []learn.Term     `json:"glossary"`
	// Bar is what the strip under the terminal shows, ui.bar: cheer or
	// tips; Tips are the tips it shows one at a time when it is tips
	// (DESIGN §2.10). Both are empty from a core from before them.
	Bar  string   `json:"bar,omitempty"`
	Tips []string `json:"tips,omitempty"`
	// Topics are what the session's project's own docs teach, in their
	// order: the Teach tile lists them, and steps through them as a tour.
	// None without a session, or from a core from before them.
	Topics []LearnTopic `json:"topics,omitempty"`
	// Saved are the explanations the Teach tile kept for the session's
	// project, the newest first (learn.library).
	Saved []SavedExplanation `json:"saved,omitempty"`
}

// SavedExplanation is an explanation the library keeps: its question, the
// topic it explains, its Markdown file, its versions, whether the person
// kept it, and when its newest was made.
type SavedExplanation struct {
	Question string    `json:"question"`
	Topic    string    `json:"topic,omitempty"`
	File     string    `json:"file"`
	Versions int       `json:"versions"`
	Kept     bool      `json:"kept,omitempty"`
	Made     time.Time `json:"made"`
}

// LearnTopic is one thing a project's docs teach: an item of a list in
// them that leads with its name in bold, the file it is in, and the
// heading it sits under.
type LearnTopic struct {
	Title   string `json:"title"`
	File    string `json:"file"`
	Heading string `json:"heading,omitempty"`
}

type ShowArgs struct {
	Session string `json:"session"`
	Agent   string `json:"agent,omitempty"`
	Focus   bool   `json:"focus"`
	// Split shows the session beside its teammates, for the Mac app: its
	// window goes into AttachInfoResult.View, at that client's size, and
	// the slot shows its conversation.
	Split bool `json:"split,omitempty"`
}

// RenameArgs give a session a new name. The core makes its whitespace and
// control characters single spaces, and numbers a name another row has.
type RenameArgs struct {
	Session string `json:"session"`
	Name    string `json:"name"`
}

// RenameResult is the session with the name it got.
type RenameResult struct {
	Session Session `json:"session"`
}

// HookArgs carry one hook event from the shim: the harness's own payload,
// whose strings the shim has capped.
type HookArgs struct {
	Harness string          `json:"harness"`
	Session string          `json:"session"`
	Payload json.RawMessage `json:"payload"`
}

// HookResult is what the shim tells the agent: context for it, or a reason
// to deny the call. Both are empty when there is nothing to say.
type HookResult struct {
	Context string `json:"context,omitempty"`
	Deny    string `json:"deny,omitempty"`
	// Unfinished answers a Stop: what is left of the jot, which its agent
	// goes on to finish (DESIGN §4.8).
	Unfinished string `json:"unfinished,omitempty"`
	// Allow answers a PreModelSwitch: the switch is Irie's own, at a usage
	// limit, and needs no confirmation (DESIGN §6.4).
	Allow bool `json:"allow,omitempty"`
	// Ask answers a PreToolUse with a reason to ask the user before the call
	// runs, which the harness shows them in its permission prompt, as
	// Mikael does before a change to what their own git runs (DESIGN §4.11).
	// Deny wins over it.
	Ask string `json:"ask,omitempty"`
}

// Frame types streamed after subscribe.
const (
	FrameSnapshot = "snapshot"
	FrameUpsert   = "upsert"
	FrameRemove   = "remove"
	FrameEvent    = "event"  // only with SubscribeArgs.Events
	FrameHeader   = "header" // the header changed; an addition to DESIGN §2.4
	// FrameOutside lists the sessions outside Irie (DESIGN §4.6): once
	// after the first snapshot, then whenever the list or its problem
	// changes. A subscription to one session gets none.
	FrameOutside = "outside"
	// FrameClosed lists the closed sessions reopen can carry on, the last
	// closed first: once after the first snapshot, then whenever they
	// change. A subscription to one session gets none.
	FrameClosed = "closed"
	// FrameHistory carries the labels of what undo and redo would do next,
	// empty when nothing: once after the first snapshot, then whenever they
	// change. A subscription to one session gets none.
	FrameHistory = "history"
	// FramePing is the freeze dog's ping to a window it watches, the only
	// frame a ViewWatch subscription gets. The window answers it with a
	// Pong.
	FramePing = "ping"
	// FrameCard asks the Mac app to show a card of Kind beside the session
	// ID (OpCard), a code card with the file Path open at Line and Col when
	// it has them, a plugin's card with its web pane Pane at Address. Only
	// the app's subscriptions get it.
	FrameCard = "card"
)

// Frame is one streamed message. Which fields are set depends on T.
type Frame struct {
	T        string           `json:"t"`
	Sessions []Session        `json:"sessions,omitempty"` // snapshot
	Header   *Header          `json:"header,omitempty"`   // snapshot, header
	Session  *Session         `json:"session,omitempty"`  // upsert
	ID       string           `json:"id,omitempty"`       // remove
	Event    *event.Event     `json:"event,omitempty"`    // event
	Outside  []OutsideSession `json:"outside,omitempty"`  // outside
	Problem  string           `json:"problem,omitempty"`  // outside: why the list may be old
	Closed   []ClosedSession  `json:"closed,omitempty"`   // closed
	Undo     string           `json:"undo,omitempty"`     // history
	Redo     string           `json:"redo,omitempty"`     // history
	Ping     uint64           `json:"ping,omitempty"`     // ping
	Kind     string           `json:"kind,omitempty"`     // card
	Path     string           `json:"path,omitempty"`     // card: a code card's file
	Line     int              `json:"line,omitempty"`     // card: a code card's cursor line, from 1
	Col      int              `json:"col,omitempty"`      // card: a code card's cursor column, from 1
	Pane     string           `json:"pane,omitempty"`     // card: a plugin card's web pane, PLUGIN.PANE
	Address  string           `json:"address,omitempty"`  // card: the page a plugin card opens, on its pane's origin

	Conversation *Conversation `json:"conversation,omitempty"` // conversation
	Screen       *Screen       `json:"screen,omitempty"`       // screen
	Notepad      *Notepad      `json:"notepad,omitempty"`      // notepad
}

// MarshalJSON writes only the fields of the frame's type, and always lists
// the sessions of a snapshot, an outside frame and a closed frame, even when
// there are none, both labels of a history frame, and both lists of a
// notepad frame.
func (f Frame) MarshalJSON() ([]byte, error) {
	switch f.T {
	case FrameSnapshot:
		h := f.Header
		if h == nil {
			h = &Header{}
		}
		s := f.Sessions
		if s == nil {
			s = []Session{}
		}
		return json.Marshal(struct {
			T        string    `json:"t"`
			Sessions []Session `json:"sessions"`
			Header   *Header   `json:"header"`
		}{f.T, s, h})
	case FrameUpsert:
		return json.Marshal(struct {
			T       string   `json:"t"`
			Session *Session `json:"session"`
		}{f.T, f.Session})
	case FrameRemove:
		return json.Marshal(struct {
			T  string `json:"t"`
			ID string `json:"id"`
		}{f.T, f.ID})
	case FrameEvent:
		return json.Marshal(struct {
			T     string       `json:"t"`
			Event *event.Event `json:"event"`
		}{f.T, f.Event})
	case FrameOutside:
		o := f.Outside
		if o == nil {
			o = []OutsideSession{}
		}
		return json.Marshal(struct {
			T       string           `json:"t"`
			Outside []OutsideSession `json:"outside"`
			Problem string           `json:"problem,omitempty"`
		}{f.T, o, f.Problem})
	case FrameClosed:
		c := f.Closed
		if c == nil {
			c = []ClosedSession{}
		}
		return json.Marshal(struct {
			T      string          `json:"t"`
			Closed []ClosedSession `json:"closed"`
		}{f.T, c})
	case FrameNotepad:
		n := Notepad{}
		if f.Notepad != nil {
			n = *f.Notepad
		}
		if n.Notes == nil {
			n.Notes = []Note{}
		}
		if n.Deleted == nil {
			n.Deleted = []Note{}
		}
		return json.Marshal(struct {
			T       string   `json:"t"`
			Notepad *Notepad `json:"notepad"`
		}{f.T, &n})
	case FrameHistory:
		return json.Marshal(struct {
			T    string `json:"t"`
			Undo string `json:"undo"`
			Redo string `json:"redo"`
		}{f.T, f.Undo, f.Redo})
	case FramePing:
		return json.Marshal(struct {
			T    string `json:"t"`
			Ping uint64 `json:"ping"`
		}{f.T, f.Ping})
	case FrameHeader:
		h := f.Header
		if h == nil {
			h = &Header{}
		}
		return json.Marshal(struct {
			T      string  `json:"t"`
			Header *Header `json:"header"`
		}{f.T, h})
	case FrameConversation:
		c := f.Conversation
		if c == nil {
			c = &Conversation{}
		}
		if c.Items == nil {
			cc := *c
			cc.Items = []Item{}
			c = &cc
		}
		return json.Marshal(struct {
			T            string        `json:"t"`
			Conversation *Conversation `json:"conversation"`
		}{f.T, c})
	case FrameScreen:
		sc := f.Screen
		if sc == nil {
			sc = &Screen{}
		}
		if sc.Options == nil {
			cp := *sc
			cp.Options = []ScreenOption{}
			sc = &cp
		}
		return json.Marshal(struct {
			T      string  `json:"t"`
			Screen *Screen `json:"screen"`
		}{f.T, sc})
	case FrameCard:
		return json.Marshal(struct {
			T       string `json:"t"`
			ID      string `json:"id"`
			Kind    string `json:"kind"`
			Path    string `json:"path,omitempty"`
			Line    int    `json:"line,omitempty"`
			Col     int    `json:"col,omitempty"`
			Pane    string `json:"pane,omitempty"`
			Address string `json:"address,omitempty"`
		}{f.T, f.ID, f.Kind, f.Path, f.Line, f.Col, f.Pane, f.Address})
	}
	return nil, fmt.Errorf("ipc: unknown frame type %q", f.T)
}
