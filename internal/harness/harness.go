// Package harness defines how Irie launches an agent CLI and reads its hooks.
// Each supported harness has an adapter in a subpackage (DESIGN §3.4); later
// milestones add reopening and subagent transcripts to the interface.
package harness

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/config"
	"github.com/irie-people/irie/internal/event"
	"github.com/irie-people/irie/internal/learn"
)

// Levels are what Irie can do with a harness (DESIGN §3.1).
type Levels uint8

const (
	Generic   Levels = 1 << iota // G: launch, freeze and thaw, alive or exited, typed notes
	Observed                     // O: working, needs you and done from its own events
	Held                         // H: pause at the next tool call, notes at tool boundaries
	Subagents                    // S: a pane, a pause and notes per subagent
)

// Has reports whether l includes every level of x.
func (l Levels) Has(x Levels) bool { return l&x == x }

func (l Levels) String() string {
	var b strings.Builder
	for i, c := range "GOHS" {
		if l.Has(1 << i) {
			b.WriteRune(c)
		}
	}
	if b.Len() == 0 {
		return "-"
	}
	return b.String()
}

// InlineMax is the largest task passed inline as an argument. It keeps the
// argument under Linux's 128 KiB per-argument limit and macOS's 1 MiB total.
const InlineMax = 100 << 10

// TaskFile is the file in the session dir that holds the task verbatim.
const TaskFile = "task.md"

// TaskArg is the task argument: the task itself when it fits, otherwise a
// pointer to the task file in dir. An argument cannot hold a NUL byte, so such
// a task also goes through the file.
func TaskArg(task, dir string) string {
	if len(task) > InlineMax || strings.IndexByte(task, 0) >= 0 {
		return "Your full task is in " + filepath.Join(dir, TaskFile) + ". Read all of it before doing anything else."
	}
	// A leading space keeps the CLI from reading the task as a flag.
	if strings.HasPrefix(task, "-") {
		return " " + task
	}
	return task
}

// Spawn describes one new session.
type Spawn struct {
	Session  string        // Irie session id
	Name     string        // the name the user chose for the session; "" lets the agent title it
	Task     string        // the task, verbatim
	Next     string        // a resumed conversation's next prompt, as a fork's task; "" waits for input
	Cwd      string        // working directory
	Repo     string        // the main checkout of the task's repo, when it runs in one
	Dir      string        // the session's state dir, sessions/<id>
	VendorID string        // vendor session id, assigned before launch
	Bin      string        // the irie binary, which hook commands run
	HoldMax  time.Duration // hold.max; hook timeouts sit above it
	Probe    Probe         // what probing the CLI found

	// StatusLine makes Irie the session's status line, to learn its cost
	// (usage.status_line). Home and Environ, the user's home and the
	// environment the agent starts with, find the user's own.
	StatusLine bool
	Home       string
	Environ    []string

	// Teams lets the agent start agent teams, each teammate in a tmux pane
	// on Irie's team server (spawn.teammates).
	Teams bool

	// PluginDir is the folder of Irie's skills for this session, which a
	// harness whose probe offers --plugin-dir passes on (internal/skills);
	// "" = none.
	PluginDir string

	// MCP are MCP servers for this session only, by name, such as Irie's
	// browser (browser.connector, DESIGN §4.15), which a harness whose probe
	// offers --mcp-config passes on.
	MCP map[string]MCPServer
	// StrictMCP loads only MCP, none of the user's own servers, and Deny
	// are tools the agent is refused, as Claude Code's permission rules:
	// an anonymous research session's shut paths (DESIGN §4.16). A
	// harness that cannot take them fails the launch rather than start
	// without them.
	StrictMCP bool
	Deny      []string
	// Sandbox shuts an anonymous research session's shell in (DESIGN
	// §4.16); nil = none. A harness that cannot fails the launch.
	Sandbox *Sandbox

	// Arch is what Irie's arch agents bring to the session (DESIGN §4.11).
	Arch Arch
	// Named are the user's named agents the session runs as or has on call
	// (DESIGN §4.25), as Claude Code's --agents takes them; Arch.NamedAs
	// names the one it runs as.
	Named []NamedAgent
	// Allow are permission rules its agent uses without asking, beside
	// those of its harness: the user's grants to the named agent it runs
	// as (agents.NAME.allow).
	Allow []string
	// Tutor is how the agent works with the user (learn.tutor,
	// docs/proposals/learning.md): config.TutorExplain or TutorTeach, or ""
	// for off.
	Tutor string
	// Visual asks an agent in a tutor mode to draw a diagram where a picture
	// helps (learn.visual).
	Visual bool
	// Tile leaves the pictures to the Teach tile, which draws them on a
	// local model (learn.pictures = "tile"): the agent is told to draw
	// none, which saves the tokens they cost, and to explain in words that
	// a picture can be made from.
	Tile bool
	// Tips are Irie's tips, for a harness that can show them, as Claude
	// Code does under its spinner (learn.agent_tips).
	Tips []learn.Tip
	// Unattended is a session no one watches, such as a bench's run
	// (DESIGN §6.6): a harness that can refuses a tool call that would
	// wait on a permission prompt, so the turn goes on without an answer.
	Unattended bool
}

