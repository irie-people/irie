package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/irie-people/irie/internal/config"
	"github.com/irie-people/irie/internal/named"
	"github.com/irie-people/irie/internal/sleep"
)

func TestCtlAgents(t *testing.T) {
	hm := t.TempDir()
	for p, text := range map[string]string{
		"Agents/Wren/" + named.File:          "---\nname: wren\ncalled: Wren\nicon: ⚒️\ntitle: forges the games\nprojects: ~/Games/starter\nsleep: on\n---\nYou are Wren.\n",
		"Agents/Wren/nights/2026-12-08.md":   "Kept a better adapter.\n",
		"Agents/Robin/" + named.File:         "You are Robin.",
		"Agents/Lark/" + named.File:          "---\nname: lark\ndirector: nobody\nsleep: off\n---\n",
		"Agents/Kept/" + named.File:          "---\nname: kept\n---\n",
		"Agents/Wren/memory/INDEX.md":        "- one thing\n",
		"Agents/Kept/nights/not-a-night.txt": "",
	} {
		f := filepath.Join(hm, p)
		if err := os.MkdirAll(filepath.Dir(f), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cfg, err := config.Parse([]byte(`[agents.wren]
home = "~/Agents/Wren"
night = ["~/bin/night", "run"]
night_order = 2

[agents.robin]
home = "~/Agents/Robin"

[agents.lark]
home = "~/Agents/Lark"
night = ["~/bin/night"]

[agents.kept]
home = "~/Agents/Kept"

[profiles.kept]
harness = "claude-code"
`), "config.toml")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	night := time.Date(2026, 12, 8, 23, 0, 0, 0, time.Local)
	if err := sleep.Save(dir, sleep.Record{Name: "wren", Night: night, Started: night, Ended: night.Add(41 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	printAgents(&b, agentRows(cfg, hm, dir))
	want := `kept (kept)
  home ~/Agents/Kept
  no +kept: profiles.kept is the config's own
  no nights: its charge says sleep: off, or the config gives it no night command

lark (lark)
  home ~/Agents/Lark
  no +lark: its director, nobody, is no profile
  no nights: its charge says sleep: off, or the config gives it no night command

robin (robin)
  home ~/Agents/Robin
  its charge does not read: ` + named.File + `: a charge starts with a line of ---, then its fields

⚒️ Wren (wren): forges the games
  home ~/Agents/Wren
  +wren works as it, on claude
  on call in ~/Games/starter
  last night 8 Dec: done in 41 min
  night_order 2: sleeps after any with a lower one, and before the agents with none
  morning note (2026-12-08): Kept a better adapter.
`
	if b.String() != want {
		t.Errorf("got\n%s\nwant\n%s", b.String(), want)
	}
	b.Reset()
	printAgents(&b, nil)
	if !strings.HasPrefix(b.String(), "No named agents") {
		t.Errorf("none: %s", b.String())
	}
}
