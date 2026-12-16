// Package claude is the Claude Code adapter (DESIGN §3.3).
package claude

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/irie-people/irie/internal/arch"
	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/config"
	"github.com/irie-people/irie/internal/harness"
	"github.com/irie-people/irie/internal/learn"
)

// InlineMax and TaskFile are the task-size rule every adapter shares.
const (
	InlineMax = harness.InlineMax
	TaskFile  = harness.TaskFile
)

// SettingsFile is the file in the session dir passed with --settings. It
// adds Irie's hooks for this session only; Claude Code merges hook lists, so
// the user's own hooks still run.
const SettingsFile = "claude-settings.json"

type Harness struct{}

func (Harness) ID() string { return "claude-code" }

// Levels: Claude Code supports every level (DESIGN §3.2).
func (Harness) Levels() harness.Levels {
	return harness.Generic | harness.Observed | harness.Held | harness.Subagents
}

// Launch builds:
//
//	<command> <args...> --model M --effort E --permission-mode P \
//	    --settings <dir>/claude-settings.json [--plugin-dir <skills>] \
//	    [--mcp-config <dir>/mcp.json] --session-id <uuid> [--name <name>] <task>
//
// The profile's own args come right after the command. A flag whose value is
// empty in the profile is left out. --name goes only with a name the user
// chose, and only to a CLI whose --help lists it: without it, Claude Code
// titles the session itself.
func (Harness) Launch(p config.Profile, s harness.Spawn) ([]string, map[string]string, map[string][]byte, error) {
	argv, env, files, err := base(p, s)
	if err != nil {
		return nil, nil, nil, err
	}
	argv = append(argv, "--session-id", s.VendorID)
	if s.Probe.Flags["--name"] && s.Name != "" {
		argv = append(argv, "--name", s.Name)
	}
	// A session that starts with no task, as a named agent's card wakes
	// into a new conversation after its night (DESIGN §4.25), waits for
	// input, and keeps the task it was first given in its file.
	if s.Task == "" {
		if p.SDK {
			return sdkArgv(s, argv, false), env, files, nil
		}
		return argv, env, files, nil
	}
	files[TaskFile] = []byte(s.Task)
	if p.SDK {
		return sdkArgv(s, argv, true), env, files, nil
	}
	argv = append(argv, harness.TaskArg(s.Task, s.Dir))
	return argv, env, files, nil
}

// sdkArgv is how a session of a profile with sdk runs (DESIGN §3.5):
//
//	<irie> sdk [--first <dir>/task.md] -- <claude command line>
//
// Irie's own pane program runs the command line as the Agent SDK's CLI and
// sends the task file's text as the first message. The command line takes
// no task, since the messages go to it as JSON.
func sdkArgv(s harness.Spawn, argv []string, first bool) []string {
	out := []string{s.Bin, "sdk"}
	if first {
		out = append(out, "--first", filepath.Join(s.Dir, TaskFile))
	}
	return append(append(out, "--"), argv...)
}

// Resume builds, for a conversation that carries on in an Irie pane:
//
//	<command> <args...> --model M --effort E --permission-mode P \
//	    --settings <dir>/claude-settings.json --resume <uuid>
//
// A resumed session keeps its id unless --fork-session is passed, so there
// is no --session-id. It waits for input, so there is no task, unless the
// spawn has a next prompt, as a fork of a context may (DESIGN §4.13): that
// comes last. --name is left out too: the conversation keeps its own name.
func (Harness) Resume(p config.Profile, s harness.Spawn) ([]string, map[string]string, map[string][]byte, error) {
	if strings.HasPrefix(s.VendorID, "-") {
		return nil, nil, nil, errors.New("claude: a session id cannot start with -")
	}
	argv, env, files, err := base(p, s)
	if err != nil {
		return nil, nil, nil, err
	}
	argv = append(argv, "--resume", s.VendorID)
	// A fork carries its conversation on with a prompt of its own, which
	// Claude Code takes as the resumed conversation's next. The spawn's
	// task, which a reopen carries, is never sent again.
	if s.Next != "" {
		files[TaskFile] = []byte(s.Next)
	}
	if p.SDK {
		return sdkArgv(s, argv, s.Next != ""), env, files, nil
	}
	if s.Next != "" {
		argv = append(argv, harness.TaskArg(s.Next, s.Dir))
	}
	return argv, env, files, nil
}

