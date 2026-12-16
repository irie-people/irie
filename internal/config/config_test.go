package config

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/irie-people/irie/internal/brand"
)

func writeFile(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDefaultsMatchDesign(t *testing.T) {
	c := Default()
	if want := (UI{SidebarWidth: 34, FocusKey: "C-]", FlipKey: `C-\`, View: "conversation", MaxSubRows: 6, RedOnDone: false, Ghostty: "auto", HelperStyle: "browser", Theme: "rosewater", FreezeDog: 10 * time.Second, NewTabs: "last", Bar: brand.Bar, TerminalLinks: "rolodex"}); c.UI != want {
		t.Errorf("ui = %+v, want %+v", c.UI, want)
	}
	if want := (Spawn{DefaultProfile: "auto", DefaultCwd: "", ReadyTimeout: 30 * time.Second, HideTmux: true, CloseWhenDone: false, CloseDelay: 30 * time.Second, ShellAfterExit: true, Teammates: "off", FollowUpWindow: 2 * time.Minute, FollowUpDelay: 8 * time.Second, Preferences: Preferences()}); !reflect.DeepEqual(c.Spawn, want) {
		t.Errorf("spawn = %+v, want %+v", c.Spawn, want)
	}
	want := Profile{
		Harness:        "claude-code",
		Command:        "claude",
		Model:          "claude-opus-5-5",
		Effort:         "max",
		PermissionMode: "auto",
		Args:           []string{},
		Env:            map[string]string{},
	}
	if got := c.Profiles["claude"]; !reflect.DeepEqual(got, want) {
		t.Errorf("profiles.claude = %+v, want %+v", got, want)
	}
	wantSonnet := Profile{
		Harness:        "claude-code",
		Command:        "claude",
		Model:          "claude-sonnet-5-5",
		Effort:         "medium",
		PermissionMode: "auto",
		Args:           []string{},
		Env:            map[string]string{},
	}
	if got := c.Profiles["sonnet"]; !reflect.DeepEqual(got, wantSonnet) {
		t.Errorf("profiles.sonnet = %+v, want %+v", got, wantSonnet)
	}
	wantLocal := Profile{
		Harness: "claude-code",
		Command: "claude",
		Args:    []string{},
		Env:     map[string]string{},
		Local:   &LocalModel{Runtime: "ollama", MinContext: 65536, Enforce: true},
	}
	if got := c.Profiles["local"]; !reflect.DeepEqual(got, wantLocal) {
		t.Errorf("profiles.local = %+v, want %+v", got, wantLocal)
	}
	wantHaiku := Profile{Harness: "claude-code", Command: "claude", Model: "claude-haiku-5-5", PermissionMode: "auto", Args: []string{}, Env: map[string]string{}}
	if got := c.Profiles["haiku"]; !reflect.DeepEqual(got, wantHaiku) {
		t.Errorf("profiles.haiku = %+v, want %+v", got, wantHaiku)
	}
	wantBig := Profile{
		Harness: "claude-code",
		Command: "claude",
		Args:    []string{},
		Env:     map[string]string{},
		Local:   &LocalModel{Runtime: "llama-server", MinContext: 65536, Enforce: true},
	}
	if got := c.Profiles["big"]; !reflect.DeepEqual(got, wantBig) {
		t.Errorf("profiles.big = %+v, want %+v", got, wantBig)
	}
	wantMikael := Profile{Harness: "claude-code", Command: "claude", Model: "claude-opus-5-5", Effort: "high", PermissionMode: "auto", Args: []string{}, Env: map[string]string{}, Arch: "mikael"}
	if got := c.Profiles["mikael"]; !reflect.DeepEqual(got, wantMikael) {
		t.Errorf("profiles.mikael = %+v, want %+v", got, wantMikael)
	}
	wantChaos := Profile{Harness: "claude-code", Command: "claude", Model: "claude-opus-5-5", Effort: "high", PermissionMode: "auto", Args: []string{}, Env: map[string]string{}, Skill: "chaos"}
	if got := c.Profiles["chaos"]; !reflect.DeepEqual(got, wantChaos) {
		t.Errorf("profiles.chaos = %+v, want %+v", got, wantChaos)
	}
	wantRaguel := Profile{Harness: "claude-code", Command: "claude", Model: "claude-opus-5-5", Effort: "high", PermissionMode: "auto", Args: []string{}, Env: map[string]string{}, Arch: "raguel"}
	if got := c.Profiles["raguel"]; !reflect.DeepEqual(got, wantRaguel) {
		t.Errorf("profiles.raguel = %+v, want %+v", got, wantRaguel)
	}
	if len(c.Profiles) != 8 {
		t.Errorf("default profiles = %v, want claude, sonnet, haiku, local, big, mikael, raguel and chaos", c.Profiles)
	}
	r := c.Route
	if !reflect.DeepEqual(r.Profiles, []string{"local", "haiku", "sonnet", "claude"}) || r.MinAccuracy != 0.85 || r.LocalMinAccuracy != 0.6 || r.PriorWeight != 10 ||
		r.Pressure != 80 || !r.Failover || !r.Delegate || r.DelegateMode != "acceptEdits" {
		t.Errorf("route = %+v", r)
	}
	if r.Accuracy["claude"]["hard"] != 0.9 || r.Accuracy["local"]["small"] != 0.85 || r.Cost["sonnet"] != 0.25 || r.Cost["local"] != 0 {
		t.Errorf("route priors = %v, %v", r.Accuracy, r.Cost)
	}
	if len(r.Words.Small) == 0 || len(r.Words.Hard) == 0 {
		t.Errorf("route words = %+v", r.Words)
	}
	if want := (Bench{Runs: 3, Judge: "claude", Pass: 70, Timeout: time.Hour, Rules: 30, Close: true}); c.Bench != want {
		t.Errorf("bench = %+v, want %+v", c.Bench, want)
	}
	if want := (Local{Here: true, Port: 11435, Context: 65536, KVCache: "q8_0", Env: map[string]string{}, LlamaPort: 11436, LlamaArgs: []string{}, LlamaSlots: 1}); !reflect.DeepEqual(c.Local, want) {
		t.Errorf("local = %+v, want %+v", c.Local, want)
	}
	if want := (Usage{StatusLine: true, Rebuilds: true, RebuildCard: 1, WakeMost: 4}); c.Usage != want {
		t.Errorf("usage = %+v, want %+v", c.Usage, want)
	}
	// The agent locks ask OSV.dev only when asked (DESIGN §4.21).
	if want := (Lock{Check: "off", OSV: "https://api.osv.dev"}); c.Lock != want {
		t.Errorf("lock = %+v, want %+v", c.Lock, want)
	}
	if want := (Repos{Roots: []string{}, Aliases: map[string]string{}}); !reflect.DeepEqual(c.Repos, want) {
		t.Errorf("repos = %+v, want %+v", c.Repos, want)
	}
	wantTree := Worktree{
		Root:         "",
		Base:         "",
		BranchPrefix: brand.Slug + "/",
		Copy:         []string{".claude/settings.local.json", "CLAUDE.local.md"},
		Submodules:   true,
		Drop:         true,
	}
	if !reflect.DeepEqual(c.Worktree, wantTree) {
		t.Errorf("worktree = %+v, want %+v", c.Worktree, wantTree)
	}
	if want := (Tmux{Path: "", Socket: brand.Slug}); c.Tmux != want {
		t.Errorf("tmux = %+v, want %+v", c.Tmux, want)
	}
	if want := (Journal{KeepDays: 30, ToolInput: "summary"}); c.Journal != want {
		t.Errorf("journal = %+v, want %+v", c.Journal, want)
	}
	if want := (Hold{Max: 24 * time.Hour}); c.Hold != want {
		t.Errorf("hold = %+v, want %+v", c.Hold, want)
	}
	if want := (Dog{Watch: true, Nudges: 2, Land: map[string]string{}}); !reflect.DeepEqual(c.Dog, want) {
		t.Errorf("dog = %+v, want %+v", c.Dog, want)
	}
	if want := (Trod{
		Start: "23:00", End: "07:00", Away: 15 * time.Minute, Questions: true, Nudges: 8, Retry: 15 * time.Minute,
		Within: 24 * time.Hour, MaxWorking: 4, MaxPlanUse: 90, KeepAwake: true, Rules: TrodRules(), Guidelines: TrodGuidelines(),
	}); !reflect.DeepEqual(c.Trod, want) {
		t.Errorf("night = %+v, want %+v", c.Trod, want)
	}
	if want := (Arch{
		Mikael:  Mikael{On: true, Door: true, Good: []string{}},
		Gabriel: Gabriel{On: true, Outside: true, Away: 5 * time.Minute, Word: 10 * time.Minute, Heavy: 50, Spare: GabrielSpare(), Boost: time.Hour, Guard: true, Tune: true},
		Raphael: Raphael{On: true, Core: 2 * time.Minute, Every: 6 * time.Hour, Known: []string{}, Rest: true, Lessons: true},
		Raguel:  Raguel{On: true, Every: 0, Plans: 5, Folder: ""},
	}); !reflect.DeepEqual(c.Arch, want) {
		t.Errorf("arch = %+v, want %+v", c.Arch, want)
	}
	if want := (Learn{Tutor: "off", Visual: true, Pictures: "agent", Library: "~/Documents/" + brand.Name + "/Explained", AgentTips: true, Links: map[string]string{}}); !reflect.DeepEqual(c.Learn, want) {
		t.Errorf("learn = %+v, want %+v", c.Learn, want)
	}
	if err := c.Validate(); err != nil {
		t.Errorf("defaults do not validate: %v", err)
	}
}

func TestMissingFileGivesDefaults(t *testing.T) {
	c, err := Load(filepath.Join(t.TempDir(), "none.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(c, Default()) {
		t.Errorf("got %+v, want defaults", c)
	}
}

func TestFileOverridesEachKey(t *testing.T) {
	c, err := Load(writeFile(t, `
[ui]
sidebar_width = 40
focus_key = "C-o"
flip_key = "M-t"
view = "terminal"
max_sub_rows = 3
red_on_done = true
ghostty = "off"
helper_style = "terminal"
theme = "lilac"
freeze_dog = "20s"
new_tabs = "next"
bar = "tips"
terminal_links = "browser"

[spawn]
default_profile = "fast"
default_cwd = "/home/alice/scratch"
ready_timeout = "45s"
close_when_done = true
close_delay = "5s"
hide_tmux = false
shell_after_exit = false
teammates = "panes"
follow_up_window = "0s"
follow_up_delay = "1s"
preferences = ["Text me in one line."]

[profiles.claude]
harness = "claude-code"
command = "/home/alice/bin/claude"
model = "claude-sonnet-5-5"
effort = "high"
permission_mode = "plan"
args = ["--verbose"]
env = { FOO = "bar" }

[profiles.fast]
model = "claude-haiku-5-5"

[profiles.aider]
harness = "generic"
command = "aider"
args = ["--model", "ollama_chat/gpt-oss:20b"]
task = "paste"
cost = "free, 50 requests a day"

[profiles.small]
model = "qwen3.5:4b"
local = { runtime = "ollama", min_context = 32768, enforce = false }

[local]
here = false
ollama = "/home/alice/bin/ollama"
port = 11500
context = 131072
kv_cache = "q4_0"
memory_gib = 24
env = { OLLAMA_MODELS = "/home/alice/models" }
llama_server = "/home/alice/llama/llama-server"
llama_port = 11600
llama_args = ["--cpu-moe"]
models = "~/gguf"

[repos]
roots = ["~/code", "/home/alice/src"]
aliases = { web = "~/code/website" }

[worktree]
root = "/home/alice/trees"
base = "origin/main"
branch_prefix = "agent/"
copy = [".env.local"]
submodules = false
drop = false

[tmux]
path = "/opt/homebrew/bin/tmux"
socket = "irie-alt"

[journal]
keep_days = 7
tool_input = "none"

[hold]
max = "2h"

[usage]
status_line = false

[dog]
watch = false
nudges = 5
land = { web = "live", "~/code/api" = "main" }

[trod]
on = true
start = "22:30"
end = "6:45"
away = "30m"
questions = false
nudges = 3
retry = "5m"
within = "0s"
max_working = 0
max_plan_use = 75.5
keep_awake = false
rules = ["Never touch production."]
guidelines = []

[learn]
tutor = "teach"
visual = false
pictures = "tile"
library = "off"
agent_tips = false
links = { "Team handbook" = "https://example.com/handbook" }
`))
	if err != nil {
		t.Fatal(err)
	}
	if want := (UI{SidebarWidth: 40, FocusKey: "C-o", FlipKey: "M-t", View: "terminal", MaxSubRows: 3, RedOnDone: true, Ghostty: "off", HelperStyle: "terminal", Theme: "lilac", FreezeDog: 20 * time.Second, NewTabs: "next", Bar: "tips", TerminalLinks: "browser"}); c.UI != want {
		t.Errorf("ui = %+v, want %+v", c.UI, want)
	}
	if want := (Spawn{DefaultProfile: "fast", DefaultCwd: "/home/alice/scratch", ReadyTimeout: 45 * time.Second, HideTmux: false, CloseWhenDone: true, CloseDelay: 5 * time.Second, ShellAfterExit: false, Teammates: "panes", FollowUpWindow: 0, FollowUpDelay: time.Second, Preferences: []string{"Text me in one line."}}); !reflect.DeepEqual(c.Spawn, want) {
		t.Errorf("spawn = %+v, want %+v", c.Spawn, want)
	}
	wantClaude := Profile{
		Harness:        "claude-code",
		Command:        "/home/alice/bin/claude",
		Model:          "claude-sonnet-5-5",
		Effort:         "high",
		PermissionMode: "plan",
		Args:           []string{"--verbose"},
		Env:            map[string]string{"FOO": "bar"},
	}
	if got := c.Profiles["claude"]; !reflect.DeepEqual(got, wantClaude) {
		t.Errorf("profiles.claude = %+v, want %+v", got, wantClaude)
	}
	if got := c.Profiles["fast"]; got.Model != "claude-haiku-5-5" || got.Harness != "claude-code" {
		t.Errorf("profiles.fast = %+v", got)
	}
	wantAider := Profile{
		Harness: "generic",
		Command: "aider",
		Args:    []string{"--model", "ollama_chat/gpt-oss:20b"},
		Env:     map[string]string{},
		Task:    "paste",
		Cost:    "free, 50 requests a day",
	}
	if got := c.Profiles["aider"]; !reflect.DeepEqual(got, wantAider) {
		t.Errorf("profiles.aider = %+v, want %+v", got, wantAider)
	}
	wantSmall := Profile{
		Harness: "claude-code",
		Model:   "qwen3.5:4b",
		Args:    []string{},
		Env:     map[string]string{},
		Local:   &LocalModel{Runtime: "ollama", MinContext: 32768, Enforce: false},
	}
	if got := c.Profiles["small"]; !reflect.DeepEqual(got, wantSmall) {
		t.Errorf("profiles.small = %+v, want %+v", got, wantSmall)
	}
	wantLocal := Local{Ollama: "/home/alice/bin/ollama", Port: 11500, Context: 131072, KVCache: "q4_0", MemoryGiB: 24, Env: map[string]string{"OLLAMA_MODELS": "/home/alice/models"},
		LlamaServer: "/home/alice/llama/llama-server", LlamaPort: 11600, LlamaArgs: []string{"--cpu-moe"}, LlamaSlots: 1, Models: "~/gguf"}
	if !reflect.DeepEqual(c.Local, wantLocal) {
		t.Errorf("local = %+v, want %+v", c.Local, wantLocal)
	}
	if c.Usage.StatusLine {
		t.Error("usage.status_line = true, want false")
	}
	if want := (Repos{Roots: []string{"~/code", "/home/alice/src"}, Aliases: map[string]string{"web": "~/code/website"}}); !reflect.DeepEqual(c.Repos, want) {
		t.Errorf("repos = %+v, want %+v", c.Repos, want)
	}
	if want := (Worktree{Root: "/home/alice/trees", Base: "origin/main", BranchPrefix: "agent/", Copy: []string{".env.local"}, Submodules: false}); !reflect.DeepEqual(c.Worktree, want) {
		t.Errorf("worktree = %+v, want %+v", c.Worktree, want)
	}
	if want := (Tmux{Path: "/opt/homebrew/bin/tmux", Socket: "irie-alt"}); c.Tmux != want {
		t.Errorf("tmux = %+v, want %+v", c.Tmux, want)
	}
	if want := (Journal{KeepDays: 7, ToolInput: "none"}); c.Journal != want {
		t.Errorf("journal = %+v, want %+v", c.Journal, want)
	}
	if want := (Hold{Max: 2 * time.Hour}); c.Hold != want {
		t.Errorf("hold = %+v, want %+v", c.Hold, want)
	}
	if want := (Dog{Watch: false, Nudges: 5, Land: map[string]string{"web": "live", "~/code/api": "main"}}); !reflect.DeepEqual(c.Dog, want) {
		t.Errorf("dog = %+v, want %+v", c.Dog, want)
	}
	// Your own rules replace the built-in ones; an empty list has none.
	if want := (Trod{
		On: true, Start: "22:30", End: "6:45", Away: 30 * time.Minute, Nudges: 3, Retry: 5 * time.Minute, MaxPlanUse: 75.5,
		Rules: []string{"Never touch production."}, Guidelines: []string{},
	}); !reflect.DeepEqual(c.Trod, want) {
		t.Errorf("night = %+v, want %+v", c.Trod, want)
	}
	if want := (Learn{Tutor: "teach", Visual: false, Pictures: "tile", Library: "off", AgentTips: false, Links: map[string]string{"Team handbook": "https://example.com/handbook"}}); !reflect.DeepEqual(c.Learn, want) {
		t.Errorf("learn = %+v, want %+v", c.Learn, want)
	}
	// The defaults themselves are untouched.
	if d := Default(); d.Profiles["claude"].Model != "claude-opus-5-5" || len(d.Worktree.Copy) != 2 || len(d.Repos.Aliases) != 0 {
		t.Error("loading a file changed the defaults")
	}
}

func TestAnEmptyPreferencesListTellsNothing(t *testing.T) {
	c, err := Load(writeFile(t, "[spawn]\npreferences = []\n"))
	if err != nil {
		t.Fatal(err)
	}
	if c.Spawn.Preferences == nil || len(c.Spawn.Preferences) != 0 {
		t.Errorf("spawn.preferences = %#v, want an empty list", c.Spawn.Preferences)
	}
}

func TestAnEmptyCopyListCopiesNothing(t *testing.T) {
	c, err := Load(writeFile(t, "[worktree]\ncopy = []\n"))
	if err != nil {
		t.Fatal(err)
	}
	if c.Worktree.Copy == nil || len(c.Worktree.Copy) != 0 {
		t.Errorf("worktree.copy = %#v, want an empty list", c.Worktree.Copy)
	}
}

func TestPartialProfileKeepsDefaults(t *testing.T) {
	c, err := Load(writeFile(t, "[profiles.claude]\nmodel = \"claude-sonnet-5-5\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	p := c.Profiles["claude"]
	if p.Model != "claude-sonnet-5-5" || p.Effort != "max" || p.PermissionMode != "auto" || p.Command != "claude" || p.Harness != "claude-code" {
		t.Errorf("profiles.claude = %+v", p)
	}
}

func TestPartialLocalTableKeepsDefaults(t *testing.T) {
	c, err := Load(writeFile(t, `
[profiles.mine]
model = "qwen3.5:9b"
local = { runtime = "ollama" }

[profiles.local]
model = "qwen3.5:4b"
`))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := c.Profiles["mine"].Local, (&LocalModel{Runtime: "ollama", MinContext: 65536, Enforce: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("profiles.mine.local = %+v, want %+v", got, want)
	}
	// Setting the built-in local profile's model keeps it local.
	if p := c.Profiles["local"]; p.Model != "qwen3.5:4b" || p.Local == nil || p.Local.Runtime != "ollama" {
		t.Errorf("profiles.local = %+v", p)
	}
	if c.Profiles["claude"].Local != nil || c.Profiles["sonnet"].Local != nil {
		t.Error("a cloud profile became local")
	}
	// The defaults' local table is not shared with a loaded config.
	if Default().Profiles["local"].Local == c.Profiles["local"].Local {
		t.Error("loading shares the default local table")
	}
}

func TestPartialRouteTablesKeepTheirDefaults(t *testing.T) {
	c, err := Load(writeFile(t, `
[spawn]
default_profile = "claude"

[route]
min_accuracy = 0.9
profiles = ["haiku", "claude"]

[route.accuracy]
local = { small = 0.95 }

[route.cost]
sonnet = 0.3

[route.words]
small = ["chore"]
`))
	if err != nil {
		t.Fatal(err)
	}
	r := c.Route
	if c.Spawn.DefaultProfile != "claude" || r.MinAccuracy != 0.9 || !reflect.DeepEqual(r.Profiles, []string{"haiku", "claude"}) {
		t.Errorf("route = %+v, spawn = %+v", r, c.Spawn)
	}
	// One class of one profile changes; the rest keep their starting guesses.
	if r.Accuracy["local"]["small"] != 0.95 || r.Accuracy["local"]["medium"] != 0.40 || r.Accuracy["claude"]["hard"] != 0.9 {
		t.Errorf("accuracy = %v", r.Accuracy)
	}
	if r.Cost["sonnet"] != 0.3 || r.Cost["claude"] != 1 {
		t.Errorf("cost = %v", r.Cost)
	}
	if !reflect.DeepEqual(r.Words.Small, []string{"chore"}) || len(r.Words.Hard) == 0 {
		t.Errorf("words = %+v", r.Words)
	}
	if p, ok := r.Prior("haiku"); !ok || p.Cost != 0.02 || p.Accuracy["small"] != 0.92 {
		t.Errorf("prior = %+v, %v", p, ok)
	}
}

func TestUnknownKeyIsNamed(t *testing.T) {
	for _, c := range []struct{ body, key string }{
		{"[ui]\nsidebar_widht = 30\n", "ui.sidebar_widht"},
		{"[bogus]\nx = 1\n", "bogus"},
		{"[profiles.claude]\nmodle = \"x\"\n", "profiles.claude.modle"},
		{"[spawn]\nreadytimeout = \"5s\"\n", "spawn.readytimeout"},
		{"top_level = 1\n", "top_level"},
		{"[journal]\nkeepdays = 3\n", "journal.keepdays"},
		{"[hold]\nmaximum = \"1h\"\n", "hold.maximum"},
		{"[repos]\nroot = []\n", "repos.root"},
		{"[worktree]\nbranchprefix = \"x/\"\n", "worktree.branchprefix"},
		{"[local]\ncontext_length = 1\n", "local.context_length"},
		{"[usage]\nstatusline = true\n", "usage.statusline"},
		{"[profiles.local]\nlocal = { runtime = \"ollama\", min_ctx = 1 }\n", "profiles.local.local.min_ctx"},
	} {
		_, err := Load(writeFile(t, c.body))
		if err == nil {
			t.Errorf("%q: no error", c.body)
			continue
		}
		if !strings.Contains(err.Error(), c.key) {
			t.Errorf("%q: error %q does not name %q", c.body, err, c.key)
		}
	}
}

func TestInvalidValuesAreRejected(t *testing.T) {
	for _, c := range []struct{ body, mention string }{
		{"[spawn]\ndefault_profile = \"nope\"\n", "nope"},
		{"[ui]\nghostty = \"sometimes\"\n", "ghostty"},
		{"[spawn]\nteammates = \"tabs\"\n", "spawn.teammates"},
		{"[ui]\nhelper_style = \"tabs\"\n", "ui.helper_style"},
		{"[ui]\nterminal_links = \"tab\"\n", "ui.terminal_links = \"tab\": must be rolodex or browser"},
		{"[ui]\ntheme = \"\"\n", "ui.theme"},
		{"[ui]\nsidebar_width = 2\n", "sidebar_width"},
		{"[ui]\nfocus_key = \"C-] x\"\n", "focus_key"},
		{"[ui]\nmax_sub_rows = -1\n", "max_sub_rows"},
		{"[ui]\nfreeze_dog = \"1s\"\n", "ui.freeze_dog = 1s: must be 0s, for never, or at least 3s"},
		{"[ui]\nfreeze_dog = \"-10s\"\n", "ui.freeze_dog"},
		{"[spawn]\nready_timeout = \"-1s\"\n", "ready_timeout"},
		{"[spawn]\nclose_delay = \"-1s\"\n", "close_delay"},
		{"[spawn]\nfollow_up_window = \"-1m\"\n", "spawn.follow_up_window"},
		{"[spawn]\nfollow_up_delay = \"-1s\"\n", "spawn.follow_up_delay"},
		{"[profiles.claude]\nharness = \"bogus\"\n", "harness"},
		{"[tmux]\nsocket = \"a/b\"\n", "socket"},
		{"[tmux]\npath = \"tmux\"\n", "path"},
		{"[ui]\nsidebar_width = \"wide\"\n", "sidebar_width"},
		{"[journal]\nkeep_days = 0\n", "keep_days"},
		{"[context]\nkeep_days = -1\n", "context.keep_days"},
		{"[journal]\ntool_input = \"everything\"\n", "tool_input"},
		{"[hold]\nmax = \"0s\"\n", "hold.max"},
		{"[skills]\ndisabled = [\"Present\"]\n", "skills.disabled"},
		{"[skills]\ndisabled = [\"a--b\"]\n", "skills.disabled"},
		{"[repos]\nroots = [\"code\"]\n", "repos.roots"},
		{"[repos.aliases]\nweb = \"code/website\"\n", "repos.aliases.web"},
		{"[repos.aliases]\n\"we b\" = \"/home/alice/code/website\"\n", "repos.aliases"},
		{"[repos.aliases]\n\"web!\" = \"/home/alice/code/website\"\n", "repos.aliases"},
		{"[worktree]\nroot = \"trees\"\n", "worktree.root"},
		{"[worktree]\nbase = \" \"\n", "worktree.base"},
		{"[worktree]\nbase = \"-x\"\n", "worktree.base"},
		{"[worktree]\nbranch_prefix = \"a b/\"\n", "worktree.branch_prefix"},
		{"[worktree]\nbranch_prefix = \"a..b/\"\n", "worktree.branch_prefix"},
		{"[worktree]\ncopy = [\"../outside\"]\n", "worktree.copy"},
		{"[worktree]\ncopy = [\"/etc/hosts\"]\n", "worktree.copy"},
		{"[worktree]\ncopy = [\"\"]\n", "worktree.copy"},
		{"[profiles.claude]\ntask = \"type\"\n", "task"},
		{"[profiles.claude]\ntask = \"paste\"\n", "task"},
		{"[profiles.g]\nharness = \"generic\"\n", "profiles.g.command"},
		{"[profiles.g]\nharness = \"generic\"\ncommand = \"aider\"\nmodel = \"claude-opus-5-5\"\n", "profiles.g.model"},
		{"[profiles.local]\nlocal = { runtime = \"lmstudio\" }\n", "profiles.local.local.runtime"},
		{"[profiles.g]\nharness = \"generic\"\ncommand = \"aider\"\nlocal = { runtime = \"ollama\" }\n", "only the claude-code harness"},
		{"[profiles.local]\nlocal = { runtime = \"ollama\", min_context = 0 }\n", "min_context"},
		{"[profiles.local]\nlocal = { runtime = \"ollama\", min_context = 200000 }\n", "above local.context"},
		{"[profiles.claude]\ncost = \"a\\nb\"\n", "profiles.claude.cost: must be one line"},
		{"[profiles.helper]\nfolder = \"Helper\"\n", "profiles.helper.folder"},
		{"[profiles.helper]\nfolder = \"./helper\"\n", "profiles.helper.folder"},
		{"[profiles.helper]\nfolder = \"~alice/helper\"\n", "profiles.helper.folder"},
		{"[local]\nollama = \"ollama\"\n", "local.ollama"},
		{"[local]\nurl = \"127.0.0.1:11434\"\n", "local.url"},
		{"[local]\nurl = \"ftp://127.0.0.1\"\n", "local.url"},
		{"[local]\nport = 0\n", "local.port"},
		{"[local]\nport = 70000\n", "local.port"},
		{"[local]\ncontext = 100\n", "local.context"},
		{"[local]\nkv_cache = \"q2\"\n", "local.kv_cache"},
		{"[local]\nmemory_gib = -1\n", "local.memory_gib"},
		{"[local.env]\nOLLAMA_HOST = \"0.0.0.0:1\"\n", "OLLAMA_HOST"},
		{"[local]\nllama_port = 11435\n", "local.llama_port"},
		{"[local]\nllama_slots = 0\n", "local.llama_slots"},
		{"[local]\nllama_slots = 17\n", "local.llama_slots"},
		{"[local]\nllama_args = [\"-np\", \"4\"]\n", "local.llama_slots"},
		{"[local]\nllama_port = 0\n", "local.llama_port"},
		{"[local]\nllama_server = \"llama-server\"\n", "local.llama_server"},
		{"[local]\nmodels = \"gguf\"\n", "local.models"},
		{"[local]\nllama_args = [\"--port\", \"1\"]\n", "--port is " + brand.Name + "'s to set"},
		{"[local]\nllama_args = [\"-c=4096\"]\n", "-c is " + brand.Name + "'s to set"},
		{"[profiles.big]\nlocal = { runtime = \"llama-server\", min_context = 200000 }\n", "above local.context"},
		{"[profiles.auto]\nmodel = \"x\"\n", "auto is " + brand.Name + "'s router"},
		{"[route]\nprofiles = [\"nope\"]\n", "route.profiles: \"nope\" is not a profile"},
		{"[profiles.mine]\nmodel = \"x\"\n\n[route]\nprofiles = [\"mine\"]\n", "needs route.accuracy.mine"},
		{"[route]\nmin_accuracy = 0\n", "route.min_accuracy"},
		{"[route]\nmin_accuracy = 1.5\n", "route.min_accuracy"},
		{"[route]\nlocal_min_accuracy = 0\n", "route.local_min_accuracy"},
		{"[route]\nlocal_min_accuracy = 1.2\n", "route.local_min_accuracy"},
		{"[route.embed]\nurl = \"127.0.0.1:11434\"\n", "route.embed.url"},
		{"[route.embed]\nnear = 1\n", "route.embed.near"},
		{"[profiles.x]\nlocal = { runtime = \"ollama\", peer = \"Asahi\" }\n", "only a llama-server profile runs on a peer's server"},
		{"[profiles.x]\nlocal = { runtime = \"llama-server\", peer = \"a b\" }\n", "must be a peer's name"},
		{"[bench]\nruns = 0\n", "bench.runs"},
		{"[bench]\nruns = 9\n", "bench.runs"},
		{"[bench]\njudge = \"nope\"\n", "bench.judge"},
		{"[bench]\npass = 0\n", "bench.pass"},
		{"[bench]\ntimeout = \"10s\"\n", "bench.timeout"},
		{"[bench]\nrules = 0\n", "bench.rules"},
		{"[route]\nprior_weight = -1\n", "route.prior_weight"},
		{"[route]\npressure = 120\n", "route.pressure"},
		{"[route]\ndelegate_mode = \"yolo\"\n", "route.delegate_mode"},
		{"[route.accuracy]\nlocal = { tiny = 0.5 }\n", "route.accuracy.local.tiny"},
		{"[route.accuracy]\nlocal = { small = 2 }\n", "route.accuracy.local.small"},
		{"[route.cost]\nlocal = -1\n", "route.cost.local"},
		{"[dog]\nnudges = -1\n", "dog.nudges"},
		{"[dog]\nland = { irie = \"\" }\n", "dog.land.irie"},
		{"[dog]\nland = { irie = \"-x\" }\n", "dog.land.irie"},
		{"[dog]\nland = { irie = \"a..b\" }\n", "dog.land.irie"},
		{"[dog]\nland = { irie = \"live now\" }\n", "dog.land.irie"},
		{"[dog]\nland = { \" \" = \"live\" }\n", "dog.land"},
		{"[trod]\nstart = \"11pm\"\n", "trod.start"},
		{"[trod]\nend = \"24:00\"\n", "trod.end"},
		{"[trod]\nend = \"7:5\"\n", "trod.end"},
		{"[trod]\naway = \"-1m\"\n", "trod.away"},
		{"[trod]\nnudges = -1\n", "trod.nudges"},
		{"[trod]\nretry = \"0s\"\n", "trod.retry"},
		{"[trod]\nwithin = \"-1h\"\n", "trod.within"},
		{"[trod]\nmax_working = -2\n", "trod.max_working"},
		{"[trod]\nmax_plan_use = 0\n", "trod.max_plan_use"},
		{"[trod]\nmax_plan_use = 101\n", "trod.max_plan_use"},
		{"[trod]\nrules = [\"Be kind.\", \"  \"]\n", "trod.rules[1]: is empty"},
		{"[trod]\nguidelines = [\"one\\ntwo\"]\n", "trod.guidelines[0]: must be one line"},
		{"[trod]\nrules = [\"" + strings.Repeat("x", 401) + "\"]\n", "trod.rules[0]: must be at most 400"},
		{"[trod]\nrules = [" + strings.Repeat("\"x\", ", 21) + "]\n", "trod.rules: at most 20"},
		{"[spawn]\npreferences = [\"Be brief.\", \"  \"]\n", "spawn.preferences[1]: is empty"},
		{"[spawn]\npreferences = [\"one\\ntwo\"]\n", "spawn.preferences[0]: must be one line"},
		{"[spawn]\npreferences = [\"" + strings.Repeat("x", 401) + "\"]\n", "spawn.preferences[0]: must be at most 400"},
		{"[spawn]\npreferences = [" + strings.Repeat("\"x\", ", 16) + "]\n", "spawn.preferences: at most 15"},
		{"[alerts]\nbackground = \"loud\"\n", `alerts.background = "loud": must be banners, alerts or "" to leave macOS's own`},
		{"[alerts]\nprivacy = \"none\"\n", "alerts.privacy"},
		{"[learn]\ntutor = \"socratic\"\n", "learn.tutor"},
		{"[learn]\npictures = \"slides\"\n", `learn.pictures = "slides": must be agent or tile`},
		{"[learn]\nlibrary = \"notes\"\n", `learn.library = "notes": must be a folder`},
		{"[profiles.teach]\nmodel = \"opus\"\n", "profiles.teach"},
		{"[profiles.explain]\nmodel = \"opus\"\n", "profiles.explain"},
		{"[learn]\nlinks = { wiki = \"ftp://example.com\" }\n", "learn.links"},
		{"[learn]\nlinks = { \" \" = \"https://example.com\" }\n", "learn.links"},
		{"[lock]\ncheck = \"hourly\"\n", `lock.check = "hourly": must be off or daily`},
		{"[lock]\nosv = \"api.osv.dev\"\n", "lock.osv"},
	} {
		_, err := Load(writeFile(t, c.body))
		if err == nil {
			t.Errorf("%q: no error", c.body)
			continue
		}
		if !strings.Contains(err.Error(), c.mention) {
			t.Errorf("%q: error %q does not mention %q", c.body, err, c.mention)
		}
	}
}

// TestNightShiftHours: the shift that a time falls in, or the last one
// before it, overnight, by day and around the clock.
func TestNightShiftHours(t *testing.T) {
	loc := time.FixedZone("EDT", -4*3600)
	at := func(day, h, m int) time.Time { return time.Date(2026, 10, day, h, m, 0, 0, loc) }
	for _, c := range []struct {
		start, end string
		t          time.Time
		from, to   time.Time
		in         bool
	}{
		// Overnight: in it after the start and before the end, either side of midnight.
		{"23:00", "07:00", at(31, 23, 30), at(31, 23, 0), at(32, 7, 0), true},
		{"23:00", "07:00", at(31, 2, 0), at(30, 23, 0), at(31, 7, 0), true},
		{"23:00", "07:00", at(31, 23, 0), at(31, 23, 0), at(32, 7, 0), true},
		// Out of it by day, the last shift is last night's; its end is not in it.
		{"23:00", "07:00", at(31, 12, 0), at(30, 23, 0), at(31, 7, 0), false},
		{"23:00", "07:00", at(31, 7, 0), at(30, 23, 0), at(31, 7, 0), false},
		// A day shift.
		{"9:00", "17:30", at(31, 12, 0), at(31, 9, 0), at(31, 17, 30), true},
		{"9:00", "17:30", at(31, 8, 59), at(30, 9, 0), at(30, 17, 30), false},
		{"9:00", "17:30", at(31, 20, 0), at(31, 9, 0), at(31, 17, 30), false},
		// Around the clock, a day at a time from its start.
		{"23:00", "23:00", at(31, 12, 0), at(30, 23, 0), at(31, 23, 0), true},
		{"0:00", "00:00", at(31, 0, 0), at(31, 0, 0), at(32, 0, 0), true},
	} {
		n := Trod{Start: c.start, End: c.end}
		from, to, in := n.Shift(c.t)
		if !from.Equal(c.from) || !to.Equal(c.to) || in != c.in {
			t.Errorf("%s–%s at %s: %s–%s %v, want %s–%s %v", c.start, c.end, c.t.Format("Jan 2 15:04"),
				from.Format("Jan 2 15:04"), to.Format("Jan 2 15:04"), in, c.from.Format("Jan 2 15:04"), c.to.Format("Jan 2 15:04"), c.in)
		}
	}
	// A change of clocks keeps the shift's hours: the night of 1 November
	// 2026, when New York's clocks go back, is nine hours long.
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip(err)
	}
	from, to, in := Trod{Start: "23:00", End: "07:00"}.Shift(time.Date(2026, 11, 1, 3, 0, 0, 0, ny))
	if !in || from.Hour() != 23 || to.Hour() != 7 || to.Sub(from) != 9*time.Hour {
		t.Errorf("across the change of clocks: %s–%s %v", from, to, in)
	}
}

// TestThemesAreNamed: a theme the sidebar does not have is refused with the
// names of those it has, and each of those loads.
func TestThemesAreNamed(t *testing.T) {
	_, err := Load(writeFile(t, "[ui]\ntheme = \"solarized\"\n"))
	if err == nil || !strings.Contains(err.Error(), `ui.theme = "solarized": must be one of rosewater, terracotta, lilac, evergreen`) {
		t.Errorf("error = %v", err)
	}
	for _, name := range Themes {
		c, err := Load(writeFile(t, "[ui]\ntheme = \""+name+"\"\n"))
		if err != nil || c.UI.Theme != name {
			t.Errorf("theme %s: %v, got %q", name, err, c.UI.Theme)
		}
	}
}

func TestPrintRoundTrips(t *testing.T) {
	var buf bytes.Buffer
	if err := Default().Write(&buf); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`model = "claude-opus-5-5"`, `ready_timeout = "30s"`, `socket = "` + brand.Slug + `"`, `keep_days = 30`, `tool_input = "summary"`, `branch_prefix = "` + brand.Slug + `/"`, `submodules = true`, `runtime = "ollama"`, `kv_cache = "q8_0"`, `status_line = true`, `theme = "rosewater"`} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("printed config lacks %s:\n%s", want, buf.String())
		}
	}
	c, err := Load(writeFile(t, buf.String()))
	if err != nil {
		t.Fatalf("printed config does not load: %v\n%s", err, buf.String())
	}
	if !reflect.DeepEqual(c, Default()) {
		t.Errorf("round trip = %+v, want defaults", c)
	}
}

