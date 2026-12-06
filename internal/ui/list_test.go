package ui

import (
	"reflect"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/ipc"
)

// repoSessions are sessions in three repos, two of them called irie, and
// one in none, started in the order given.
func repoSessions() []ipc.Session {
	rows := []ipc.Session{
		{ID: "s1", Name: "web-fix", Repo: "/home/alice/code/website", State: ipc.StateWorking},
		{ID: "s2", Name: "scratch-notes", State: ipc.StateIdle},
		{ID: "s3", Name: "irie-theme", Repo: "/home/alice/code/irie", State: ipc.StateNeedsYou, Detail: "Asks: may it run rm -rf build?"},
		{ID: "s4", Name: "fork-docs", Repo: "/home/alice/forks/irie", State: ipc.StateDone},
		{ID: "s5", Name: "web-copy", Repo: "/home/alice/code/website", State: ipc.StateFailed},
		{ID: "s6", Name: "irie-tests", Repo: "/home/alice/code/irie", State: ipc.StateStarting},
	}
	for i := range rows {
		rows[i].Created = now.Add(-time.Duration(len(rows)-i) * time.Minute)
		rows[i].Cwd = "/home/alice/code"
	}
	return rows
}

func repoModel(t *testing.T, w, h int) Model {
	t.Helper()
	m, _ := newModel(t, w, h, 0)
	m = send(m, FrameMsg{Frame: ipc.Frame{T: ipc.FrameSnapshot, Sessions: repoSessions(), Header: &ipc.Header{}}})
	return send(m, keyMsg("esc"))
}

// outline is the list's entries: a group as "▾ title count" and a session
// by its name.
func outline(m Model) []string {
	var out []string
	for _, it := range m.items() {
		switch it.kind {
		case itemGroup:
			arrow := "▾ "
			if it.group.folded {
				arrow = "▸ "
			}
			out = append(out, arrow+it.group.title)
		default:
			out = append(out, entryName(m, it))
		}
	}
	return out
}

// The Repo view, where the sidebar opens: a group per repo, named by its
// folder and told apart by the parent folder when two share a name, in the
// order their first session started, then Not in a repo, then Outside Irie.
// Sessions keep their start order, so a state change moves nothing.
func TestTheRepoViewGroupsByRepo(t *testing.T) {
	m := repoModel(t, 34, 80)
	m = send(m, outsideFrame(outsideSessions(1), ""))
	if m.view != byRepo {
		t.Fatalf("the sidebar opens in %v", m.view)
	}
	want := []string{
		"▾ website", "web-fix", "web-copy",
		"▾ code/irie", "irie-theme", "irie-tests",
		"▾ forks/irie", "fork-docs",
		"▾ Not in a repo", "scratch-notes",
		"▾ Outside " + brand.Name, "outside-00",
	}
	if got := outline(m); !reflect.DeepEqual(got, want) {
		t.Errorf("outline %q, want %q", got, want)
	}
	if list := listText(t, m); list[0] != "▾ website 2" {
		t.Errorf("first header %q, want its count", list[0])
	}
	before := listText(t, m)
	rows := repoSessions()
	rows[0].State, rows[2].State = ipc.StateDone, ipc.StateWorking
	for i := range rows[:3] {
		m = send(m, FrameMsg{Frame: ipc.Frame{T: ipc.FrameUpsert, Session: &rows[i]}})
	}
	if got := outline(m); !reflect.DeepEqual(got, want) {
		t.Errorf("after state changes the outline is %q", got)
	}
	if after := listText(t, m); len(after) != len(before) {
		t.Errorf("state changes moved lines: %d → %d", len(before), len(after))
	}
}

func TestRepoNamesTellReposApart(t *testing.T) {
	got := repoNames([]string{"/home/alice/code/irie", "/home/alice/forks/irie", "/home/alice/code/website", "/srv/a/x/api", "/srv/b/x/api"})
	want := map[string]string{
		"/home/alice/code/irie": "code/irie", "/home/alice/forks/irie": "forks/irie", "/home/alice/code/website": "website",
		"/srv/a/x/api": "a/x/api", "/srv/b/x/api": "b/x/api",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("names %v, want %v", got, want)
	}
}

