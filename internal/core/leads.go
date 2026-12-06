package core

// Under a lead (DESIGN §4.1). A session may go under another of this
// machine's sessions, its lead, and the sidebars draw it a step in under
// the lead's card, as they draw a card's helpers, though it is a session
// of its own. A session an agent starts with irie ctl spawn goes under
// that agent's session, and a delegated subtask under the session that
// handed it on; you put one under another, or take it out, by a drag or
// :lead, and undo takes that back (§4.5).
//
// A session under a lead shares its place: its space, Pinned, Parked or
// the rest, and its group. Whatever moves a lead, a drag, a pin or park,
// a group or space of yours, or undo, moves those under it too, and the
// order keeps them just after it, each with those under it (together). A
// session moved on its own, without its lead, comes out from under it, and
// its step keeps the lead for undo (leftLead). One whose lead closes stays
// where it is, on its own, until the lead opens again. Leads are in the
// journal (ui.led), which a restarted core replays.

import (
	"fmt"
	"slices"

	"github.com/irie-people/irie/internal/event"
	"github.com/irie-people/irie/internal/ipc"
)

// actLead is the action kind of the lead op (undo.go): undo puts the
// session back under the lead it was under, or none, in the place it
// left, and redo where the op put it.
const actLead = "lead"

// leftLead is the key of a step's data that keeps the lead its session
// came out from under, when the step moved it on its own: undo puts it
// back under that lead, and redo takes it out again (relead); leftAt, the
// sessions that came after it there (nextOf), where undo puts it back
// among those under the lead (reseat).
const (
	leftLead = "left_lead"
	leftAt   = "left_at"
)

// loosened is a session an op took out from under its lead (loosen): the
// lead, and the sessions that came after it under it.
type loosened struct {
	lead string
	at   []string
}

func init() {
	registerAction(actLead, actionKind{verb: "move",
		label: leadLabel,
		undo:  effect{check: checkLead("from", "was"), do: doLead("from", "was")},
		redo:  effect{check: checkLead("to", "now"), do: doLead("to", "now")}})
}

// leadLabel is a lead step's label: `put "worker" under "lead"`, or `take
// "worker" out from under "lead"`.
func leadLabel(a action) string {
	if a.str("to") != "" {
		return fmt.Sprintf("put %q under %q", a.Name, a.str("to_name"))
	}
	return fmt.Sprintf("take %q out from under %q", a.Name, a.str("from_name"))
}

// samePlace reports whether x is drawn where l is: in the same space, in
// Pinned, Parked or the rest with it, and in the same group. The caller
// holds c.mu.
func (c *Core) samePlace(x, l *session) bool {
	return c.spaceOf(x) == c.spaceOf(l) && x.track.pinned == l.track.pinned &&
		x.track.parked == l.track.parked && c.groupOf(x) == c.groupOf(l)
}

// directLead is the session x was put under, while it is open, in x's
// place and not x itself; nil otherwise. The caller holds c.mu.
func (c *Core) directLead(x *session) *session {
	if x == nil || x.track.lead == "" || x.track.lead == x.id {
		return nil
	}
	if l := c.sessions[x.track.lead]; l != nil && c.samePlace(x, l) {
		return l
	}
	return nil
}

// leadOf is the session x is under, as its row says it: its lead while
// that is open and in x's place, with x no more than ipc.MaxLeadDepth
// leads deep and in no ring of leads; "" for none. The caller holds c.mu.
func (c *Core) leadOf(x *session) string {
	l := c.directLead(x)
	if l == nil {
		return ""
	}
	chain := []*session{x, l}
	for y := c.directLead(l); y != nil; y = c.directLead(y) {
		if slices.Contains(chain, y) || len(chain) > ipc.MaxLeadDepth {
			return ""
		}
		chain = append(chain, y)
	}
	return l.id
}

