package web

import (
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	// shellList is sw.js's list of the files it keeps.
	shellList = regexp.MustCompile(`(?s)const SHELL = \[(.*?)\];`)
	// quoted is one entry of it.
	quoted = regexp.MustCompile(`'([^']*)'`)
	// moduleImport is a module's import of another of the app's, static
	// (import … from './x.js', import './x.js') or dynamic (import('./x.js')).
	moduleImport = regexp.MustCompile(`(?m)(?:^\s*import\s[^'"]*?|\bimport\(\s*)['"](\.{1,2}/[^'"]+)['"]`)
	// pageLink is a file the page itself loads.
	pageLink = regexp.MustCompile(`<(?:link|script)\b[^>]*\b(?:href|src)="([^"]+)"`)
)

// TestTheServiceWorkerKeepsEveryFileTheAppLoads: the app opens from the
// service worker's copy while the machine that served it can't be reached,
// and then says so. A module it imports that isn't kept fails every module
// above it, and the phone shows a white page instead, as js/zen.js did in
// December 2026. So every module app.js reaches, and every file the page
// loads, is in sw.js's list and preloaded by the page; and everything on
// the list exists.
func TestTheServiceWorkerKeepsEveryFileTheAppLoads(t *testing.T) {
	read := func(name string) string {
		t.Helper()
		b, err := fs.ReadFile(FS, name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	m := shellList.FindStringSubmatch(read("sw.js"))
	if m == nil {
		t.Fatal("sw.js has no SHELL list")
	}
	kept := map[string]bool{}
	for _, q := range quoted.FindAllStringSubmatch(m[1], -1) {
		name := path.Clean(q[1])
		if name == "." {
			continue // the scope itself: the page, as index.html
		}
		kept[name] = true
		if _, err := fs.Stat(FS, name); err != nil {
			t.Errorf("sw.js keeps %s, which the app doesn't have", name)
		}
	}

	page := read("index.html")
	var preloaded []string
	for _, l := range pageLink.FindAllStringSubmatch(page, -1) {
		name := path.Clean(l[1])
		if strings.Contains(l[0], `rel="modulepreload"`) {
			preloaded = append(preloaded, name)
		}
		if !kept[name] {
			t.Errorf("index.html loads %s, which sw.js doesn't keep", name)
		}
	}

	// Every module app.js reaches, through every import.
	reached := map[string]bool{}
	for todo := []string{"app.js"}; len(todo) > 0; {
		name := todo[0]
		todo = todo[1:]
		if reached[name] {
			continue
		}
		reached[name] = true
		for _, imp := range moduleImport.FindAllStringSubmatch(read(name), -1) {
			todo = append(todo, path.Join(path.Dir(name), imp[1]))
		}
	}
	if !reached["js/zen.js"] || !reached["js/net.js"] {
		t.Fatalf("the imports were not followed: %v", reached)
	}
	for name := range reached {
		if !kept[name] {
			t.Errorf("the app imports %s, which sw.js doesn't keep: without the machine, the app is a white page", name)
		}
		if name != "app.js" && !slices.Contains(preloaded, name) {
			t.Errorf("the app imports %s, which index.html doesn't preload", name)
		}
	}
}
