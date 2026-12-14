package tmux

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/testutil"
)

func TestMain(m *testing.M) { testutil.Main(m) }

var want = Want{Bin: "/opt/irie/bin/irie", SidebarWidth: 34, Version: "v1"}

// sound is a healthy layout: the core window, the sidebar and the placeholder
// in irie:0, and one agent window sized like the slot.
func sound() Snapshot {
	return Snapshot{Panes: []Pane{
		{Session: AgentsSession, WindowID: "@1", WindowIndex: 0, WindowPanes: 1, ID: "%0", Index: 0, Width: 80, Height: 24, WindowWidth: 80, WindowHeight: 24, Role: RoleCore},
		{Session: MainSession, WindowID: "@2", WindowIndex: 0, WindowPanes: 2, ID: "%1", Index: 0, Width: 34, Height: 24, WindowWidth: 80, WindowHeight: 24, Role: RoleUI, Version: "v1"},
		{Session: MainSession, WindowID: "@2", WindowIndex: 0, WindowPanes: 2, ID: "%2", Index: 1, Width: 45, Height: 24, WindowWidth: 80, WindowHeight: 24, Role: RolePlaceholder},
		{Session: AgentsSession, WindowID: "@3", WindowIndex: 1, WindowPanes: 1, ID: "%3", Index: 0, Width: 45, Height: 24, WindowWidth: 45, WindowHeight: 24, Role: RoleAgent, IrieSession: "s1"},
	}}
}

func edit(s Snapshot, id string, f func(*Pane)) Snapshot {
	out := Snapshot{Panes: slices.Clone(s.Panes), View: slices.Clone(s.View)}
	for i := range out.Panes {
		if out.Panes[i].ID == id {
			f(&out.Panes[i])
		}
	}
	return out
}

func drop(s Snapshot, id string) Snapshot {
	out := Snapshot{View: slices.Clone(s.View)}
	for _, p := range s.Panes {
		if p.ID != id {
			out.Panes = append(out.Panes, p)
		}
	}
	return out
}

// shown returns sound() with the agent %3 in the slot and the placeholder %2
// in the agent's window.
func shown() Snapshot {
	s := edit(sound(), "%2", func(p *Pane) {
		p.Session, p.WindowID, p.WindowIndex, p.WindowPanes, p.Index = AgentsSession, "@3", 1, 1, 0
		p.WindowWidth, p.WindowHeight = 45, 24
	})
	return edit(s, "%3", func(p *Pane) {
		p.Session, p.WindowID, p.WindowIndex, p.WindowPanes, p.Index = MainSession, "@2", 0, 2, 1
		p.WindowWidth, p.WindowHeight = 80, 24
	})
}

func first(cmds [][]string) string {
	if len(cmds) == 0 {
		return ""
	}
	return strings.Join(cmds[0], " ")
}

func TestPlanLeavesASoundLayoutAlone(t *testing.T) {
	if cmds := Plan(sound(), want); cmds != nil {
		t.Errorf("plan = %q", cmds)
	}
	if cmds := Plan(shown(), want); cmds != nil {
		t.Errorf("plan with an agent shown = %q", cmds)
	}
}

func TestPlanRepairs(t *testing.T) {
	s := sound()
	twoPlaceholders := Snapshot{Panes: append(slices.Clone(s.Panes),
		Pane{Session: AgentsSession, WindowID: "@5", WindowIndex: 2, WindowPanes: 1, ID: "%5", Width: 45, Height: 24, WindowWidth: 45, WindowHeight: 24, Role: RolePlaceholder})}
	extraInMain := Snapshot{Panes: append(slices.Clone(s.Panes),
		Pane{Session: MainSession, WindowID: "@2", WindowIndex: 0, WindowPanes: 3, ID: "%6", Index: 2, Width: 10, Height: 24, WindowWidth: 80, WindowHeight: 24, Role: RoleAgent, IrieSession: "s6"})}
	lonePlaceholder := edit(drop(s, "%3"), "%2", func(p *Pane) {
		p.Session, p.WindowID, p.WindowIndex, p.WindowPanes, p.Index = AgentsSession, "@4", 1, 1, 0
	})

	for _, c := range []struct {
		name string
		snap Snapshot
		want string
	}{
		{"no main session", drop(drop(s, "%1"), "%2"), "new-session -d -s " + brand.Slug},
		{"slot missing", drop(s, "%2"), "split-window -h -d -t %1"},
		{"slot missing, placeholder elsewhere", lonePlaceholder, "join-pane -h -d -s %2 -t %1"},
		{"sidebar missing", drop(s, "%1"), "split-window -h -b -d -t %2"},
		{"sidebar dead", edit(s, "%1", func(p *Pane) { p.Dead = true }), "respawn-pane -k -t %1"},
		{"sidebar too wide", edit(edit(s, "%1", func(p *Pane) { p.Width = 50 }), "%2", func(p *Pane) { p.Width = 29 }), "resize-pane -t %1 -x 34"},
		{"agent window size differs", edit(s, "%3", func(p *Pane) { p.WindowWidth, p.WindowHeight, p.Width, p.Height = 80, 24, 80, 24 }), "resize-window -t @3 -x 45 -y 24"},
		{"shown agent has no home", drop(shown(), "%2"), "new-window -d -t " + brand.Slug + "-agents: -n " + brand.Slug + "-home"},
		{"two placeholders", twoPlaceholders, "kill-pane -t %5"},
		{"extra pane in irie:0", extraInMain, "break-pane -d -s %6 -t " + brand.Slug + "-agents:"},
		{"dead placeholder", edit(s, "%2", func(p *Pane) { p.Dead = true }), "respawn-pane -k -t %2"},
	} {
		got := first(Plan(c.snap, want))
		if !strings.HasPrefix(got, c.want) {
			t.Errorf("%s: plan starts %q, want %q", c.name, got, c.want)
		}
	}
}