// base is what a launch and a resume share: the profile's command, args and
// flags, Irie's settings file with the flag that passes it, and what Irie's
// arch agents bring to the session (DESIGN §4.11), with the file that says
// so.
func base(p config.Profile, s harness.Spawn) ([]string, map[string]string, map[string][]byte, error) {
	if s.VendorID == "" {
		return nil, nil, nil, errors.New("claude: no session id")
	}
	if s.Bin == "" {
		return nil, nil, nil, errors.New("claude: no " + brand.Slug + " binary for the hooks")
	}
	p, allow := localPermissions(p)
	taken, err := TakeArch(p, s)
	if err != nil {
		return nil, nil, nil, err
	}
	var status *StatusLine
	if s.StatusLine {
		user, ok := UserStatusLine(s.Cwd, s.Repo, s.Home, s.Environ)
		l := statusLine(s.Bin, user, ok)
		status = &l
	}
	var doors []arch.Door
	if taken.Door {
		for _, name := range taken.With {
			if a, ok := arch.Get(name); ok && a.Door != nil {
				doors = append(doors, *a.Door)
			}
		}
	}
	deny := s.Deny
	if p.Local != nil {
		deny = append(slices.Clone(s.Deny), LocalDenied...)
	}
	if len(s.Allow) > 0 {
		allow = append(slices.Clone(allow), s.Allow...)
	}
	x := Extra{Status: status, Teams: s.Teams, Style: Styles[s.Tutor], Doors: doors, Allow: allow, Deny: deny}
	// A session no one watches refuses what would wait on a prompt. An
	// older Claude Code doesn't know the key, so its file leaves it out and
	// the session asks as before (the core warns).
	x.NoPrompts = s.Unattended && AtLeast(s.Probe.Version, DenyPromptsVersion)
	// An anonymous session's shell runs in Claude Code's sandbox, or the
	// session doesn't start (sandbox.go).
	if s.Sandbox != nil {
		if !AtLeast(s.Probe.Version, MinVersion) {
			return nil, nil, nil, fmt.Errorf("claude: anonymous research needs Claude Code %s or later, for its sandbox", MinVersion)
		}
		if err := loosened(ConfigDir(s.Home, s.Environ)); err != nil {
			return nil, nil, nil, fmt.Errorf("claude: %v", err)
		}
		x.Sandbox = sandboxFor(s.Sandbox)
	}
	// Irie's theme, so the panel Claude Code docks beside the conversation
	// sits in Irie's palette (theme.go).
	if AtLeast(s.Probe.Version, ThemeVersion) {
		x.Theme = SessionTheme(ConfigDir(s.Home, s.Environ))
	}
	// Tips as objects, with an id and a cooldown, need 2.1.247.
	if AtLeast(s.Probe.Version, TipsVersion) {
		x.Tips = s.Tips
	}
	settings, err := Settings(s.Bin, s.HoldMax, AtLeast(s.Probe.Version, MinVersion), x)
	if err != nil {
		return nil, nil, nil, err
	}
	command := p.Command
	if command == "" {
		command = "claude"
	}
	argv := append([]string{command}, p.Args...)
	for _, f := range [][2]string{{"--model", p.Model}, {"--effort", p.Effort}, {"--permission-mode", p.PermissionMode}} {
		if f[1] != "" {
			argv = append(argv, f[0], f[1])
		}
	}
	argv = append(argv, "--settings", filepath.Join(s.Dir, SettingsFile))
	// Irie's skills, as a plugin for this session only (internal/skills),
	// only to a CLI the probe saw load one.
	if s.PluginDir != "" && s.Probe.Flags["--plugin-dir"] {
		argv = append(argv, "--plugin-dir", s.PluginDir)
	}
	// Irie's MCP servers, such as its browser, for this session only, in a
	// file of their own beside the user's own servers, which still load. A
	// profile that passes --mcp-config itself keeps to its own. The flag
	// takes several files, so a flag always follows it, never the task.
	// An anonymous research session loads Irie's servers and no other,
	// or doesn't start (DESIGN §4.16).
	if s.StrictMCP {
		switch {
		case !s.Probe.Flags["--mcp-config"] || !s.Probe.Flags["--strict-mcp-config"]:
			return nil, nil, nil, errors.New("claude: anonymous research needs a Claude Code whose --help lists --mcp-config and --strict-mcp-config")
		case hasFlag(p.Args, "--mcp-config") || hasFlag(p.Args, "--strict-mcp-config"):
			return nil, nil, nil, errors.New("claude: anonymous research can't run on a profile that passes its own --mcp-config")
		case len(s.MCP) == 0:
			return nil, nil, nil, errors.New("claude: anonymous research needs " + brand.Name + "'s own MCP servers")
		}
	}
	var mcp []byte
	if len(s.MCP) > 0 && s.Probe.Flags["--mcp-config"] && !hasFlag(p.Args, "--mcp-config") {
		b, err := json.MarshalIndent(map[string]any{"mcpServers": s.MCP}, "", "  ")
		if err != nil {
			return nil, nil, nil, err
		}
		mcp = append(b, '\n')
		argv = append(argv, "--mcp-config", filepath.Join(s.Dir, harness.MCPFile))
		if s.StrictMCP {
			argv = append(argv, "--strict-mcp-config")
		}
	}
	// In a tutor mode, the note on pictures goes after Claude Code's own
	// instructions and its output style, taking nothing away: draw them,
	// or leave them to the Teach tile.
	if n := harness.PictureNote(s.Tutor, s.Visual, s.Tile); n != "" && s.Probe.Flags["--append-system-prompt"] {
		argv = append(argv, "--append-system-prompt", n)
	}
	files := map[string][]byte{SettingsFile: settings}
	if mcp != nil {
		files[harness.MCPFile] = mcp
	}
	if taken.OnCall {
		names := taken.With
		if taken.As != "" && !slices.Contains(names, taken.As) {
			names = append(slices.Clone(names), taken.As)
		}
		defs, err := arch.DefinitionMap(names, taken.Good)
		if err != nil {
			return nil, nil, nil, err
		}
		// The user's named agents join them (DESIGN §4.25).
		for _, n := range s.Named {
			if slices.Contains(taken.Named, n.Name) {
				defs[n.Name] = arch.Definition{Description: n.Description, Prompt: n.Prompt, Tools: n.Tools, Color: n.Color, Model: n.Model}
			}
		}
		v, err := arch.Encode(defs)
		if err != nil {
			return nil, nil, nil, err
		}
		if v != "" {
			argv = append(argv, "--agents", v)
		}
		if as := cmp.Or(taken.As, taken.NamedAs); as != "" {
			argv = append(argv, "--agent", as)
		}
	}
	if len(taken.With) > 0 || taken.As != "" || len(taken.Named) > 0 {
		b, err := json.Marshal(taken)
		if err != nil {
			return nil, nil, nil, err
		}
		files[harness.ArchFile] = append(b, '\n')
	}
	env := maps.Clone(p.Env)
	if env == nil {
		env = map[string]string{}
	}
	return argv, env, files, nil
}

