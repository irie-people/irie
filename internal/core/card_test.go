package core

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/irie-people/irie/internal/config"
	"github.com/irie-people/irie/internal/ipc"
)

// TestTheCardOp: a card is asked of every Mac app open, for a session the
// core has, of a kind the app has; a plugin's card waits for its plugin;
// and with no app open it says so.
func TestTheCardOp(t *testing.T) {
	c := bareCore(t, config.Default())
	x := &session{id: "s0000000000c1", name: "inbox"}
	c.mu.Lock()
	c.sessions[x.id] = x
	c.mu.Unlock()
	if err := c.cardOp(ipc.CardArgs{Session: x.id, Kind: "fax"}); err == nil || !strings.Contains(err.Error(), "terminal, browser") {
		t.Errorf("an unknown kind: %v", err)
	}
	if err := c.cardOp(ipc.CardArgs{Session: "s0000000000zz", Kind: "terminal"}); err == nil || !strings.Contains(err.Error(), "No session") {
		t.Errorf("an unknown session: %v", err)
	}
	// A plugin's card waits for its plugin, and a build without the plugin
	// has no such card at all.
	if err := c.cardOp(ipc.CardArgs{Session: x.id, Kind: "markets"}); err == nil || marketsBuilt && !strings.Contains(err.Error(), "plugins on markets") || !marketsBuilt && !strings.Contains(err.Error(), `No card is called "markets"`) {
		t.Errorf("markets with its plugin off, or not built: %v", err)
	}
	if !mailBuilt {
		if err := c.cardOp(ipc.CardArgs{Session: x.id, Kind: "mail"}); err == nil || !strings.Contains(err.Error(), `No card is called "mail"`) {
			t.Errorf("mail in a build without it: %v", err)
		}
	}
	if obsidianBuilt {
		cfg := *c.cfg()
		cfg.Plugins.Obsidian = false
		c.useConfig(cfg)
		if err := c.cardOp(ipc.CardArgs{Session: x.id, Kind: "vault"}); err == nil || !strings.Contains(err.Error(), "plugins on obsidian") {
			t.Errorf("the vault with its plugin off: %v", err)
		}
		cfg.Plugins.Obsidian = true
		c.useConfig(cfg)
		if err := c.cardOp(ipc.CardArgs{Session: x.id, Kind: "vault"}); err == nil || !strings.Contains(err.Error(), "app is open") {
			t.Errorf("the vault, no app open: %v", err)
		}
	}
	if err := c.cardOp(ipc.CardArgs{Session: x.id, Kind: "terminal"}); err == nil || !strings.Contains(err.Error(), "app is open") {
		t.Errorf("no app open: %v", err)
	}

	raw, _ := json.Marshal(ipc.SubscribeArgs{View: ipc.ViewApp})
	frames, cancel, err := c.Subscribe(raw)
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()
	if err := c.cardOp(ipc.CardArgs{Session: x.id, Kind: "terminal"}); err != nil {
		t.Fatal(err)
	}
	deadline := time.After(5 * time.Second)
	for {
		select {
		case f := <-frames:
			if f.T != ipc.FrameCard {
				continue
			}
			if f.ID != x.id || f.Kind != "terminal" {
				t.Fatalf("card frame %+v", f)
			}
			b, _ := json.Marshal(f)
			if string(b) != `{"t":"card","id":"s0000000000c1","kind":"terminal"}` {
				t.Errorf("on the wire: %s", b)
			}
			return
		case <-deadline:
			t.Fatal("the app got no card frame")
		}
	}
}