// crewOf are the sessions under session id, those under them included.
// The caller holds c.mu.
func (c *Core) crewOf(id string) map[string]bool {
	crew := map[string]bool{}
	for next := []string{id}; len(next) > 0; {
		var more []string
		for _, y := range c.sessions {
			if y.track.lead != "" && y.id != id && !crew[y.id] && slices.Contains(next, y.track.lead) && c.leadOf(y) == y.track.lead {
				crew[y.id] = true
				more = append(more, y.id)
			}
		}
		next = more
	}
	return crew
}

// blockOfLead is session id with those under it, in the list's order. The
// caller holds c.mu.
func (c *Core) blockOfLead(id string) []string {
	crew := c.crewOf(id)
	out := []string{id}
	for _, s := range c.fullOrder() {
		if crew[s] {
			out = append(out, s)
		}
	}
	return out
}

// leadDepth is how many leads deep x is: 0 for one under none. The caller
// holds c.mu.
func (c *Core) leadDepth(x *session) int {
	n := 0
	for l := c.leadOf(x); l != "" && n <= ipc.MaxLeadDepth; l = c.leadOf(c.sessions[l]) {
		n++
	}
	return n
}

// leadHeight is how many leads deep those under x go below it: 0 when
// none is. The caller holds c.mu.
func (c *Core) leadHeight(x *session) int {
	d, h := c.leadDepth(x), 0
	for s := range c.crewOf(x.id) {
		h = max(h, c.leadDepth(c.sessions[s])-d)
	}
	return h
}

// isUnder reports whether session id is x, or under x as the sessions were
// put, whether or not their rows show it: putting x under id would make a
// ring. The caller holds c.mu.
func (c *Core) isUnder(id string, x *session) bool {
	for n := 0; id != "" && n <= 2*ipc.MaxLeadDepth+2; n++ {
		if id == x.id {
			return true
		}
		y := c.sessions[id]
		if y == nil {
			return false
		}
		id = y.track.lead
	}
	return false
}

// setLead puts x under session lead, or under none for "", and reports
// whether that changed anything. It moves nothing itself: the order keeps
// those under a lead just after it (together). The caller holds c.mu.
func (c *Core) setLead(x *session, lead, source string) bool {
	if x == nil || x.track.lead == lead {
		return false
	}
	c.record(x, event.Event{Source: source, Kind: event.UILed, Data: map[string]any{"lead": lead}})
	return true
}

// crewTogether is ids with each session's crew just after it, as the
// sidebars draw them: those under a lead in the order they have, each with
// its own. Those under no lead keep their order. The caller holds c.mu.
func (c *Core) crewTogether(ids []string) []string {
	in := make(map[string]bool, len(ids))
	for _, s := range ids {
		in[s] = true
	}
	lead := map[string]string{}
	kids := map[string][]string{}
	for _, s := range ids {
		if l := c.leadOf(c.sessions[s]); l != "" && in[l] {
			lead[s] = l
			kids[l] = append(kids[l], s)
		}
	}
	if len(lead) == 0 {
		return ids
	}
	out := make([]string, 0, len(ids))
	var emit func(string)
	emit = func(s string) {
		out = append(out, s)
		for _, k := range kids[s] {
			emit(k)
		}
	}
	for _, s := range ids {
		if lead[s] == "" {
			emit(s)
		}
	}
	return out
}

// rootsOf are those of ids under none of the others, nor under one under
// them: the rest go with them anyway. The caller holds c.mu.
func (c *Core) rootsOf(ids []string) []string {
	in := map[string]bool{}
	for _, id := range ids {
		in[id] = true
	}
	var out []string
	for _, id := range ids {
		under := false
		for l, n := c.leadOf(c.sessions[id]), 0; l != "" && n <= ipc.MaxLeadDepth; l, n = c.leadOf(c.sessions[l]), n+1 {
			if in[l] {
				under = true
				break
			}
		}
		if !under {
			out = append(out, id)
		}
	}
	return out
}

