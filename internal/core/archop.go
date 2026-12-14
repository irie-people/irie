package core

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/irie-people/irie/internal/arch"
	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/config"
	"github.com/irie-people/irie/internal/ipc"
	"github.com/irie-people/irie/internal/proc"
)

// The arch op (DESIGN §4.11) shows every arch agent the way any client draws
// him: his name and work from his file (internal/arch), and from the table
// below what he does now, what a person can do with him, and his settings
// with their values. So a client draws a new arch agent with no change of
// its own: an arch agent is his file, his work in the core, and his row
// here.

// archNow is what an arch agent does now, as the op says it.
type archNow struct {
	on      bool
	status  string
	actions []ipc.ArchAction
	items   []ipc.ArchItem
}

// archEntry is an arch agent's row: his settings, in the order to show
// them (their keys are under arch.<name>), and what he does now. now holds
// no lock when it is called.
type archEntry struct {
	settings []ipc.ArchSetting
	now      func(c *Core) archNow
}

// archTable has a row for each arch agent the core runs.
var archTable = map[string]archEntry{
	"mikael": {
		settings: []ipc.ArchSetting{
			{Key: "arch.mikael.on", Kind: ipc.ArchBool, Label: brand.Mikael + " goes with every session"},
			{Key: "arch.mikael.door", Kind: ipc.ArchBool, Label: "He weighs calls that can’t be taken back", Help: "A small model weighs each such call in his name and stops one that would do evil, telling the agent why."},
			{Key: "arch.mikael.good", Kind: ipc.ArchLines, Label: "The good you want to see in the world", Help: "In your own words: every agent he goes with hears them."},
		},
		now: (*Core).mikaelNow,
	},
	"gabriel": {
		settings: []ipc.ArchSetting{
			{Key: "arch.gabriel.on", Kind: ipc.ArchBool, Label: brand.Gabriel + " gives your focus the machine first"},
			{Key: "arch.gabriel.outside", Kind: ipc.ArchBool, Label: "Slow your heavy apps outside " + brand.Name + " too"},
			{Key: "arch.gabriel.away", Kind: ipc.ArchDuration, Label: "You’re away after", Help: "With no keyboard or mouse this long, nothing is held back."},
			{Key: "arch.gabriel.word", Kind: ipc.ArchDuration, Label: "A session you message stays in your focus for"},
			{Key: "arch.gabriel.guard", Kind: ipc.ArchBool, Label: "Keep agents from taking your focus", Help: "An agent's call that would put a window where you work, in front of you or on the desktop you are on, is turned away, and it is told how to keep the window out of sight."},
			{Key: "arch.gabriel.boost", Kind: ipc.ArchDuration, Label: "A boost lasts", Help: "Your focus first at once, busy or not; it changes only what runs first, never a clock or a fan."},
			{Key: "arch.gabriel.always", Kind: ipc.ArchBool, Label: "Always boost while you’re at the computer", Help: "A boost that never ends. The rest runs on the efficiency cores even when there is room to spare, so it finishes later; nothing is held back while you’re away."},
			{Key: "arch.gabriel.heavy", Kind: ipc.ArchNumber, Label: "Heavy from (percent of a CPU)", Help: "An app outside " + brand.Name + " this busy is slowed. The tab you’re on this busy has every other session but an install step back for it, the rest of your focus too."},
			{Key: "arch.gabriel.spare", Kind: ipc.ArchLines, Label: "Apps " + brand.Gabriel + " never slows", Help: "Calls, music, video and recording; an app that plays sound or holds a call is spared too."},
			{Key: "arch.gabriel.tune", Kind: ipc.ArchBool, Label: "Tune his lines each night", Help: "While you’re away at night he replays the day and moves where the machine counts as busy and calm a small step at most, so your window stays fast. Undo takes a night back; a line you set by hand stays yours."},
		},
		now: (*Core).gabrielNow,
	},
	"raphael": {
		settings: []ipc.ArchSetting{
			{Key: "arch.raphael.on", Kind: ipc.ArchBool, Label: brand.Raffi + " restarts what stops answering, and looks over your Mac", Help: "Agents keep running through every restart. " + brand.Raffi + " fixes a thing only once you say OK to what " + brand.He + " will run."},
			{Key: "ui.freeze_dog", Kind: ipc.ArchDuration, Label: "Restart the Mac app when it has not answered for", Help: "0s for never; a sidebar gets a minute at least. A report of where it was stuck goes in the freezes folder beside core.log."},
			{Key: "arch.raphael.core", Kind: ipc.ArchDuration, Label: "Restart the core when its loop has stood still for", Help: "0s for never. Its supervisor starts it again at once."},
			{Key: "arch.raphael.every", Kind: ipc.ArchDuration, Label: "Look over your Mac every", Help: "0s for only when you ask. " + brand.Raffi + " looks in the background, so your work comes first."},
			{Key: "arch.raphael.known", Kind: ipc.ArchLines, Label: "Startup items you know", Help: "By label, plist or program: " + brand.Raffi + " no longer flags them. It's mine adds one."},
			{Key: "arch.raphael.rest", Kind: ipc.ArchBool, Label: "Rest idle cards while memory is short", Help: "Their agents end and the cards stay, conversation and all. Opening one, or a message to it, starts its agent again."},
			{Key: "arch.raphael.lessons", Kind: ipc.ArchBool, Label: "Draft lessons in " + brand.His + " sleep", Help: "Once a night while you’re away, a local model on this computer drafts lessons from what agents failed at most, for you to keep or turn down. It costs no tokens, and waits while lessons of " + brand.His + " wait for your word."},
		},
		now: (*Core).raphaelNow,
	},
}

