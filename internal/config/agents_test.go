package config

import (
	"slices"
	"strings"
	"testing"

	"github.com/irie-people/irie/internal/brand"
)

func TestAgents(t *testing.T) {
	c, err := Parse([]byte(`[agents.wren]
home = "~/Documents/Agents/Wren"
night = ["~/Documents/Agents/night/bin/night", "run", "--agent", "wren"]
night_order = 1
allow = ["Bash(irie ctl list:*)"]

[profiles.wren-local]
harness = "claude-code"
agent = "wren"

[arch.mikael]
night_order = 4

[arch.gabriel]
night_order = 5
`), "config.toml")
	if err != nil {
		t.Fatal(err)
	}
	a := c.Agents["wren"]
	if a.Home != "~/Documents/Agents/Wren" || len(a.Night) != 4 || a.Night[3] != "wren" || a.NightOrder != 1 || !slices.Equal(a.Allow, []string{"Bash(irie ctl list:*)"}) {
		t.Errorf("agent: %+v", a)
	}
	if c.Arch.NightOrder("mikael") != 4 || c.Arch.NightOrder("gabriel") != 5 || c.Arch.NightOrder("raphael") != 0 || c.Arch.NightOrder("wren") != 0 {
		t.Errorf("the arch agents' night_order: %+v", c.Arch)
	}
	if c.Profiles["wren-local"].Agent != "wren" {
		t.Errorf("profile: %+v", c.Profiles["wren-local"])
	}
	// The defaults name none, and a config without any prints none.
	if len(Default().Agents) != 0 {
		t.Errorf("default agents: %v", Default().Agents)
	}
	var b strings.Builder
	if err := Default().Write(&b); err != nil || strings.Contains(b.String(), "[agents") {
		t.Errorf("printed agents: %v", err)
	}
}

func TestAgentsRefused(t *testing.T) {
	for body, want := range map[string]string{
		"[agents.Wren]\nhome = \"~/A\"\n":                   "a named agent's name is lower case",
		"[agents.teach]\nhome = \"~/A\"\n":                  "+teach is a word of " + brand.Name + "'s own",
		"[agents.claude]\nhome = \"~/A\"\n":                 "is one of " + brand.Name + "'s own profiles",
		"[agents.wren]\n":                                   `agents.wren.home = "": must be a /… or ~/… path`,
		"[agents.wren]\nhome = \"Agents/Wren\"\n":           "must be a /… or ~/… path",
		"[agents.wren]\nhome = \"~/A\"\nnight = [\" \"]\n":  "its first word is the program to run",
		"[agents.wren]\nhome = \"~/A\"\nallow = [\"\"]\n":   "each rule is one line",
		"[agents.wren]\nhome = \"~/A\"\nnight_order = -1\n": "agents.wren.night_order = -1: must be 1 or more",
		"[arch.raguel]\nnight_order = -2\n":                 "arch.raguel.night_order = -2: must be 1 or more",
		"[agents.wren]\nhome = \"~/A\"\nkeep = \"auto\"\n":  "unknown key",
		"[profiles.x]\nagent = \"wren\"\n":                  `profiles.x.agent = "wren": is not one of agents`,
		"[agents.wren]\nhome = \"~/A\"\n[profiles.x]\nagent = \"wren\"\nharness = \"generic\"\ncommand = \"sh\"\n": "only the claude-code harness runs as a named agent",
		"[agents.wren]\nhome = \"~/A\"\n[profiles.x]\nagent = \"wren\"\narch = \"mikael\"\n":                       "runs as an arch agent and a named agent at once",
		"[agents.wren]\nhome = \"~/A\"\n[profiles.x]\nagent = \"wren\"\nargs = [\"--agents={}\"]\n":                "passes no --agent or --agents of its own",
	} {
		_, err := Parse([]byte(body), "config.toml")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", body, err, want)
		}
	}
}