func TestFreezeDogIsADurationAndZeroIsNever(t *testing.T) {
	for body, want := range map[string]time.Duration{
		"":                            10 * time.Second,
		"[ui]\nfreeze_dog = \"0s\"\n": 0,
		"[ui]\nfreeze_dog = \"3s\"\n": 3 * time.Second,
		"[ui]\nfreeze_dog = \"1m\"\n": time.Minute,
	} {
		c, err := Load(writeFile(t, body))
		if err != nil {
			t.Errorf("%q: %v", body, err)
			continue
		}
		if c.UI.FreezeDog != want {
			t.Errorf("%q: freeze_dog = %v, want %v", body, c.UI.FreezeDog, want)
		}
	}
	if got := Tree(Default())["ui"].(map[string]any)["freeze_dog"]; got != "10s" {
		t.Errorf("the config op shows freeze_dog as %v, want 10s", got)
	}
}

func TestSkillsAreOnUntilTurnedOff(t *testing.T) {
	d := Default()
	if !d.Skills.Enabled || len(d.Skills.Disabled) != 0 {
		t.Errorf("default skills = %+v, want on with none left out", d.Skills)
	}
	for name, p := range d.Profiles {
		if !p.TakesSkills() {
			t.Errorf("profiles.%s takes no skills by default", name)
		}
	}
	c, err := Load(writeFile(t, `
[skills]
disabled = ["present"]

[profiles.local]
skills = false

[profiles.mine]
command = "claude"
`))
	if err != nil {
		t.Fatal(err)
	}
	if !c.Skills.Enabled || !reflect.DeepEqual(c.Skills.Disabled, []string{"present"}) {
		t.Errorf("skills = %+v", c.Skills)
	}
	if c.Profiles["local"].TakesSkills() {
		t.Error("profiles.local takes skills after skills = false")
	}
	if c.Profiles["local"].Local == nil {
		t.Error("profiles.local lost its local table")
	}
	if !c.Profiles["mine"].TakesSkills() || !c.Profiles["claude"].TakesSkills() {
		t.Error("a profile that says nothing about skills takes none")
	}
	off, err := Load(writeFile(t, "[skills]\nenabled = false\n"))
	if err != nil {
		t.Fatal(err)
	}
	if off.Skills.Enabled || off.Skills.Disabled == nil {
		t.Errorf("skills = %+v, want off with an empty list", off.Skills)
	}
}