// The List view: one list in the core's order, with no header, so a state
// change moves nothing. v switches, and so does a click on a tab.
func TestTheListViewKeepsOneOrder(t *testing.T) {
	m := repoModel(t, 34, 80)
	m = send(m, keyMsg("v"))
	if m.view != byList {
		t.Fatalf("v left the view at %v", m.view)
	}
	want := []string{"web-fix", "scratch-notes", "irie-theme", "fork-docs", "web-copy", "irie-tests"}
	if got := outline(m); !reflect.DeepEqual(got, want) {
		t.Errorf("outline %q, want %q", got, want)
	}
	before := listText(t, m)
	rows := repoSessions()
	rows[0].State, rows[2].State, rows[3].State = ipc.StateDone, ipc.StateWorking, ipc.StateNeedsYou
	for i := range rows[:4] {
		m = send(m, FrameMsg{Frame: ipc.Frame{T: ipc.FrameUpsert, Session: &rows[i]}})
	}
	if got := outline(m); !reflect.DeepEqual(got, want) {
		t.Errorf("after state changes the outline is %q", got)
	}
	if after := listText(t, m); len(after) != len(before) {
		t.Errorf("state changes moved lines: %d → %d", len(before), len(after))
	}
	// The selection stays on its session across views.
	m = selectNamed(t, m, "fork-docs")
	m = send(m, keyMsg("v"))
	if m.view != byRepo || selectedName(m) != "fork-docs" {
		t.Errorf("view %v, selection %s", m.view, selectedName(m))
	}
	m = send(m, keyMsg("v"))
	if m.view != byList || selectedName(m) != "fork-docs" {
		t.Errorf("view %v, selection %s", m.view, selectedName(m))
	}
	m = send(m, keyMsg("v"))
	// Clicks on the tabs, under the header's two lines.
	lines, y := screen(t, m), m.tabsTop()
	if y != 2 || lines[y] != "  List │ Repo                     " {
		t.Fatalf("tab bar on line %d: %q", y, lines[y])
	}
	m = send(m, tea.MouseClickMsg{X: strings.Index(lines[y], "List"), Y: y, Button: tea.MouseLeft})
	if m.view != byList {
		t.Errorf("a click on List left the view at %v", m.view)
	}
	m = send(m, tea.MouseClickMsg{X: strings.Index(lines[y], "Repo") - 2, Y: y, Button: tea.MouseLeft})
	if m.view != byRepo {
		t.Errorf("a click on Repo left the view at %v", m.view)
	}
	// The tab in use is on the selection fill.
	raw := strings.Split(m.View().Content, "\n")[y]
	if c := cells(raw); c[strings.Index(lines[y], "List")].bg != rgb(m.pal.sidebar) || c[11].bg != rgb(m.pal.selection) {
		t.Errorf("tabs: List on %s, Repo on %s", c[2].bg, c[11].bg)
	}
}

// parkedSessions are repoSessions with web-copy, which failed, and
// scratch-notes parked.
func parkedSessions() []ipc.Session {
	rows := repoSessions()
	rows[1].Parked, rows[4].Parked = true, true
	return rows
}

