package plugins

import (
	"strings"
	"testing"
)

// cardEnv has two plugins of yours with web panes: one that opens drawings,
// and one with two panes, the second of which opens JSON.
func cardEnv(t *testing.T) Env {
	t.Helper()
	e := env(t)
	manifest(t, e, "drawings.toml", `
title = "Drawings"

[panes.drawings]
title = "Sketches"
address = "http://127.0.0.1:8686/"
opens = [".Excalidraw", ".excalidraw.json", ".excalidraw"]
open = "/?file={path}"
`)
	manifest(t, e, "pair.toml", `
[panes.left]
address = "http://127.0.0.1:9001/"

[panes.right]
address = "http://127.0.0.1:9002/"
opens = [".json"]
open = "/view#{path}"
`)
	return e
}

// TestAWebPaneShowsAsACard: a web pane of a plugin that is on shows as a
// card by its id, or its plugin's name when that has one; a file it opens
// goes to the page that shows it, with the path escaped in it.
func TestAWebPaneShowsAsACard(t *testing.T) {
	e := cardEnv(t)
	pane, page, err := CardPane(e, "drawings", "")
	if err != nil || pane.ID != "drawings.drawings" || pane.Store != "drawings" || pane.Title != "Sketches" || page != "http://127.0.0.1:8686/" {
		t.Errorf("by its plugin's name: %+v %q %v", pane, page, err)
	}
	pane, page, err = CardPane(e, "pair.left", "")
	if err != nil || pane.ID != "pair.left" || pane.Store != "pair" || page != "http://127.0.0.1:9001/" {
		t.Errorf("by its id: %+v %q %v", pane, page, err)
	}
	pane, page, err = CardPane(e, "drawings.drawings", "/home/alice/Plans & notes/Hall+1 #2.EXCALIDRAW")
	if want := "http://127.0.0.1:8686/?file=%2Fhome%2Falice%2FPlans%20%26%20notes%2FHall%2B1%20%232.EXCALIDRAW"; err != nil || pane.ID != "drawings.drawings" || page != want {
		t.Errorf("a drawing: %q %v, want %q", page, err, want)
	}
	if _, page, err = CardPane(e, "pair.right", "/home/alice/a.json"); err != nil || page != "http://127.0.0.1:9002/view#%2Fhome%2Falice%2Fa.json" {
		t.Errorf("a page that takes the path after #: %q %v", page, err)
	}
}

// TestAFileGoesToThePaneThatOpensIt: the pane with the longest ending the
// file has opens it, whatever its case; a file named only an ending, or
// one no pane opens, has none.
func TestAFileGoesToThePaneThatOpensIt(t *testing.T) {
	e := cardEnv(t)
	for path, want := range map[string]string{
		"/home/alice/Hall.excalidraw":      "drawings.drawings",
		"/home/alice/Hall.EXCALIDRAW":      "drawings.drawings",
		"/home/alice/Hall.excalidraw.json": "drawings.drawings",
		"/home/alice/data.JSON":            "pair.right",
		"/home/alice/.excalidraw":          "",
		"/home/alice/notes.md":             "",
		"/home/alice/excalidraw":           "",
	} {
		pane, ok := Opener(e, path)
		if ok != (want != "") || pane.ID != want {
			t.Errorf("%s: %q %v, want %q", path, pane.ID, ok, want)
		}
	}
}

