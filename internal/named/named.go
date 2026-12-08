// Package named holds the user's named agents (DESIGN §4.25): lasting
// specialists of the user's own. Each has a home, a folder of the user's
// that holds its charge (agent.md), what its work taught it
// (memory/INDEX.md) and its nights (nights/DATE.md), which a night tool of
// the user's own writes while it sleeps. Irie reads those three. It writes
// one thing there: the user's own words to the agent, day by day
// (day/DATE.jsonl), the one text of its day that its own mind may learn
// from.
package named

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/repo"
)

// Charge is a named agent's charge: the fields at the top of its agent.md,
// an arch agent's (internal/arch) and a named agent's own, then the prompt
// it works by.
type Charge struct {
	Name        string   // its key, such as wren: a Claude Code agent's name and a profile's
	Called      string   // its name as a person reads it, such as Wren
	Nickname    string   // what people may call it for short; "" for none
	Icon        string   // its mark, one or two emoji
	Title       string   // its work in a few words
	Description string   // when an agent should call on it, as Claude Code's agent list shows it
	Tools       []string // the tools it may use; none means every tool
	Color       string   // its colour in Claude Code's task list
	Model       string   // the model it runs on when called, such as opus; "" = the caller's
	Director    string   // the profile that works as it by day; "" = claude
	Sleep       bool     // it sleeps: sleep: on
	Projects    []string // the folders it is on call in, as written
	Prompt      string   // what follows the fields: the prompt it works by
}

// File is the charge's file in an agent's home.
const File = "agent.md"

// DefaultDirector is the profile a charge that names none works on.
const DefaultDirector = "claude"

// nameRe is the shape of an agent's name: a Claude Code agent name, a
// profile name and a night job's name (internal/sleep) at once.
var nameRe = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}$`)

// CheckName says what is wrong with an agent's name, nil when it is fine.
func CheckName(n string) error {
	if !nameRe.MatchString(n) {
		return fmt.Errorf("a named agent's name is lower case letters, digits and hyphens, starting with a letter, at most 40, not %q", n)
	}
	return nil
}

// ParseCharge reads a charge: a line of ---, its fields as key: value
// lines, a line of --- again, then its prompt. A list is a value of commas
// (tools: Read, Grep), one in brackets ([Read, Grep]) or lines of "- "
// under an empty key.
func ParseCharge(data []byte) (Charge, error) {
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	rest, ok := strings.CutPrefix(text, "---\n")
	if !ok {
		return Charge{}, errors.New("a charge starts with a line of ---, then its fields")
	}
	front, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		front, ok = strings.CutSuffix(rest, "\n---")
		if !ok {
			return Charge{}, errors.New("a charge's fields end with a line of ---")
		}
	}
	fields, lists := map[string]string{}, map[string][]string{}
	last := ""
	for _, line := range strings.Split(front, "\n") {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		if item, isItem := strings.CutPrefix(t, "- "); isItem && last != "" && fields[last] == "" {
			lists[last] = append(lists[last], unquote(item))
			continue
		}
		k, v, isField := strings.Cut(line, ":")
		if !isField || strings.TrimSpace(k) == "" {
			return Charge{}, fmt.Errorf("the charge's line %q is not key: value", t)
		}
		last = strings.TrimSpace(k)
		fields[last] = strings.TrimSpace(v)
	}
	list := func(k string) []string {
		if l := lists[k]; len(l) > 0 {
			return l
		}
		v := strings.TrimSuffix(strings.TrimPrefix(fields[k], "["), "]")
		var out []string
		for _, s := range strings.Split(v, ",") {
			if s = unquote(strings.TrimSpace(s)); s != "" {
				out = append(out, s)
			}
		}
		return out
	}
	field := func(k string) string { return unquote(fields[k]) }
	c := Charge{
		Name: field("name"), Called: field("called"), Nickname: field("nickname"), Icon: field("icon"),
		Title: field("title"), Description: field("description"), Tools: list("tools"), Color: field("color"),
		Model: field("model"), Director: field("director"), Projects: list("projects"), Prompt: strings.TrimSpace(body),
	}
	switch strings.ToLower(field("sleep")) {
	case "on", "true", "yes":
		c.Sleep = true
	}
	if err := CheckName(c.Name); err != nil {
		return Charge{}, err
	}
	if c.Called == "" {
		c.Called = c.Name
	}
	if c.Description == "" {
		c.Description = c.Called + ", the user's named agent"
		if c.Title != "" {
			c.Description += ": " + c.Title
		}
	}
	return c, nil
}

// unquote takes the quotes off a value written in them.
func unquote(v string) string {
	if len(v) >= 2 && (v[0] == '"' && v[len(v)-1] == '"' || v[0] == '\'' && v[len(v)-1] == '\'') {
		return v[1 : len(v)-1]
	}
	return v
}

// Agent is a named agent as Irie knows it: its place in the config, its
// charge, and what its home says now.
type Agent struct {
	Name     string   // its key in the config, [agents.NAME]
	Home     string   // its home, ~ expanded
	Night    []string // the command its night runs; none: Irie runs no night for it
	Charge   Charge
	Projects []string  // its projects, ~ expanded and cleaned
	Index    string    // memory/INDEX.md, cut to IndexMax bytes
	Morning  string    // the morning note: the first line of its newest night
	Slept    string    // the date of its newest night, as its file names it
	Read     time.Time // when this was read
	Err      string    // why its charge does not read; "" when it does
}

// IndexMax is the most of memory/INDEX.md a session hears as it starts.
// The night tool keeps the index within 6,000 characters.
const IndexMax = 8 << 10

// nightFile is the shape of a night's file: nights/2026-12-09.md, or
// another the same day with a label after the date, such as a second,
// nights/2026-12-09-2.md, or one run by hand, nights/2026-12-09-hand.md.
var nightFile = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}(-[a-z0-9-]+)?\.md$`)