func TestVPNSection(t *testing.T) {
	// Off in Irie; on in a copy whose brand names its VPNs.
	if v := Default().VPN; v.On != (brand.VPNs != "") || v.Mullvad != "" {
		t.Errorf("default vpn = %+v", v)
	}
	c, err := Load(writeFile(t, "[vpn]\non = true\nmullvad = \"/usr/local/bin/mullvad\"\n"))
	if err != nil || !c.VPN.On || c.VPN.Mullvad != "/usr/local/bin/mullvad" {
		t.Errorf("vpn = %+v, %v", c.VPN, err)
	}
	if _, err := Load(writeFile(t, "[vpn]\nmullvad = \"mullvad\"\n")); err == nil || !strings.Contains(err.Error(), "vpn.mullvad") {
		t.Errorf("a bare name: %v", err)
	}
	// Any VPN, chosen by vpn.provider (DESIGN §4.18).
	if v := Default().VPN; v.Provider != VPNOffered()[0] || v.Server != brand.VPNServer {
		t.Errorf("default vpn = %+v, want the first VPN offered and the brand's server", v)
	}
	custom := "[vpn]\non = true\nprovider = \"command\"\nserver = \"vpn.example.com\"\nstatus = [\"/usr/local/bin/myvpn\", \"status\"]\nconnect = [\"myvpn\", \"up\"]\nconnected = \"(?m)^State: Connected$\"\n"
	c, err = Load(writeFile(t, custom))
	switch {
	case !slices.Contains(VPNOffered(), "command"):
		if err == nil || !strings.Contains(err.Error(), "this copy of") {
			t.Errorf("a VPN this copy doesn't offer: %v", err)
		}
	case err != nil || c.VPN.Provider != "command" || c.VPN.Status[1] != "status" || c.VPN.Connect[0] != "myvpn" || c.VPN.Connected != "(?m)^State: Connected$" || c.VPN.Server != "vpn.example.com":
		t.Errorf("command vpn = %+v, %v", c.VPN, err)
	}
	// A file that turned the privacy plugin off kept its VPN off; it still
	// does, unless it says the VPN plugin's own.
	for file, want := range map[string]bool{
		"[vpn]\non = true\n\n[plugins]\nprivacy = false\n":             false,
		"[vpn]\non = true\n\n[plugins]\nprivacy = false\nvpn = true\n": true,
		"[vpn]\non = true\n\n[plugins]\nprivacy = true\n":              true,
	} {
		if c, err := Load(writeFile(t, file)); err != nil || c.Plugins.VPN != want {
			t.Errorf("%q: plugins.vpn = %v, %v; want %v", file, c.Plugins.VPN, err, want)
		}
	}
	for file, want := range map[string]string{
		"[vpn]\nprovider = \"openvpn9\"\n": "vpn.provider",
		"[vpn]\ncli = \"warp-cli\"\n":      "vpn.cli",
		"[vpn]\nconnected = \"(\"\n":       "vpn.connected",
		"[vpn]\nstatus = [\"--json\"]\n":   "vpn.status",
		"[vpn]\nserver = \"a\\nb\"\n":      "vpn.server",
	} {
		if _, err := Load(writeFile(t, file)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %s", file, err, want)
		}
	}
}