// TestACardSaysWhyItCant: a name no pane has, a plugin with two, a file the
// pane doesn't open, and a plugin that is off each say why.
func TestACardSaysWhyItCant(t *testing.T) {
	e := cardEnv(t)
	for name, c := range map[string]struct{ pane, path, why string }{
		"no such pane":         {"nope", "", `No web pane is called "nope": those on are `},
		"two panes":            {"pair", "", "The pair plugin has 2 web panes: name one, as pair.left or pair.right."},
		"a pane that opens no": {"pair.left", "/home/alice/a.json", "opens no files"},
		"a file it doesn't":    {"drawings", "/home/alice/a.md", "Sketches opens .excalidraw, .excalidraw.json files, and a.md isn't one."},
	} {
		_, _, err := CardPane(e, c.pane, c.path)
		if err == nil || !strings.Contains(err.Error(), c.why) {
			t.Errorf("%s: %v, want %q", name, err, c.why)
		}
	}
	if _, _, err := CardPane(e, "nope", ""); err == nil || !strings.Contains(err.Error(), "drawings.drawings") || !strings.Contains(err.Error(), "pair.left") {
		t.Errorf("no such pane names those on: %v", err)
	}

	// Off by your switch: no card, and no file goes to it.
	e.Config.Plugins.Manifests = map[string]bool{"drawings": false}
	if _, _, err := CardPane(e, "drawings", ""); err == nil || !strings.Contains(err.Error(), "Sketches is off, as the Drawings plugin is") {
		t.Errorf("off: %v", err)
	}
	if pane, ok := Opener(e, "/home/alice/Hall.excalidraw"); ok {
		t.Errorf("a file went to a pane that is off: %+v", pane)
	}
	if _, _, err := CardPane(e, "nope", ""); err == nil || strings.Contains(err.Error(), "drawings.drawings") {
		t.Errorf("a pane that is off is named among those on: %v", err)
	}

	// No plugin with a web pane on at all.
	e = env(t)
	e.Config.Plugins.Terms = false
	if _, _, err := CardPane(e, "nope", ""); err == nil || !strings.Contains(err.Error(), "no plugin with one is on") {
		t.Errorf("none on: %v", err)
	}
}

// TestAPaneOpensFilesByTheirEnding: opens and open come together; each
// ending is a dot and a word, lowercased and kept once; the page is a path
// on the pane's own origin with {path} in it once. A pane whose manifest
// gets them wrong says why, and shows nothing.
func TestAPaneOpensFilesByTheirEnding(t *testing.T) {
	for name, c := range map[string]struct{ keys, why string }{
		"open alone":         {`open = "/?file={path}"`, "opens no ending"},
		"opens alone":        {`opens = [".x"]`, "and open no page"},
		"no dot":             {`opens = ["excalidraw"]` + "\n" + `open = "/?file={path}"`, `"excalidraw" isn't a file's ending`},
		"a space":            {`opens = [".my file"]` + "\n" + `open = "/?file={path}"`, "isn't a file's ending"},
		"too long":           {`opens = [".` + strings.Repeat("x", 40) + `"]` + "\n" + `open = "/?file={path}"`, "isn't a file's ending"},
		"too many":           {`opens = [".a", ".b", ".c", ".d", ".e", ".f", ".g", ".h", ".i", ".j", ".k", ".l", ".m", ".n", ".o", ".p", ".q"]` + "\n" + `open = "/?file={path}"`, "opens has 17 endings"},
		"a whole address":    {`opens = [".x"]` + "\n" + `open = "http://127.0.0.1:8686/?file={path}"`, "isn't a page on the pane's own address"},
		"another host":       {`opens = [".x"]` + "\n" + `open = "//example.com/?file={path}"`, "isn't a page on the pane's own address"},
		"no {path}":          {`opens = [".x"]` + "\n" + `open = "/view"`, "isn't a page on the pane's own address"},
		"{path} twice":       {`opens = [".x"]` + "\n" + `open = "/{path}?again={path}"`, "isn't a page on the pane's own address"},
		"a space in a page":  {`opens = [".x"]` + "\n" + `open = "/my view?file={path}"`, "isn't a page on the pane's own address"},
		"a backslash":        {`opens = [".x"]` + "\n" + `open = "/\\evil?file={path}"`, "isn't a page on the pane's own address"},
		"a page that's long": {`opens = [".x"]` + "\n" + `open = "/` + strings.Repeat("a", 300) + `?file={path}"`, "isn't a page on the pane's own address"},
	} {
		e := env(t)
		manifest(t, e, "draw.toml", "[panes.draw]\naddress = \"http://127.0.0.1:8686/\"\n"+c.keys+"\n")
		p := mine(t, e, "draw")
		if len(p.Parts) != 1 || p.Parts[0].Pane != nil || !strings.Contains(p.Parts[0].Detail, c.why) {
			t.Errorf("%s: %+v, want %q", name, p.Parts, c.why)
		}
	}
	e := cardEnv(t)
	x := mine(t, e, "drawings").Parts[0]
	if x.Pane == nil || !strings.Contains(x.Summary, "It opens .excalidraw, .excalidraw.json files beside a session") || !strings.Contains(strings.Join(x.Brings, "; "), "a card beside a session") {
		t.Errorf("a pane that opens files: %+v", x)
	}
}