func TestPlanCreatesPanesWithRoles(t *testing.T) {
	cmds := Plan(drop(drop(sound(), "%1"), "%2"), want)
	joined := fmt.Sprint(cmds)
	for _, part := range []string{"/opt/irie/bin/irie ui --supervise", "@irie_role ui", "@irie_version v1"} {
		if !strings.Contains(joined, part) {
			t.Errorf("plan %q lacks %q", cmds, part)
		}
	}
}

func TestPlanRecordsThePlaceholdersVersion(t *testing.T) {
	cmds := fmt.Sprint(Plan(drop(sound(), "%2"), want))
	if !strings.Contains(cmds, "/opt/irie/bin/irie placeholder") || !strings.Contains(cmds, "@irie_version v1") {
		t.Errorf("plan = %s", cmds)
	}
}

func TestSwapInCommands(t *testing.T) {
	cmds, err := SwapIn(sound(), "%3", true)
	if err != nil {
		t.Fatal(err)
	}
	if want := [][]string{
		{"swap-pane", "-d", "-s", "%3", "-t", Slot},
		{"select-pane", "-t", Slot},
	}; !slices.EqualFunc(cmds, want, slices.Equal) {
		t.Errorf("show from the placeholder = %q", cmds)
	}

	// With an agent shown, it goes home first.
	s := Snapshot{Panes: append(shown().Panes,
		Pane{Session: AgentsSession, WindowID: "@7", WindowIndex: 3, WindowPanes: 1, ID: "%7", Width: 45, Height: 24, WindowWidth: 45, WindowHeight: 24, Role: RoleAgent, IrieSession: "s7"})}
	cmds, err = SwapIn(s, "%7", false)
	if err != nil {
		t.Fatal(err)
	}
	if want := [][]string{
		{"swap-pane", "-d", "-s", Slot, "-t", "%2"},
		{"swap-pane", "-d", "-s", "%7", "-t", Slot},
	}; !slices.EqualFunc(cmds, want, slices.Equal) {
		t.Errorf("show from another agent = %q", cmds)
	}

	// Showing what is already shown only focuses it.
	cmds, _ = SwapIn(shown(), "%3", true)
	if want := [][]string{{"select-pane", "-t", Slot}}; !slices.EqualFunc(cmds, want, slices.Equal) {
		t.Errorf("show of the shown agent = %q", cmds)
	}
	if _, err := SwapIn(sound(), "%99", false); err == nil {
		t.Error("no error for an unknown pane")
	}
}

// zoomedApp is sound() as the Mac app keeps it: the slot zoomed to the whole
// window, and the agent window sized like it.
func zoomedApp() Snapshot {
	s := edit(sound(), "%1", func(p *Pane) { p.Zoomed = true })
	s = edit(s, "%2", func(p *Pane) { p.Zoomed, p.Active, p.Width = true, true, 80 })
	return edit(s, "%3", func(p *Pane) { p.Width, p.WindowWidth = 80, 80 })
}

func TestPlanZoomsTheSlotForTheApp(t *testing.T) {
	app := want
	app.Zoom = true
	toggle := "resize-pane -Z -t " + Slot
	if got := first(Plan(sound(), app)); got != toggle {
		t.Errorf("zoom = %q, want %q", got, toggle)
	}
	if cmds := Plan(zoomedApp(), app); cmds != nil {
		t.Errorf("zoomed layout needs %q", cmds)
	}
	// The sidebar's width waits until the zoom ends.
	if cmds := Plan(edit(zoomedApp(), "%1", func(p *Pane) { p.Width = 44 }), app); cmds != nil {
		t.Errorf("zoomed layout with a wide sidebar needs %q", cmds)
	}
	// Another pane is zoomed: unzoom first.
	other := edit(edit(zoomedApp(), "%2", func(p *Pane) { p.Active = false }), "%1", func(p *Pane) { p.Active = true })
	if got := first(Plan(other, app)); got != toggle {
		t.Errorf("sidebar zoomed = %q, want %q", got, toggle)
	}
	// The app closed: unzoom.
	if got := first(Plan(zoomedApp(), want)); got != toggle {
		t.Errorf("unzoom = %q, want %q", got, toggle)
	}
}