// TestTheVPNsACopyOffers: a copy's brand names its VPNs, the first the
// default, each once; none names them all.
func TestTheVPNsACopyOffers(t *testing.T) {
	for list, want := range map[string][]string{
		"":                       VPNKinds,
		"cisco":                  {"cisco"},
		" cisco, command ,cisco": {"cisco", "command"},
	} {
		if got := offeredVPNs(list); !slices.Equal(got, want) {
			t.Errorf("offeredVPNs(%q) = %v, want %v", list, got, want)
		}
	}
}

func TestLidSection(t *testing.T) {
	if l := Default().Lid; l != (Lid{Awake: LidWork, Grace: 2 * time.Minute, Battery: 10}) {
		t.Errorf("default lid = %+v, want awake while sessions work, 2m grace, down to 10%%", l)
	}
	c, err := Load(writeFile(t, "[lid]\nawake = \"always\"\n"))
	if err != nil || c.Lid != (Lid{Awake: LidAlways, Grace: 2 * time.Minute, Battery: 10}) {
		t.Errorf("lid = %+v, %v: one key keeps the others' defaults", c.Lid, err)
	}
	for _, c := range []struct{ body, mention string }{
		{"[lid]\nawake = \"sometimes\"\n", "lid.awake = \"sometimes\": must be work, always or off"},
		{"[lid]\ngrace = \"-1m\"\n", "lid.grace"},
		{"[lid]\nbattery = 101\n", "lid.battery"},
		{"[lid]\nbattery = -1\n", "lid.battery"},
	} {
		if _, err := Load(writeFile(t, c.body)); err == nil || !strings.Contains(err.Error(), c.mention) {
			t.Errorf("%q: %v, want an error that mentions %q", c.body, err, c.mention)
		}
	}
}