// Parked comes after the view's groups, in either view, and before Outside
// Irie; a parked session shows only there. It starts folded, so what is
// parked is out of sight. Its title is red while one of them needs you, and
// folded it says how many do.
func TestParkedComesLast(t *testing.T) {
	m := repoModel(t, 34, 80)
	m = send(m, FrameMsg{Frame: ipc.Frame{T: ipc.FrameSnapshot, Sessions: parkedSessions(), Header: &ipc.Header{}}})
	m = send(m, outsideFrame(outsideSessions(1), ""))
	want := []string{
		"▾ website", "web-fix",
		"▾ code/irie", "irie-theme", "irie-tests",
		"▾ forks/irie", "fork-docs",
		"▸ Parked",
		"▾ Outside " + brand.Name, "outside-00",
	}
	if got := outline(m); !reflect.DeepEqual(got, want) {
		t.Errorf("Repo view %q, want %q", got, want)
	}
	if row := screen(t, m)[lineOf(t, m, "Parked")]; !strings.Contains(row, "▸ Parked  2 · 1 needs you") {
		t.Errorf("folded header %q", row)
	}
	m = selectNamed(t, m, "Parked")
	m = send(m, keyMsg("enter"))
	want = []string{
		"▾ website", "web-fix",
		"▾ code/irie", "irie-theme", "irie-tests",
		"▾ forks/irie", "fork-docs",
		"▾ Parked", "scratch-notes", "web-copy",
		"▾ Outside " + brand.Name, "outside-00",
	}
	if got := outline(m); !reflect.DeepEqual(got, want) {
		t.Errorf("Repo view, Parked open: %q, want %q", got, want)
	}
	m = send(m, keyMsg("v"))
	want = []string{
		"web-fix", "irie-theme", "fork-docs", "irie-tests",
		"▾ Parked", "scratch-notes", "web-copy",
		"▾ Outside " + brand.Name, "outside-00",
	}
	if got := outline(m); !reflect.DeepEqual(got, want) {
		t.Errorf("List view %q, want %q", got, want)
	}
	y := lineOf(t, m, "Parked")
	if row := screen(t, m)[y]; !strings.Contains(row, "▾ Parked  2") {
		t.Errorf("header %q", row)
	}
	// The colour of the P of Parked.
	title := func() string {
		y := lineOf(t, m, "Parked")
		line := screen(t, m)[y]
		x := len([]rune(line[:strings.Index(line, "Parked")]))
		return cells(strings.Split(m.View().Content, "\n")[y])[x].fg
	}
	if title() != rgb(m.pal.needs) {
		t.Errorf("Parked's title is %s with a failed session in it, want red", title())
	}
	m = selectNamed(t, m, "Parked")
	m = send(m, keyMsg("enter"))
	if row := screen(t, m)[lineOf(t, m, "Parked")]; !strings.Contains(row, "▸ Parked  2 · 1 needs you") {
		t.Errorf("folded header %q", row)
	}
	if got := statusText(t, m); !strings.Contains(got, "z unparks one") {
		t.Errorf("the details on Parked say %q", got)
	}
	// Both views have Parked, so its header stays selected across them.
	m = send(m, keyMsg("v"))
	if m.view != byRepo || selectedName(m) != "Parked" {
		t.Errorf("view %v, selection %s", m.view, selectedName(m))
	}
	m = send(m, keyMsg("v"))
	// With nothing in it that needs you, its title is ink.
	rows := parkedSessions()
	rows[4].State = ipc.StateExited
	m = send(m, FrameMsg{Frame: ipc.Frame{T: ipc.FrameUpsert, Session: &rows[4]}})
	if title() != rgb(m.pal.ink) {
		t.Errorf("Parked's title is %s with nothing in it that needs you", title())
	}
	if row := screen(t, m)[lineOf(t, m, "Parked")]; strings.Contains(row, "needs you") {
		t.Errorf("folded header %q", row)
	}
	// With nothing parked, there is no Parked.
	m = send(m, FrameMsg{Frame: ipc.Frame{T: ipc.FrameSnapshot, Sessions: repoSessions(), Header: &ipc.Header{}}})
	if got := strings.Join(outline(m), " "); strings.Contains(got, "Parked") {
		t.Errorf("outline %q", got)
	}
}

// A header folds its group and unfolds it again, from Enter, Space or a
// click. Folded, it says how many inside need you, in red, and the arrows
// walk only what shows.
func TestGroupsFold(t *testing.T) {
	m := repoModel(t, 34, 80)
	m = selectNamed(t, m, "code/irie")
	m = send(m, keyMsg("enter"))
	if got := outline(m); !reflect.DeepEqual(got[3:5], []string{"▸ code/irie", "▾ forks/irie"}) {
		t.Fatalf("after Enter: %q", got)
	}
	y := lineOf(t, m, "▸ code/irie")
	if row := screen(t, m)[y]; !strings.Contains(row, "▸ code/irie  2 · 1 needs you") {
		t.Errorf("folded header %q", row)
	}
	raw := strings.Split(m.View().Content, "\n")[y]
	if !hasFG(raw, m.pal.needs) {
		t.Errorf("the folded header's needs-you count is not red: %q", raw)
	}
	m = send(m, keyMsg("down"))
	if selectedName(m) != "forks/irie" {
		t.Errorf("down from a folded header went to %s", selectedName(m))
	}
	m = send(m, keyMsg("up"))
	m = send(m, keyMsg("space"))
	if got := outline(m); got[3] != "▾ code/irie" || got[4] != "irie-theme" {
		t.Errorf("after Space: %q", got)
	}
	// A click on a header selects and folds it.
	m = click(m, 4, lineOf(t, m, "website"))
	if selectedName(m) != "website" || outline(m)[0] != "▸ website" {
		t.Errorf("after a click: selection %s, outline %q", selectedName(m), outline(m))
	}
	// Folding the group of the selected session puts the selection on its
	// header.
	m = selectNamed(t, m, "fork-docs")
	m.fold("repo:/home/alice/forks/irie")
	if selectedName(m) != "forks/irie" {
		t.Errorf("folded around the selection, which is now on %s", selectedName(m))
	}
	// A frame from the core keeps a group folded.
	rows := repoSessions()
	m = send(m, FrameMsg{Frame: ipc.Frame{T: ipc.FrameUpsert, Session: &rows[3]}})
	if !strings.Contains(strings.Join(outline(m), " "), "▸ forks/irie") {
		t.Errorf("an upsert unfolded a group: %q", outline(m))
	}
}