// Sandbox is the box an anonymous research session's shell runs in, as
// Claude Code's sandbox makes it (DESIGN §4.16): its programs reach the
// network only through the two ports on 127.0.0.1 of the session's
// forwarder, never a Unix socket or the machine's other ports, and can't
// read DenyRead or see the variables DenyEnv names.
type Sandbox struct {
	SOCKSPort, HTTPPort int
	DenyRead            []string // paths, absolute or from ~/, which may end in a wildcard
	DenyEnv             []string // variables' names
}

// MCPServer is an MCP server of a session's, as an entry of an mcpServers
// config: a program the agent runs and talks to over stdio, by its command
// and arguments; or, of Type MCPHTTP, a server it reaches at URL over MCP's
// Streamable HTTP, with Headers on each request and at most Timeout
// milliseconds for each tool call (0 = the agent's own limits), such as
// Irie's shared browser server (DESIGN §4.15).
type MCPServer struct {
	Type    string            `json:"type,omitempty"`
	Command string            `json:"command,omitempty"`
	Args    []string          `json:"args,omitempty"`
	URL     string            `json:"url,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Timeout int               `json:"timeout,omitempty"`
}

// MCPHTTP is the Type of a server reached over HTTP, as Claude Code's
// mcpServers config names it.
const MCPHTTP = "http"

// MarshalJSON writes a stdio server as its command and its arguments, and
// a server of another type with what it has.
func (m MCPServer) MarshalJSON() ([]byte, error) {
	if m.Type == "" {
		return json.Marshal(struct {
			Command string   `json:"command"`
			Args    []string `json:"args"`
		}{m.Command, m.Args})
	}
	type plain MCPServer
	return json.Marshal(plain(m))
}

// MCPFile is the file in the session dir that holds a session's MCP
// servers, as {"mcpServers": {name: server}}.
const MCPFile = "mcp.json"

// AnonEnvFile is the file in an anonymous research session's dir that holds
// its compartment's proxy variables as a shell's export lines, which `irie
// hook` adds to Claude Code's CLAUDE_ENV_FILE at SessionStart, so that
// Claude Code runs them before each Bash command (DESIGN §4.16).
const AnonEnvFile = "anon.env"

// TutorNote is what goes before the task of an agent whose harness has no
// output styles, for a tutor mode: the instruction alone.
func TutorNote(mode string) string {
	switch mode {
	case config.TutorExplain:
		return "As you work, explain the reasons for your choices in a few short notes, so that the user learns from what you do."
	case config.TutorTeach:
		return "The user wants to learn by doing. Do the routine work yourself. Where a piece of code holds a real decision, leave it to the user: mark the place with a TODO(human) comment, say what is built, what to write and what to weigh, then stop and wait for them."
	}
	return ""
}

// VisualNote asks an agent in a tutor mode for pictures. Words and a picture
// together teach better than words alone (docs/proposals/learning.md §2).
const VisualNote = "When a picture would help the user follow an explanation, such as how parts of the code connect, what happens in what order, or how branches and commits relate, draw it as a small Mermaid diagram in a ```mermaid code block, and go on explaining in words beside it."

// TileNote tells an agent in a tutor mode that Irie draws its pictures. A
// diagram in a reply costs output tokens; the Teach tile makes one on a
// local model from the session's conversation, for what the person asks.
// Words that name the parts and their order are what it is made from.
const TileNote = brand.Name + " draws pictures for the user on a local model, in its Teach tile, from this conversation, when they ask to have something explained. So draw no diagrams yourself, in Mermaid or in text: explain in words, and name the parts, how they connect and in what order, plainly, since a picture is made from those words."

// PictureNote is what an agent in the tutor mode tutor is told of pictures:
// to draw them (VisualNote), to leave them to the Teach tile (TileNote),
// or nothing, outside a tutor mode or with learn.visual off.
func PictureNote(tutor string, visual, tile bool) string {
	switch {
	case tutor == "" || tutor == config.TutorOff || !visual:
		return ""
	case tile:
		return TileNote
	}
	return VisualNote
}

// WithTutor puts mode's note before task, with pictures, the note on
// pictures (PictureNote), after it.
func WithTutor(mode, pictures, task string) string {
	n := TutorNote(mode)
	if n == "" {
		return task
	}
	if pictures != "" {
		n += " " + pictures
	}
	return n + "\n\n" + task
}

// Arch is what Irie's arch agents bring to a session (DESIGN §4.11). The
// core asks for it; the adapter gives what its CLI can take and writes that
// to ArchFile, which the core reads to put their word in front of the
// session and its subagents as they start.
type Arch struct {
	With   []string `json:"with,omitempty"`    // the arch agents with the session, by rank
	As     string   `json:"as,omitempty"`      // the arch agent the session runs as; "" = none
	Good   []string `json:"good,omitempty"`    // the good the user wants to see in the world, in their words
	OnCall bool     `json:"on_call,omitempty"` // the agent can call on them, and on As
	Door   bool     `json:"door,omitempty"`    // those with a door weigh each call that could do harm before it runs
	// The user's named agents (DESIGN §4.25), which ride with the arch
	// agents: those on call by name, and the one the session runs as; "" =
	// none.
	Named   []string `json:"named,omitempty"`
	NamedAs string   `json:"named_as,omitempty"`
}

// NamedAgent is one of the user's named agents (DESIGN §4.25), as Claude
// Code's --agents takes it.
type NamedAgent struct {
	Name        string
	Description string
	Prompt      string
	Tools       []string
	Color       string
	Model       string
}

// ArchFile is the file in the session dir that says what the arch agents
// brought to the session: Arch, as JSON.
const ArchFile = "arch.json"

// Probe is what a harness learned about its CLI before a launch.
type Probe struct {
	Version  string          // the CLI's version; "" when unknown
	Flags    map[string]bool // optional flags the CLI offers
	Warnings []string        // what Irie cannot do with this CLI, and why
}

// HookReply is the core's answer to a hook: context for the agent, or a
// reason to deny the call it is about to make. Both empty means nothing to
// say.
type HookReply struct {
	Context string
	Deny    string
	// Unfinished is what is left of the task when its turn ends: the
	// agent goes on to finish it, as the jot dog asks (DESIGN §4.8).
	Unfinished string
	// Allow lets a model switch that Irie asked for go ahead without the
	// user's confirmation (DESIGN §6.4).
	Allow bool
	// Ask is a reason to ask the user before the call runs, shown in the
	// harness's permission prompt (DESIGN §4.11). Deny wins over it.
	Ask string
}

// Harness is one agent CLI.
type Harness interface {
	ID() string
	Levels() Levels
	// Launch returns argv, extra env and files to write into the session's
	// state dir (name → contents) for a new session.
	Launch(p config.Profile, s Spawn) (argv []string, env map[string]string, files map[string][]byte, err error)
	// Normalize turns one raw hook payload into envelope events (DESIGN
	// §5.1). The core stamps their session, seq and time.
	Normalize(raw []byte) ([]event.Event, error)
	// Respond renders the core's reply in the harness's own hook output
	// dialect; nil means print nothing.
	Respond(e event.Event, r HookReply) []byte
}

// Resumer is a harness that can carry one of its CLI's conversations on in a
// new pane, such as a Claude Code session moved into Irie (DESIGN §4.6).
// Reopening a closed session (§4.5) will build on it.
type Resumer interface {
	// Resume returns argv, extra env and files to write for a session that
	// continues the conversation s.VendorID instead of starting one. It
	// takes no task: the agent waits for input.
	Resume(p config.Profile, s Spawn) (argv []string, env map[string]string, files map[string][]byte, err error)
}

// Prober is a harness that inspects its CLI before a launch.
type Prober interface {
	// Probe runs the profile's CLI with env to learn its version and flags.
	Probe(p config.Profile, env []string) Probe
}

// NewUUID returns a random version 4 UUID (RFC 9562).
func NewUUID() string {
	var b [16]byte
	rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