// TakeArch is what of s.Arch a session of p takes (DESIGN §4.11). The arch
// agents go on call through --agents, which the CLI's --help must list and
// the profile's args must not pass themselves. They keep the door only on
// a Claude Code of MinVersion or later, whose prompt hooks take if and
// continueOnBlock. A session that runs as an arch agent fails to start
// when the CLI cannot take him, rather than start as someone else. The
// user's named agents (s.Named, DESIGN §4.25) come the same way: those on
// call only where --agents may be passed, and the one a session runs as
// (NamedAs) or none, alone, by its definition.
func TakeArch(p config.Profile, s harness.Spawn) (harness.Arch, error) {
	a := harness.Arch{With: slices.Clone(s.Arch.With), As: s.Arch.As, Good: slices.Clone(s.Arch.Good), NamedAs: s.Arch.NamedAs}
	for _, n := range s.Named {
		a.Named = append(a.Named, n.Name)
	}
	if len(a.With) == 0 && a.As == "" && len(a.Named) == 0 {
		return harness.Arch{}, nil
	}
	if a.NamedAs != "" && (a.As != "" || !slices.Contains(a.Named, a.NamedAs)) {
		return harness.Arch{}, fmt.Errorf("claude: this session runs as the named agent %s, which needs its definition, and no arch agent besides", a.NamedAs)
	}
	flags := s.Probe.Flags["--agents"] && !hasFlag(p.Args, "--agents")
	if as := cmp.Or(a.As, a.NamedAs); as != "" && (!flags || !s.Probe.Flags["--agent"] || hasFlag(p.Args, "--agent")) {
		who := "arch"
		if a.NamedAs != "" {
			who = "named"
		}
		return harness.Arch{}, fmt.Errorf("claude: this session runs as the %s agent %s, which needs a Claude Code whose --help lists --agents and --agent, and a profile that passes neither itself", who, as)
	}
	// The named agents come only through --agents.
	if !flags {
		a.Named = nil
	}
	a.OnCall = flags
	a.Door = s.Arch.Door && len(a.With) > 0 && AtLeast(s.Probe.Version, MinVersion)
	return a, nil
}