func TestArchMikaelFromTheFile(t *testing.T) {
	c, err := Load(writeFile(t, "[arch.mikael]\ndoor = false\ngood = [\"Give credit where it is due.\", \"Be honest with clients.\"]\n"))
	if err != nil {
		t.Fatal(err)
	}
	if want := (Mikael{On: true, Door: false, Good: []string{"Give credit where it is due.", "Be honest with clients."}}); !reflect.DeepEqual(c.Arch.Mikael, want) {
		t.Errorf("arch.mikael = %+v, want %+v", c.Arch.Mikael, want)
	}
	c, err = Load(writeFile(t, "[arch.mikael]\non = false\n"))
	if err != nil || c.Arch.Mikael.On || !c.Arch.Mikael.Door || c.Arch.Mikael.Good == nil {
		t.Errorf("arch.mikael = %+v, %v; want off, the rest kept", c.Arch.Mikael, err)
	}
	if _, err := Load(writeFile(t, "[arch.uriel]\non = true\n")); err == nil || !strings.Contains(err.Error(), "arch.uriel") {
		t.Errorf("an arch agent Irie lacks: %v", err)
	}
}

func TestArchValidation(t *testing.T) {
	for body, want := range map[string]string{
		"[arch.mikael]\ngood = [\"\"]\n":                                                     "arch.mikael.good[0]: is empty",
		"[arch.mikael]\ngood = [\"one\\ntwo\"]\n":                                            "arch.mikael.good[0]: must be one line",
		"[arch.mikael]\ngood = [\"" + strings.Repeat("g", 401) + "\"]\n":                     "at most 400 characters",
		"[arch.mikael]\ngood = [" + strings.Repeat("\"g\", ", 21) + "]\n":                    "arch.mikael.good: at most 20",
		"[profiles.helper]\narch = \"nobody\"\n":                                             `profiles.helper.arch = "nobody": the arch agents a session can run as are mikael`,
		"[profiles.helper]\nharness = \"generic\"\ncommand = \"aider\"\narch = \"mikael\"\n": "profiles.helper.arch: only the claude-code harness",
		"[profiles.helper]\narch = \"mikael\"\nargs = [\"--agent\", \"x\"]\n":                "profiles.helper.args: a profile that runs as an arch agent",
	} {
		if _, err := Load(writeFile(t, body)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: err = %v, want %q", body, err, want)
		}
	}
	c, err := Load(writeFile(t, "[profiles.mikael-sonnet]\nmodel = \"claude-sonnet-5-5\"\narch = \"mikael\"\n"))
	if err != nil || c.Profiles["mikael-sonnet"].Arch != "mikael" {
		t.Errorf("a profile of the user's own that runs as "+brand.Mikael+": %+v, %v", c.Profiles["mikael-sonnet"], err)
	}
}