// loosen takes each of ids, which an op is to move without its lead (as
// rootsOf leaves them), out from under that lead before the op moves it,
// so that the order lets it go (together). It returns them, by session,
// for keepLoose. The caller holds c.mu.
func (c *Core) loosen(ids []string) map[string]loosened {
	loose := map[string]loosened{}
	for _, id := range ids {
		x := c.sessions[id]
		if l := c.leadOf(x); l != "" {
			loose[id] = loosened{lead: l, at: c.nextOf(id)}
			c.setLead(x, "", event.SourceUser)
		}
	}
	return loose
}

// keepLoose ends what loosen began, once the op moved what it moved: one
// it took a step of stays out from under its lead, which the step's data
// keep for undo (leftLead, leftAt); one it left as it was goes back under
// it. The caller holds c.mu.
func (c *Core) keepLoose(loose map[string]loosened, steps map[string]map[string]any) {
	back := false
	for id, l := range loose {
		if d := steps[id]; d != nil {
			d[leftLead], d[leftAt] = l.lead, l.at
			continue
		}
		if c.setLead(c.sessions[id], l.lead, event.SourceUser) {
			back = true
		}
	}
	if back {
		c.tidyOrder()
	}
}

// relead puts a's session back under the lead its step took it out from
// under, for undo, or takes it out again, for redo; never into a ring. It
// reports whether that changed anything. The caller holds c.mu.
func (c *Core) relead(dir string, a action) bool {
	l, x := a.str(leftLead), c.sessions[a.Session]
	if l == "" || x == nil {
		return false
	}
	if dir == dirRedo {
		l = ""
	} else if c.isUnder(l, x) {
		return false
	}
	if !c.setLead(x, l, event.SourceUser) {
		return false
	}
	c.tidyOrder()
	return true
}

// reseat puts a's session back where it was among those under the lead
// its step took it out from under, once undo has put it back under the
// lead and in its place (relead), which a step that moves no session in
// the order, as a move to another space, leaves to it. It reports whether
// that moved it. The caller holds c.mu.
func (c *Core) reseat(dir string, a action) bool {
	x, at := c.sessions[a.Session], a.strs(leftAt)
	if dir != dirUndo || x == nil || len(at) == 0 || c.leadOf(x) != a.str(leftLead) || c.placed(x.id, at) {
		return false
	}
	c.putBack(x.id, at)
	return true
}

// matchPlace puts x, with those under it, in l's place: pinned or parked
// as l is, and in l's group. Its space is l's already. The caller holds
// c.mu.
func (c *Core) matchPlace(x, l *session, source string) {
	if !l.track.pinned {
		c.setPinned(x.id, false)
	}
	if !l.track.parked {
		c.setParked(x.id, false)
	}
	if l.track.pinned {
		c.setPinned(x.id, true)
	}
	if l.track.parked {
		c.setParked(x.id, true)
	}
	c.setGroup(x, c.groupOf(l), source)
}

// putUnder puts session id, with those under it, among those under lead
// l: just before session before or just after session after of them, and
// those under after; else last. The caller holds c.mu.
func (c *Core) putUnder(id, l, before, after string) {
	own := c.crewOf(id)
	own[id] = true
	crew := c.crewOf(l)
	order := c.fullOrder()
	var block []string
	for _, s := range order {
		if own[s] {
			block = append(block, s)
		}
	}
	last := func(top string, set map[string]bool) string {
		out := top
		for _, s := range order {
			if set[s] && !own[s] {
				out = s
			}
		}
		return out
	}
	switch {
	case before != "" && crew[before] && !own[before]:
		c.gather(block, "", before)
	case after != "" && crew[after] && !own[after]:
		c.gather(block, last(after, c.crewOf(after)), "")
	default:
		c.gather(block, last(l, crew), "")
	}
}