func TestSwapInKeepsTheZoom(t *testing.T) {
	cmds, err := SwapIn(zoomedApp(), "%3", true)
	if err != nil {
		t.Fatal(err)
	}
	if want := [][]string{
		{"swap-pane", "-Z", "-d", "-s", "%3", "-t", Slot},
		{"select-pane", "-Z", "-t", Slot},
	}; !slices.EqualFunc(cmds, want, slices.Equal) {
		t.Errorf("show while zoomed = %q", cmds)
	}
}

func TestQuoteArgEndingInSemicolon(t *testing.T) {
	got := listArgs([][]string{{"display-message", "a;"}, {"set-option", "x", "y"}})
	want := []string{"display-message", `a\;`, ";", "set-option", "x", "y"}
	if !slices.Equal(got, want) {
		t.Errorf("args = %q, want %q", got, want)
	}
}

// Tests against a private tmux server.

func fakeBin(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "irie")
	if err := os.WriteFile(p, []byte("#!/bin/sh\nexec sleep 600\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func startServer(t *testing.T) (*Runner, Want) {
	t.Helper()
	bin := testutil.NeedTmux(t)
	e := testutil.NewEnv(t)
	fake := fakeBin(t)
	conf := filepath.Join(t.TempDir(), "tmux.conf")
	if err := os.WriteFile(conf, []byte(Conf(ConfOptions{FocusKey: "C-]", SidebarWidth: 34})), 0o600); err != nil {
		t.Fatal(err)
	}
	r := &Runner{Bin: bin, Socket: e.Socket}
	if err := r.StartServer(conf, []string{fake, "core"}); err != nil {
		t.Fatal(err)
	}
	return r, Want{Bin: fake, SidebarWidth: 34, Version: "v1"}
}

func settle(t *testing.T, r *Runner, w Want) Snapshot {
	t.Helper()
	for range 12 {
		s, err := r.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		cmds := Plan(s, w)
		if cmds == nil {
			return s
		}
		if _, err := r.RunList(cmds); err != nil {
			t.Fatalf("plan %q: %v", cmds, err)
		}
	}
	t.Fatal("layout did not settle")
	return Snapshot{}
}

func run(t *testing.T, r *Runner, args ...string) string {
	t.Helper()
	out, err := r.Run(args...)
	if err != nil {
		t.Fatalf("tmux %q: %v", args, err)
	}
	return strings.TrimSpace(out)
}

func TestOnlyStartServerStartsTheServer(t *testing.T) {
	bin := testutil.NeedTmux(t)
	e := testutil.NewEnv(t)
	r := &Runner{Bin: bin, Socket: e.Socket}
	// A layout repair with the server gone, as while it goes away under a
	// running core, fails and starts no server.
	plan := Plan(Snapshot{}, Want{Bin: fakeBin(t), SidebarWidth: 34, Version: "v1"})
	if _, err := r.RunList(plan); !errors.Is(err, ErrNoServer) {
		t.Errorf("a repair with no server: %v, want ErrNoServer", err)
	}
	if _, err := r.Snapshot(); !errors.Is(err, ErrNoServer) {
		t.Fatalf("a server runs after the repair: %v", err)
	}
	conf := filepath.Join(t.TempDir(), "tmux.conf")
	if err := os.WriteFile(conf, []byte(Conf(ConfOptions{FocusKey: "C-]", SidebarWidth: 34})), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := r.StartServer(conf, []string{fakeBin(t), "core"}); err != nil {
		t.Fatal(err)
	}
	if s, err := r.Snapshot(); err != nil || !s.HasSession(AgentsSession) {
		t.Errorf("after StartServer: %v, %+v", err, s)
	}
}

// A stopped server, as a chaos monkey or a swapped-out machine leaves it,
// holds every client that talks to it. Each command gives up at its
// deadline, and the server answers again once it runs.
func TestACommandToAStoppedServerGivesUpAtItsDeadline(t *testing.T) {
	r, _ := startServer(t)
	pid, err := strconv.Atoi(run(t, r, "display-message", "-p", "#{pid}"))
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Kill(pid, syscall.SIGSTOP); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { syscall.Kill(pid, syscall.SIGCONT) })
	short := *r
	short.Timeout = 300 * time.Millisecond
	start := time.Now()
	_, err = short.Run("list-sessions")
	if took := time.Since(start); !errors.Is(err, ErrTimeout) || took > 5*time.Second {
		t.Fatalf("list-sessions on a stopped server: %v after %s, want ErrTimeout at once", err, took)
	}
	if err := syscall.Kill(pid, syscall.SIGCONT); err != nil {
		t.Fatal(err)
	}
	if out := run(t, r, "list-sessions", "-F", "#{session_name}"); !strings.Contains(out, AgentsSession) {
		t.Errorf("after the server runs again: %q", out)
	}
}

func TestConfLoadsIntoTmux(t *testing.T) {
	r, _ := startServer(t)
	for _, c := range [][2]string{
		{"show-options -gv status", "off"},
		{"show-options -gv prefix", "None"},
		{"show-options -gv mouse", "on"},
		{"show-options -gv base-index", "0"},
		{"show-options -gwv pane-base-index", "0"},
		{"show-options -gwv remain-on-exit", "on"},
		{"show-options -gv history-limit", "50000"},
		{"show-options -gwv allow-passthrough", "on"},
		{"show-options -sv focus-events", "on"},
		{"show-options -sv extended-keys", "on"},
		{"show-options -gv set-titles", "on"},
		{"show-options -gv set-titles-string", brand.Name},
		{"show-options -sv escape-time", "10"},
		{"show-options -gwv window-size", "latest"},
	} {
		if got := run(t, r, strings.Fields(c[0])...); got != c[1] {
			t.Errorf("%s = %q, want %q", c[0], got, c[1])
		}
	}
	if got := run(t, r, "show-options", "-sv", "terminal-features"); !strings.Contains(got, "xterm*:extkeys") {
		t.Errorf("terminal-features = %q", got)
	}
	var binding string
	for _, line := range strings.Split(run(t, r, "list-keys", "-T", "root"), "\n") {
		if f := strings.Fields(line); len(f) > 3 && f[3] == "C-]" {
			binding = line
		}
	}
	if !strings.Contains(binding, "select-pane -t "+brand.Slug+":0.1") || !strings.Contains(binding, "select-pane -t "+brand.Slug+":0.0") ||
		!strings.Contains(binding, "window_zoomed_flag") || !strings.Contains(binding, "send-keys C-]") {
		t.Errorf("focus key binding = %q", binding)
	}
	if got := run(t, r, "show-hooks", "-g", "window-resized"); !strings.Contains(got, "resize-pane -t "+brand.Slug+":0.0 -x 34") || !strings.Contains(got, "window_zoomed_flag") {
		t.Errorf("window-resized hook = %q", got)
	}
}

func TestSnapshotReadsPaneOptions(t *testing.T) {
	r, _ := startServer(t)
	run(t, r, "set-option", "-p", "-t", AgentsSession+":0", "@irie_role", RoleCore)
	run(t, r, "set-option", "-p", "-t", AgentsSession+":0", "@irie_name", "core pane")
	s, err := r.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Panes) != 1 {
		t.Fatalf("panes = %+v", s.Panes)
	}
	p := s.Panes[0]
	if p.Session != AgentsSession || p.Role != RoleCore || p.Name != "core pane" || p.PID == 0 || !strings.HasPrefix(p.ID, "%") || !strings.HasPrefix(p.WindowID, "@") {
		t.Errorf("pane = %+v", p)
	}
}