// archList is the arch op: every arch agent, by rank.
func (c *Core) archList() ipc.ArchResult {
	tree := config.Tree(*c.cfg())
	r := ipc.ArchResult{Agents: []ipc.ArchAgent{}}
	for _, a := range arch.All() {
		ag := ipc.ArchAgent{Name: a.Name, Called: a.Called, Nickname: a.Nickname, Icon: a.Icon, Title: a.Title, About: a.Description}
		if e, ok := archTable[a.Name]; ok {
			n := e.now(c)
			ag.On, ag.Status, ag.Actions, ag.Items = n.on, n.status, n.actions, n.items
			for _, s := range e.settings {
				s.Value = settingValue(tree, s.Key)
				ag.Settings = append(ag.Settings, s)
			}
		}
		r.Agents = append(r.Agents, ag)
	}
	if c.paths.State != "" {
		r.Sleep = c.sleepReport(time.Now())
	}
	return r
}

// settingValue is the value of a dotted config key in tree, as JSON.
func settingValue(tree map[string]any, key string) json.RawMessage {
	var v any = tree
	for _, k := range strings.Split(key, ".") {
		m, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		v = m[k]
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return b
}

func (c *Core) mikaelNow() archNow {
	m := c.cfg().Arch.Mikael
	n := archNow{on: m.On}
	switch {
	case !m.On:
		n.status = "Off: sessions start without him."
	case m.Door:
		n.status = "With every Claude Code session, weighing the calls that can’t be taken back."
	default:
		n.status = "With every Claude Code session; his door is off."
	}
	// Talking with him starts a session that runs as him (+mikael).
	if _, ok := c.cfg().Profiles["mikael"]; ok {
		args, _ := json.Marshal(ipc.SpawnArgs{Task: "Hello, " + brand.Mikael + ". Say who you are in a line, and ask what I would like your help with.", Profile: "mikael", Name: "mikael"})
		n.actions = append(n.actions, ipc.ArchAction{Label: "Talk with " + brand.Mikael, Op: ipc.OpSpawn, Args: args, Done: brand.Mikael + " is starting in a session of " + brand.His + " own."})
	}
	return n
}

func (c *Core) gabrielNow() archNow {
	g := c.cfg().Arch.Gabriel
	on := g.On && proc.CanBackground && !gabrielOff()
	c.mu.Lock()
	st := c.gab
	note := c.tune.Note
	pushing := c.push.on
	held := 0
	for id, x := range c.sessions {
		if st.holding && x.demoted && x.track.priority == 0 && !st.focus[id] {
			held++
		}
	}
	c.mu.Unlock()
	n := archNow{on: on}
	boosting := time.Now().Before(st.boostUntil)
	// The user's own boosts hold the rest back while they work, away or
	// not, and whether he is on (priority.go): then "nothing is held back"
	// is true of him alone, and the row says why the rest runs slow.
	none := "nothing is held back"
	if pushing {
		none = brand.He + " holds nothing back"
	}
	switch {
	case !on:
		n.status = "Off: " + none + " for your focus."
	case !st.present && !st.idleRead.IsZero():
		n.status = "You’re away, so " + none + "."
	case st.holding:
		var what []string
		if held > 0 {
			what = append(what, counted(held, "session"))
		}
		if len(st.outside) > 0 {
			what = append(what, counted(len(st.outside), "app"))
		}
		focus := "your focus"
		if st.frontOK && st.front.Name != "" {
			focus = st.front.Name
		}
		if len(what) == 0 {
			n.status = "Giving " + focus + " the machine first; nothing needs holding back."
		} else {
			n.status = "Holding back " + strings.Join(what, " and ") + " for " + focus + "."
		}
		if st.topBusy {
			n.status += " The tab you’re on is at work, so the rest of your focus steps back for it too."
		}
	case g.Always:
		// Just switched on: the next sweep, seconds away, holds back.
		n.status = "Giving your focus the machine first."
	default:
		n.status = "Room to spare, so " + none + "."
	}
	if pushing {
		n.status += " A boosted session is at work, so the others step back for it."
	}
	switch {
	case on && g.Always:
		// A boost of an hour would add nothing: the switch is the way back.
		n.status += " Always boosting while you’re at the computer."
		return n
	case boosting:
		n.status += " Boosting until " + st.boostUntil.Local().Format("15:04") + "."
	}
	if on {
		if boosting {
			n.actions = []ipc.ArchAction{{Label: "Stop the boost", Op: ipc.OpGabriel, Args: json.RawMessage(`{"stop":true}`), Done: "The boost is over."}}
		} else {
			n.actions = []ipc.ArchAction{{Label: "Boost for " + spokenFor(g.Boost), Op: ipc.OpGabriel, Args: json.RawMessage(`{"boost":true}`), Done: "Boosting your focus: the rest runs on the efficiency cores."}}
		}
	}
	// The morning note: what his night's tuning moved, and why.
	if on && g.Tune && note != "" {
		n.items = append(n.items, ipc.ArchItem{Text: note, Level: ipc.ArchNote,
			Detail: "Each night he replays the day and moves his lines a step at most; Edit › Undo takes a night back while it is the latest step, and arch.gabriel.busy or calm set by hand win."})
	}
	return n
}

// counted is n things in words: "1 session", "3 sessions".
func counted(n int, thing string) string {
	if n == 1 {
		return "1 " + thing
	}
	return fmt.Sprintf("%d %ss", n, thing)
}

// spokenFor is a duration in words, such as "1 hour" or "30 minutes".
func spokenFor(d time.Duration) string {
	h, m := int(d.Hours()), int(d.Minutes())%60
	switch {
	case h > 0 && m == 0:
		return counted(h, "hour")
	case h > 0:
		return fmt.Sprintf("%s %s", counted(h, "hour"), counted(m, "minute"))
	}
	return counted(int(d.Minutes()), "minute")
}
