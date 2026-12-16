package main

import (
	"testing"

	"github.com/irie-people/irie/internal/ipc"
)

// TestCardArgsNameAPluginsWebPane: a kind of the app's own asks for its
// card; any other name asks for a plugin's web pane by that name, which
// the core looks up.
func TestCardArgsNameAPluginsWebPane(t *testing.T) {
	if a := cardArgs("s1", "terminal"); a != (ipc.CardArgs{Session: "s1", Kind: "terminal"}) {
		t.Errorf("terminal: %+v", a)
	}
	for _, name := range []string{"excalidraw", "excalidraw.excalidraw"} {
		if a := cardArgs("s1", name); a != (ipc.CardArgs{Session: "s1", Kind: ipc.CardPlugin, Pane: name}) {
			t.Errorf("%s: %+v", name, a)
		}
	}
}
