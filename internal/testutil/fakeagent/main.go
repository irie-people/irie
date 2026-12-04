// Command fakeagent stands in for Claude Code in Irie's tests (DESIGN §8.1,
// §3.3). It accepts the flags Irie passes, reads the hooks of --settings and
// runs a step script by calling those hooks with Claude-shaped JSON on
// stdin, as Claude Code's hooks reference describes. It logs every hook's
// reply to a file.
//
// The task is the script when it is one:
//
//	prompt            UserPromptSubmit with the task
//	tool:<name>       PreToolUse, then PostToolUse; AskUserQuestion and
//	                  ExitPlanMode wait for a line of input in between. A
//	                  PreToolUse hook that denies the call stops it there,
//	                  as in Claude Code: no input, no PostToolUse, and the
//	                  log records the reason the agent was given
//	ask               tool:AskUserQuestion
//	permission        PreToolUse, PermissionRequest and a permission_prompt
//	                  Notification for Bash, a numbered menu as Claude Code
//	                  draws one, a line of input, then PostToolUse
//	stop              Stop; when a Stop hook answers with additionalContext
//	                  or a block, the turn goes on, as in Claude Code, and
//	                  stops again with stop_hook_active, up to 8 times
//	stop:bg           Stop with a shell task running in the background
//	stop:ask          Stop whose last message asks the user a question
//	stop:asks         the same, asking again each time a Stop hook sends
//	                  the turn on
//	stop:faster       Stop whose last message says the change is faster,
//	                  and stop:same one that says its output is unchanged,
//	                  each saying so again when a Stop hook sends it on
//	ab:<verdict>      a Bash call that runs `irie ab`, whose report says
//	                  faster, slower, even (neither) or differs
//	write:<file>      write a file in the agent's folder, as an edit does
//	commit            git add -A and git commit in the agent's folder
//	stopfail:<error>  StopFailure
//	limit:<family>    StopFailure at a model family's own usage limit, as
//	                  Claude Code reports Fable's: rate_limit, with its
//	                  message "You've reached your Fable limit. …"
//	sub:<id>:<steps>  SubagentStart, the steps (joined by +) inside the
//	                  subagent, then SubagentStop
//	sleep:<duration>  a pause
//	exit:<n>          exit with code n at once, without SessionEnd
//	status:<cost>     run the status line command of --settings with
//	                  Claude-shaped JSON, as the status line docs describe:
//	                  that cost in dollars, 12% of the context, and 33% of
//	                  the plan's five hours, with IRIE_FAKE_WEEK percent of
//	                  its week when that is set
//	kids              start two children that run for an hour: one in the
//	                  agent's process group, and a shell in a group of its
//	                  own with a child of its own, as a tool's background
//	                  job may be; the log records their pids
//	strays            start a tool that waits for the file go in the
//	                  folder IRIE_FAKE_STRAYS names, then lets two jobs
//	                  go and ends at once, so that launchd takes both: a
//	                  sleep in the tool's process group, as `nohup job &`
//	                  leaves one, and this program as a daemon in a
//	                  session of its own. The log records the tool's pid,
//	                  and the folder gets three files: tool, the tool's
//	                  priority under ps as it let them go; job, the
//	                  sleep's pid; and daemon, the daemon's pid and the
//	                  priority it started at
//	box               while idle, draw Claude Code's prompt before each
//	                  line, between two rules, with the cursor after its
//	                  mark, so what is typed shows in it as the terminal
//	                  echoes it
//	box:away          the same, with the cursor under it instead, so what
//	                  is typed never shows in the prompt, as when something
//	                  else takes the keys
//
// Any other task runs the script "prompt". After the script the agent idles:
// each line typed is a prompt and a turn, and EOF, Ctrl-D at the start of a
// line or a hangup ends the session with SessionEnd. A line that starts with
// / is a command, run as Claude Code runs its own, with no turn: /model NAME
// switches the model (command), any other is unknown. As Claude Code runs
// its terminal raw, the agent turns the terminal's line editing off, so a
// line of any length reaches it whole: a terminal that edits lines cuts one
// longer than MAX_CANON, 1024 bytes on macOS. With --resume and no task it starts from a
// resume and idles at once.
//
// --agents takes a JSON object of agents, each with a description and a
// prompt, and --agent must name one of them: as from 2.1.243, Claude Code
// exits at once on one that does not read. The log's first line has both
// in the agent's argv.
//
// `fakeagent agents --json` lists no sessions, as `claude agents --json`
// does on a machine with none outside Irie. `fakeagent auth status --json`
// says it is signed in, as Claude Code does, unless IRIE_FAKE_SIGNED_OUT
// is set. The log's first line records
// the agent's argv, pid and the names, not the values, of its environment;
// each SIGHUP, SIGTERM or SIGINT it gets is logged too.
//
// Environment:
//
//	IRIE_FAKE_VERSION      what --version reports (default 2.1.300); a version
//	                       before 2.1.295 refuses settings that use onFailure
//	IRIE_FAKE_NO_NAME      when set, --help lists no --name and --name is refused
//	IRIE_FAKE_PLUGINS      when set, --help lists --plugin-dir and
//	                       `plugin list --json` lists each --plugin-dir's
//	                       plugin as <name>@inline, as Claude Code does, so
//	                       the probe hands sessions Irie's skills; unset, the
//	                       probe finds neither and sessions get none
//	IRIE_FAKE_MCP          when set, --help lists --mcp-config, so the probe
//	                       hands sessions Irie's MCP servers; the flag is
//	                       taken and kept in argv either way
//	IRIE_FAKE_IGNORE_TERM  when set, SIGTERM is logged and ignored, as by an
//	                       agent that hangs
//	IRIE_FAKE_PACE         a pause before each step, such as 300ms
//	IRIE_FAKE_WEEK         how much of the plan's week the status line says
//	                       is used, in percent, resetting in three days
//	IRIE_FAKE_TURNS        how the turns of typed lines go, in order, comma
//	                       separated, each a script whose steps are joined
//	                       by +, such as stopfail:server_error,sleep:3s+stop;
//	                       the turns after them stop, as by default
//	IRIE_FAKE_LOG          the log file; by default fakeagent.ndjson next to
//	                       the --settings file
//	IRIE_FAKE_SCRIPT       the script a task that is not one runs, in place
//	                       of "prompt"
//	IRIE_FAKE_SAY          a file whose text a plain stop step's turn ends
//	                       with, as its last message, when the file exists
//	IRIE_FAKE_STRAYS       the folder of the strays step
//	IRIE_FAKE_DAEMON       when set, to that folder, the program is the
//	                       daemon the strays step lets go, and no agent
package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/irie-people/irie/internal/brand"
)

