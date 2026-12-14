package plugins

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/irie-people/irie/internal/ipc"
)

// A plugin's web pane shows as a card beside a session too, in the Mac
// app's panes, as `irie ctl card PANE` asks. A pane whose manifest names
// the endings of the files it opens (opens and open) shows such a file on
// its card, as `irie ctl open FILE` asks: the card loads the pane's page
// for the file, with the file's path in it, and the pane's app reads the
// file. Irie reads nothing of it.

// cardPane is a web pane as a card shows it.
type cardPane struct {
	pane  ipc.PluginPane // with its id and store
	on    bool           // its plugin and its part are on
	title string         // its plugin's title
	opens []string
	page  string
}

// cardPanes are the web panes there are, Irie's plugins' then yours.
func cardPanes(e Env) []cardPane {
	mine, _ := Mine(e.Paths.Plugins())
	var out []cardPane
	for _, p := range append(All(), mine...) {
		if p.problem != "" {
			continue
		}
		on := p.on(e.Config)
		for _, x := range p.Parts {
			if x.Pane == nil || x.Pane.Kind != ipc.PaneWeb || x.Held != "" {
				continue
			}
			pane := *x.Pane
			if pane.ID == "" {
				pane.ID = p.Name + "." + x.Name
			}
			if pane.Store == "" {
				pane.Store = p.Name
			}
			out = append(out, cardPane{pane: pane, on: on && x.own(e.Config), title: p.Title, opens: x.opens, page: x.page})
		}
	}
	return out
}

// plugin is the name of the plugin whose pane has the id.
func (c cardPane) plugin() string {
	name, _, _ := strings.Cut(c.pane.ID, ".")
	return name
}

// ending is the longest of the endings the pane opens that path's file
// has, or "": a file named only an ending has none.
func (c cardPane) ending(path string) string {
	base := strings.ToLower(filepath.Base(path))
	best := ""
	for _, e := range c.opens {
		if len(base) > len(e) && strings.HasSuffix(base, e) && len(e) > len(best) {
			best = e
		}
	}
	return best
}

// CardPane is the web pane a card shows for name: a pane's id, PLUGIN.PANE,
// or a plugin's name when the plugin has one web pane; and the page the
// card opens, the pane's own, or path's when path is given, which the pane
// must open by its ending. The pane must be on: what is wrong is in a
// sentence.
func CardPane(e Env, name, path string) (ipc.PluginPane, string, error) {
	all := cardPanes(e)
	var named []cardPane
	for _, c := range all {
		if c.pane.ID == name {
			named = []cardPane{c}
			break
		}
		if c.plugin() == name {
			named = append(named, c)
		}
	}
	switch {
	case len(named) == 0:
		var on []string
		for _, c := range all {
			if c.on {
				on = append(on, c.pane.ID)
			}
		}
		if len(on) == 0 {
			return ipc.PluginPane{}, "", fmt.Errorf("No web pane is called %q, and no plugin with one is on: a plugin's web pane shows as a card while its plugin is on.", name)
		}
		return ipc.PluginPane{}, "", fmt.Errorf("No web pane is called %q: those on are %s.", name, strings.Join(on, ", "))
	case len(named) > 1:
		var ids []string
		for _, c := range named {
			ids = append(ids, c.pane.ID)
		}
		return ipc.PluginPane{}, "", fmt.Errorf("The %s plugin has %d web panes: name one, as %s.", name, len(named), strings.Join(ids, " or "))
	}
	c := named[0]
	if !c.on {
		// Only the person turns a plugin on, in Settings › Plugins or
		// with `irie plugins on`, which an agent can't run.
		return ipc.PluginPane{}, "", fmt.Errorf("%s is off, as the %s plugin is: its card shows once it is turned on in Settings › Plugins.", c.pane.Title, c.title)
	}
	if path == "" {
		return c.pane, c.pane.Address, nil
	}
	if len(c.opens) == 0 {
		return ipc.PluginPane{}, "", fmt.Errorf("%s opens no files: its manifest names no endings in opens.", c.pane.Title)
	}
	if c.ending(path) == "" {
		return ipc.PluginPane{}, "", fmt.Errorf("%s opens %s files, and %s isn't one.", c.pane.Title, strings.Join(c.opens, ", "), filepath.Base(path))
	}
	return c.pane, filePage(c.pane.Origin, c.page, path), nil
}

// Opener is the web pane that is on and opens path by its ending, the one
// with the longest ending path's file has when more than one does, the
// first of those in the plugins' order; false for none.
func Opener(e Env, path string) (ipc.PluginPane, bool) {
	var best cardPane
	end := ""
	for _, c := range cardPanes(e) {
		if x := c.ending(path); c.on && len(x) > len(end) {
			best, end = c, x
		}
	}
	return best.pane, end != ""
}

// filePage is the page of a pane's that shows the file at path: open on
// origin, with path in place of {path}, escaped as a query's value is but
// for a space, as %20, so it reads the same in a page's path.
func filePage(origin, open, path string) string {
	return origin + strings.Replace(open, "{path}", strings.ReplaceAll(url.QueryEscape(path), "+", "%20"), 1)
}