// The card under the pointer takes the hover fill, and so does an entry or
// a tab; the margins and the rest of the sidebar light nothing, and the
// light goes out when the pane loses focus.
func TestHoverLightsWhatIsUnderThePointer(t *testing.T) {
	m := repoModel(t, 34, 30)
	fill := func(y int) string { return cells(strings.Split(m.View().Content, "\n")[y])[4].bg }
	y := lineOf(t, m, "irie-tests")
	if fill(y) != rgb(m.pal.card) {
		t.Fatalf("a quiet card on %s", fill(y))
	}
	m = send(m, tea.MouseMotionMsg{X: 10, Y: y + 1})
	if m.hover != sessionKey("s6") || fill(y) != rgb(m.pal.hover) || fill(y+1) != rgb(m.pal.hover) {
		t.Errorf("hover %q, card on %s", m.hover, fill(y))
	}
	if fill(lineOf(t, m, "web-fix")) != rgb(m.pal.selection) {
		t.Errorf("the selected card lost its fill to the hover")
	}
	m = send(m, tea.MouseMotionMsg{X: 0, Y: y})
	if m.hover != "" || fill(y) != rgb(m.pal.card) {
		t.Errorf("in the margin: hover %q", m.hover)
	}
	m = send(m, tea.MouseMotionMsg{X: 10, Y: y})
	m = send(m, tea.BlurMsg{})
	if m.hover != "" {
		t.Errorf("after the pane lost focus: hover %q", m.hover)
	}
	// A header and a tab.
	m = send(m, tea.MouseMotionMsg{X: 6, Y: lineOf(t, m, "code/irie")})
	if m.hover != "repo:/home/alice/code/irie" {
		t.Errorf("over a header: hover %q", m.hover)
	}
	m = send(m, tea.MouseMotionMsg{X: 3, Y: m.tabsTop()})
	if raw := strings.Split(m.View().Content, "\n")[m.tabsTop()]; m.hover != tabKey(byList) || cells(raw)[3].bg != rgb(m.pal.hover) {
		t.Errorf("over the List tab: hover %q", m.hover)
	}
	m = send(m, tea.MouseMotionMsg{X: 3, Y: 0})
	if m.hover != "" {
		t.Errorf("over the header: hover %q", m.hover)
	}
	// The wheel scrolls under the pointer and keeps what it is over lit.
	m = send(m, tea.MouseWheelMsg{X: 10, Y: 6, Button: tea.MouseWheelDown})
	if it, _, _ := m.at(6); m.hover != m.items()[it].key {
		t.Errorf("after the wheel: hover %q", m.hover)
	}
}