const defaultVersion = "2.1.300"

func main() { os.Exit(run(os.Args[1:])) }

type options struct {
	model, effort, mode, settings, sessionID, name, resume string
	agents, agent                                          string
	appendPrompt                                           string // --append-system-prompt, taken and kept in argv
	mcpConfig                                              string // --mcp-config, taken and kept in argv
	version, help                                          bool
	task                                                   string
	plugins                                                []string // --plugin-dir, repeatable
	pluginList                                             bool     // plugin list: print them
	json                                                   bool     // --json
}

var (
	uuid    = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	modes   = []string{"acceptEdits", "auto", "bypassPermissions", "default", "dontAsk", "manual", "plan"}
	efforts = []string{"high", "low", "max", "medium", "xhigh"}
)

func parseArgs(args []string) (options, error) {
	var o options
	var positional []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			positional = append(positional, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(a, "-") {
			positional = append(positional, a)
			continue
		}
		flag, value, inline := strings.Cut(a, "=")
		switch flag {
		case "-v", "--version":
			o.version = true
			continue
		case "-h", "--help":
			o.help = true
			continue
		case "--json":
			o.json = true
			continue
		}
		var dst *string
		switch flag {
		case "--model":
			dst = &o.model
		case "--effort":
			dst = &o.effort
		case "--permission-mode":
			dst = &o.mode
		case "--settings":
			dst = &o.settings
		case "--append-system-prompt":
			dst = &o.appendPrompt
		case "--session-id":
			dst = &o.sessionID
		case "-r", "--resume":
			dst = &o.resume
		case "-n", "--name":
			if os.Getenv("IRIE_FAKE_NO_NAME") == "" {
				dst = &o.name
			}
		case "--plugin-dir":
			o.plugins = append(o.plugins, "")
			dst = &o.plugins[len(o.plugins)-1]
		case "--mcp-config":
			dst = &o.mcpConfig
		case "--agents":
			dst = &o.agents
		case "--agent":
			dst = &o.agent
		}
		if dst == nil {
			return o, fmt.Errorf("error: unknown option '%s'", flag)
		}
		if !inline {
			if i+1 >= len(args) {
				return o, fmt.Errorf("error: option '%s' argument missing", flag)
			}
			i++
			value = args[i]
		}
		*dst = value
	}
	// `plugin list --json` lists the plugins, as Claude Code does.
	if len(positional) == 2 && positional[0] == "plugin" && positional[1] == "list" {
		o.pluginList = true
		return o, nil
	}
	if len(positional) > 1 {
		return o, fmt.Errorf("error: too many arguments: %q", positional)
	}
	if len(positional) == 1 {
		o.task = positional[0]
	}
	if o.mode != "" && !slices.Contains(modes, o.mode) {
		return o, fmt.Errorf("error: option '--permission-mode <mode>' argument '%s' is invalid. Allowed choices are %s.", o.mode, strings.Join(modes, ", "))
	}
	if o.effort != "" && !slices.Contains(efforts, o.effort) {
		return o, fmt.Errorf("error: option '--effort <level>' argument '%s' is invalid. Allowed choices are %s.", o.effort, strings.Join(efforts, ", "))
	}
	if o.sessionID != "" && !uuid.MatchString(o.sessionID) {
		return o, fmt.Errorf("error: --session-id must be a valid UUID")
	}
	var agents map[string]struct {
		Description string   `json:"description"`
		Prompt      string   `json:"prompt"`
		Tools       []string `json:"tools"`
		Color       string   `json:"color"`
	}
	if o.agents != "" {
		dec := json.NewDecoder(strings.NewReader(o.agents))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&agents); err != nil {
			return o, fmt.Errorf("Invalid --agents configuration: %v", err)
		}
		for name, a := range agents {
			if a.Description == "" || a.Prompt == "" {
				return o, fmt.Errorf("Invalid --agents configuration: agent %q needs a description and a prompt", name)
			}
		}
	}
	if _, ok := agents[o.agent]; o.agent != "" && !ok {
		return o, fmt.Errorf("error: agent %q not found", o.agent)
	}
	return o, nil
}

const help = `Usage: claude [options] [prompt]

Options:
  --agent <agent>            Agent for the current session
  --agents <json-or-file>    JSON object defining custom agents
  --append-system-prompt <prompt>  Append a system prompt to the default system prompt
  --effort <level>           Effort level for the current session
  -h, --help                 Display help for command
  --mcp-config <configs...>  Load MCP servers from JSON files or strings
  --model <model>            Model for the current session
  -n, --name <name>          Set a display name for this session
  --permission-mode <mode>   Permission mode to use for the session
  --plugin-dir <path>        Load a plugin from a directory for this session only
  -r, --resume [value]       Resume a conversation by session ID
  --session-id <uuid>        Use a specific session ID for the conversation
  --settings <file-or-json>  Path to a settings JSON file or a JSON string
  -v, --version              Output the version number
`