// Load reads the named agent name whose home is home, ~ standing for the
// user's home folder hm. An agent whose charge does not read, or names
// another agent, comes back with Err set.
func Load(name, home string, night []string, hm string) Agent {
	a := Agent{Name: name, Home: repo.Expand(home, hm), Night: slices.Clone(night), Read: time.Now()}
	if len(a.Night) > 0 {
		a.Night[0] = repo.Expand(a.Night[0], hm)
	}
	b, err := os.ReadFile(filepath.Join(a.Home, File))
	if err != nil {
		a.Err = err.Error()
		return a
	}
	c, err := ParseCharge(b)
	switch {
	case err != nil:
		a.Err = File + ": " + err.Error()
		return a
	case c.Name != name:
		a.Err = fmt.Sprintf("%s names %q, not %q", File, c.Name, name)
		return a
	}
	a.Charge = c
	for _, p := range c.Projects {
		if repo.IsPath(p) {
			a.Projects = append(a.Projects, repo.Expand(p, hm))
		}
	}
	if b, err := os.ReadFile(filepath.Join(a.Home, "memory", "INDEX.md")); err == nil {
		a.Index = cut(strings.TrimSpace(string(b)), IndexMax)
	}
	a.Slept, a.Morning = morning(filepath.Join(a.Home, "nights"))
	return a
}

// morning is the newest night's date and the first line of its file, in
// dir.
func morning(dir string) (date, note string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", ""
	}
	// The newest date's night, and of two that day the one written last:
	// their labels say nothing of their order (DATE-hand-2.md sorts
	// before DATE-hand.md).
	var newest string
	var written time.Time
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !nightFile.MatchString(n) {
			continue
		}
		fi, err := e.Info()
		if err != nil {
			continue
		}
		t := fi.ModTime()
		if newest == "" || n[:10] > newest[:10] || n[:10] == newest[:10] && t.After(written) {
			newest, written = n, t
		}
	}
	if newest == "" {
		return "", ""
	}
	b, err := os.ReadFile(filepath.Join(dir, newest))
	if err != nil {
		return "", ""
	}
	for _, line := range strings.Split(string(b), "\n") {
		if t := strings.TrimSpace(strings.TrimLeft(line, "# ")); t != "" {
			note = cut(t, 600)
			break
		}
	}
	return strings.TrimSuffix(newest, ".md")[:10], note
}

// cut shortens s to at most n bytes, at a line's or a rune's end.
func cut(s string, n int) string {
	if len(s) <= n {
		return s
	}
	s = s[:n]
	if i := strings.LastIndexByte(s, '\n'); i > n/2 {
		return s[:i] + "\n…"
	}
	for len(s) > 0 && !validEnd(s) {
		s = s[:len(s)-1]
	}
	return s + "…"
}

// validEnd says whether s ends at a whole rune.
func validEnd(s string) bool {
	r := []rune(s[max(0, len(s)-4):])
	return len(r) > 0 && r[len(r)-1] != '�'
}

// OK says whether the agent's charge read.
func (a Agent) OK() bool { return a.Err == "" }

// Mark is how the agent shows: its icon and its name, such as ⚒️ Wren.
func (a Agent) Mark() string {
	if a.Charge.Icon == "" {
		return a.Charge.Called
	}
	return a.Charge.Icon + " " + a.Charge.Called
}

