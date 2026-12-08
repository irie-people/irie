package core

import (
	"bufio"
	"bytes"
	"context"
	"math"
	"os"
	"os/exec"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/irie-people/irie/internal/ipc"
	"github.com/irie-people/irie/internal/localmodel"
	"github.com/irie-people/irie/internal/sysload"
)

// Memory is a cost too (DESIGN §6.3): every agent takes the machine's
// memory, and a local model takes gigabytes of it. The core measures what
// each session's processes take, what the models of Irie's own server
// take, and what the machine has free, every sampleEvery ticks.
const sampleEvery = 5

// availableStep rounds the free memory the header carries, and what the
// agents take, so it changes when they do and not with every page.
const availableStep = 100 << 20

// shownMemory is a session's memory as its row carries it: two significant
// figures, rounded down, about as a sidebar shows it. A process tree's
// resident size moves by a few pages every sample, and each move sent every
// client a frame for the row: on 2026-11-01, 96 of 168 rows that changed in
// 20 s had changed only in memory (docs/proposals/optimisation.md §2.1).
// Rounded down, a row never says more than the header's total.
func shownMemory(n int64) int64 {
	step := int64(1)
	for n/step >= 100 {
		step *= 10
	}
	return n / step * step
}

// sample measures memory and tells subscribers what changed. One runs at a
// time; the caller holds no lock.
func (c *Core) sample() {
	if !c.sampling.CompareAndSwap(false, true) {
		return
	}
	defer c.sampling.Store(false)
	defer c.perf.Since("sample", time.Now())
	c.mu.Lock()
	roots := map[string]int{}
	for id, x := range c.sessions {
		if p := c.snap.Pane(x.pane); p != nil && !p.Dead && p.PID > 0 {
			roots[id] = p.PID
		}
	}
	rt := c.runtimePane()
	own := c.cfg().Local.URL == "" && rt != nil && !rt.Dead
	// Irie's llama-server, by a key no session has.
	const llamaKey = "\x00llama"
	if _, lp := c.llamaRunning(); lp != nil && lp.PID > 0 {
		roots[llamaKey] = lp.PID
	}
	c.mu.Unlock()

	use := treeUsage(roots)
	llama := use[llamaKey].mem
	var local int64
	if own {
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		if loaded, err := (localmodel.Ollama{URL: c.ownURL(), HTTP: c.http}).Running(ctx); err == nil {
			for _, l := range loaded {
				local += l.Size
			}
		}
		cancel()
	}
	c.readMachine()
	load, loadErr := sysload.Read()
	room, roomErr := readRoom()
	c.mu.Lock()
	if loadErr == nil {
		c.load = load
	}
	if roomErr == nil {
		c.room = room
	}
	for id, x := range c.sessions {
		x.memory, x.cpu = use[id].mem, use[id].cpu
	}
	c.localMem, c.llamaMem = local, llama
	// While memory is short, Raffi rests idle cards (rest.go).
	c.restUnderPressure(time.Now())
	frames := c.changes()
	c.mu.Unlock()
	c.publish(frames)
	c.publishHeader()
	c.easeModels() // what Irie's own model servers hold for nobody goes (localhere.go)
}

// readRoom reads the swap's room on disk, or FakeRoomEnv's for a test
// core.
func readRoom() (sysload.Room, error) {
	if f, ok := fakeRoom(os.Getenv(FakeRoomEnv)); ok {
		return f, nil
	}
	return sysload.ReadRoom()
}

// roomNow is the swap's room as the last sample read it, or as it is now
// before the first sample. The caller holds no lock.
func (c *Core) roomNow() sysload.Room {
	c.mu.Lock()
	room := c.room
	c.mu.Unlock()
	if !room.Known() {
		room, _ = readRoom()
	}
	return room
}

// FakeRoomEnv names the swap's room for a test core, as
// "RAM/FREE/SWAP", each in GiB, such as "18/8/1": 18 GiB of RAM, 8 GiB
// free on the disk and 1 GiB of swap in use.
const FakeRoomEnv = "IRIE_FAKE_ROOM"

// fakeRoom reads FakeRoomEnv's value.
func fakeRoom(v string) (sysload.Room, bool) {
	f := strings.Split(v, "/")
	if len(f) != 3 {
		return sysload.Room{}, false
	}
	var n [3]int64
	for i, s := range f {
		x, err := strconv.ParseInt(s, 10, 64)
		if err != nil || x < 0 {
			return sysload.Room{}, false
		}
		n[i] = x * sysload.GiB
	}
	return sysload.Room{RAM: n[0], DiskFree: n[1], DiskTotal: max(n[1], 1000*sysload.GiB), SwapUsed: n[2], SwapTotal: n[2]}, true
}

// treeUse is what a process tree takes of the machine.
type treeUse struct {
	mem int64   // resident size, in bytes
	cpu float64 // its share of the CPUs, in percent of one, as ps averages it over the last seconds
}