func run(args []string) int {
	if dir := os.Getenv("IRIE_FAKE_DAEMON"); dir != "" {
		return daemon(dir)
	}
	if len(args) > 1 && args[0] == "auth" && args[1] == "status" {
		if os.Getenv("IRIE_FAKE_SIGNED_OUT") != "" {
			fmt.Println(`{"loggedIn": false, "authMethod": "none", "apiProvider": "firstParty"}`)
			return 1
		}
		fmt.Println(`{"loggedIn": true, "authMethod": "claude.ai", "apiProvider": "firstParty", "email": "alice@example.com"}`)
		return 0
	}
	if len(args) > 0 && args[0] == "agents" {
		if !slices.Contains(args[1:], "--json") {
			fmt.Fprintln(os.Stderr, "fakeagent: agents needs --json")
			return 1
		}
		fmt.Println("[]")
		return 0
	}
	o, err := parseArgs(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	version := os.Getenv("IRIE_FAKE_VERSION")
	if version == "" {
		version = defaultVersion
	}
	switch {
	case o.version:
		fmt.Printf("%s (Claude Code)\n", version)
		return 0
	case o.help:
		h := help
		if os.Getenv("IRIE_FAKE_NO_NAME") != "" {
			h = strings.Replace(h, "  -n, --name <name>          Set a display name for this session\n", "", 1)
		}
		if os.Getenv("IRIE_FAKE_PLUGINS") == "" {
			h = strings.Replace(h, "  --plugin-dir <path>        Load a plugin from a directory for this session only\n", "", 1)
		}
		if os.Getenv("IRIE_FAKE_MCP") == "" {
			h = strings.Replace(h, "  --mcp-config <configs...>  Load MCP servers from JSON files or strings\n", "", 1)
		}
		fmt.Print(h)
		return 0
	}
	if o.pluginList {
		if os.Getenv("IRIE_FAKE_PLUGINS") == "" {
			fmt.Fprintln(os.Stderr, "error: too many arguments: [\"plugin\" \"list\"]")
			return 1
		}
		return listPlugins(o.plugins)
	}
	if err := findSkill(o.task, o.plugins); err != nil {
		fmt.Fprintln(os.Stderr, "fakeagent:", err)
		return 1
	}
	a, err := newAgent(o, version)
	if err != nil {
		fmt.Fprintln(os.Stderr, "fakeagent:", err)
		return 1
	}
	return a.run()
}

// listPlugins prints `plugin list --json`: each plugin of a --plugin-dir,
// loaded for this session only, as <name>@inline.
func listPlugins(dirs []string) int {
	type entry struct {
		ID      string `json:"id"`
		Enabled bool   `json:"enabled"`
	}
	list := []entry{}
	for _, dir := range dirs {
		var m struct{ Name string }
		b, err := os.ReadFile(filepath.Join(dir, ".claude-plugin", "plugin.json"))
		if err != nil || json.Unmarshal(b, &m) != nil || m.Name == "" {
			continue
		}
		list = append(list, entry{ID: m.Name + "@inline", Enabled: true})
	}
	b, _ := json.Marshal(list)
	fmt.Println(string(b))
	return 0
}

// findSkill checks a task that runs a plugin's skill, /<plugin>:<skill>, as
// Claude Code would: some --plugin-dir must hold a plugin of that name with
// that skill.
func findSkill(task string, plugins []string) error {
	cmd, _, _ := strings.Cut(task, " ")
	plugin, skill, ok := strings.Cut(strings.TrimPrefix(cmd, "/"), ":")
	if !strings.HasPrefix(cmd, "/") || !ok {
		return nil
	}
	for _, dir := range plugins {
		var m struct{ Name string }
		b, err := os.ReadFile(filepath.Join(dir, ".claude-plugin", "plugin.json"))
		if err != nil || json.Unmarshal(b, &m) != nil || m.Name != plugin {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, "skills", skill, "SKILL.md")); err == nil {
			return nil
		}
	}
	return fmt.Errorf("unknown skill %s", cmd)
}

// handler and group are the hook settings of Claude Code's hooks reference.
// A prompt hook, which asks a model, is read and checked but never runs.
type handler struct {
	Type            string   `json:"type"`
	Command         string   `json:"command"`
	Args            []string `json:"args"`
	Timeout         int      `json:"timeout"`
	OnFailure       string   `json:"onFailure"`
	If              string   `json:"if"`
	Prompt          string   `json:"prompt"`
	ContinueOnBlock bool     `json:"continueOnBlock"`
}

type group struct {
	Matcher string    `json:"matcher"`
	Hooks   []handler `json:"hooks"`
}

// handlerKeys are the hook fields the hooks reference documents, for
// command and prompt hooks.
var handlerKeys = []string{"type", "command", "args", "timeout", "onFailure", "async", "asyncRewake", "shell", "if", "statusMessage", "once", "prompt", "model", "continueOnBlock"}

