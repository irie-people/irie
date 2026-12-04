package schools

import (
	"slices"
	"strings"
	"testing"
)

// TestTheAmericanPie: the whole pie holds the sketch's twelve slices in its
// order, each one subject, a planned slice grey and empty, a built one
// what its own file builds; and every pie under a built slice keeps
// Common Schools' rules (TestThePies): its id under its parent's, or a pie
// of Common Schools' own inside Education; no id twice; a size above
// nothing and an amount to read; a unit and a title for a pie, and never
// a pie of one slice; a source and texts the page can name; and no two
// slices side by side on the whole pie in one colour.
func TestTheAmericanPie(t *testing.T) {
	ls := PieLenses()
	if len(ls) != 1 {
		t.Fatalf("%d lenses; want the whole pie alone", len(ls))
	}
	root := ls[0].Root
	if root.ID != ls[0].ID || !root.Every || root.Unit != "subjects" {
		t.Errorf("the whole pie: id %q, every %v, unit %q", root.ID, root.Every, root.Unit)
	}
	if len(PieSlices) != 12 || len(root.Parts) != len(PieSlices) {
		t.Fatalf("%d slices; the sketch has 12", len(root.Parts))
	}
	coloured := 0
	for i, p := range root.Parts {
		if p.Name != PieSlices[i] || p.ID != slug(PieSlices[i]) || p.Value != 1 {
			t.Errorf("slice %d: %q, %q, value %v; want %q, %q, 1", i, p.Name, p.ID, p.Value, PieSlices[i], slug(PieSlices[i]))
		}
		if _, ok := built[p.Name]; ok == p.Planned {
			t.Errorf("%s: built %v, planned %v", p.ID, ok, p.Planned)
		}
		if p.Planned && (len(p.Parts) > 0 || len(p.Also) > 0 || p.Figure != "Planned") {
			t.Errorf("%s: planned, yet it holds %d slices, %q", p.ID, len(p.Parts), p.Figure)
		}
		if !p.Planned {
			coloured++
		}
	}
	// The page gives the built slices the colours in turn, the planned
	// grey: past six a colour comes round again, so no two slices side by
	// side, the last beside the first, may take the same one.
	colours, slot := len(SliceColours().Light), 0
	slots := make([]int, len(root.Parts))
	for i, p := range root.Parts {
		slots[i] = -1
		if !p.Planned {
			slots[i] = slot % colours
			slot++
		}
	}
	for i := range slots {
		j := (i + 1) % len(slots)
		if slots[i] >= 0 && slots[i] == slots[j] && coloured > 1 {
			t.Errorf("%s and %s, side by side, take the same colour", root.Parts[i].ID, root.Parts[j].ID)
		}
	}
	for name := range built {
		if !slices.Contains(PieSlices, name) {
			t.Errorf("built %q isn't one of the sketch's slices", name)
		}
	}
	commonSchools := map[string]bool{}
	for _, l := range Lenses() {
		commonSchools[l.ID] = true
	}
	ids := map[string]bool{}
	walk(root, nil, func(n, parent *Node) {
		if ids[n.ID] {
			t.Errorf("%s twice", n.ID)
		}
		ids[n.ID] = true
		under := parent == nil || parent == root || strings.HasPrefix(n.ID, parent.ID+"/") ||
			parent.ID == "education" && commonSchools[n.ID]
		if !under {
			t.Errorf("%s isn't under %s", n.ID, parent.ID)
		}
		if strings.Contains(n.ID, "~") {
			t.Errorf("%s: ~ is the page's mark for a pie's rest", n.ID)
		}
		if n != root && n.Every {
			t.Errorf("%s: only the whole pie shows every slice", n.ID)
		}
		if n.Planned && parent != root {
			t.Errorf("%s: only the whole pie's slices are planned", n.ID)
		}
		if n.Name == "" || n.Figure == "" {
			t.Errorf("%s: name %q, figure %q", n.ID, n.Name, n.Figure)
		}
		if parent != nil && !(n.Value > 0) {
			t.Errorf("%s: value %v", n.ID, n.Value)
		}
		if len(n.Parts) == 1 {
			t.Errorf("%s: a pie of one slice", n.ID)
		}
		if len(n.Parts) > 0 && (n.Unit == "" || n.Title == "") {
			t.Errorf("%s: a pie with no unit or title", n.ID)
		}
		for _, id := range append([]string{n.Source}, n.More...) {
			if _, ok := SourceByID(id); id != "" && !ok {
				t.Errorf("%s: no source %q", n.ID, id)
			}
		}
		for _, id := range n.Texts {
			if _, ok := ByID(id); !ok {
				t.Errorf("%s: no text %q", n.ID, id)
			}
		}
	})
}

// TestEverySourceOnce: no two sources share an id, so a card names the
// one it means.
func TestEverySourceOnce(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range AllSources() {
		if seen[s.ID] {
			t.Errorf("source %s twice", s.ID)
		}
		seen[s.ID] = true
		if s.Title == "" || s.By == "" || !strings.HasPrefix(s.URL, "https://") || len(s.Read) != len("2006-01-02") {
			t.Errorf("source %s: %+v", s.ID, s)
		}
	}
}