// ownPin reports whether x is pinned of its own, rather than only with the
// lead it is under, which keeps the lead pinned, not those under it: one
// under a pinned lead closes when done (spawn.close_when_done), and Close
// All Finished closes it, as either would in the list, so that the
// subtasks of a pinned lead don't pile up under it. ownPark is the same
// for Parked. The caller holds c.mu.
func (c *Core) ownPin(x *session) bool { return x.track.pinned && c.leadOf(x) == "" }

func (c *Core) ownPark(x *session) bool { return x.track.parked && c.leadOf(x) == "" }

// spawnLead is the lead a new session goes under: a.Lead, the session
// whose agent started it, else for a delegated subtask the session that
// handed it on.
func spawnLead(a ipc.SpawnArgs) string {
	if a.Lead == "" && a.Delegate {
		return a.Parent
	}
	return a.Lead
}

// placeUnder puts session id, just spawned by a, under its lead
// (spawnLead), last among those under it and in its place, pinned or
// parked with it and in its group, while it started in the lead's space
// and in the lead's group, should a have asked for one. Sent to the top,
// or too deep, it goes under none. It records no step: a new session is
// not a move of yours. The caller holds c.mu.
func (c *Core) placeUnder(id string, a ipc.SpawnArgs) {
	x, l := c.sessions[id], c.sessions[spawnLead(a)]
	if x == nil || l == nil || x == l || a.Top || c.spaceOf(x) != c.spaceOf(l) || c.leadDepth(l) >= ipc.MaxLeadDepth {
		return
	}
	if a.Group != "" && c.groupOf(x) != c.groupOf(l) {
		return
	}
	c.matchPlace(x, l, event.SourceIrie)
	c.setLead(x, l.id, event.SourceIrie)
	c.putUnder(x.id, l.id, "", "")
}

// leadOp puts sessions under a lead, or takes them out from under theirs
// (ipc.LeadArgs), as one step of the history for each session it moved.
func (c *Core) leadOp(a ipc.LeadArgs) (ipc.LeadResult, error) {
	c.mu.Lock()
	c.tidyOrder()
	steps, err := c.leadSteps(a)
	label := ""
	if len(steps) > 1 {
		var names []string
		for _, s := range steps {
			names = append(names, c.nameOf(s.id))
		}
		if a.Lead != "" {
			label = namesLabel("put", names) + fmt.Sprintf(" under %q", c.nameOf(a.Lead))
		} else {
			label = namesLabel("take", names) + " out from under their leads"
		}
	}
	res := ipc.LeadResult{Steps: len(steps)}
	for _, s := range steps {
		res.Sessions = append(res.Sessions, s.id)
	}
	if len(steps) > 0 {
		c.saveGroups()
	}
	frames := c.changes()
	c.mu.Unlock()
	c.publish(frames)
	if len(steps) > 0 {
		c.publishHeader()
	}
	taken := make([]takenStep, len(steps))
	for i, s := range steps {
		if label != "" {
			s.data["batch_label"] = label
		}
		taken[i] = takenStep{kind: actLead, session: s.id, data: s.data}
	}
	c.recordTaken(taken)
	return res, err
}