// loadHooks reads the hooks of a --settings value, a path or inline JSON. It
// is strict, as a CLI that validates its settings would be.
func loadHooks(value, version string) (map[string][]group, error) {
	if value == "" {
		return nil, nil
	}
	b := []byte(value)
	if !strings.HasPrefix(strings.TrimSpace(value), "{") {
		var err error
		if b, err = os.ReadFile(value); err != nil {
			return nil, err
		}
	}
	var raw struct {
		Hooks map[string][]struct {
			Matcher string                       `json:"matcher"`
			Hooks   []map[string]json.RawMessage `json:"hooks"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, fmt.Errorf("settings: %w", err)
	}
	out := map[string][]group{}
	for ev, groups := range raw.Hooks {
		for gi, g := range groups {
			out[ev] = append(out[ev], group{Matcher: g.Matcher})
			for hi, fields := range g.Hooks {
				where := fmt.Sprintf("hooks.%s[%d].hooks[%d]", ev, gi, hi)
				for k := range fields {
					if !slices.Contains(handlerKeys, k) {
						return nil, fmt.Errorf("settings: %s: unknown key %q", where, k)
					}
				}
				buf, _ := json.Marshal(fields)
				var h handler
				if err := json.Unmarshal(buf, &h); err != nil {
					return nil, fmt.Errorf("settings: %s: %w", where, err)
				}
				if h.OnFailure != "" && (h.OnFailure != "block" && h.OnFailure != "continue" || !atLeast(version, "2.1.295")) {
					return nil, fmt.Errorf("settings: %s: onFailure %q is not supported", where, h.OnFailure)
				}
				switch {
				case h.Type == "command" && (h.Command == "" || h.Prompt != "" || h.ContinueOnBlock):
					return nil, fmt.Errorf("settings: %s: a command hook takes a command, and no prompt or continueOnBlock", where)
				case h.Type == "prompt" && (h.Prompt == "" || h.Command != ""):
					return nil, fmt.Errorf("settings: %s: a prompt hook takes a prompt, and no command", where)
				case h.Type != "command" && h.Type != "prompt":
					return nil, fmt.Errorf("settings: %s: hook type %q is not supported", where, h.Type)
				case h.If != "" && ev != "PreToolUse" && ev != "PostToolUse" && ev != "PostToolUseFailure" && ev != "PermissionRequest" && ev != "PermissionDenied":
					return nil, fmt.Errorf("settings: %s: if is only for tool events", where)
				}
				out[ev][gi].Hooks = append(out[ev][gi].Hooks, h)
			}
		}
	}
	return out, nil
}

func atLeast(v, min string) bool {
	part := func(s string, i int) int {
		f := strings.Split(s, ".")
		if i >= len(f) {
			return 0
		}
		n, _ := strconv.Atoi(f[i])
		return n
	}
	for i := range 3 {
		x, y := part(v, i), part(min, i)
		if x != y {
			return x > y
		}
	}
	return true
}

// matcherSupport lists the events whose matcher filters a payload field.
var matcherSupport = map[string]bool{
	"PreToolUse": true, "PostToolUse": true, "PostToolUseFailure": true, "PermissionRequest": true,
	"Notification": true, "SessionStart": true, "SessionEnd": true, "StopFailure": true,
	"SubagentStart": true, "SubagentStop": true, "PreModelSwitch": true, "PostModelSwitch": true,
}

var exact = regexp.MustCompile(`^[A-Za-z0-9_\- ,|]+$`)

// matches reports whether a matcher selects value: "*" or "" selects
// everything, plain names are an exact list split by | or ",", and anything
// else is an unanchored regular expression.
func matches(matcher, value string) bool {
	if matcher == "" || matcher == "*" {
		return true
	}
	if exact.MatchString(matcher) {
		for _, m := range strings.FieldsFunc(matcher, func(r rune) bool { return r == '|' || r == ',' }) {
			if strings.TrimSpace(m) == value {
				return true
			}
		}
		return false
	}
	re, err := regexp.Compile(matcher)
	return err == nil && re.MatchString(value)
}

type agent struct {
	o          options
	version    string
	hooks      map[string][]group
	logPath    string
	sessionID  string
	transcript string
	cwd        string
	mode       string
	model      string
	in         *bufio.Reader
	pace       time.Duration
	turns      int // the turns of typed lines that IRIE_FAKE_TURNS scripted so far

	mu     sync.Mutex // one hook at a time
	warm   bool       // a prompt went to the model, so its prompt cache is warm
	tools  int
	writes int
	box    string // the box step: idle, it draws Claude Code's prompt; "in" or "away", where the cursor waits
}

func newAgent(o options, version string) (*agent, error) {
	hooks, err := loadHooks(o.settings, version)
	if err != nil {
		return nil, err
	}
	a := &agent{o: o, version: version, hooks: hooks, in: bufio.NewReader(os.Stdin), model: o.model, mode: o.mode}
	a.cwd, _ = os.Getwd()
	switch {
	case o.resume != "":
		a.sessionID = o.resume
	case o.sessionID != "":
		a.sessionID = o.sessionID
	default:
		a.sessionID = newUUID()
	}
	if a.model == "" {
		a.model = "claude-opus-5-5"
	}
	if a.mode == "" || a.mode == "manual" {
		a.mode = "default"
	}
	base := os.TempDir()
	if o.settings != "" && !strings.HasPrefix(strings.TrimSpace(o.settings), "{") {
		base = filepath.Dir(o.settings)
		a.logPath = filepath.Join(base, "fakeagent.ndjson")
	}
	if p := os.Getenv("IRIE_FAKE_LOG"); p != "" {
		a.logPath = p
	}
	a.transcript = filepath.Join(base, "transcripts", a.sessionID+".jsonl")
	if d, err := time.ParseDuration(os.Getenv("IRIE_FAKE_PACE")); err == nil {
		a.pace = d
	}
	return a, nil
}

func newUUID() string {
	var b [16]byte
	rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// record appends one line to the log.
func (a *agent) record(v map[string]any) {
	if a.logPath == "" {
		return
	}
	f, err := os.OpenFile(a.logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	b, _ := json.Marshal(v)
	f.Write(append(b, '\n'))
}

func (a *agent) run() int {
	rawLines()
	env := map[string]string{}
	// The product's own variables, by the brand's names (IRIE_SESSION for
	// Irie, PESTO_SESSION for a copy called Pesto).
	for _, k := range []string{brand.Env("SESSION"), brand.Env("SOCKET"), brand.Env("BIN"), "TMUX", "TMUX_PANE"} {
		if v, ok := os.LookupEnv(k); ok {
			env[k] = v
		}
	}
	var names []string
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		names = append(names, k)
	}
	slices.Sort(names)
	a.record(map[string]any{"t": "start", "argv": os.Args[1:], "cwd": a.cwd, "env": env, "env_names": names, "pid": os.Getpid(), "session_id": a.sessionID})
	fmt.Printf("fakeagent %s · session %s\n", a.version, a.sessionID)

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGHUP, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		for s := range sigs {
			a.record(map[string]any{"t": "signal", "signal": s.String()})
			if s == syscall.SIGTERM && os.Getenv("IRIE_FAKE_IGNORE_TERM") != "" {
				continue
			}
			a.end("other")
			os.Exit(0)
		}
	}()

	source := "startup"
	if a.o.resume != "" {
		source = "resume"
	}
	// IRIE_FAKE_BOX draws Claude Code's prompt box from the start, as a
	// resumed agent's shows ("in", or "away" for a cursor elsewhere).
	if b := os.Getenv("IRIE_FAKE_BOX"); b != "" {
		a.box = b
	}
	a.fire("SessionStart", source, map[string]any{"source": source, "model": a.model})

	first, _, _ := strings.Cut(strings.TrimSpace(a.o.task), "\n")
	steps, err := parseScript(first)
	if err != nil {
		steps = []step{{kind: "prompt"}}
		if script := os.Getenv("IRIE_FAKE_SCRIPT"); script != "" {
			if steps, err = parseScript(script); err != nil {
				fmt.Fprintln(os.Stderr, "fakeagent: IRIE_FAKE_SCRIPT:", err)
				return 2
			}
		}
	}
	if strings.TrimSpace(a.o.task) == "" {
		steps = nil
	}
	for i, s := range steps {
		time.Sleep(a.pace)
		a.record(map[string]any{"t": "step", "n": i + 1, "step": s.kind, "arg": s.arg})
		if code, exit := a.do(s, nil); exit {
			return code
		}
	}
	fmt.Println("idle")
	for {
		if a.box != "" {
			drawPrompt(a.box == "away")
		}
		line, ok := a.line()
		if !ok {
			a.end("other")
			return 0
		}
		if line = strings.TrimSpace(line); line == "" {
			continue
		}
		fmt.Println("› " + line)
		if strings.HasPrefix(line, "/") {
			a.command(line)
			continue
		}
		a.fire("UserPromptSubmit", "", map[string]any{"prompt": line})
		steps := a.nextTurn()
		if steps == nil {
			a.stop("")
			continue
		}
		for _, s := range steps {
			if code, exit := a.do(s, nil); exit {
				return code
			}
		}
	}
}

// nextTurn is the script of the next turn of a typed line, from
// IRIE_FAKE_TURNS; nil once those are used up, or when a script does not
// read.
func (a *agent) nextTurn() []step {
	turns := strings.Split(os.Getenv("IRIE_FAKE_TURNS"), ",")
	if a.turns >= len(turns) || strings.TrimSpace(turns[a.turns]) == "" {
		return nil
	}
	script := strings.ReplaceAll(turns[a.turns], "+", ",")
	a.turns++
	steps, err := parseScript(script)
	if err != nil {
		return nil
	}
	a.record(map[string]any{"t": "turn", "n": a.turns, "script": script})
	return steps
}

// command runs a command typed at the prompt as Claude Code runs its own,
// with no turn and no UserPromptSubmit. /model NAME runs the PreModelSwitch
// hooks; when none allows the switch and the prompt cache is warm, it asks
// first, and a line of 1 confirms. It then switches, saves NAME as the
// default for new sessions in CLAUDE_CONFIG_DIR's settings.json, when that
// is set, so a test never writes the user's own, and runs the
// PostModelSwitch hooks. The log records each.
func (a *agent) command(line string) {
	name, to, _ := strings.Cut(strings.TrimPrefix(line, "/"), " ")
	to = strings.TrimSpace(to)
	if name != "model" || to == "" {
		fmt.Println("⏺ Unknown command: /" + name)
		a.record(map[string]any{"t": "command", "line": line})
		return
	}
	fields := func() map[string]any {
		return map[string]any{"from_model": a.model, "to_model": to, "requested_model": to, "source": "command",
			"context_tokens": 1000, "prompt_cache_warm": a.warm, "cache_ttl": "1h"}
	}
	decision := ""
	rank := map[string]int{"": 0, "allow": 1, "ask": 2, "deny": 3}
	for _, out := range a.fire("PreModelSwitch", to, fields()) {
		var r struct {
			Decision string `json:"decision"`
			Specific struct {
				PermissionDecision string `json:"permissionDecision"`
			} `json:"hookSpecificOutput"`
		}
		if json.Unmarshal([]byte(out), &r) != nil {
			continue
		}
		d := r.Specific.PermissionDecision
		if r.Decision == "block" {
			d = "deny"
		}
		if rank[d] > rank[decision] {
			decision = d
		}
	}
	asked := decision == "ask" || decision == "" && a.warm
	rec := map[string]any{"t": "model", "from": a.model, "to": to, "decision": decision, "asked": asked}
	if decision == "deny" {
		fmt.Println("⏺ A PreModelSwitch hook blocked the switch")
		rec["switched"] = false
		a.record(rec)
		return
	}
	if asked {
		fmt.Println("Switch to " + to + "? The prompt cache is warm, so the next request reads it all again. 1. Yes  2. No")
		if l, ok := a.line(); !ok || strings.TrimSpace(l) != "1" {
			rec["switched"] = false
			a.record(rec)
			return
		}
	}
	a.model = to
	a.saveModel(to)
	a.fire("PostModelSwitch", to, fields())
	fmt.Println("  ⎿  Set model to " + to + " and saved as your default for new sessions")
	rec["switched"] = true
	a.record(rec)
}

// saveModel saves model as the default for new sessions, as /model does:
// in CLAUDE_CONFIG_DIR's settings.json, keeping its other keys; with none
// set it saves nothing.
func (a *agent) saveModel(model string) {
	dir := os.Getenv("CLAUDE_CONFIG_DIR")
	if dir == "" {
		return
	}
	path := filepath.Join(dir, "settings.json")
	m := map[string]any{}
	if b, err := os.ReadFile(path); err == nil {
		json.Unmarshal(b, &m)
	}
	m["model"] = model
	b, _ := json.MarshalIndent(m, "", "  ")
	if err := os.WriteFile(path, append(b, '\n'), 0o600); err != nil {
		a.record(map[string]any{"t": "save_model", "err": err.Error()})
	}
}

func (a *agent) end(reason string) {
	a.fire("SessionEnd", reason, map[string]any{"reason": reason})
	a.record(map[string]any{"t": "exit", "code": 0})
}

// subagent is the context of steps run inside a subagent.
type subagent struct{ id, kind string }

func (s *subagent) fields(m map[string]any) map[string]any {
	if s != nil {
		m["agent_id"], m["agent_type"] = s.id, s.kind
	}
	return m
}

func (a *agent) do(s step, sub *subagent) (int, bool) {
	switch s.kind {
	case "prompt":
		first, _, _ := strings.Cut(a.o.task, "\n")
		fmt.Println("› " + strings.TrimSpace(first))
		a.fire("UserPromptSubmit", "", map[string]any{"prompt": a.o.task})
	case "tool":
		a.tool(s.arg, sub)
	case "test":
		a.test(s.arg == "pass", sub)
	case "ab":
		a.ab(s.arg, sub)
	case "permission":
		a.permission(sub)
	case "stop":
		a.stop(s.arg)
	case "write":
		n := a.writes + 1
		a.writes = n
		err := os.WriteFile(filepath.Join(a.cwd, s.arg), []byte(fmt.Sprintf("edit %d\n", n)), 0o600)
		a.record(map[string]any{"t": "write", "file": s.arg, "err": errText(err)})
	case "commit":
		out, err := exec.Command("/bin/sh", "-c", `git add -A && git commit -q -m "Fake work"`).CombinedOutput()
		a.record(map[string]any{"t": "commit", "out": string(out), "err": errText(err)})
	case "limit":
		msg := "You've reached your " + strings.ToUpper(s.arg[:1]) + s.arg[1:] + " limit. Run /usage-credits to continue or switch models with /model."
		fmt.Println("  ⎿  " + msg)
		a.fire("StopFailure", "rate_limit", map[string]any{"error": "rate_limit", "error_details": "429 Too Many Requests", "last_assistant_message": msg})
	case "stopfail":
		fmt.Println("✕ API Error: " + s.arg)
		a.fire("StopFailure", s.arg, map[string]any{"error": s.arg, "error_details": "fake " + s.arg, "last_assistant_message": "API Error: " + s.arg})
	case "sub":
		in := &subagent{id: s.arg, kind: "Explore"}
		fmt.Println("◇ subagent " + s.arg)
		a.fire("SubagentStart", in.kind, in.fields(map[string]any{}))
		for _, inner := range s.sub {
			a.do(inner, in)
		}
		a.fire("SubagentStop", in.kind, in.fields(map[string]any{
			"agent_transcript_path":  filepath.Join(strings.TrimSuffix(a.transcript, ".jsonl"), "subagents", "agent-"+s.arg+".jsonl"),
			"last_assistant_message": "Subagent done.",
			"stop_hook_active":       false,
			"background_tasks":       []any{},
			"session_crons":          []any{},
		}))
	case "sleep":
		time.Sleep(s.d)
	case "exit":
		a.record(map[string]any{"t": "exit", "code": s.n})
		fmt.Printf("fakeagent: exit %d\n", s.n)
		return s.n, true
	case "status":
		a.status(s.arg)
	case "kids":
		a.kids()
	case "strays":
		a.strays()
	case "box":
		a.box = "in"
		if s.arg != "" {
			a.box = s.arg
		}
	}
	return 0, false
}

// drawPrompt draws Claude Code's prompt as it stands empty: a rule, its
// mark, a rule and a hint, then puts the cursor after the mark, where the
// terminal echoes what is typed, or away under it all.
func drawPrompt(away bool) {
	rule := strings.Repeat("─", 40)
	cursor := "\x1b[2A\r\x1b[2C"
	if away {
		cursor = "\n"
	}
	fmt.Print(rule + "\n❯ \n" + rule + "\n  ? for shortcuts" + cursor)
}

// kids starts the children of the kids step.
func (a *agent) kids() {
	same := exec.Command("sleep", "3600")
	own := exec.Command("/bin/sh", "-c", "sleep 3601 & wait")
	own.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	var pids []int
	for _, c := range []*exec.Cmd{same, own} {
		if err := c.Start(); err != nil {
			a.record(map[string]any{"t": "kids", "err": err.Error()})
			return
		}
		pids = append(pids, c.Process.Pid)
		go c.Wait()
	}
	a.record(map[string]any{"t": "kids", "pids": pids})
}

// straysTool is the tool of the strays step: it waits for the file go in
// the folder $1, says how it runs itself, and lets a sleep and the daemon,
// this program at $2, go as it ends.
const straysTool = `while [ ! -e "$1/go" ]; do sleep 0.1; done
ps -o pri= -p $$ > "$1/tool.new" && mv "$1/tool.new" "$1/tool"
sleep 3602 &
echo $! > "$1/job.new" && mv "$1/job.new" "$1/job"
IRIE_FAKE_DAEMON="$1" "$2" &
`

// strays starts the tool of the strays step.
func (a *agent) strays() {
	self, err := os.Executable()
	if err != nil {
		a.record(map[string]any{"t": "strays", "err": err.Error()})
		return
	}
	tool := exec.Command("/bin/sh", "-c", straysTool, "sh", os.Getenv("IRIE_FAKE_STRAYS"), self)
	if err := tool.Start(); err != nil {
		a.record(map[string]any{"t": "strays", "err": err.Error()})
		return
	}
	go tool.Wait()
	a.record(map[string]any{"t": "strays", "pid": tool.Process.Pid})
}

// daemon is this program as the daemon the strays step lets go: it moves
// into a session of its own, as a daemon does (setsid(2)), writes its pid
// and the priority it started at, by ps, to the file daemon in dir, and
// sleeps until it is killed or dir is gone, for an hour at most.
func daemon(dir string) int {
	pid := strconv.Itoa(os.Getpid())
	pri, _ := exec.Command("ps", "-o", "pri=", "-p", pid).Output()
	if _, err := syscall.Setsid(); err != nil {
		fmt.Fprintln(os.Stderr, "fakeagent: setsid:", err)
		return 1
	}
	file := filepath.Join(dir, "daemon")
	if err := os.WriteFile(file+".new", []byte(pid+" "+strings.TrimSpace(string(pri))+"\n"), 0o600); err != nil {
		fmt.Fprintln(os.Stderr, "fakeagent:", err)
		return 1
	}
	if err := os.Rename(file+".new", file); err != nil {
		fmt.Fprintln(os.Stderr, "fakeagent:", err)
		return 1
	}
	for end := time.Now().Add(time.Hour); time.Now().Before(end); time.Sleep(time.Second) {
		if _, err := os.Stat(dir); err != nil {
			break
		}
	}
	return 0
}

// status runs the settings' status line command once, as Claude Code does
// after a change: JSON on stdin, through sh, in the session's directory.
func (a *agent) status(cost string) {
	command := loadStatusLine(a.o.settings)
	if command == "" {
		a.record(map[string]any{"t": "status", "error": "no status line"})
		return
	}
	usd, _ := strconv.ParseFloat(cost, 64)
	in, _ := json.Marshal(map[string]any{
		"session_id": a.sessionID, "transcript_path": a.transcript, "cwd": a.cwd,
		"model":          map[string]any{"id": a.model, "display_name": "Fake"},
		"workspace":      map[string]any{"current_dir": a.cwd, "project_dir": a.cwd},
		"version":        a.version,
		"cost":           map[string]any{"total_cost_usd": usd, "total_duration_ms": 1000, "total_api_duration_ms": 500},
		"context_window": map[string]any{"total_input_tokens": 24000, "total_output_tokens": 800, "context_window_size": 200000, "used_percentage": 12, "remaining_percentage": 88},
		"rate_limits":    a.rateLimits(),
	})
	cmd := exec.Command("sh", "-c", command)
	cmd.Stdin, cmd.Dir = bytes.NewReader(in), a.cwd
	out, err := cmd.Output()
	exit := 0
	if err != nil {
		exit = -1
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			exit = ee.ExitCode()
		}
	}
	a.record(map[string]any{"t": "status", "stdout": string(out), "exit": exit})
}

// rateLimits is the plan's use the status line reports: 33% of its five
// hours, and IRIE_FAKE_WEEK percent of its week when that is set.
func (a *agent) rateLimits() map[string]any {
	limits := map[string]any{"five_hour": map[string]any{"used_percentage": 33, "resets_at": time.Now().Add(2 * time.Hour).Unix()}}
	if week, err := strconv.ParseFloat(os.Getenv("IRIE_FAKE_WEEK"), 64); err == nil {
		limits["seven_day"] = map[string]any{"used_percentage": week, "resets_at": time.Now().Add(72 * time.Hour).Unix()}
	}
	return limits
}

// loadStatusLine returns the status line command of a --settings value.
func loadStatusLine(value string) string {
	b := []byte(value)
	if !strings.HasPrefix(strings.TrimSpace(value), "{") {
		var err error
		if b, err = os.ReadFile(value); err != nil {
			return ""
		}
	}
	var s struct {
		StatusLine struct {
			Type    string `json:"type"`
			Command string `json:"command"`
		} `json:"statusLine"`
	}
	json.Unmarshal(b, &s)
	return s.StatusLine.Command
}

// stop ends the turn. A Stop hook that answers with additionalContext, or
// with a block and its reason, sends the turn on, as Claude Code's hooks
// reference describes: the agent goes on, then stops again with
// stop_hook_active set, at most 8 times in a row. how is "bg" for a turn
// that leaves a shell task running in the background, "ask" for one whose
// last message asks the user something, "turn" for a teach-mode request
// that the user write a part at a TODO(human), which ends in a full stop,
// "passes" for one that says the tests pass and keeps saying so, and
// "faster" and "same" for one that says so of its change and keeps saying
// so.
func (a *agent) stop(how string) {
	fmt.Println("✓ done")
	first, _, _ := strings.Cut(strings.TrimSpace(a.o.task), "\n")
	msg, tasks := "Done: "+first, []any{}
	if b, err := os.ReadFile(os.Getenv("IRIE_FAKE_SAY")); how == "" && err == nil {
		msg = string(b)
	}
	switch how {
	case "bg":
		msg = "The install runs in the background; I'll report when it lands."
		tasks = []any{map[string]any{"id": "task-001", "type": "shell", "status": "running", "description": "Install the build", "command": "tools/live.sh"}}
	case "ask", "asks":
		msg = "It works. Shall I land it?"
	case "turn":
		msg = "Learn by doing\n\nThe notes file has its headings.\n\n**Your Task**: In notes.md, write the summary line under TODO(human).\n\nWeigh how short it can be and still be clear."
	case "passes":
		msg = "Done. All tests pass."
	case "faster":
		msg = "Done. The new build is 40% faster."
	case "same":
		msg = "Done. The output is unchanged."
	}
	for i := range 8 {
		out := a.fire("Stop", "", map[string]any{"stop_hook_active": i > 0, "last_assistant_message": msg, "background_tasks": tasks, "session_crons": []any{}})
		more := goesOn(out)
		if more == "" {
			return
		}
		a.record(map[string]any{"t": "continued", "context": more})
		fmt.Println("↻ " + strings.SplitN(more, "\n", 2)[0])
		if how != "asks" && how != "passes" && how != "faster" && how != "same" {
			msg = "I stopped on purpose."
		}
	}
}

// denied is the reason a PreToolUse hook gave for denying the call, or ""
// when none denied it.
func denied(outputs []string) string {
	for _, o := range outputs {
		var r struct {
			Specific struct {
				Decision string `json:"permissionDecision"`
				Reason   string `json:"permissionDecisionReason"`
			} `json:"hookSpecificOutput"`
		}
		if json.Unmarshal([]byte(o), &r) == nil && r.Specific.Decision == "deny" {
			return r.Specific.Reason
		}
	}
	return ""
}

// goesOn is why the hooks' answer to a Stop sends the turn on, or "".
func goesOn(outputs []string) string {
	for _, o := range outputs {
		var r struct {
			Decision string `json:"decision"`
			Reason   string `json:"reason"`
			Specific struct {
				AdditionalContext string `json:"additionalContext"`
			} `json:"hookSpecificOutput"`
		}
		if json.Unmarshal([]byte(o), &r) != nil {
			continue
		}
		if r.Specific.AdditionalContext != "" {
			return r.Specific.AdditionalContext
		}
		if r.Decision == "block" {
			return r.Reason
		}
	}
	return ""
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func (a *agent) toolID() string {
	a.tools++
	return fmt.Sprintf("toolu_fake%04d", a.tools)
}

const question = "Which colour should the button be?"

func (a *agent) toolInput(name string) map[string]any {
	switch name {
	case "Bash":
		return map[string]any{"command": "echo fake", "description": "Print a word"}
	case "Read", "Write", "Edit":
		return map[string]any{"file_path": filepath.Join(a.cwd, "README.md")}
	case "Grep", "Glob":
		return map[string]any{"pattern": "TODO"}
	case "AskUserQuestion":
		return map[string]any{"questions": []any{map[string]any{
			"question": question, "header": "Colour", "multiSelect": false,
			"options": []any{map[string]any{"label": "Green", "description": "Calm"}, map[string]any{"label": "Gold", "description": "Warm"}},
		}}}
	case "ExitPlanMode":
		return map[string]any{"plan": "## Plan\n1. Make the change\n2. Run the tests"}
	}
	return map[string]any{}
}

// readLine waits for a line typed into the agent's terminal.
func (a *agent) readLine() string {
	line, _ := a.line()
	return strings.TrimSpace(line)
}

// line reads one line typed into the terminal, up to Enter; it is false
// at EOF, or at Ctrl-D at the start of a line, which the terminal no
// longer turns into EOF (rawLines).
func (a *agent) line() (string, bool) {
	var b []byte
	for {
		c, err := a.in.ReadByte()
		switch {
		case err != nil, c == 4 && len(b) == 0:
			return string(b), false
		case c == '\n':
			return string(b), true
		}
		b = append(b, c)
	}
}

// rawLines turns off the line editing of the terminal the agent reads,
// keeping its echo, its signal keys and Enter's newline; it does nothing
// when stdin is not a terminal.
func rawLines() {
	cmd := exec.Command("stty", "-icanon", "min", "1", "time", "0")
	cmd.Stdin = os.Stdin
	cmd.Run()
}

// test runs the tests with a Bash call, as Claude Code reports one: a run
// that passes ends with PostToolUse and its output in tool_response, and
// one that fails, by its exit code, with PostToolUseFailure and an error
// whose first line is "Exit code 1", then the output.
func (a *agent) test(pass bool, sub *subagent) {
	id := a.toolID()
	input := map[string]any{"command": "go test ./...", "description": "Run the tests"}
	fmt.Println("● Bash: go test ./...")
	pre := a.fire("PreToolUse", "Bash", sub.fields(map[string]any{"tool_name": "Bash", "tool_input": input, "tool_use_id": id}))
	if reason := denied(pre); reason != "" {
		a.record(map[string]any{"t": "denied", "tool": "Bash", "reason": reason})
		return
	}
	if pass {
		a.fire("PostToolUse", "Bash", sub.fields(map[string]any{
			"tool_name": "Bash", "tool_input": input, "tool_use_id": id, "duration_ms": 12,
			"tool_response": map[string]any{"stdout": "ok  \texample.com/fake\t0.012s\n", "stderr": "", "interrupted": false, "isImage": false},
		}))
		return
	}
	a.fire("PostToolUseFailure", "Bash", sub.fields(map[string]any{
		"tool_name": "Bash", "tool_input": input, "tool_use_id": id, "duration_ms": 12, "is_interrupt": false,
		"error": "Exit code 1\n--- FAIL: TestFake (0.00s)\n    fake_test.go:9: got 1, want 2\nFAIL\nFAIL\texample.com/fake\t0.012s\nFAIL",
	}))
}

// ab runs `irie ab` with a Bash call (DESIGN §4.24), as Claude Code reports
// one: a run whose outputs are the same ends with PostToolUse and its
// report in tool_response, and one whose outputs differ exits 1, so with
// PostToolUseFailure and the report in its error. verdict is faster,
// slower, even or differs.
func (a *agent) ab(verdict string, sub *subagent) {
	id := a.toolID()
	cmd := brand.Slug + " ab -n 10 ./gold ./new -- big.ldif"
	input := map[string]any{"command": cmd, "description": "A/B the new build"}
	fmt.Println("● Bash: " + cmd)
	pre := a.fire("PreToolUse", "Bash", sub.fields(map[string]any{"tool_name": "Bash", "tool_input": input, "tool_use_id": id}))
	if reason := denied(pre); reason != "" {
		a.record(map[string]any{"t": "denied", "tool": "Bash", "reason": reason})
		return
	}
	if verdict == "differs" {
		a.fire("PostToolUseFailure", "Bash", sub.fields(map[string]any{
			"tool_name": "Bash", "tool_input": input, "tool_use_id": id, "duration_ms": 30, "is_interrupt": false,
			"error": "Exit code 1\noutput  differs at line 3:\n  gold  a\n  new   b\n" + brand.Slug + ": ab: new's output differs from gold's, so its times are for different work",
		}))
		return
	}
	words := "neither clearly faster nor slower"
	if verdict == "faster" || verdict == "slower" {
		words = verdict
	}
	a.fire("PostToolUse", "Bash", sub.fields(map[string]any{
		"tool_name": "Bash", "tool_input": input, "tool_use_id": id, "duration_ms": 30,
		"tool_response": map[string]any{"stdout": "time   1.2s   1.5s   25% more\n\nnew is " + words + ", with the same output\n", "stderr": "", "interrupted": false, "isImage": false},
	}))
}

func (a *agent) tool(name string, sub *subagent) {
	id, input := a.toolID(), a.toolInput(name)
	fmt.Println("● " + name)
	pre := a.fire("PreToolUse", name, sub.fields(map[string]any{"tool_name": name, "tool_input": input, "tool_use_id": id}))
	if reason := denied(pre); reason != "" {
		a.record(map[string]any{"t": "denied", "tool": name, "reason": reason})
		fmt.Println("⊘ " + strings.SplitN(reason, "\n", 2)[0])
		return
	}
	start := time.Now()
	response := map[string]any{"stdout": "fake", "stderr": "", "interrupted": false, "isImage": false}
	switch name {
	case "AskUserQuestion":
		fmt.Println("? " + question + " (type an answer, then Enter)")
		response = map[string]any{"questions": input["questions"], "answers": map[string]any{question: a.readLine()}}
	case "ExitPlanMode":
		fmt.Println("? approve the plan (Enter)")
		a.readLine()
		response = map[string]any{"plan": input["plan"]}
	}
	a.fire("PostToolUse", name, sub.fields(map[string]any{
		"tool_name": name, "tool_input": input, "tool_response": response, "tool_use_id": id,
		"duration_ms": time.Since(start).Milliseconds(),
	}))
}

func (a *agent) permission(sub *subagent) {
	id := a.toolID()
	input := map[string]any{"command": "rm -rf build", "description": "Remove the build directory"}
	fmt.Println("● Bash rm -rf build")
	a.fire("PreToolUse", "Bash", sub.fields(map[string]any{"tool_name": "Bash", "tool_input": input, "tool_use_id": id}))
	start := time.Now()
	a.fire("PermissionRequest", "Bash", sub.fields(map[string]any{"tool_name": "Bash", "tool_input": input, "permission_suggestions": []any{}}))
	a.fire("Notification", "permission_prompt", sub.fields(map[string]any{
		"message": "Claude needs your permission to use Bash", "title": "Permission needed", "notification_type": "permission_prompt",
	}))
	// The menu Claude Code draws for a permission, which the screen op
	// reads; any line typed answers it.
	fmt.Println("? allow Bash: rm -rf build (Enter)")
	fmt.Println("╭────────────────────────────────────────────────╮")
	fmt.Println("│ Do you want to proceed?                        │")
	fmt.Println("│ ❯ 1. Yes                                       │")
	fmt.Println("│   2. Yes, and don't ask again for rm commands  │")
	fmt.Println("│   3. No, and tell Claude what to do differently │")
	fmt.Println("╰────────────────────────────────────────────────╯")
	a.readLine()
	a.fire("PostToolUse", "Bash", sub.fields(map[string]any{
		"tool_name": "Bash", "tool_input": input, "tool_use_id": id, "duration_ms": time.Since(start).Milliseconds(),
		"tool_response": map[string]any{"stdout": "", "stderr": "", "interrupted": false, "isImage": false},
	}))
}

// fire runs the hooks configured for an event, one after another, logs
// each reply and returns what each printed.
func (a *agent) fire(event, value string, fields map[string]any) []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	payload := map[string]any{
		"session_id":      a.sessionID,
		"transcript_path": a.transcript,
		"cwd":             a.cwd,
		"hook_event_name": event,
		"permission_mode": a.mode,
	}
	for k, v := range fields {
		payload[k] = v
	}
	if event == "UserPromptSubmit" {
		a.warm = true
	}
	body, _ := json.Marshal(payload)
	var outputs []string
	for _, g := range a.hooks[event] {
		if matcherSupport[event] && !matches(g.Matcher, value) {
			continue
		}
		for _, h := range g.Hooks {
			if h.Type == "command" {
				outputs = append(outputs, a.runHook(event, value, h, body))
			}
		}
	}
	return outputs
}

func (a *agent) runHook(event, value string, h handler, body []byte) string {
	timeout := time.Duration(h.Timeout) * time.Second
	if timeout <= 0 {
		timeout = 600 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	var cmd *exec.Cmd
	if h.Args != nil {
		cmd = exec.CommandContext(ctx, h.Command, h.Args...)
	} else {
		cmd = exec.CommandContext(ctx, "/bin/sh", "-c", h.Command)
	}
	// Hooks run in their own session, without a controlling terminal.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	var stdout, stderr bytes.Buffer
	cmd.Stdin, cmd.Stdout, cmd.Stderr = bytes.NewReader(body), &stdout, &stderr
	start := time.Now()
	err := cmd.Run()
	code := 0
	var exitErr *exec.ExitError
	switch {
	case errors.As(err, &exitErr):
		code = exitErr.ExitCode()
	case err != nil:
		code = -1
	}
	timedOut := ctx.Err() != nil
	failed := timedOut || (code != 0 && code != 2)
	a.record(map[string]any{
		"t": "hook", "event": event, "match": value, "exit": code, "stdout": stdout.String(),
		"stderr": stderr.String(), "ms": time.Since(start).Milliseconds(), "timed_out": timedOut,
		"blocked": code == 2 || failed && h.OnFailure == "block",
	})
	return stdout.String()
}