// A card has the state's glyph, the name and the age, then what it does,
// then up to three of its helpers and how many more there are.
func TestCardsShowTheirHelpers(t *testing.T) {
	m := repoModel(t, 34, 40)
	rows := repoSessions()
	rows[0].Detail = "Running the tests"
	for _, kind := range []string{"Explore", "Plan", "", "general-purpose", "Explore"} {
		rows[0].Subagents = append(rows[0].Subagents, ipc.Subagent{Type: kind, Detail: "Reading DESIGN.md"})
	}
	rows[0].Subagents[1].NeedsYou, rows[0].Subagents[1].Detail = true, "Asks: may it edit go.mod?"
	m = send(m, FrameMsg{Frame: ipc.Frame{T: ipc.FrameUpsert, Session: &rows[0]}})
	y := lineOf(t, m, "web-fix")
	got := screen(t, m)[y-1 : y+7]
	want := []string{
		" ╭──────────────────────────────╮ ",
		" │ ◐ web-fix                 6m │ ",
		" │ Running the tests            │ ",
		" │ ↳ Explore  Reading DESIGN.md │ ",
		" │ ↳ Plan  Asks: may it edit g… │ ",
		" │ ↳ agent  Reading DESIGN.md   │ ",
		" │ and 2 more                   │ ",
		" ╰──────────────────────────────╯ ",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("card:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if raw := strings.Split(m.View().Content, "\n")[y+3]; !hasFG(raw, m.pal.needs) {
		t.Errorf("a helper that needs you is not red: %q", raw)
	}
}

// Narrow panes, and lists too short for a card, draw one-line rows in the
// same palette, so DESIGN §4.1's edge cases hold; a growing command bar
// never turns cards into rows.
func TestSmallPanesFallBackToRows(t *testing.T) {
	for _, c := range []struct {
		w, h    int
		compact bool
	}{
		{34, 30, false}, {34, 15, false}, {24, 30, false},
		{34, 14, true}, {23, 30, true}, {34, 8, true}, {34, 5, true}, {34, 3, true},
	} {
		m := repoModel(t, c.w, c.h)
		if m.compact() != c.compact {
			t.Errorf("%d×%d: compact %v, want %v", c.w, c.h, m.compact(), c.compact)
			continue
		}
		lines := screen(t, m)
		if len(lines) != c.h || !strings.Contains(lines[0], brand.Name) {
			t.Errorf("%d×%d: %d lines, header %q", c.w, c.h, len(lines), lines[0])
		}
		if m.listHeight() < 1 {
			t.Errorf("%d×%d: no list row", c.w, c.h)
		}
		if c.compact {
			for i, l := range lines[m.listTop() : m.listTop()+m.listHeight()] {
				if strings.ContainsAny(l, "╭╰") {
					t.Errorf("%d×%d: list line %d is a card's border: %q", c.w, c.h, i, l)
				}
			}
			if m.listHeight() > 1 {
				if y := lineOf(t, m, "web-fix"); !strings.HasPrefix(lines[y], "▌◐ web-fix") {
					t.Errorf("%d×%d: row %q", c.w, c.h, lines[y])
				}
			}
		}
	}
	m := repoModel(t, 34, 15)
	m = send(m, keyMsg("tab"))
	for range 7 {
		m = send(m, keyMsg("ctrl+j"))
	}
	if m.compact() {
		t.Error("a growing command bar turned the cards into rows")
	}
}

// Under spawn.close_when_done a finished session closes itself: the header
// has no To verify count. Both views show every session until it goes.
func TestCloseWhenDoneDropsTheCount(t *testing.T) {
	m := repoModel(t, 100, 80)
	m = send(m, FrameMsg{Frame: ipc.Frame{T: ipc.FrameHeader, Header: &ipc.Header{CloseWhenDone: true}}})
	if header := screen(t, m)[0]; strings.Contains(header, "to verify") || !strings.Contains(header, "working") {
		t.Errorf("header %q", header)
	}
	for range 2 {
		if got := strings.Join(outline(m), " "); !strings.Contains(got, "fork-docs") {
			t.Errorf("the %v view lost the done session: %s", m.view, got)
		}
		m = send(m, keyMsg("v"))
	}
}

// A paired machine's sessions wait under a header of their own, after
// Parked and before Outside Irie, in both views, in the core's order (DESIGN
// §2.8); parked, one goes into Parked with the rest. Under the header a
// card leaves out where it runs, which the header says, but still says
// when its machine isn't answering; in Parked it keeps it.
func TestAnotherMachinesSessionsHaveAGroupOfTheirOwn(t *testing.T) {
	down := time.Date(2026, 11, 1, 10, 41, 0, 0, time.UTC)
	m, _ := newModel(t, 60, 60, 0)
	m = send(m, FrameMsg{Frame: ipc.Frame{T: ipc.FrameSnapshot, Header: &ipc.Header{}, Sessions: []ipc.Session{
		{ID: "s1", Name: "web-fix", Repo: "/home/alice/code/website", State: ipc.StateWorking, Detail: "Editing main.go", Created: now, Order: 0},
		{ID: "s2", Name: "old-notes", State: ipc.StateDone, Parked: true, Created: now, Order: 1},
		{ID: "Asahi/s1", Name: "fix the build", Repo: "/home/alice/code/website", State: ipc.StateWorking, Detail: "on Asahi · running go test", Host: "Asahi", Created: now, Order: 2},
		{ID: "Asahi/s2", Name: "write the docs", State: ipc.StateIdle, Detail: "Asahi isn't answering · idle", Host: "Asahi", HostDown: &down, Created: now, Order: 3},
		{ID: "Asahi/s3", Name: "spike", State: ipc.StateDone, Detail: "on Asahi · done", Host: "Asahi", Parked: true, Created: now, Order: 4},
	}}})
	m = send(m, outsideFrame(outsideSessions(1), ""))
	m = send(m, keyMsg("esc"))
	for _, c := range []struct {
		view listView
		want []string
	}{
		{byRepo, []string{"▾ website", "web-fix", "▸ Parked", "▾ On Asahi", "fix the build", "write the docs", "▾ Outside " + brand.Name, "outside-00"}},
		{byList, []string{"web-fix", "▸ Parked", "▾ On Asahi", "fix the build", "write the docs", "▾ Outside " + brand.Name, "outside-00"}},
	} {
		if m.view != c.view {
			m = send(m, keyMsg("v"))
		}
		if got := outline(m); !reflect.DeepEqual(got, c.want) {
			t.Errorf("the %v view's outline is %q, want %q", c.view, got, c.want)
		}
	}
	view := strings.Join(screen(t, m), "\n")
	for _, want := range []string{"On Asahi  2", "running go test", "Asahi isn't answering · "} {
		if !strings.Contains(view, want) {
			t.Errorf("no %q in\n%s", want, view)
		}
	}
	if strings.Contains(view, "on Asahi · ") {
		t.Errorf("a card under On Asahi says where it runs again:\n%s", view)
	}
	m = send(m, keyMsg("Z"))
	if got, want := outline(m)[:4], []string{"web-fix", "▾ Parked", "old-notes", "spike"}; !reflect.DeepEqual(got, want) {
		t.Errorf("with Parked open the outline starts %q, want %q", got, want)
	}
	if view := strings.Join(screen(t, m), "\n"); !strings.Contains(view, "on Asahi · done") {
		t.Errorf("the parked card doesn't say where it runs:\n%s", view)
	}
}

// Your groups, in the List view: each where the first of its sessions is,
// under a header that folds it, with the rest of its sessions after it,
// and the sessions of none between your groups with no header. A parked
// session of a group waits in Parked; the Repo view groups by repo alone.
func TestTheListViewDrawsYourGroups(t *testing.T) {
	m := repoModel(t, 34, 80)
	m = send(m, keyMsg("v"))
	rows := repoSessions()
	// web-fix, scratch-notes, irie-theme, fork-docs, web-copy, irie-tests:
	// scratch-notes and web-copy in Steak, fork-docs in Gigbot, irie-tests
	// in a group the header no longer lists.
	rows[1].Group, rows[4].Group, rows[3].Group, rows[5].Group = "g1", "g1", "g2", "gone"
	head := &ipc.Header{Groups: []ipc.Group{{ID: "g1", Name: "Steak"}, {ID: "g2", Name: "Gigbot"}}}
	m = send(m, FrameMsg{Frame: ipc.Frame{T: ipc.FrameSnapshot, Sessions: rows, Header: head}})
	want := []string{"web-fix", "▾ Steak", "scratch-notes", "web-copy", "irie-theme", "▾ Gigbot", "fork-docs", "irie-tests"}
	if got := outline(m); !reflect.DeepEqual(got, want) {
		t.Errorf("outline %q, want %q", got, want)
	}
	if y := lineOf(t, m, "Steak"); !strings.Contains(screen(t, m)[y], "▾ Steak  2") {
		t.Errorf("Steak's header %q", screen(t, m)[y])
	}
	m.fold(userKey("g1"))
	if got := outline(m); !reflect.DeepEqual(got[:3], []string{"web-fix", "▸ Steak", "irie-theme"}) {
		t.Errorf("folded: %q", got)
	}
	m.fold(userKey("g1"))
	// A parked one waits in Parked, out of its group.
	rows[4].Parked = true
	m = send(m, FrameMsg{Frame: ipc.Frame{T: ipc.FrameUpsert, Session: &rows[4]}})
	if got := outline(m); !reflect.DeepEqual(got[:4], []string{"web-fix", "▾ Steak", "scratch-notes", "irie-theme"}) || got[len(got)-1] != "▸ Parked" {
		t.Errorf("with web-copy parked: %q", got)
	}
	// The Repo view leaves your groups out.
	m = send(m, keyMsg("v"))
	if got := strings.Join(outline(m), " "); strings.Contains(got, "Steak") || strings.Contains(got, "Gigbot") {
		t.Errorf("the Repo view draws your groups: %q", got)
	}
}

// treeRows are repoSessions in your groups, groups inside groups, in the
// order the core keeps them: web-fix in none, scratch-notes in Clients,
// irie-theme in Acme inside Clients, fork-docs in Clients after Acme,
// web-copy in Garden inside Home, which holds nothing of its own, and
// irie-tests in none.
func treeRows() ([]ipc.Session, *ipc.Header) {
	rows := repoSessions()
	rows[1].Group, rows[2].Group, rows[3].Group, rows[4].Group = "g1", "g2", "g1", "g4"
	return rows, &ipc.Header{Groups: []ipc.Group{
		{ID: "g1", Name: "Clients"},
		{ID: "g2", Name: "Acme", Parent: "g1"},
		{ID: "g3", Name: "Home"},
		{ID: "g4", Name: "Garden", Parent: "g3"},
	}}
}

// treeOutline is the outline treeRows draw with every group open.
var treeOutline = []string{"web-fix", "▾ Clients", "scratch-notes", "▾ Acme", "irie-theme", "fork-docs", "▾ Home", "▾ Garden", "web-copy", "irie-tests"}

// treeModel is a w×h sidebar in the List view, showing treeRows.
func treeModel(t *testing.T, w, h int) Model {
	t.Helper()
	m := repoModel(t, w, h)
	m = send(m, keyMsg("v"))
	rows, head := treeRows()
	return send(m, FrameMsg{Frame: ipc.Frame{T: ipc.FrameSnapshot, Sessions: rows, Header: head}})
}

// column is the screen column where s starts on the first line that
// holds it.
func column(t *testing.T, m Model, s string) int {
	t.Helper()
	line := screen(t, m)[lineOf(t, m, s)]
	return len([]rune(line[:strings.Index(line, s)]))
}

// Your groups hold groups, as folders hold folders. Each is drawn where
// the first session in it is, one of a group inside it too, under a header
// a step in from the header of the group around it, with its own sessions
// a step in from its header and the groups inside it where their first
// sessions are. A group that holds only groups has a header all the same,
// and a group's sessions after a group inside it go on after that group,
// with no header of their own. Rows out of the core's order draw the same
// tree.
func TestTheListViewDrawsGroupsInsideGroups(t *testing.T) {
	// How many steps in each entry is drawn.
	steps := map[string]int{
		"web-fix": 0, "Clients": 0, "scratch-notes": 1, "Acme": 1, "irie-theme": 2,
		"fork-docs": 1, "Home": 0, "Garden": 1, "web-copy": 2, "irie-tests": 0,
	}
	for _, c := range []struct {
		w, h        int
		title, name int // where a header's title and a session's name start, at the top of the list
	}{{34, 80, 4, 5}, {22, 40, 3, 3}} {
		m := treeModel(t, c.w, c.h)
		if m.compact() != (c.w < cardMinWidth) {
			t.Fatalf("%d×%d: compact %v", c.w, c.h, m.compact())
		}
		if got := outline(m); !reflect.DeepEqual(got, treeOutline) {
			t.Fatalf("%d×%d: outline %q, want %q", c.w, c.h, got, treeOutline)
		}
		for _, it := range m.items() {
			name := entryName(m, it)
			want := c.name + indentStep*steps[name]
			if it.kind == itemGroup {
				want = c.title + indentStep*steps[name]
			}
			if got := column(t, m, name); got != want {
				t.Errorf("%d×%d: %s starts at column %d, want %d:\n%s", c.w, c.h, name, got, want, strings.Join(screen(t, m), "\n"))
			}
		}
	}
	m := treeModel(t, 34, 80)
	rows, head := treeRows()
	rows[3], rows[4] = rows[4], rows[3]
	m = send(m, FrameMsg{Frame: ipc.Frame{T: ipc.FrameSnapshot, Sessions: rows, Header: head}})
	if got := outline(m); !reflect.DeepEqual(got, treeOutline) {
		t.Errorf("with fork-docs after web-copy: outline %q, want %q", got, treeOutline)
	}
}

// A header counts every session in its group, those of the groups inside
// it too, and folded, how many of them need you. The details of a group
// inside another are titled by its path, and name it by its name, or by
// its path while a group nearer the top has the name.
func TestAGroupCountsWhatIsInsideIt(t *testing.T) {
	m := treeModel(t, 34, 80)
	row := func(title string) string { return screen(t, m)[lineOf(t, m, title)] }
	for title, want := range map[string]string{"Clients": "▾ Clients  3", "Acme": "▾ Acme  1", "Home": "▾ Home  1", "Garden": "▾ Garden  1"} {
		if got := row(title); !strings.Contains(got, want) {
			t.Errorf("header %q, want %q", got, want)
		}
	}
	m.fold(userKey("g1"))
	m.fold(userKey("g3"))
	for title, want := range map[string]string{"Clients": "▸ Clients  3 · 1 needs you", "Home": "▸ Home  1 · 1 needs you"} {
		if got := row(title); !strings.Contains(got, want) {
			t.Errorf("folded header %q, want %q", got, want)
		}
	}
	m.fold(userKey("g3"))
	m = selectNamed(t, m, "Garden")
	got := statusText(t, m)
	for _, want := range []string{"Home / Garden", "1 session · 1 needs you", ":group Garden puts one in", ":nest NAME nests this group", "Enter folds it"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in the details: %q", want, got)
		}
	}
	m = selectNamed(t, m, "Home")
	if got := statusText(t, m); strings.Contains(got, " / ") || !strings.Contains(got, ":group Home puts one in") {
		t.Errorf("the details of a group at the top: %q", got)
	}
	// Another Garden at the top of the list.
	_, head := treeRows()
	head.Groups = append(head.Groups, ipc.Group{ID: "g5", Name: "Garden"})
	m = send(m, FrameMsg{Frame: ipc.Frame{T: ipc.FrameHeader, Header: head}})
	m = selectNamed(t, m, "Garden")
	if got := statusText(t, m); !strings.Contains(got, ":group Home/Garden ") {
		t.Errorf("the details of a Garden inside Home, with another at the top: %q", got)
	}
	// The status strip of a shorter pane says the path too.
	m = treeModel(t, 34, 16)
	m = selectNamed(t, m, "Acme")
	if got := statusText(t, m); !strings.HasPrefix(got, "Clients / Acme · 1 session") {
		t.Errorf("the status strip on Acme says %q", got)
	}
}