// leadSteps does what a asks of the lead op, and returns a step for each
// session it moved. The caller holds c.mu.
func (c *Core) leadSteps(a ipc.LeadArgs) ([]groupStep, error) {
	for _, s := range []string{a.Before, a.After} {
		if s != "" && c.sessions[s] == nil {
			return nil, ipc.Errorf(ipc.CodeNotFound, "no session %q", s)
		}
	}
	xs := c.groupable(a.Sessions)
	if len(xs) == 0 {
		return nil, ipc.Errorf(ipc.CodeBadArgs, "no session of this machine's to move")
	}
	if a.Lead == "" {
		return c.takeOut(xs, a.Before, a.After), nil
	}
	l := c.sessions[a.Lead]
	if l == nil {
		return nil, ipc.Errorf(ipc.CodeNotFound, "no session %q of this machine's to go under", a.Lead)
	}
	// One under another of xs goes with it.
	var ids []string
	for _, x := range xs {
		ids = append(ids, x.id)
	}
	xs = c.groupable(c.rootsOf(ids))
	depth := c.leadDepth(l)
	for _, x := range xs {
		switch {
		case x == l:
			return nil, ipc.Errorf(ipc.CodeBadArgs, "%q can't go under itself", x.name)
		case c.isUnder(l.id, x):
			return nil, ipc.Errorf(ipc.CodeBadArgs, "%q is under %q, so %q can't go under it", l.name, x.name, x.name)
		case c.spaceOf(x) != c.spaceOf(l):
			return nil, ipc.Errorf(ipc.CodeBadArgs, "%q is in another space than %q", x.name, l.name)
		case depth+1+c.leadHeight(x) > ipc.MaxLeadDepth:
			return nil, ipc.Errorf(ipc.CodeBadArgs, "under %q, %q would be more than %d leads deep", l.name, x.name, ipc.MaxLeadDepth)
		}
	}
	was := map[string][]string{}
	for _, x := range xs {
		was[x.id] = c.nextOf(x.id)
	}
	var steps []groupStep
	before, after := a.Before, a.After
	for _, x := range xs {
		placed := before != "" || after != ""
		if c.leadOf(x) == l.id && !placed {
			continue
		}
		d := map[string]any{}
		c.noteLead(d, "from", x)
		from := c.placeOf(x)
		c.matchPlace(x, l, event.SourceUser)
		c.setLead(x, l.id, event.SourceUser)
		c.putUnder(x.id, l.id, before, after)
		if placed {
			before, after = "", x.id
		}
		if c.placeOf(x) != from {
			c.notePlaceOf(d, "from", from)
			c.notePlaceOf(d, "to", c.placeOf(x))
		}
		c.noteLead(d, "to", x)
		steps = append(steps, groupStep{kind: actLead, id: x.id, data: d})
	}
	c.notePlaces(steps, was)
	return steps, nil
}

// takeOut takes the sessions xs out from under their leads, each staying
// in its lead's place, just after the lead and those still under it; or
// where a drag dropped them, just before session before or just after
// session after. It returns a step for each one it took out. The caller
// holds c.mu.
func (c *Core) takeOut(xs []*session, before, after string) []groupStep {
	was := map[string][]string{}
	for _, x := range xs {
		was[x.id] = c.nextOf(x.id)
	}
	var steps []groupStep
	var moved []string
	for _, x := range xs {
		if x.track.lead == "" {
			continue
		}
		d := map[string]any{}
		c.noteLead(d, "from", x)
		c.setLead(x, "", event.SourceUser)
		c.noteLead(d, "to", x)
		steps = append(steps, groupStep{kind: actLead, id: x.id, data: d})
		moved = append(moved, x.id)
	}
	c.tidyOrder()
	if len(moved) > 0 && (before != "" || after != "") {
		var block []string
		for _, id := range moved {
			block = append(block, c.blockOfLead(id)...)
		}
		c.gather(block, after, before)
	}
	c.notePlaces(steps, was)
	return steps
}

// cardPlace is where a session is drawn, which one under a lead shares with
// it, besides its space: pinned, parked or neither, and its group.
type cardPlace struct {
	pinned, parked bool
	group          string
}

// placeOf is x's place. The caller holds c.mu.
func (c *Core) placeOf(x *session) cardPlace {
	return cardPlace{pinned: x.track.pinned, parked: x.track.parked, group: c.groupOf(x)}
}

// noteLead keeps in d, by k, the lead x was put under, with its name. The
// caller holds c.mu.
func (c *Core) noteLead(d map[string]any, k string, x *session) {
	d[k] = x.track.lead
	if x.track.lead != "" {
		d[k+"_name"] = c.nameOf(x.track.lead)
	}
}