// TestACodeCardCarriesItsFile: a code card names a file that exists, with
// where to put the cursor, and the app gets all three; a path the card
// can't open, or on a card that takes none, is refused.
func TestACodeCardCarriesItsFile(t *testing.T) {
	c := bareCore(t, config.Default())
	x := &session{id: "s0000000000c2", name: "editor"}
	c.mu.Lock()
	c.sessions[x.id] = x
	c.mu.Unlock()
	raw, _ := json.Marshal(ipc.SubscribeArgs{View: ipc.ViewApp})
	frames, cancel, err := c.Subscribe(raw)
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()

	dir := t.TempDir()
	good := filepath.Join(dir, "main.go")
	if err := os.WriteFile(good, []byte("package main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	big := filepath.Join(dir, "big.bin")
	f, err := os.Create(big)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(ipc.CardFileMax + 1); err != nil {
		t.Fatal(err)
	}
	f.Close()
	edge := filepath.Join(dir, "edge.bin")
	f, err = os.Create(edge)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(ipc.CardFileMax); err != nil {
		t.Fatal(err)
	}
	f.Close()
	link := filepath.Join(dir, "link.go")
	if err := os.Symlink(good, link); err != nil {
		t.Fatal(err)
	}

	for name, a := range map[string]ipc.CardArgs{
		"a missing file":      {Kind: "code", Path: filepath.Join(dir, "nope.go")},
		"a folder":            {Kind: "code", Path: dir},
		"a relative path":     {Kind: "code", Path: "main.go"},
		"an unclean path":     {Kind: "code", Path: dir + "/sub/../main.go"},
		"a too big file":      {Kind: "code", Path: big},
		"a path on a browser": {Kind: "browser", Path: good},
		"a negative line":     {Kind: "code", Path: good, Line: -1},
		"a negative column":   {Kind: "code", Path: good, Line: 1, Col: -2},
	} {
		a.Session = x.id
		err := c.cardOp(a)
		if err == nil || code(err) != ipc.CodeBadArgs {
			t.Errorf("%s: %v", name, err)
		}
	}

	next := func() ipc.Frame {
		t.Helper()
		deadline := time.After(5 * time.Second)
		for {
			select {
			case f := <-frames:
				if f.T == ipc.FrameCard {
					return f
				}
			case <-deadline:
				t.Fatal("the app got no card frame")
			}
		}
	}
	for _, p := range []string{good, link, edge} {
		if err := c.cardOp(ipc.CardArgs{Session: x.id, Kind: "code", Path: p, Line: 12, Col: 3}); err != nil {
			t.Fatalf("%s: %v", p, err)
		}
		fr := next()
		if fr.Kind != "code" || fr.Path != p || fr.Line != 12 || fr.Col != 3 {
			t.Errorf("card frame %+v", fr)
		}
	}
	if err := c.cardOp(ipc.CardArgs{Session: x.id, Kind: "code", Path: good, Line: 12, Col: 3}); err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(next())
	if want := `{"t":"card","id":"s0000000000c2","kind":"code","path":` + strconv.Quote(good) + `,"line":12,"col":3}`; string(b) != want {
		t.Errorf("on the wire: %s, want %s", b, want)
	}
	// A code card with no file is the session's code card.
	if err := c.cardOp(ipc.CardArgs{Session: x.id, Kind: "code"}); err != nil {
		t.Fatal(err)
	}
	b, _ = json.Marshal(next())
	if string(b) != `{"t":"card","id":"s0000000000c2","kind":"code"}` {
		t.Errorf("on the wire: %s", b)
	}
}

// TestAPluginCardShowsItsWebPane: a plugin's card names its web pane and
// the page it opens; `irie ctl open` sends a file a web pane opens to that
// pane's card, at the page for the file, and any other file to the code
// card, as it does while the plugin is off; and what can't show says why.
func TestAPluginCardShowsItsWebPane(t *testing.T) {
	c := bareCore(t, config.Default())
	if err := os.MkdirAll(c.paths.Plugins(), 0o700); err != nil {
		t.Fatal(err)
	}
	manifest := "title = \"Drawings\"\n\n[panes.drawings]\naddress = \"http://127.0.0.1:8686/\"\nopens = [\".excalidraw\"]\nopen = \"/?file={path}\"\n"
	if err := os.WriteFile(filepath.Join(c.paths.Plugins(), "drawings.toml"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	x := &session{id: "s0000000000c3", name: "sketch"}
	c.mu.Lock()
	c.sessions[x.id] = x
	c.mu.Unlock()
	raw, _ := json.Marshal(ipc.SubscribeArgs{View: ipc.ViewApp})
	frames, cancel, err := c.Subscribe(raw)
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()
	next := func() ipc.Frame {
		t.Helper()
		deadline := time.After(5 * time.Second)
		for {
			select {
			case f := <-frames:
				if f.T == ipc.FrameCard {
					return f
				}
			case <-deadline:
				t.Fatal("the app got no card frame")
			}
		}
	}

	if err := c.cardOp(ipc.CardArgs{Session: x.id, Kind: ipc.CardPlugin, Pane: "drawings"}); err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(next())
	if string(b) != `{"t":"card","id":"s0000000000c3","kind":"plugin","pane":"drawings.drawings","address":"http://127.0.0.1:8686/"}` {
		t.Errorf("on the wire: %s", b)
	}

	dir := t.TempDir()
	drawing := filepath.Join(dir, "Hall plan.excalidraw")
	gofile := filepath.Join(dir, "main.go")
	for _, p := range []string{drawing, gofile} {
		if err := os.WriteFile(p, []byte("{}\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.cardOp(ipc.CardArgs{Session: x.id, Kind: "code", Path: drawing, Line: 3, Pick: true}); err != nil {
		t.Fatal(err)
	}
	f := next()
	if want := "http://127.0.0.1:8686/?file=" + strings.ReplaceAll(url.QueryEscape(drawing), "+", "%20"); f.Kind != ipc.CardPlugin || f.Pane != "drawings.drawings" || f.Address != want || f.Path != "" || f.Line != 0 {
		t.Errorf("a drawing picked: %+v, want its page %s", f, want)
	}
	if err := c.cardOp(ipc.CardArgs{Session: x.id, Kind: "code", Path: gofile, Line: 3, Pick: true}); err != nil {
		t.Fatal(err)
	}
	if f := next(); f.Kind != "code" || f.Path != gofile || f.Line != 3 || f.Pane != "" {
		t.Errorf("a Go file picked: %+v", f)
	}
	if err := c.cardOp(ipc.CardArgs{Session: x.id, Kind: "code", Path: drawing}); err != nil {
		t.Fatal(err)
	}
	if f := next(); f.Kind != "code" || f.Path != drawing {
		t.Errorf("a drawing on the code card, as --code asks: %+v", f)
	}

	for name, a := range map[string]ipc.CardArgs{
		"no such pane":           {Kind: ipc.CardPlugin, Pane: "nope"},
		"a file it doesn't open": {Kind: ipc.CardPlugin, Pane: "drawings", Path: gofile},
		"a missing drawing":      {Kind: ipc.CardPlugin, Pane: "drawings", Path: filepath.Join(dir, "gone.excalidraw")},
		"a missing drawing too":  {Kind: "code", Path: filepath.Join(dir, "gone.excalidraw"), Pick: true},
	} {
		a.Session = x.id
		if err := c.cardOp(a); err == nil || code(err) != ipc.CodeBadArgs {
			t.Errorf("%s: %v", name, err)
		}
	}

	// Turned off, its card waits, and its files open as code.
	cfg := *c.cfg()
	cfg.Plugins.Manifests = map[string]bool{"drawings": false}
	c.useConfig(cfg)
	if err := c.cardOp(ipc.CardArgs{Session: x.id, Kind: ipc.CardPlugin, Pane: "drawings"}); err == nil || !strings.Contains(err.Error(), "is off") {
		t.Errorf("off: %v", err)
	}
	if err := c.cardOp(ipc.CardArgs{Session: x.id, Kind: "code", Path: drawing, Pick: true}); err != nil {
		t.Fatal(err)
	}
	if f := next(); f.Kind != "code" || f.Path != drawing {
		t.Errorf("a drawing picked while its plugin is off: %+v", f)
	}
}