// Folding a group hides all it holds, the groups inside it too; a folded
// group inside an open one shows just its header. A selection inside the
// group folded goes to its header, the arrows walk only what shows, and
// showing a session unfolds every group around it.
func TestFoldingAGroupHidesTheGroupsInsideIt(t *testing.T) {
	m := treeModel(t, 34, 80)
	m.fold(userKey("g2"))
	want := []string{"web-fix", "▾ Clients", "scratch-notes", "▸ Acme", "fork-docs", "▾ Home", "▾ Garden", "web-copy", "irie-tests"}
	if got := outline(m); !reflect.DeepEqual(got, want) {
		t.Errorf("Acme folded: %q, want %q", got, want)
	}
	m = selectNamed(t, m, "fork-docs")
	m.fold(userKey("g1"))
	want = []string{"web-fix", "▸ Clients", "▾ Home", "▾ Garden", "web-copy", "irie-tests"}
	if got := outline(m); !reflect.DeepEqual(got, want) || selectedName(m) != "Clients" {
		t.Errorf("Clients folded: %q, selection %s", got, selectedName(m))
	}
	m = send(m, keyMsg("down"))
	if selectedName(m) != "Home" {
		t.Errorf("down from folded Clients went to %s", selectedName(m))
	}
	// Open again, Clients shows Acme as it was, folded.
	m = send(m, keyMsg("up"))
	m = send(m, keyMsg("enter"))
	if got := outline(m); !reflect.DeepEqual(got[:5], []string{"web-fix", "▾ Clients", "scratch-notes", "▸ Acme", "fork-docs"}) {
		t.Errorf("Clients open again: %q", got)
	}
	// A session in a group inside the group folded.
	m = selectNamed(t, m, "web-copy")
	m.fold(userKey("g3"))
	if selectedName(m) != "Home" {
		t.Errorf("folded Home around web-copy, and the selection is on %s", selectedName(m))
	}
	m.fold(userKey("g1"))
	m.unfoldFor("s3")
	want = []string{"web-fix", "▾ Clients", "scratch-notes", "▾ Acme", "irie-theme", "fork-docs", "▸ Home", "irie-tests"}
	if got := outline(m); !reflect.DeepEqual(got, want) {
		t.Errorf("after unfolding for irie-theme: %q, want %q", got, want)
	}
	// A frame from the core keeps a group folded.
	rows, head := treeRows()
	m = send(m, FrameMsg{Frame: ipc.Frame{T: ipc.FrameSnapshot, Sessions: rows, Header: head}})
	if got := outline(m); !reflect.DeepEqual(got, want) {
		t.Errorf("after a frame: %q, want %q", got, want)
	}
}