// A name is text: tmux would replace #{…} in a window's name and run the
// command in #(…).
func TestLiteralKeepsAWindowsNameAsTyped(t *testing.T) {
	r, _ := startServer(t)
	name := "-v2 #{session_name} #(echo hi) ## #"
	run(t, r, "rename-window", "-t", AgentsSession+":0", "--", Literal(name))
	if got := run(t, r, "display-message", "-p", "-t", AgentsSession+":0", "#{window_name}"); got != name {
		t.Errorf("window name = %q, want %q", got, name)
	}
}

func TestSnapshotReadsNamesWithoutAUTF8Locale(t *testing.T) {
	r, _ := startServer(t)
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_CTYPE", "")
	t.Setenv("LANG", "C")
	name := "Café ☀ 日本"
	run(t, r, "set-option", "-p", "-t", AgentsSession+":0", "@irie_name", name)
	s, err := r.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Panes) != 1 || s.Panes[0].Name != name {
		t.Errorf("panes = %+v, want the name %q", s.Panes, name)
	}
}

func agentWindow(t *testing.T, r *Runner, w Want, id string) string {
	t.Helper()
	out, err := r.RunList([][]string{
		{"new-window", "-d", "-t", AgentsSession + ":", "-n", id, "-P", "-F", "#{pane_id}", "--", w.Bin},
		{"set-option", "-p", "-t", AgentsSession + ":=" + id, "@irie_role", RoleAgent},
		{"set-option", "-p", "-t", AgentsSession + ":=" + id, "@irie_session", id},
	})
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(out)
}

func paneByID(s Snapshot, id string) Pane {
	for _, p := range s.Panes {
		if p.ID == id {
			return p
		}
	}
	return Pane{}
}

