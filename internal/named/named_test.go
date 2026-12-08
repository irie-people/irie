package named

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const wren = `---
name: wren
called: Wren
nickname: Wren
icon: ⚒️
title: forges the games
description: Wren builds games and their tools in Godot and Rust.
model: opus
color: orange
projects: ~/Games/starter
director: claude
base: mlx-community/Qwen3-4B-Instruct-2507-4bit@0000000000000000000000000000000000000000
sleep: on
keep: auto
steak:
---

You are Wren, the user's game engineer.
`

func TestParseCharge(t *testing.T) {
	c, err := ParseCharge([]byte(wren))
	if err != nil {
		t.Fatal(err)
	}
	want := Charge{
		Name: "wren", Called: "Wren", Nickname: "Wren", Icon: "⚒️", Title: "forges the games",
		Description: "Wren builds games and their tools in Godot and Rust.", Color: "orange", Model: "opus",
		Director: "claude", Sleep: true, Projects: []string{"~/Games/starter"}, Prompt: "You are Wren, the user's game engineer.",
	}
	if c.Name != want.Name || c.Called != want.Called || c.Icon != want.Icon || c.Title != want.Title || c.Description != want.Description ||
		c.Color != want.Color || c.Model != want.Model || c.Director != want.Director || !c.Sleep || c.Prompt != want.Prompt ||
		len(c.Projects) != 1 || c.Projects[0] != want.Projects[0] || len(c.Tools) != 0 {
		t.Fatalf("got %+v\nwant %+v", c, want)
	}
}

func TestParseChargeLists(t *testing.T) {
	for _, tc := range []struct{ name, front string }{
		{"commas", "tools: Read, Grep\nprojects: ~/a, /b\n"},
		{"brackets", "tools: [Read, \"Grep\"]\nprojects: ['~/a', /b]\n"},
		{"items", "tools:\n  - Read\n  - Grep\nprojects:\n  - ~/a\n  - \"/b\"\n"},
	} {
		c, err := ParseCharge([]byte("---\nname: wren\n" + tc.front + "sleep: off\n---\nPrompt."))
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if strings.Join(c.Tools, "|") != "Read|Grep" || strings.Join(c.Projects, "|") != "~/a|/b" {
			t.Errorf("%s: tools %q, projects %q", tc.name, c.Tools, c.Projects)
		}
		if c.Sleep || c.Called != "wren" || !strings.Contains(c.Description, "wren") {
			t.Errorf("%s: sleep %v, called %q, description %q", tc.name, c.Sleep, c.Called, c.Description)
		}
	}
}

func TestParseChargeRefuses(t *testing.T) {
	for name, text := range map[string]string{
		"no fields":     "You are Wren.",
		"no end":        "---\nname: wren\n",
		"not key-value": "---\nname: wren\njust words\n---\n",
		"bad name":      "---\nname: Wren Smith\n---\n",
		"no name":       "---\ncalled: Wren\n---\n",
	} {
		if _, err := ParseCharge([]byte(text)); err == nil {
			t.Errorf("%s: read", name)
		}
	}
	// A charge whose fields end the file, and one with Windows line ends.
	if c, err := ParseCharge([]byte("---\r\nname: wren\r\n---")); err != nil || c.Name != "wren" || c.Prompt != "" {
		t.Errorf("ends at its fields: %+v, %v", c, err)
	}
}

func TestCheckName(t *testing.T) {
	for _, n := range []string{"wren", "game-dev2", "a"} {
		if err := CheckName(n); err != nil {
			t.Errorf("%s: %v", n, err)
		}
	}
	for _, n := range []string{"", "Wren", "2wren", "-wren", "wren_x", strings.Repeat("a", 41)} {
		if CheckName(n) == nil {
			t.Errorf("%q passed", n)
		}
	}
}

