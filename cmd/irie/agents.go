package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/config"
	"github.com/irie-people/irie/internal/named"
	"github.com/irie-people/irie/internal/paths"
	"github.com/irie-people/irie/internal/repo"
	"github.com/irie-people/irie/internal/sleep"
)

const agentsUsage = "usage: " + brand.Slug + " ctl agents [--json]"

const agentsHelp = `  ` + brand.Slug + ` ctl agents [--json]               your named agents: each one's home,
                                         profile and projects, its last night
                                         and its morning note
`

// agentRow is one of the user's named agents, as irie ctl agents gives it.
type agentRow struct {
	Name      string    `json:"name"`
	Called    string    `json:"called,omitempty"`
	Icon      string    `json:"icon,omitempty"`
	Title     string    `json:"title,omitempty"`
	Home      string    `json:"home"`
	Profile   string    `json:"profile,omitempty"`    // the profile +NAME starts it on, when it has one
	Director  string    `json:"director,omitempty"`   // the profile that works as it
	NoProfile string    `json:"no_profile,omitempty"` // why +NAME starts no session as it
	Projects  []string  `json:"projects,omitempty"`
	Sleeps    bool      `json:"sleeps"`                // Irie gives it a night: sleep: on, and a night command
	Order     int       `json:"night_order,omitempty"` // its place in the user's order of nights, 1 first
	Night     time.Time `json:"night,omitzero"`        // the night it last ran in
	Note      string    `json:"note,omitempty"`        // what came of that night
	Slept     string    `json:"slept,omitempty"`       // its newest night's date, as its home names it
	Morning   string    `json:"morning,omitempty"`     // that night's morning note
	Error     string    `json:"error,omitempty"`       // why its charge does not read
}

// ctlAgents is `irie ctl agents` (DESIGN §4.25): the user's named agents,
// from the config and their homes, with each one's last night.
func ctlAgents(args []string) error {
	fs := flag.NewFlagSet("ctl agents", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "print them as JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return errors.New(agentsUsage)
	}
	p, err := paths.FromEnv()
	if err != nil {
		return err
	}
	cfg, err := config.Load(p.ConfigFile())
	if err != nil {
		return err
	}
	hm, _ := os.UserHomeDir()
	rows := agentRows(cfg, hm, sleep.Dir(p.State))
	if *asJSON {
		return json.NewEncoder(os.Stdout).Encode(rows)
	}
	printAgents(os.Stdout, rows)
	return nil
}

// agentRows are cfg's named agents, by name, read from their homes, with
// their nights' records in dir; hm is the user's home folder.
func agentRows(cfg config.Config, hm, dir string) []agentRow {
	rows := []agentRow{}
	for _, name := range slices.Sorted(maps.Keys(cfg.Agents)) {
		c := cfg.Agents[name]
		a := named.Load(name, c.Home, c.Night, hm)
		row := agentRow{Name: name, Home: repo.Tilde(a.Home, hm), Order: c.NightOrder, Error: a.Err}
		if a.OK() {
			ch := a.Charge
			row.Called, row.Icon, row.Title, row.Director = ch.Called, ch.Icon, ch.Title, cmp.Or(ch.Director, named.DefaultDirector)
			for _, pr := range a.Projects {
				row.Projects = append(row.Projects, repo.Tilde(pr, hm))
			}
			row.Sleeps = ch.Sleep && len(a.Night) > 0
			row.Slept, row.Morning = a.Slept, a.Morning
			if q, ok := cfg.Profiles[name]; ok && q.Agent == name {
				row.Profile = name
			} else if _, err := cfg.AgentProfile(name, ch.Director); err != nil {
				row.NoProfile = err.Error()
			} else {
				row.Profile = name
			}
		}
		if last, ok := sleep.Last(dir, name); ok {
			row.Night, row.Note = last.Night, last.Note()
		}
		rows = append(rows, row)
	}
	return rows
}

// printAgents writes rows as irie ctl agents says them.
func printAgents(w io.Writer, rows []agentRow) {
	if len(rows) == 0 {
		fmt.Fprintln(w, "No named agents: an [agents.NAME] table in the config names one, with its home (DESIGN §4.25).")
		return
	}
	for i, r := range rows {
		if i > 0 {
			fmt.Fprintln(w)
		}
		who := strings.TrimSpace(r.Icon + " " + cmp.Or(r.Called, r.Name))
		head := fmt.Sprintf("%s (%s)", who, r.Name)
		if r.Title != "" {
			head += ": " + r.Title
		}
		fmt.Fprintln(w, head)
		fmt.Fprintf(w, "  home %s\n", r.Home)
		if r.Error != "" {
			fmt.Fprintf(w, "  its charge does not read: %s\n", r.Error)
			continue
		}
		if r.Profile != "" {
			fmt.Fprintf(w, "  +%s works as it, on %s\n", r.Profile, r.Director)
		} else {
			fmt.Fprintf(w, "  no +%s: %s\n", r.Name, r.NoProfile)
		}
		if len(r.Projects) > 0 {
			fmt.Fprintf(w, "  on call in %s\n", strings.Join(r.Projects, ", "))
		}
		switch {
		case !r.Sleeps:
			fmt.Fprintln(w, "  no nights: its charge says sleep: off, or the config gives it no night command")
		case r.Night.IsZero():
			fmt.Fprintln(w, "  no night yet")
		default:
			fmt.Fprintf(w, "  last night %s: %s\n", r.Night.Format("2 Jan"), r.Note)
		}
		switch {
		case !r.Sleeps || r.Order == 0:
		case r.Order == 1:
			fmt.Fprintln(w, "  night_order 1: sleeps first of all, before the arch agents")
		default:
			fmt.Fprintf(w, "  night_order %d: sleeps after the arch agents and those before it\n", r.Order)
		}
		if r.Morning != "" {
			fmt.Fprintf(w, "  morning note (%s): %s\n", r.Slept, r.Morning)
		}
	}
}