// treeUsage returns what the process tree under each root takes, by key,
// from one run of ps: its memory, and its share of the CPUs, which tells
// Gabriel when the tab the user is on works the machine (gabriel.go).
func treeUsage(roots map[string]int) map[string]treeUse {
	out := map[string]treeUse{}
	if len(roots) == 0 {
		return out
	}
	ps := exec.Command("ps", "-A", "-o", "pid=,ppid=,rss=,%cpu=")
	// ps writes %cpu in the locale's numbers, such as 0,5 in German.
	ps.Env = append(os.Environ(), "LC_ALL=C")
	b, err := ps.Output()
	if err != nil {
		return out
	}
	procs, kids := parsePS(b)
	for key, root := range roots {
		var sum treeUse
		for todo := []int{root}; len(todo) > 0; {
			pid := todo[len(todo)-1]
			todo = append(todo[:len(todo)-1], kids[pid]...)
			sum.mem += procs[pid].mem
			sum.cpu += procs[pid].cpu
		}
		out[key] = sum
	}
	return out
}

// parsePS reads `ps -o pid=,ppid=,rss=,%cpu=`: each process's resident size
// in bytes (ps gives KiB) and share of a CPU, and each process's children.
// A share it cannot read, as in a locale that writes 0,5, counts as none,
// and the process's memory still counts.
func parsePS(b []byte) (procs map[int]treeUse, kids map[int][]int) {
	procs, kids = map[int]treeUse{}, map[int][]int{}
	sc := bufio.NewScanner(bytes.NewReader(b))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) != 4 {
			continue
		}
		pid, err1 := strconv.Atoi(f[0])
		ppid, err2 := strconv.Atoi(f[1])
		kb, err3 := strconv.ParseInt(f[2], 10, 64)
		if err1 != nil || err2 != nil || err3 != nil || pid == ppid {
			continue
		}
		cpu, _ := strconv.ParseFloat(strings.Replace(f[3], ",", ".", 1), 64)
		procs[pid] = treeUse{mem: kb << 10, cpu: cpu}
		kids[ppid] = append(kids[ppid], pid)
	}
	return procs, kids
}

// memoryNow is the machine's memory and what Irie's work takes of it. The
// caller holds c.mu.
func (c *Core) memoryNow() ipc.Memory {
	m := c.machine
	out := ipc.Memory{
		Total: m.Total, Available: m.Available / availableStep * availableStep,
		Local: c.localMem + c.llamaMem, Budget: localmodel.Budget(c.cfg().Local.MemoryGiB, m),
		Low: m.Total > 0 && m.Available < localmodel.Reserve(m),
	}
	for _, x := range c.sessions {
		out.Agents += x.memory
	}
	// Rounded to a step, as the free memory is: the agents' pages change
	// with every sample, and the header with them would be sent again each
	// time. Up, so the agents never take less than the rows say, nor
	// nothing while some run.
	out.Agents = (out.Agents + availableStep - 1) / availableStep * availableStep
	return out
}

// headerNow is the header subscribers see. The caller holds c.mu.
func (c *Core) headerNow() ipc.Header {
	cfg := c.cfg()
	h := ipc.Header{Version: c.version, RedOnDone: cfg.UI.RedOnDone, CloseWhenDone: cfg.Spawn.CloseWhenDone, HelperStyle: cfg.UI.HelperStyle,
		TerminalLinks: cfg.UI.TerminalLinks}
	if c.plan.FiveHour != nil || c.plan.SevenDay != nil {
		p := c.plan
		h.Plan = &p
	}
	if c.machine.Total > 0 {
		m := c.memoryNow()
		h.Memory = &m
	}
	h.Load = c.loadNow()
	h.Machine = c.mach
	h.Peers = c.peersInfo()
	h.Trod = c.trodHeader(c.awakeNow())
	h.Spaces = slices.Clone(c.spaces)
	h.Groups = slices.Clone(c.groups)
	h.VPN = c.vpnHeader(time.Now())
	h.Boost = c.boostHeader(time.Now())
	h.Theme = c.appColors
	h.Zen = c.zenHeader()
	h.Tells = c.tellsNow(time.Now())
	if r := cfg.Remote; r.Link != "" {
		label := r.LinkLabel
		if label == "" {
			label = "Links"
		}
		h.Link = &ipc.Link{Label: label, URL: r.Link}
	}
	return h
}

// loadNow is how busy the machine is, last read, or nil before the first
// read. The run queue is rounded to a whole CPU and the ptys in use to 8,
// so the header changes when the load does and not with every sample. The
// caller holds c.mu.
func (c *Core) loadNow() *ipc.Load {
	l := c.load
	if l.CPUs == 0 {
		return nil
	}
	return &ipc.Load{CPUs: l.CPUs, RunQueue: math.Round(l.RunQueue), Pressure: l.Pressure, PTYs: l.PTYs / 8 * 8, PTYMax: l.PTYMax}
}

// publishHeader sends a header frame to every subscriber when the header
// changed since the last one.
func (c *Core) publishHeader() {
	c.mu.Lock()
	h := c.headerNow()
	changed := !reflect.DeepEqual(h, c.lastHeader)
	c.lastHeader = h
	if changed {
		c.perf.Add("header.changed", 1)
	}
	subs := make([]*subscriber, 0, len(c.subs))
	for s := range c.subs {
		subs = append(subs, s)
	}
	c.mu.Unlock()
	if changed {
		for _, s := range subs {
			s.noteHeader()
		}
	}
}