func TestLayoutAndSwapInKeepSizes(t *testing.T) {
	r, w := startServer(t)
	s := settle(t, r, w)
	ui, slot := s.Sidebar(), s.SlotPane()
	if ui == nil || slot == nil || ui.Role != RoleUI || slot.Role != RolePlaceholder || ui.Width != 34 {
		t.Fatalf("layout: sidebar %+v slot %+v", ui, slot)
	}
	if n := len(s.Window(MainSession, 0)); n != 2 {
		t.Fatalf("irie:0 has %d panes", n)
	}

	a := agentWindow(t, r, w, "sa")
	b := agentWindow(t, r, w, "sb")
	s = settle(t, r, w)
	sizeA := [2]int{paneByID(s, a).Width, paneByID(s, a).Height}
	sizeB := [2]int{paneByID(s, b).Width, paneByID(s, b).Height}
	if want := [2]int{slot.Width, slot.Height}; sizeA != want || sizeB != want {
		t.Fatalf("agent sizes %v %v, slot %v", sizeA, sizeB, want)
	}

	show := func(id string, focus bool) Snapshot {
		t.Helper()
		s, err := r.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		cmds, err := SwapIn(s, id, focus)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := r.RunList(cmds); err != nil {
			t.Fatal(err)
		}
		s, err = r.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		return s
	}

	s = show(a, false)
	if got := s.SlotPane(); got == nil || got.ID != a {
		t.Fatalf("slot holds %+v, want %s", got, a)
	}
	s = show(b, true)
	if got := s.SlotPane(); got == nil || got.ID != b {
		t.Fatalf("slot holds %+v, want %s", got, b)
	}
	pa := paneByID(s, a)
	if pa.Session != AgentsSession || pa.WindowPanes != 1 {
		t.Errorf("A did not go home: %+v", pa)
	}
	if got := [2]int{pa.Width, pa.Height}; got != sizeA {
		t.Errorf("A resized from %v to %v", sizeA, got)
	}
	pb := paneByID(s, b)
	if got := [2]int{pb.Width, pb.Height}; got != sizeB {
		t.Errorf("B resized from %v to %v", sizeB, got)
	}
	if got := run(t, r, "display-message", "-p", "-t", MainSession+":0", "#{pane_index}"); got != "1" {
		t.Errorf("active pane after a focused show = %s, want 1", got)
	}
	if cmds := Plan(s, w); cmds != nil {
		t.Errorf("layout after swaps needs %q", cmds)
	}
}

func TestZoomedSlotFillsTheWindowThroughSwaps(t *testing.T) {
	r, w := startServer(t)
	w.Zoom = true
	s := settle(t, r, w)
	slot := s.SlotPane()
	if slot == nil || !slot.Zoomed || !slot.Active || slot.Width != slot.WindowWidth {
		t.Fatalf("slot = %+v", slot)
	}
	a := agentWindow(t, r, w, "sa")
	b := agentWindow(t, r, w, "sb")
	s = settle(t, r, w)
	if pa := paneByID(s, a); pa.Width != slot.Width || pa.Height != slot.Height {
		t.Fatalf("agent %+v is not the zoomed slot's size %dx%d", pa, slot.Width, slot.Height)
	}
	for _, id := range []string{a, b, a} {
		cmds, err := SwapIn(s, id, true)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := r.RunList(cmds); err != nil {
			t.Fatal(err)
		}
		if s, err = r.Snapshot(); err != nil {
			t.Fatal(err)
		}
		if got := s.SlotPane(); got == nil || got.ID != id || !got.Zoomed || got.Width != slot.Width {
			t.Fatalf("after showing %s the slot is %+v", id, got)
		}
	}
	if cmds := Plan(s, w); cmds != nil {
		t.Errorf("zoomed layout after swaps needs %q", cmds)
	}

	w.Zoom = false
	s = settle(t, r, w)
	if ui := s.Sidebar(); ui == nil || ui.Zoomed || ui.Width != 34 {
		t.Errorf("after the zoom the sidebar is %+v", ui)
	}
}