// TestASkillProfile: a profile may start its sessions on one of Irie's
// skills, as +chaos does, if it is a Claude Code profile that takes them.
// Whether the skill is there and on, the spawn says.
func TestASkillProfile(t *testing.T) {
	for body, want := range map[string]string{
		"[profiles.helper]\nskill = \"Chaos Monkey\"\n":                                      `profiles.helper.skill = "Chaos Monkey": not a skill's name`,
		"[profiles.helper]\nharness = \"generic\"\ncommand = \"aider\"\nskill = \"chaos\"\n": "profiles.helper.skill: only the claude-code harness",
		"[profiles.helper]\nskill = \"chaos\"\nskills = false\n":                             "profiles.helper.skill: a profile that starts on a skill takes " + brand.Name + "'s skills",
	} {
		if _, err := Load(writeFile(t, body)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: err = %v, want %q", body, err, want)
		}
	}
	c, err := Load(writeFile(t, "[profiles.chaos-sonnet]\nmodel = \"claude-sonnet-5-5\"\neffort = \"medium\"\nskill = \"chaos\"\n"))
	if p := c.Profiles["chaos-sonnet"]; err != nil || p.Skill != "chaos" || p.Model != "claude-sonnet-5-5" || p.Harness != "claude-code" {
		t.Errorf("a chaos monkey of the user's own on Sonnet: %+v, %v", p, err)
	}
	if c, err := Load(writeFile(t, "[profiles.chaos]\nskill = \"\"\n")); err != nil || c.Profiles["chaos"].Skill != "" || c.Profiles["chaos"].Model != "claude-opus-5-5" {
		t.Errorf("+chaos with its skill taken off: %+v, %v", c.Profiles["chaos"], err)
	}
}