// An arch agent may also be a named agent with a night of its own (the
// owner, 2026-12-11: sleep-train the arch agents with LoRA). Mikael and
// Raguel are profiles of Irie's own too, the arch session's: a named agent
// of that name is not given another, and the arch agent's built-in sleep is
// the core's. Gabriel and Raffi are no profiles, so one is given them.
func TestArchAgentAsNamedAgent(t *testing.T) {
	c, err := Parse([]byte(`[agents.mikael]
home = "~/Documents/Agents/Mikael"
night = ["~/Documents/Agents/night/bin/night", "run", "--agent", "mikael"]

[agents.raphael]
home = "~/Documents/Agents/Raphael"
night = ["~/Documents/Agents/night/bin/night", "run", "--agent", "raphael"]
`), "config.toml")
	if err != nil {
		t.Fatalf("an arch agent as a named agent was refused: %v", err)
	}
	full := c.WithAgents(map[string]string{"mikael": "claude", "raphael": "claude"})
	// Mikael keeps Irie's own +mikael, the arch agent's; he is not given
	// another over it.
	if full.Profiles["mikael"].Arch != "mikael" {
		t.Errorf("+mikael is no longer the arch agent's: %+v", full.Profiles["mikael"])
	}
	// Raffi is no profile of Irie's, so the named agent is given one.
	if full.Profiles["raphael"].Agent != "raphael" {
		t.Errorf("+raphael: %+v", full.Profiles["raphael"])
	}
}

func TestAgentProfile(t *testing.T) {
	c, err := Parse([]byte(`[agents.wren]
home = "~/Documents/Agents/Wren"

[agents.robin]
home = "/srv/agents/robin"

[agents.kept]
home = "~/K"

[profiles.kept]
harness = "claude-code"
model = "claude-sonnet-5-5"

[profiles.plain]
harness = "generic"
command = "sh"
`), "config.toml")
	if err != nil {
		t.Fatal(err)
	}
	p, err := c.AgentProfile("wren", "")
	if err != nil {
		t.Fatal(err)
	}
	claude := c.Profiles["claude"]
	if p.Agent != "wren" || p.Folder != "~/Documents/Agents/Wren" || p.Model != claude.Model || p.Harness != "claude-code" {
		t.Errorf("wren's profile: %+v", p)
	}
	// Its args and env are its own, not the director's.
	p.Env["X"] = "1"
	if _, ok := c.Profiles["claude"].Env["X"]; ok {
		t.Error("the director's env changed")
	}
	for _, tc := range []struct{ name, director, want string }{
		{"nobody", "", "no agents.nobody"},
		{"kept", "", "profiles.kept is the config's own"},
		{"robin", "missing", "its director, missing, is no profile"},
		{"robin", "plain", "its director, plain, does not run Claude Code"},
		{"robin", "raguel", "its director, raguel, runs as another agent"},
	} {
		if _, err := c.AgentProfile(tc.name, tc.director); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s on %q: %v, want %q", tc.name, tc.director, err, tc.want)
		}
	}
	full := c.WithAgents(map[string]string{"wren": "", "robin": "missing", "kept": ""})
	if full.Profiles["wren"].Agent != "wren" {
		t.Errorf("no wren: %+v", full.Profiles["wren"])
	}
	if _, ok := full.Profiles["robin"]; ok {
		t.Error("robin got a profile with no director")
	}
	if full.Profiles["kept"].Model != "claude-sonnet-5-5" || full.Profiles["kept"].Agent != "" {
		t.Errorf("the config's own profile changed: %+v", full.Profiles["kept"])
	}
	if _, ok := c.Profiles["wren"]; ok {
		t.Error("WithAgents changed the config it was given")
	}
	if same := c.WithAgents(nil); len(same.Profiles) != len(c.Profiles) {
		t.Error("no directors, yet profiles")
	}
}

// A named agent's profile is made of its director's at run time (§4.25),
// so the file holds no [profiles.NAME] for it. spawn.default_profile may
// still name the agent: the picker offers it, and a task started with no
// +profile runs as it. A name that is neither a profile nor a named agent
// is still refused.
func TestDefaultProfileCanNameAnAgent(t *testing.T) {
	c, err := Parse([]byte(`[agents.wren]
home = "~/Documents/Agents/Wren"

[spawn]
default_profile = "wren"
`), "config.toml")
	if err != nil {
		t.Fatalf("a named agent as the default profile was refused: %v", err)
	}
	if c.Spawn.DefaultProfile != "wren" {
		t.Errorf("default_profile = %q", c.Spawn.DefaultProfile)
	}
	if _, err := Parse([]byte("[spawn]\ndefault_profile = \"nobody\"\n"), "config.toml"); err == nil || !strings.Contains(err.Error(), "no such profile or named agent") {
		t.Errorf("nobody: %v, want a refusal naming profile or named agent", err)
	}
}