// hasFlag reports whether args pass flag, alone or as flag=value.
func hasFlag(args []string, flag string) bool {
	return slices.ContainsFunc(args, func(a string) bool { return a == flag || strings.HasPrefix(a, flag+"=") })
}

// heldExtra is how far the tool hooks' timeout sits above hold.max, so the
// shim always releases a held call itself before Claude Code gives up on it.
const heldExtra = 120 * time.Second

// hooks is the hook table of DESIGN §3.3. A zero timeout is hold.max plus
// heldExtra.
var hooks = []struct {
	event, matcher string
	timeout        time.Duration
	block          bool // onFailure: "block", so a failed or timed-out hook never lets the call through
	recent         bool // only for a Claude Code of MinVersion or later, which has the event
}{
	{"SessionStart", "", 10 * time.Second, false, false},
	{"UserPromptSubmit", "", 10 * time.Second, false, false},
	{"PreToolUse", "*", 0, true, false},
	{"PostToolUse", "*", 0, false, false},
	{"PostToolUseFailure", "*", 0, false, false},
	{"PermissionRequest", "*", 10 * time.Second, false, false},
	{"Notification", "", 10 * time.Second, false, false},
	{"Elicitation", "", 10 * time.Second, false, false},
	{"Stop", "", 10 * time.Second, false, false},
	{"StopFailure", "", 10 * time.Second, false, false},
	{"SubagentStart", "", 10 * time.Second, false, false},
	{"SubagentStop", "", 10 * time.Second, false, false},
	{"SessionEnd", "", time.Second, false, false},
	// A model switch, for Irie's own at a usage limit (DESIGN §6.4).
	{"PreModelSwitch", "", 10 * time.Second, false, true},
	{"PostModelSwitch", "", 10 * time.Second, false, true},
}

// hookHandler is one handler of the settings file: Irie's own command, or
// the prompt of an arch agent's door.
type hookHandler struct {
	Type            string `json:"type"`
	Command         string `json:"command,omitempty"`
	If              string `json:"if,omitempty"` // a permission rule the call must match
	Prompt          string `json:"prompt,omitempty"`
	Timeout         int    `json:"timeout"` // seconds
	OnFailure       string `json:"onFailure,omitempty"`
	StatusMessage   string `json:"statusMessage,omitempty"`
	ContinueOnBlock bool   `json:"continueOnBlock,omitempty"`
}

type matcherGroup struct {
	Matcher string        `json:"matcher,omitempty"`
	Hooks   []hookHandler `json:"hooks"`
}

// Styles are Claude Code's output styles for Irie's tutor modes
// (learn.tutor, docs/proposals/learning.md). Claude Code matches the names
// exactly, and a name it does not know gives its Default style.
var Styles = map[string]string{config.TutorExplain: "Explanatory", config.TutorTeach: "Learning"}

// TipsVersion is the first Claude Code that takes a spinner tip as an object
// with an id and a cooldown.
const TipsVersion = "2.1.247"

// TipsLabel is what Claude Code shows before Irie's tips.
const TipsLabel = brand.Name + " tip"

// tipCooldown is how many sessions Claude Code waits before it shows one of
// Irie's tips again, so they come seldom among its own.
const tipCooldown = 5