func TestKilledSlotIsRepaired(t *testing.T) {
	r, w := startServer(t)
	settle(t, r, w)
	run(t, r, "kill-pane", "-t", Slot)
	s := settle(t, r, w)
	if slot := s.SlotPane(); slot == nil || slot.Role != RolePlaceholder {
		t.Fatalf("slot after kill = %+v", slot)
	}

	// Kill the slot while an agent is shown: its placeholder comes back.
	a := agentWindow(t, r, w, "sa")
	s = settle(t, r, w)
	cmds, err := SwapIn(s, a, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.RunList(cmds); err != nil {
		t.Fatal(err)
	}
	run(t, r, "kill-pane", "-t", Slot)
	s = settle(t, r, w)
	if slot := s.SlotPane(); slot == nil || slot.Role != RolePlaceholder {
		t.Fatalf("slot after killing a shown agent = %+v", slot)
	}
	if n := len(s.ByRole(RolePlaceholder)); n != 1 {
		t.Errorf("%d placeholders", n)
	}
}

func TestSnapshotReadsTheCommandAndPasteMode(t *testing.T) {
	r, _ := startServer(t)
	run(t, r, "new-window", "-d", "-t", AgentsSession+":", "-n", "paste", "--", "/bin/sh", "-c", `printf '\033[?2004h'; exec sleep 600`)
	pane := func(window string) (Pane, bool) {
		s, err := r.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range s.Panes {
			if p.WindowID == window {
				return p, true
			}
		}
		return Pane{}, false
	}
	id := run(t, r, "display-message", "-p", "-t", AgentsSession+":=paste", "#{window_id}")
	// tmux says whether a pane asked for bracketed paste from 3.7 on (its
	// CHANGES); an older one, such as Ubuntu's 3.6, leaves the flag empty.
	known := run(t, r, "display-message", "-p", "-t", AgentsSession+":=paste", "#{bracket_paste_flag}") != ""
	testutil.Eventually(t, 5*time.Second, "the pane did not ask for bracketed paste", func() bool {
		p, ok := pane(id)
		return ok && (p.BracketPaste || !known) && p.Command == "sleep"
	})
	core := run(t, r, "display-message", "-p", "-t", AgentsSession+":0", "#{window_id}")
	// The core window runs a script that never asks for it.
	if p, ok := pane(core); !ok || p.BracketPaste || p.Command == "" {
		t.Errorf("core pane = %+v", p)
	}
}

// TestSnapshotCountsAttachedClients attaches a client from inside a second
// private server, which stands in for a terminal.
func TestSnapshotCountsAttachedClients(t *testing.T) {
	r, _ := startServer(t)
	s, err := r.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if n := s.Attached(AgentsSession); n != 0 {
		t.Errorf("%d clients before any attached", n)
	}
	term := r.Socket + "-term"
	t.Cleanup(func() { exec.Command(r.Bin, "-L", term, "kill-server").Run() })
	if out, err := exec.Command(r.Bin, "-L", term, "-f", "/dev/null", "new-session", "-d", "-s", "t", "-x", "80", "-y", "24", "--",
		"env", "-u", "TMUX", r.Bin, "-L", r.Socket, "attach-session", "-t", AgentsSession).CombinedOutput(); err != nil {
		t.Fatalf("attach a client: %v\n%s", err, out)
	}
	testutil.Eventually(t, 5*time.Second, "the client did not count as attached", func() bool {
		s, err := r.Snapshot()
		return err == nil && s.Attached(AgentsSession) == 1 && s.Attached(MainSession) == 0
	})
}

// split is shown() with the agent %3 home again and the view session made:
// its dead first pane, and %3's window linked and current there.
func split() Snapshot {
	s := sound()
	s.View = []Pane{
		{Session: ViewSession, WindowID: "@9", WindowIndex: 0, WindowPanes: 1, ID: "%9", Dead: true, Width: 45, Height: 24, WindowWidth: 45, WindowHeight: 24},
		{Session: ViewSession, WindowID: "@3", WindowIndex: 1, WindowPanes: 1, ID: "%3", Width: 45, Height: 24, WindowWidth: 45, WindowHeight: 24, Role: RoleAgent, IrieSession: "s1", WindowActive: true, WindowSize: "latest"},
	}
	return edit(s, "%3", func(p *Pane) { p.WindowSize = "latest" })
}

func TestPlanKeepsTheSplit(t *testing.T) {
	w := want
	w.Split = "%3"
	if cmds := Plan(split(), w); cmds != nil {
		t.Errorf("a sound split needs %q", cmds)
	}
	// The lead follows the view's client: its own size is left alone.
	wide := edit(split(), "%3", func(p *Pane) { p.Width, p.Height, p.WindowWidth, p.WindowHeight = 120, 40, 120, 40 })
	if cmds := Plan(wide, w); cmds != nil {
		t.Errorf("a lead at the view's size needs %q", cmds)
	}
	unlinked := split()
	unlinked.View = unlinked.View[:1]
	notCurrent := split()
	notCurrent.View[1].WindowActive = false
	other := split()
	other.Panes = append(other.Panes, Pane{Session: AgentsSession, WindowID: "@7", WindowIndex: 3, WindowPanes: 1, ID: "%7", Width: 45, Height: 24, WindowWidth: 45, WindowHeight: 24, Role: RoleAgent, IrieSession: "s7"})
	other.View = append(other.View, Pane{Session: ViewSession, WindowID: "@7", WindowIndex: 2, WindowPanes: 1, ID: "%7", Role: RoleAgent})
	manual := edit(split(), "%3", func(p *Pane) { p.WindowSize = "manual" })

	for _, c := range []struct {
		name string
		snap Snapshot
		want string
	}{
		{"the lead is in the slot", edit(shown(), "%3", func(p *Pane) {}), "swap-pane -d -s " + brand.Slug + ":0.1 -t %2"},
		{"no view session", sound(), "new-session -d -s " + brand.Slug + "-view -x 45 -y 24 -- true"},
		{"the lead's window is not linked", unlinked, "link-window -d -s @3 -t =" + brand.Slug + "-view:"},
		{"another window is current", notCurrent, "select-window -t =" + brand.Slug + "-view:@3"},
		{"another agent's window is linked", other, "unlink-window -t =" + brand.Slug + "-view:@7"},
		{"the lead's window has a fixed size", manual, "set-option -w -t @3 window-size latest"},
	} {
		if got := first(Plan(c.snap, w)); got != c.want {
			t.Errorf("%s: plan starts %q, want %q", c.name, got, c.want)
		}
	}

	// With no split the view session goes, and the lead takes the slot's
	// size again.
	if got := first(Plan(split(), want)); got != "kill-session -t ="+brand.Slug+"-view" {
		t.Errorf("no split: plan starts %q", got)
	}
	gone := wide
	gone.View = nil
	if got := first(Plan(gone, want)); got != "resize-window -t @3 -x 45 -y 24" {
		t.Errorf("after the split: plan starts %q", got)
	}
	// A split of a pane that is not an agent's is no split.
	w.Split = "%2"
	if got := first(Plan(split(), w)); got != "kill-session -t ="+brand.Slug+"-view" {
		t.Errorf("split of the placeholder: plan starts %q", got)
	}
}

func TestSnapshotKeepsTheViewApart(t *testing.T) {
	r, w := startServer(t)
	settle(t, r, w)
	a := agentWindow(t, r, w, "sa")
	w.Split = a
	s := settle(t, r, w)
	n := 0
	for _, p := range s.Panes {
		if p.ID == a {
			n++
		}
	}
	if n != 1 {
		t.Errorf("the lead is listed %d times in Panes", n)
	}
	if len(s.View) != 2 {
		t.Fatalf("view = %+v", s.View)
	}
	if got := paneByID(s, a); got.Session != AgentsSession || got.WindowSize != "latest" {
		t.Errorf("lead = %+v", got)
	}
}

// viewClient attaches a control-mode client of the given size to the view
// session, as the Mac app's split does with a terminal.
func viewClient(t *testing.T, r *Runner, cols, rows int) {
	t.Helper()
	cmd := exec.Command(r.Bin, "-L", r.Socket, "-C", "attach-session", "-t", "="+ViewSession)
	cmd.Env = WithoutEnv(os.Environ(), "TMUX", "TMUX_PANE")
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { in.Close(); cmd.Process.Kill(); cmd.Wait() })
	fmt.Fprintf(in, "refresh-client -C %dx%d\n", cols, rows)
}