// The List view draws a session under its lead a step in, with a ↳ by its
// name as by a helper's, and one under that a step further; the Repo view
// draws none.
func TestTheListViewDrawsASessionUnderItsLead(t *testing.T) {
	rows := repoSessions()
	rows[1].Lead, rows[2].Lead = "s1", "s2"
	steps := map[string]int{"web-fix": 0, "scratch-notes": 1, "irie-theme": 2, "fork-docs": 0}
	for _, c := range []struct{ w, h, name int }{{34, 80, 5}, {22, 40, 3}} {
		m := repoModel(t, c.w, c.h)
		m = send(m, keyMsg("v"))
		m = send(m, FrameMsg{Frame: ipc.Frame{T: ipc.FrameSnapshot, Sessions: rows, Header: &ipc.Header{}}})
		for name, n := range steps {
			if got, want := column(t, m, name), c.name+indentStep*n; got != want {
				t.Errorf("%d×%d: %s starts at column %d, want %d:\n%s", c.w, c.h, name, got, want, strings.Join(screen(t, m), "\n"))
			}
			if line := screen(t, m)[lineOf(t, m, name)]; strings.Contains(line, "↳") != (n > 0) {
				t.Errorf("%d×%d: %s's line %q", c.w, c.h, name, line)
			}
		}
		// The Repo view sorts by repo and draws no lead.
		m = send(m, keyMsg("v"))
		for _, it := range m.items() {
			if it.kind == itemSession && m.indent(it) != 0 {
				t.Errorf("%d×%d: the Repo view draws %s %d in", c.w, c.h, m.sessions[it.s].Name, m.indent(it))
			}
		}
	}
}