// Definition is the agent as Claude Code's --agents takes it: its charge's
// prompt, and where its home is.
func (a Agent) Definition() (description, prompt string) {
	prompt = a.Charge.Prompt
	prompt += "\n\n## Your home\n\nYour home is " + a.Home + ": your memory (memory/INDEX.md first), what you studied (knowledge/), your library and your diary (diary/) are there."
	return a.Charge.Description, strings.TrimSpace(prompt)
}

// OnCallIn says whether the agent is on call for a session that works in
// dir, or in a worktree of the repository whose main checkout is
// checkout: either is one of its projects, or inside one.
func (a Agent) OnCallIn(dir, checkout string) bool {
	for _, p := range a.Projects {
		if within(dir, p) || checkout != "" && within(checkout, p) {
			return true
		}
	}
	return false
}

// within says whether path is dir or inside it.
func within(path, dir string) bool {
	if path == "" || dir == "" {
		return false
	}
	path, dir = filepath.Clean(path), filepath.Clean(dir)
	return path == dir || strings.HasPrefix(path, strings.TrimSuffix(dir, "/")+"/")
}

// StartNote is what a session that runs as the agent hears as it starts,
// by name the product's name, such as Irie: who it is, its home, its last
// morning note and what its work taught it.
func (a Agent) StartNote(name string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "[%s] You are %s, a named agent of the user's own. Your home is %s.", name, a.Mark(), a.Home)
	if a.Morning != "" {
		fmt.Fprintf(&b, " Your last night (%s): %s", a.Slept, a.Morning)
	}
	if a.Index != "" {
		b.WriteString("\n\nWhat your work taught you (memory/INDEX.md in your home):\n\n" + a.Index)
	}
	return b.String()
}

// OnCallNote is what a session hears as it starts in a folder where
// agents are on call: who, and how to ask them. "" for none.
func OnCallNote(name string, agents []Agent) string {
	var who []string
	for _, a := range agents {
		w := a.Mark()
		if a.Charge.Title != "" {
			w += " (" + a.Charge.Title + ")"
		}
		who = append(who, w+": the "+a.Name+" agent")
	}
	if len(who) == 0 {
		return ""
	}
	return fmt.Sprintf("[%s] On call in this folder, as named agents of the user's own: %s. Ask one with the Agent tool when its knowledge helps the task.", name, strings.Join(who, "; "))
}

// Words is a line of the user's own words to an agent, in its day record.
// ID names the words that came through the front door, for the agent to
// hand on by reference (Route).
type Words struct {
	Kind    string    `json:"kind"` // words
	ID      string    `json:"id,omitempty"`
	At      time.Time `json:"at"`
	Session string    `json:"session"`
	Text    string    `json:"text"`
}

// Route is a line of the orchestrator's day record: where a request went,
// and who sent it there (DESIGN §4.25). Only the lines By the owner teach
// its own mind; its own picks, and Irie's, never do.
type Route struct {
	Kind   string    `json:"kind"` // route
	At     time.Time `json:"at"`
	By     string    `json:"by"`              // ByOwner, the agent's name, or ByIrie
	How    string    `json:"how"`             // HowPicked, HowForwarded, HowStarted or HowMoved
	Words  string    `json:"words,omitempty"` // the id of the words line, for those that came through the front door
	Text   string    `json:"text"`            // the request, as the user typed it
	Roster []Seat    `json:"roster"`          // the sessions open when it came
	To     string    `json:"to"`              // the roster's id of the session that took it, or ToNew
}

// Seat is a session on a route line's roster: its id, its name, and who
// wrote the name, ByOwner only when the user did. Another writer is named
// as such, such as claude for Claude Code's title or local:MODEL for a
// local model's.
type Seat struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	By    string `json:"by"`
}

// What a route line says.
const (
	ByOwner      = "owner"     // the user routed it
	ByIrie       = brand.Slug  // Irie started it, as the front door could not take it
	HowPicked    = "picked"    // the user sent the task on themselves
	HowForwarded = "forwarded" // the orchestrator handed it on
	HowStarted   = "started"   // Irie started it without the orchestrator
	HowMoved     = "moved"     // the user moved one the orchestrator had sent
	ToNew        = "new"       // a new session was started for it
)

// DayFile is the agent's day record for the day of t, in its home.
func DayFile(home string, t time.Time) string {
	return filepath.Join(home, "day", t.Local().Format("2006-01-02")+".jsonl")
}

// AppendDay adds line, as one JSON line, to the day record of its day in
// home: day/DATE.jsonl, which the night tool reads. The folder is made
// when it is missing; a home that is missing is an error.
func AppendDay(home string, at time.Time, line any) error {
	if fi, err := os.Stat(home); err != nil || !fi.IsDir() {
		return fmt.Errorf("named: no home at %s", home)
	}
	b, err := json.Marshal(line)
	if err != nil {
		return err
	}
	path := DayFile(home, at)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(append(b, '\n'))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}