func TestSplitSizesOnlyTheLead(t *testing.T) {
	r, w := startServer(t)
	w.Zoom = true
	settle(t, r, w)
	a := agentWindow(t, r, w, "sa")
	b := agentWindow(t, r, w, "sb")
	s := settle(t, r, w)
	slot := s.SlotPane()
	sizeB := [2]int{paneByID(s, b).Width, paneByID(s, b).Height}

	w.Split = a
	settle(t, r, w)
	viewClient(t, r, 61, 21)
	deadline := time.Now().Add(5 * time.Second)
	for {
		s = settle(t, r, w)
		if pa := paneByID(s, a); pa.Width == 61 && pa.Height == 21 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the lead is %+v, want 61x21", paneByID(s, a))
		}
		time.Sleep(50 * time.Millisecond)
	}
	if got := [2]int{paneByID(s, b).Width, paneByID(s, b).Height}; got != sizeB {
		t.Errorf("the split resized another agent from %v to %v", sizeB, got)
	}
	if got := s.SlotPane(); got == nil || got.Role != RolePlaceholder || !got.Zoomed || got.Width != slot.Width {
		t.Errorf("during the split the slot is %+v", got)
	}

	w.Split = ""
	s = settle(t, r, w)
	if len(s.View) != 0 {
		t.Errorf("the view session outlives the split: %+v", s.View)
	}
	if pa := paneByID(s, a); pa.Session != AgentsSession || pa.Width != slot.Width || pa.Height != slot.Height {
		t.Errorf("after the split the lead is %+v, want the slot's %dx%d", pa, slot.Width, slot.Height)
	}
}

// The window-resized hook keeps the sidebar's width. It fires for an agent's
// window too, as the core sizes one, and must leave the Mac app's zoom be.
func TestResizingAnAgentWindowKeepsTheZoom(t *testing.T) {
	r, w := startServer(t)
	w.Zoom = true
	settle(t, r, w)
	a := agentWindow(t, r, w, "sa")
	settle(t, r, w)
	run(t, r, "resize-window", "-t", a, "-x", "50", "-y", "20")
	time.Sleep(200 * time.Millisecond)
	if got := run(t, r, "display-message", "-p", "-t", MainSession+":0", "#{window_zoomed_flag}"); got != "1" {
		t.Errorf("after an agent window's resize irie:0 is zoomed %q", got)
	}
}

// The Mac app shows each session's terminal at its own size: narrower
// beside its panes. Every agent window keeps its session's size, and the
// shown agent's way home the slot's.
func TestPlanKeepsEachSessionsSize(t *testing.T) {
	app := want
	app.Zoom = true
	app.Size, app.Sizes = Size{80, 24}, map[string]Size{"s1": {50, 24}}
	if got, want := first(Plan(zoomedApp(), app)), "resize-window -t @3 -x 50 -y 24"; got != want {
		t.Errorf("an agent whose session shows its panes: %q, want %q", got, want)
	}
	narrow := edit(zoomedApp(), "%3", func(p *Pane) { p.Width, p.WindowWidth = 50, 50 })
	if cmds := Plan(narrow, app); cmds != nil {
		t.Errorf("each window at its session's size needs %q", cmds)
	}
	// One not listed takes Size, whatever the slot's.
	app.Sizes = nil
	if cmds := Plan(edit(narrow, "%2", func(p *Pane) { p.Width, p.WindowWidth = 50, 50 }), app); first(cmds) != "resize-window -t @3 -x 80 -y 24" {
		t.Errorf("an agent of no size of its own: %q", cmds)
	}
	// No sizes: every agent window at the slot's, as before.
	if got := first(Plan(narrow, Want{Bin: want.Bin, SidebarWidth: 34, Version: "v1", Zoom: true})); got != "resize-window -t @3 -x 80 -y 24" {
		t.Errorf("no sizes: %q", got)
	}
	// The window that holds the placeholder, the shown agent's way home,
	// keeps the slot's size.
	home := edit(shown(), "%2", func(p *Pane) { p.WindowWidth = 45 })
	app.Zoom, app.Sizes = false, map[string]Size{"s1": {45, 24}}
	if cmds := Plan(home, app); cmds != nil {
		t.Errorf("the shown agent's home needs %q", cmds)
	}
}