func TestArchGabrielFromTheFile(t *testing.T) {
	c, err := Load(writeFile(t, "[arch.gabriel]\noutside = false\naway = \"2m\"\nspare = [\"Xcode\"]\nalways = true\n"))
	if err != nil {
		t.Fatal(err)
	}
	if want := (Gabriel{On: true, Outside: false, Away: 2 * time.Minute, Word: 10 * time.Minute, Heavy: 50, Spare: []string{"Xcode"}, Boost: time.Hour, Always: true, Guard: true, Tune: true}); !reflect.DeepEqual(c.Arch.Gabriel, want) {
		t.Errorf("arch.gabriel = %+v, want %+v", c.Arch.Gabriel, want)
	}
	for body, want := range map[string]string{
		"[arch.gabriel]\nheavy = 0\n":       "arch.gabriel.heavy = 0",
		"[arch.gabriel]\naway = \"-1m\"\n":  "must not be negative",
		"[arch.gabriel]\nspare = [\"\"]\n":  "arch.gabriel.spare[0]: is empty",
		"[arch.gabriel]\nboost = \"13h\"\n": "arch.gabriel.boost = 13h0m0s: must be from 1m to 12h0m0s",
		"[arch.gabriel]\nboost = \"10s\"\n": "arch.gabriel.boost = 10s",
	} {
		if _, err := Load(writeFile(t, body)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: err = %v, want %q", body, err, want)
		}
	}
}

func TestArchRaguelFromTheFile(t *testing.T) {
	c, err := Load(writeFile(t, "[arch.raguel]\nevery = \"168h\"\nplans = 3\nfolder = \"~/Notes/Council\"\nlocal = true\n"))
	if err != nil {
		t.Fatal(err)
	}
	if want := (Raguel{On: true, Every: 168 * time.Hour, Plans: 3, Folder: "~/Notes/Council", Local: true}); c.Arch.Raguel != want {
		t.Errorf("arch.raguel = %+v, want %+v", c.Arch.Raguel, want)
	}
	// +raguel runs as him, on Opus at high effort.
	if p := c.Profiles["raguel"]; p.Arch != "raguel" || p.Model != "claude-opus-5-5" || p.Effort != "high" || p.PermissionMode != "auto" || p.Harness != "claude-code" {
		t.Errorf("+raguel = %+v", p)
	}
	if _, err := Load(writeFile(t, "[arch.raguel]\nfolder = \"/home/alice/Council\"\nplans = 10\n")); err != nil {
		t.Errorf("an absolute folder and 10 plans: %v", err)
	}
	for body, want := range map[string]string{
		"[arch.raguel]\nplans = 0\n":             "arch.raguel.plans = 0: must be from 1 to 10",
		"[arch.raguel]\nplans = 11\n":            "arch.raguel.plans = 11",
		"[arch.raguel]\nevery = \"-1h\"\n":       "arch.raguel.every = -1h0m0s: must not be negative",
		"[arch.raguel]\nfolder = \"Council\"\n":  `arch.raguel.folder = "Council": must be an absolute path`,
		"[arch.raguel]\nfolder = \"~alice/x\"\n": `arch.raguel.folder = "~alice/x"`,
	} {
		if _, err := Load(writeFile(t, body)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: err = %v, want %q", body, err, want)
		}
	}
}

// TestSDKKeepsTheProfilesOtherDefaults is a machine whose sessions run on
// the Agent SDK (DESIGN §3.5): one key per profile, the rest as before.
func TestSDKKeepsTheProfilesOtherDefaults(t *testing.T) {
	c, err := Load(writeFile(t, "[profiles.claude]\nsdk = true\n"))
	if err != nil {
		t.Fatal(err)
	}
	got, want := c.Profiles["claude"], Default().Profiles["claude"]
	want.SDK = true
	if !reflect.DeepEqual(got, want) {
		t.Errorf("profiles.claude = %+v, want %+v", got, want)
	}
	if c.Profiles["sonnet"].SDK {
		t.Error("sdk reached a profile the file did not name")
	}
	_, err = Load(writeFile(t, "[profiles.g]\nharness = \"generic\"\ncommand = \"aider\"\nsdk = true\n"))
	if err == nil || !strings.Contains(err.Error(), "profiles.g.sdk: only the claude-code harness") {
		t.Errorf("sdk on a generic profile: %v", err)
	}
}

// TestPluginsOfYourOwnHaveSwitches: plugins.manifests holds the switches
// of the plugins from manifests in the plugins folder, each on until set
// off (docs/proposals/plugin-panes.md).
func TestPluginsOfYourOwnHaveSwitches(t *testing.T) {
	c, err := Parse([]byte("[plugins.manifests]\ninvoices = false\nledger = true\n"), "config.toml")
	if err != nil {
		t.Fatal(err)
	}
	if c.Plugins.ManifestOn("invoices") || !c.Plugins.ManifestOn("ledger") || !c.Plugins.ManifestOn("shop") || !c.Plugins.Privacy {
		t.Errorf("plugins = %+v", c.Plugins)
	}
	if d := Default(); d.Plugins.Manifests == nil || len(d.Plugins.Manifests) != 0 {
		t.Errorf("default = %+v", d.Plugins)
	}
	if v, err := ParseValue("plugins.manifests.invoices", []byte("true")); err != nil || v != true {
		t.Errorf("ParseValue = %v, %v", v, err)
	}
	if _, err := Parse([]byte("[plugins.manifests]\n\"Bad Name\" = false\n"), "config.toml"); err == nil || !strings.Contains(err.Error(), "not a manifest's name") {
		t.Errorf("a bad name: %v", err)
	}
	out, err := Apply([]byte("[plugins]\nprivacy = true\n"), []Edit{{Key: "plugins.manifests.invoices", Value: false}})
	if err != nil {
		t.Fatal(err)
	}
	if c, err := Parse(out, "config.toml"); err != nil || c.Plugins.ManifestOn("invoices") {
		t.Errorf("after the edit: %v\n%s", err, out)
	}
}