// home makes a home for wren under a home folder of its own, with what
// files gives, by path.
func home(t *testing.T, files map[string]string) (hm, dir string) {
	t.Helper()
	hm = t.TempDir()
	dir = filepath.Join(hm, "Agents", "Wren")
	for p, text := range files {
		f := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(f), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return hm, dir
}

func TestLoad(t *testing.T) {
	hm, dir := home(t, map[string]string{
		File:                     wren,
		"memory/INDEX.md":        "\n# Index\n\n- Godot's physics tick is 60 Hz.\n",
		"nights/2026-12-08.md":   "# Learned the input map.\n\nMore.",
		"nights/2026-12-09.md":   "\n## Kept a better adapter: 31 of 40, from 28.\n\nThe rest.",
		"nights/2026-12-09-2.x":  "not a night",
		"nights/notes.md":        "not a night either",
		"nights/2026-12-09-X.md": "nor a label in capitals",
	})
	a := Load("wren", "~/Agents/Wren", []string{"~/bin/night", "run"}, hm)
	if !a.OK() {
		t.Fatal(a.Err)
	}
	if a.Home != dir || a.Night[0] != filepath.Join(hm, "bin", "night") || a.Night[1] != "run" {
		t.Errorf("home %q, night %q", a.Home, a.Night)
	}
	if a.Index != "# Index\n\n- Godot's physics tick is 60 Hz." {
		t.Errorf("index %q", a.Index)
	}
	if a.Slept != "2026-12-09" || a.Morning != "Kept a better adapter: 31 of 40, from 28." {
		t.Errorf("slept %q, morning %q", a.Slept, a.Morning)
	}
	if len(a.Projects) != 1 || a.Projects[0] != filepath.Join(hm, "Games", "starter") {
		t.Errorf("projects %q", a.Projects)
	}
	if a.Mark() != "⚒️ Wren" {
		t.Errorf("mark %q", a.Mark())
	}
	// Of two nights the same day, the one written last, whatever its
	// label: the night tool's second by hand sorts before its first.
	at := time.Now()
	for i, n := range []string{"2026-12-09-hand-2.md", "2026-12-09-hand.md", "2026-12-09.md"} {
		f := filepath.Join(dir, "nights", n)
		if err := os.WriteFile(f, []byte(n), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(f, at, at.Add(time.Duration(-i)*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	if a := Load("wren", dir, nil, hm); a.Slept != "2026-12-09" || a.Morning != "2026-12-09-hand-2.md" {
		t.Errorf("of three that day: %q, %q", a.Slept, a.Morning)
	}
	// A later date wins, however long ago it was written.
	f := filepath.Join(dir, "nights", "2026-12-10-hand.md")
	if err := os.WriteFile(f, []byte("By hand."), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(f, at, at.Add(-48*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if a := Load("wren", dir, nil, hm); a.Slept != "2026-12-10" || a.Morning != "By hand." {
		t.Errorf("a later date: %q, %q", a.Slept, a.Morning)
	}
}

func TestLoadFails(t *testing.T) {
	hm, dir := home(t, map[string]string{File: wren})
	if a := Load("wren", dir, nil, hm); !a.OK() || a.Index != "" || a.Morning != "" {
		t.Errorf("a bare home: %+v", a)
	}
	if a := Load("robin", dir, nil, hm); a.OK() || !strings.Contains(a.Err, `"wren", not "robin"`) {
		t.Errorf("another's charge: %q", a.Err)
	}
	if a := Load("wren", filepath.Join(hm, "none"), nil, hm); a.OK() {
		t.Error("no home read")
	}
	if err := os.WriteFile(filepath.Join(dir, File), []byte("no fields"), 0o600); err != nil {
		t.Fatal(err)
	}
	if a := Load("wren", dir, nil, hm); a.OK() || a.Mark() != "" {
		t.Errorf("a bad charge: %+v", a)
	}
}

func TestIndexCut(t *testing.T) {
	long := strings.Repeat("- a line of the index\n", 1000)
	hm, dir := home(t, map[string]string{File: wren, "memory/INDEX.md": long})
	a := Load("wren", dir, nil, hm)
	if len(a.Index) > IndexMax+len("\n…") || !strings.HasSuffix(a.Index, "\n…") {
		t.Errorf("index of %d bytes, ending %q", len(a.Index), a.Index[len(a.Index)-10:])
	}
	if got := cut(strings.Repeat("é", 10), 5); got != "éé…" {
		t.Errorf("cut mid-rune: %q", got)
	}
	if got := cut("short", 10); got != "short" {
		t.Errorf("short: %q", got)
	}
}

func TestOnCallIn(t *testing.T) {
	a := Agent{Projects: []string{"/home/alice/Games/starter"}}
	for _, tc := range []struct {
		dir, checkout string
		want          bool
	}{
		{"/home/alice/Games/starter", "", true},
		{"/home/alice/Games/starter/src", "", true},
		{"/home/alice/Games/starter-two", "", false},
		{"/home/alice/.worktrees/starter/fix", "/home/alice/Games/starter", true},
		{"/home/alice/Games", "", false},
		{"", "", false},
	} {
		if got := a.OnCallIn(tc.dir, tc.checkout); got != tc.want {
			t.Errorf("%q, %q: %v", tc.dir, tc.checkout, got)
		}
	}
}

func TestNotes(t *testing.T) {
	c, err := ParseCharge([]byte(wren))
	if err != nil {
		t.Fatal(err)
	}
	a := Agent{Name: "wren", Home: "/home/alice/Agents/Wren", Charge: c, Index: "- one thing", Morning: "Kept it.", Slept: "2026-12-09"}
	n := a.StartNote("Irie")
	for _, want := range []string{"[Irie] You are ⚒️ Wren", "/home/alice/Agents/Wren", "Your last night (2026-12-09): Kept it.", "- one thing"} {
		if !strings.Contains(n, want) {
			t.Errorf("start note lacks %q:\n%s", want, n)
		}
	}
	if n := (Agent{Name: "wren", Home: "/h", Charge: c}).StartNote("Irie"); strings.Contains(n, "last night") || strings.Contains(n, "taught") {
		t.Errorf("a new agent's note: %s", n)
	}
	desc, prompt := a.Definition()
	if desc != c.Description || !strings.HasPrefix(prompt, "You are Wren") || !strings.Contains(prompt, "Your home is /home/alice/Agents/Wren") {
		t.Errorf("definition: %q, %q", desc, prompt)
	}
	if OnCallNote("Irie", nil) != "" {
		t.Error("an on-call note for no one")
	}
	on := OnCallNote("Irie", []Agent{a, {Name: "robin", Charge: Charge{Called: "Robin"}}})
	if on != "[Irie] On call in this folder, as named agents of the user's own: ⚒️ Wren (forges the games): the wren agent; Robin: the robin agent. Ask one with the Agent tool when its knowledge helps the task." {
		t.Errorf("on call: %s", on)
	}
}

func TestAppendDay(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2026, 12, 9, 14, 2, 11, 0, time.Local)
	for _, text := range []string{"Make the jump feel lighter.", "And the dash."} {
		if err := AppendDay(dir, at, Words{Kind: "words", At: at.UTC(), Session: "s1", Text: text}); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(filepath.Join(dir, "day", "2026-12-09.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) != 2 {
		t.Fatalf("%d lines: %s", len(lines), b)
	}
	var w Words
	if err := json.Unmarshal([]byte(lines[1]), &w); err != nil || w.Kind != "words" || w.Text != "And the dash." || w.Session != "s1" || !w.At.Equal(at) {
		t.Errorf("%+v, %v", w, err)
	}
	if err := AppendDay(filepath.Join(dir, "none"), at, w); err == nil {
		t.Error("wrote to a home that is not there")
	}
	if err := AppendDay(dir, at, func() {}); err == nil {
		t.Error("wrote what JSON cannot say")
	}
}