// A swap while the app is open gives the slot the size of the window coming
// in first, as the placeholder fills it, so that agent comes in at its own
// size; then irie:0 holds that size until it is let go of, and follows its
// client again.
func TestSwapInGivesTheSlotTheSizeOfTheSessionComingIn(t *testing.T) {
	s := edit(zoomedApp(), "%3", func(p *Pane) { p.Width, p.WindowWidth = 50, 50 })
	cmds, err := SwapIn(s, "%3", false)
	if err != nil {
		t.Fatal(err)
	}
	if want := [][]string{
		{"resize-window", "-t", MainSession + ":0", "-x", "50", "-y", "24"},
		{"swap-pane", "-Z", "-d", "-s", "%3", "-t", Slot},
	}; !slices.EqualFunc(cmds, want, slices.Equal) {
		t.Errorf("show a narrower session = %q", cmds)
	}
	// Not zoomed, as for the terminal sidebar, nothing is sized.
	if cmds, _ := SwapIn(edit(sound(), "%3", func(p *Pane) { p.WindowWidth = 50 }), "%3", false); len(cmds) != 1 {
		t.Errorf("show without the app = %q", cmds)
	}

	held := edit(zoomedApp(), "%1", func(p *Pane) { p.WindowSize = "manual" })
	app := want
	app.Zoom = true
	if got, want := first(Plan(held, app)), "set-option -w -t "+MainSession+":0 window-size latest"; got != want {
		t.Errorf("let go of irie:0: %q, want %q", got, want)
	}
	app.Hold = true
	if cmds := Plan(held, app); cmds != nil {
		t.Errorf("held, irie:0 needs %q", cmds)
	}
}

func TestEachSessionKeepsItsOwnSizeThroughSwaps(t *testing.T) {
	r, w := startServer(t)
	w.Zoom = true
	s := settle(t, r, w)
	slot := s.SlotPane()
	if slot == nil || slot.Width < 40 {
		t.Fatalf("slot = %+v", slot)
	}
	wide, narrow := Size{slot.Width, slot.Height}, Size{slot.Width - 20, slot.Height}
	a := agentWindow(t, r, w, "sa")
	b := agentWindow(t, r, w, "sb")
	w.Size, w.Sizes = wide, map[string]Size{"sa": narrow}
	s = settle(t, r, w)
	size := func(s Snapshot, id string) Size { p := paneByID(s, id); return Size{p.Width, p.Height} }
	if got := size(s, a); got != narrow {
		t.Fatalf("A, beside its panes, is %v, want %v", got, narrow)
	}
	if got := size(s, b); got != wide {
		t.Fatalf("B is %v, want %v", got, wide)
	}
	show := func(id string) Snapshot {
		t.Helper()
		s, err := r.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		cmds, err := SwapIn(s, id, true)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := r.RunList(cmds); err != nil {
			t.Fatal(err)
		}
		if s, err = r.Snapshot(); err != nil {
			t.Fatal(err)
		}
		return s
	}
	w.Hold = true
	for _, step := range []struct {
		id   string
		size Size
	}{{a, narrow}, {b, wide}, {a, narrow}} {
		s = show(step.id)
		got := s.SlotPane()
		if got == nil || got.ID != step.id || !got.Zoomed {
			t.Fatalf("after showing %s the slot is %+v", step.id, got)
		}
		if g := (Size{got.Width, got.Height}); g != step.size {
			t.Errorf("%s came in at %v, want its own %v", step.id, g, step.size)
		}
		// The layout is sound as it is: the other agent kept its size.
		if cmds := Plan(s, w); cmds != nil {
			t.Errorf("after showing %s the layout needs %q", step.id, cmds)
		}
	}
	if got := size(s, b); got != wide {
		t.Errorf("B at home is %v, want %v", got, wide)
	}
	// Let go of, irie:0 follows its client again; with none attached here
	// it keeps the size it has.
	w.Hold = false
	s = settle(t, r, w)
	if ui := s.Sidebar(); ui == nil || ui.WindowSize != "latest" {
		t.Errorf("irie:0 after the hold: %+v", ui)
	}
	if got := size(s, a); got != narrow {
		t.Errorf("A after the hold is %v, want %v", got, narrow)
	}
}