// Extra is what a session's settings file carries besides Irie's hooks.
type Extra struct {
	Status *StatusLine // Irie as the session's status line
	Teams  bool        // agent teams open their teammates in tmux panes
	Style  string      // the session's output style, such as Explanatory; "" leaves the user's own
	Tips   []learn.Tip // Irie's tips under the spinner, with Claude Code's own
	Doors  []arch.Door // the doors of the session's arch agents (DESIGN §4.11)
	Allow  []string    // what the agent runs without asking, as Claude Code's permission rules
	Deny   []string    // what the agent is refused, as Claude Code's permission rules
	// NoPrompts refuses a tool call that would wait on a permission
	// prompt, and the turn goes on: a session no one watches
	// (permissions.denyInsteadOfPrompting, from DenyPromptsVersion).
	NoPrompts bool
	Theme     string // the session's colour theme, such as Irie's "custom:irie"; "" leaves the user's own
	// Sandbox is an anonymous session's sandbox (sandbox.go); nil = none.
	Sandbox *sandboxSettings
}

type permissions struct {
	Allow                  []string `json:"allow,omitempty"`
	Deny                   []string `json:"deny,omitempty"`
	DenyInsteadOfPrompting bool     `json:"denyInsteadOfPrompting,omitempty"`
}

// DenyPromptsVersion is the first Claude Code that refuses, rather than
// asks, when its settings say no one will answer a permission prompt
// (permissions.denyInsteadOfPrompting).
const DenyPromptsVersion = "2.1.319"

// LocalAllowed are the commands a local model's session runs without
// asking (localPermissions): building, testing, vetting and formatting, in
// Go, Python, JavaScript and Rust, setting up a Go module, reading Go's
// version and docs, and committing its work where it runs, so that a
// bench's run (DESIGN §6.6) gets through on its own. A test runs any code
// it likes, so go run adds no new risk; nothing here pushes. Claude Code
// runs its read-only commands, such as ls, cat and git diff, without
// asking in every mode, but not go version: a bench's runs on Dory each
// asked for it first, and waited for an answer no one gave.
var LocalAllowed = []string{
	"Bash(go build *)", "Bash(go test *)", "Bash(go vet *)", "Bash(go fmt *)", "Bash(gofmt *)",
	"Bash(go mod *)", "Bash(go run *)", "Bash(go version *)", "Bash(go doc *)", "Bash(go list *)",
	"Bash(git add *)", "Bash(git commit *)",
	"Bash(pytest *)", "Bash(python -m pytest *)", "Bash(python3 -m pytest *)",
	"Bash(npm test *)", "Bash(npm run test *)", "Bash(npm run build *)", "Bash(npm run lint *)",
	"Bash(cargo build *)", "Bash(cargo check *)", "Bash(cargo test *)", "Bash(cargo fmt *)",
	"Bash(make test *)", "Bash(make check *)",
}

// LocalDenied are the tools a local model's session is refused, in every
// mode: Agent (Task before it was renamed) and Workflow start subagents,
// and each subagent is a conversation of its own on the model's server.
// That server has a slot for each of a few sessions (DESIGN §6.5). One more
// conversation takes another's slot, and the state that slot held is lost,
// since at a local model's context it is bigger than llama-server keeps
// aside (--cache-ram), so that session reads its whole prompt again,
// minutes each time. On 21 Nov 2026 one of a bench's three runs on Dory
// started three Explore subagents, and in two hours none of the runs wrote
// a line (DESIGN §6.1). A rule for a whole tool also takes it out of what
// Claude Code sends the model: 2.7K tokens of a 13.8K-token first request.
var LocalDenied = []string{"Agent", "Task", "Workflow"}

// localPermissions gives a local model's session a mode it can work in. A
// local model cannot answer auto mode's check, which Claude Code asks of
// the session's own model before each command it runs, so every command
// would be refused (DESIGN §6.1). Such a session takes edits instead and
// runs LocalAllowed on its own; Claude Code asks for anything else. A mode
// the profile names other than auto stays, and only acceptEdits gets the
// list.
func localPermissions(p config.Profile) (config.Profile, []string) {
	if p.Local == nil {
		return p, nil
	}
	if p.PermissionMode == "" || p.PermissionMode == "auto" {
		p.PermissionMode = "acceptEdits"
	}
	if p.PermissionMode != "acceptEdits" {
		return p, nil
	}
	return p, LocalAllowed
}