// notePlaceOf keeps in d, by k, place p, with its group's name and the
// groups around it, which undo makes again should they be gone. The
// caller holds c.mu.
func (c *Core) notePlaceOf(d map[string]any, k string, p cardPlace) {
	d[k+"_pinned"], d[k+"_parked"], d[k+"_group"] = p.pinned, p.parked, p.group
	if p.group != "" {
		d[k+"_group_name"], d[k+"_group_groups"] = c.groupNameOf(p.group), shotOf(c.chainOf(p.group))
	}
}

// checkLead is what makes putting a's session back under the lead its
// data keep as k, in its place then, uncertain: that it is closed or gone;
// that the lead is under it now, which would make a ring; that its group
// went to another space; or that it is so already.
func checkLead(k, at string) func(c *Core, a action) []problem {
	return func(c *Core, a action) []problem {
		x := c.sessions[a.Session]
		if x == nil {
			return notOpen(c, a, "move")
		}
		lead := a.str(k)
		if lead != "" && c.isUnder(lead, x) {
			return []problem{{code: "ring", question: fmt.Sprintf("%q is under %q now, so %q can't go under it.", c.nameOf(lead), x.name, x.name), recommend: ipc.ChoiceSkip}}
		}
		_, moves := a.Data[k+"_pinned"]
		if g := a.str(k + "_group"); moves && g != "" && c.groupIndex(g) >= 0 && !c.groupIn(g, c.spaceOf(x), map[string]bool{x.id: true}) {
			return []problem{{code: "space", question: fmt.Sprintf("The group %q is in another space than %q now.", c.groupNameOf(g), x.name), recommend: ipc.ChoiceSkip}}
		}
		same := !moves || c.placeOf(x) == cardPlace{pinned: a.flag(k + "_pinned"), parked: a.flag(k + "_parked"), group: a.str(k + "_group")}
		if _, ok := a.Data[at]; ok && !c.placed(x.id, a.strs(at)) {
			same = false
		}
		if x.track.lead == lead && same {
			return []problem{alreadyDone(fmt.Sprintf("%q is there already.", x.name))}
		}
		return nil
	}
}

// doLead puts a's session back in the place its data keep as k, pinned,
// parked and grouped as it was, with the groups around it made again
// should they be gone; under the lead they keep as k; and where the order
// had it (at).
func doLead(k, at string) func(c *Core, a action) (action, error) {
	return func(c *Core, a action) (action, error) {
		c.mu.Lock()
		x := c.sessions[a.Session]
		if x == nil {
			c.mu.Unlock()
			return a, ipc.Errorf(ipc.CodeNotFound, "no session %q", a.Session)
		}
		c.tidyOrder()
		_, moves := a.Data[k+"_pinned"]
		if moves {
			pinned, parked := a.flag(k+"_pinned"), a.flag(k+"_parked")
			if !pinned {
				c.setPinned(x.id, false)
			}
			if !parked {
				c.setParked(x.id, false)
			}
			if pinned {
				c.setPinned(x.id, true)
			}
			if parked {
				c.setParked(x.id, true)
			}
			g := a.str(k + "_group")
			if shot := a.shot(k + "_group_groups"); len(shot) > 0 {
				c.restoreGroups(shot)
			} else {
				c.ensureGroup(g, a.str(k+"_group_name"))
			}
			if g == "" || c.groupIn(g, c.spaceOf(x), map[string]bool{x.id: true}) {
				c.setGroup(x, g, event.SourceUser)
			}
		}
		if lead := a.str(k); lead == "" || !c.isUnder(lead, x) {
			c.setLead(x, lead, event.SourceUser)
		}
		if _, ok := a.Data[at]; ok {
			c.putBack(x.id, a.strs(at))
		}
		c.tidyOrder()
		if moves {
			c.saveGroups()
		}
		a.Name = x.name
		frames := c.changes()
		c.mu.Unlock()
		c.publish(frames)
		if moves {
			c.publishHeader()
		}
		return a, nil
	}
}