// TestFallbackModel is a profile that switches its sessions to another
// model at their own model's usage limit (DESIGN §6.4), by typing /model.
func TestFallbackModel(t *testing.T) {
	c, err := Load(writeFile(t, "[profiles.fable]\nmodel = \"claude-fable-5-1\"\nfallback_model = \"claude-opus-5-5\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Profiles["fable"].FallbackModel; got != "claude-opus-5-5" {
		t.Errorf("fallback_model = %q", got)
	}
	if c.Profiles["claude"].FallbackModel != "" {
		t.Error("a profile the file did not name has a fallback")
	}
	for body, want := range map[string]string{
		"[profiles.f]\nmodel = \"claude-fable-5-1\"\nfallback_model = \"claude-fable-5-1\"\n":                                  "is the profile's own model",
		"[profiles.f]\nmodel = \"claude-fable-5-1\"\nfallback_model = \"claude opus\"\n":                                       "must be one model name",
		"[profiles.f]\nmodel = \"claude-fable-5-1\"\nfallback_model = \"opus\"\nargs = [\"--disable-slash-commands\"]\n":       "--disable-slash-commands in args turns off",
		"[profiles.f]\nharness = \"generic\"\ncommand = \"aider\"\nfallback_model = \"opus\"\n":                                "only a Claude Code profile",
		"[profiles.f]\nmodel = \"claude-fable-5-1\"\nfallback_model = \"opus\"\nsdk = true\n":                                  "only a Claude Code profile",
		"[profiles.f]\nmodel = \"dory-4b\"\nfallback_model = \"opus\"\nlocal = { runtime = \"ollama\", min_context = 8192 }\n": "only a Claude Code profile",
	} {
		if _, err := Load(writeFile(t, body)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: err = %v, want %q", body, err, want)
		}
	}
}

// TestRemoteLink: remote.link is a page the phone app's home screen links
// to, which must be an http or https address.
func TestRemoteLink(t *testing.T) {
	c, err := Load(writeFile(t, "[remote]\nlink = \"https://example.com/links/\"\nlink_label = \"Alice's links\"\n"))
	if err != nil || c.Remote.Link != "https://example.com/links/" || c.Remote.LinkLabel != "Alice's links" {
		t.Fatalf("remote.link = %q, %q, %v", c.Remote.Link, c.Remote.LinkLabel, err)
	}
	for body, want := range map[string]string{
		"[remote]\nlink = \"javascript:alert(1)\"\n":                          "must be an http or https address",
		"[remote]\nlink = \"example.com/links/\"\n":                           "must be an http or https address",
		"[remote]\nlink = \"https:///links/\"\n":                              "must be an http or https address",
		"[remote]\nlink = \"https://example.com/\"\nlink_label = \"a\\nb\"\n": "must be one line of at most 20 characters",
		"[remote]\nlink_label = \"Alice's links and more\"\n":                 "must be one line of at most 20 characters",
	} {
		if _, err := Load(writeFile(t, body)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: err = %v, want %q", body, err, want)
		}
	}
}

// TestRemotePanes: remote.panes names the panes phones reach, each at a
// port of its own that isn't the phone app's or another pane's.
func TestRemotePanes(t *testing.T) {
	c, err := Load(writeFile(t, "[remote.panes]\n\"invoices.invoices\" = 7390\n\"shop-front.till\" = 7391\n"))
	if err != nil || !reflect.DeepEqual(c.Remote.Panes, map[string]int{"invoices.invoices": 7390, "shop-front.till": 7391}) {
		t.Fatalf("remote.panes = %v, %v", c.Remote.Panes, err)
	}
	// The phone app has one port: the one below it, its setup page's
	// until December 2026, is free for a pane.
	if c, err := Load(writeFile(t, "[remote.panes]\n\"invoices.invoices\" = 7386\n")); err != nil || c.Remote.Panes["invoices.invoices"] != 7386 {
		t.Errorf("a pane on the port below the app's: %v, %v", c.Remote.Panes, err)
	}
	for body, want := range map[string]string{
		"[remote.panes]\ninvoices = 7390\n":                                     `"invoices" isn't a pane's id`,
		"[remote.panes]\n\"Invoices.invoices\" = 7390\n":                        `"Invoices.invoices" isn't a pane's id`,
		"[remote.panes]\n\"invoices.invoices\" = 80\n":                          `remote.panes."invoices.invoices" = 80: must be a port from 1024`,
		"[remote.panes]\n\"invoices.invoices\" = 7387\n":                        "the phone app has that port",
		"[remote]\nport = 7500\n[remote.panes]\n\"invoices.invoices\" = 7500\n": "the phone app has that port",
		"[remote.panes]\n\"a.a\" = 7390\n\"b.b\" = 7390\n":                      `remote.panes."b.b" = 7390: a.a has that port too`,
	} {
		if _, err := Load(writeFile(t, body)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: err = %v, want %q", body, err, want)
		}
	}
}

// The obsidian plugin is on, with no vault until one is chosen, and keeps
// the notepad in it as Irie Notes.md once there is one; obsidian.note must
// be a Markdown note's path inside the vault.
func TestObsidianSection(t *testing.T) {
	d := Default()
	if !d.Plugins.Obsidian || d.Obsidian.Vault != "" || !d.Obsidian.Notes || d.Obsidian.Note != brand.Name+" Notes.md" || d.ObsidianOn() != ObsidianBuilt {
		t.Errorf("default = %+v, plugin %v", d.Obsidian, d.Plugins.Obsidian)
	}
	c, err := Parse([]byte("[obsidian]\nvault = \"~/Notes\"\nnotes = false\nnote = \"Inbox/To do.md\"\n"), "config.toml")
	if err != nil {
		t.Fatal(err)
	}
	if c.Obsidian != (Obsidian{Vault: "~/Notes", Notes: false, Note: "Inbox/To do.md"}) {
		t.Errorf("from the file: %+v", c.Obsidian)
	}
	if v, err := ParseValue("obsidian.vault", []byte(`"/home/alice/Notes"`)); err != nil || v != "/home/alice/Notes" {
		t.Errorf("ParseValue = %v, %v", v, err)
	}
	for _, body := range []string{
		"[obsidian]\nvault = \"Notes\"\n",
		"[obsidian]\nnote = \"\"\n",
		"[obsidian]\nnote = \"/home/alice/Notes/x.md\"\n",
		"[obsidian]\nnote = \"../x.md\"\n",
		"[obsidian]\nnote = \"a/../../x.md\"\n",
		"[obsidian]\nnote = \".obsidian/x.md\"\n",
		"[obsidian]\nnote = \"Notes.txt\"\n",
		"[obsidian]\nnote = \"a//b.md\"\n",
	} {
		if _, err := Parse([]byte(body), "config.toml"); err == nil || !strings.Contains(err.Error(), "obsidian.") {
			t.Errorf("%q: %v", body, err)
		}
	}
	for _, ok := range []string{"Irie Notes.md", "Inbox/To do.md", "notes.MD", "Ünïcode/ノート.md"} {
		if !NoteInVault(ok) {
			t.Errorf("NoteInVault(%q) = false", ok)
		}
	}
}

func TestAlertsSection(t *testing.T) {
	if c := Default(); c.Alerts != (Alerts{}) {
		t.Errorf("default alerts = %+v: macOS's own, until the person chooses", c.Alerts)
	}
	c, err := Load(writeFile(t, "[alerts]\nbackground = \"banners\"\nprivacy = \"alerts\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	if c.Alerts != (Alerts{Background: AlertsBanners, Privacy: AlertsAlerts}) {
		t.Errorf("alerts = %+v", c.Alerts)
	}
}