type spinnerTips struct {
	Label string       `json:"label"`
	Tips  []spinnerTip `json:"tips"`
}

type spinnerTip struct {
	ID       string `json:"id"`
	Text     string `json:"text"`
	Cooldown int    `json:"cooldownSessions"`
}

// Settings returns the settings file that sends every hook of the table to
// `<bin> hook`. recent says the Claude Code is of MinVersion or later: only
// such a one gets onFailure and the table's recent events. With
// x.Status, Irie is the session's status line. With x.Teams, agent teams
// open their teammates in tmux panes, which the shim on the agent's PATH
// takes to Irie's team server. Each of x.Doors, an arch agent's door, adds
// a prompt hook before each tool call its rules match (doorHooks). x.Style
// sets the session's output style above the user's own files, and x.Tips go
// under the spinner.
func Settings(bin string, holdMax time.Duration, recent bool, x Extra) ([]byte, error) {
	command := shellQuote(bin) + " hook"
	file := struct {
		Hooks        map[string][]matcherGroup `json:"hooks"`
		StatusLine   *StatusLine               `json:"statusLine,omitempty"`
		TeammateMode string                    `json:"teammateMode,omitempty"`
		OutputStyle  string                    `json:"outputStyle,omitempty"`
		Tips         *spinnerTips              `json:"spinnerTipsOverride,omitempty"`
		Permissions  *permissions              `json:"permissions,omitempty"`
		Theme        string                    `json:"theme,omitempty"`
		Sandbox      *sandboxSettings          `json:"sandbox,omitempty"`
	}{Hooks: map[string][]matcherGroup{}, StatusLine: x.Status, OutputStyle: x.Style, Theme: x.Theme, Sandbox: x.Sandbox}
	if len(x.Allow) > 0 || len(x.Deny) > 0 || x.NoPrompts {
		file.Permissions = &permissions{Allow: x.Allow, Deny: x.Deny, DenyInsteadOfPrompting: x.NoPrompts}
	}
	if x.Teams {
		file.TeammateMode = "tmux"
	}
	if len(x.Tips) > 0 {
		file.Tips = &spinnerTips{Label: TipsLabel}
		for _, t := range x.Tips {
			file.Tips.Tips = append(file.Tips.Tips, spinnerTip{ID: t.ID, Text: t.Text, Cooldown: tipCooldown})
		}
	}
	for _, h := range hooks {
		if h.recent && !recent {
			continue
		}
		timeout := h.timeout
		if timeout == 0 {
			timeout = holdMax + heldExtra
		}
		c := hookHandler{Type: "command", Command: command, Timeout: int(timeout / time.Second)}
		if h.block && recent {
			c.OnFailure = "block"
		}
		file.Hooks[h.event] = []matcherGroup{{Matcher: h.matcher, Hooks: []hookHandler{c}}}
	}
	file.Hooks["PreToolUse"] = append(file.Hooks["PreToolUse"], doorHooks(x.Doors)...)
	b, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// doorHooks are the PreToolUse prompt hooks of the doors, one for each
// rule, grouped by the tool the rule names (DESIGN §4.11). Claude Code's
// small background model weighs each call a rule matches, which runs at
// once while Irie's own hook may hold it. A call it stops comes back to the
// agent as the tool's error, with the reason, and the turn goes on; a
// judgment that fails or takes too long lets the call run. Write calls are
// checked against Edit rules, as permissions are.
func doorHooks(doors []arch.Door) []matcherGroup {
	var groups []matcherGroup
	at := map[string]int{}
	for _, d := range doors {
		for _, r := range d.Rules {
			tool, _, _ := strings.Cut(r, "(")
			if tool == "Edit" {
				tool = "Edit|Write"
			}
			i, ok := at[tool]
			if !ok {
				i = len(groups)
				at[tool] = i
				groups = append(groups, matcherGroup{Matcher: tool})
			}
			groups[i].Hooks = append(groups[i].Hooks, hookHandler{
				Type: "prompt", If: r, Prompt: d.Prompt, Timeout: d.Timeout,
				StatusMessage: d.Status, ContinueOnBlock: true,
			})
		}
	}
	return groups
}

// shellQuote quotes s for sh, which runs a command hook.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
