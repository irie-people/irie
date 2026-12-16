package claude

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/irie-people/irie/internal/harness"
)

// wren is one of the user's named agents (DESIGN §4.25), as the core gives
// it.
var wren = harness.NamedAgent{Name: "wren", Description: "Wren builds games.", Prompt: "You are Wren.", Color: "orange", Model: "opus"}

// withWren is withMikael's spawn with wren too: on call, or the agent the
// session runs as.
func withWren(as bool) harness.Spawn {
	s := withMikael()
	s.Named = []harness.NamedAgent{wren}
	if as {
		s.Arch.NamedAs = "wren"
	}
	return s
}

// agentsOf is what --agents gives in argv, by name.
func agentsOf(t *testing.T, argv []string) map[string]map[string]any {
	t.Helper()
	i := slices.Index(argv, "--agents")
	if i < 0 {
		t.Fatalf("no --agents in %q", argv)
	}
	var defs map[string]map[string]any
	if err := json.Unmarshal([]byte(argv[i+1]), &defs); err != nil {
		t.Fatal(err)
	}
	return defs
}

func TestNamedAgentOnCall(t *testing.T) {
	argv, _, files := launchSpawn(t, defaultProfile(), withWren(false))
	defs := agentsOf(t, argv)
	if defs["mikael"] == nil || defs["wren"]["prompt"] != "You are Wren." || defs["wren"]["model"] != "opus" || defs["wren"]["color"] != "orange" {
		t.Errorf("--agents: %v", defs)
	}
	if slices.Contains(argv, "--agent") {
		t.Errorf("runs as someone: %q", argv)
	}
	var took harness.Arch
	if err := json.Unmarshal(files[harness.ArchFile], &took); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(took.Named, []string{"wren"}) || took.NamedAs != "" {
		t.Errorf("arch file: %+v", took)
	}
}

func TestRunsAsANamedAgent(t *testing.T) {
	s := withWren(true)
	s.Arch.With = nil
	argv, _, files := launchSpawn(t, defaultProfile(), s)
	if i := slices.Index(argv, "--agent"); i < 0 || argv[i+1] != "wren" {
		t.Fatalf("argv = %q", argv)
	}
	if defs := agentsOf(t, argv); len(defs) != 1 || defs["wren"] == nil {
		t.Errorf("--agents: %v", defs)
	}
	var took harness.Arch
	if err := json.Unmarshal(files[harness.ArchFile], &took); err != nil {
		t.Fatal(err)
	}
	if want := (harness.Arch{Good: []string{"Give credit."}, Named: []string{"wren"}, NamedAs: "wren", OnCall: true}); !reflect.DeepEqual(took, want) {
		t.Errorf("arch file = %+v, want %+v", took, want)
	}
}

func TestNamedAgentFailures(t *testing.T) {
	// One that runs as the agent starts as no one else.
	s := withWren(true)
	delete(s.Probe.Flags, "--agent")
	if _, _, _, err := (Harness{}).Launch(defaultProfile(), s); err == nil || !strings.Contains(err.Error(), "runs as the named agent wren") {
		t.Errorf("no --agent: %v", err)
	}
	p := defaultProfile()
	p.Args = []string{"--agents", "{}"}
	if _, _, _, err := (Harness{}).Launch(p, withWren(true)); err == nil {
		t.Error("a profile that passes its own --agents ran as wren")
	}
	s = withWren(true)
	s.Arch.As = "mikael"
	if _, _, _, err := (Harness{}).Launch(defaultProfile(), s); err == nil || !strings.Contains(err.Error(), "no arch agent besides") {
		t.Errorf("two agents at once: %v", err)
	}
	s = withWren(true)
	s.Named = nil
	if _, _, _, err := (Harness{}).Launch(defaultProfile(), s); err == nil || !strings.Contains(err.Error(), "needs its definition") {
		t.Errorf("no definition: %v", err)
	}
	// One on call is left out where the CLI cannot take it.
	s = withWren(false)
	delete(s.Probe.Flags, "--agents")
	argv, _, files := launchSpawn(t, defaultProfile(), s)
	if slices.Contains(argv, "--agents") {
		t.Errorf("--agents without the flag: %q", argv)
	}
	var took harness.Arch
	if err := json.Unmarshal(files[harness.ArchFile], &took); err != nil || len(took.Named) != 0 {
		t.Errorf("arch file: %+v, %v", took, err)
	}
	// With nothing else to bring, no arch file at all.
	s = spawnOf("x")
	s.Named = []harness.NamedAgent{wren}
	if _, _, files := launchSpawn(t, defaultProfile(), s); files[harness.ArchFile] != nil {
		t.Errorf("an arch file with nothing taken: %s", files[harness.ArchFile])
	}
}

func TestNamedAgentGrants(t *testing.T) {
	s := withWren(true)
	s.Allow = []string{"Bash(irie ctl list:*)"}
	_, _, files := launchSpawn(t, defaultProfile(), s)
	var settings struct {
		Permissions struct {
			Allow []string `json:"allow"`
		} `json:"permissions"`
	}
	if err := json.Unmarshal(files[SettingsFile], &settings); err != nil || !slices.Contains(settings.Permissions.Allow, "Bash(irie ctl list:*)") {
		t.Errorf("allow = %q, %v", settings.Permissions.Allow, err)
	}
}

func TestLaunchWithNoTask(t *testing.T) {
	argv, _, files := launch(t, defaultProfile(), "")
	if argv[len(argv)-2] != "--name" || slices.Contains(argv, "") {
		t.Errorf("argv ends %q", argv[len(argv)-3:])
	}
	if _, ok := files[TaskFile]; ok {
		t.Error("wrote over the task file")
	}
	p := defaultProfile()
	p.SDK = true
	argv, _, _ = launch(t, p, "")
	if slices.Contains(argv, "--first") || argv[1] != "sdk" {
		t.Errorf("sdk argv = %q", argv)
	}
}
