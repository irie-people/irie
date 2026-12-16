package core

// The list's order (DESIGN §4.1). The core keeps one order, which both
// sidebars draw: a new session goes last, and only the user moves one, by a
// drag (reorder), a park, a pin or a group of theirs (groups.go). Neither a
// state change nor a boost, a promotion included, ever moves one: a boost
// changes only how the machine serves a session (priority.go).
// The order lives in a user option of the agents' tmux session, as the
// registry lives in pane options, so a restarted core keeps it, and in a
// copy in the state folder, so a new tmux server does too (layout.go). A closed
// session keeps its place for its reopen.
//
// Parking a session puts it last in the Parked group at the end of the
// list, and unparking it puts it last among the rest, just above Parked;
// parking a pinned one unpins it (pin.go):
// either way it goes to the end of the one order, which the sidebars draw
// with the parked sessions apart. Park is in the journal (ui.parked,
// ui.unparked), which a restarted core replays. A park or unpark the user
// asks for is a step of the history (DESIGN §4.5), so undo takes it back,
// to the place it left.

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/event"
	"github.com/irie-people/irie/internal/ipc"
	"github.com/irie-people/irie/internal/tmux"
)

// optOrder holds the order: session ids, space-separated, from the top.
const optOrder = "@irie_order"

// agentsTarget is exactly the agents' session, for its options.
const agentsTarget = "=" + tmux.AgentsSession + ":"

// loadOrder reads the order a previous core kept.
func (c *Core) loadOrder() {
	out, err := c.layoutOption(optOrder)
	if err != nil {
		c.log.Warn("order", "err", err)
		return
	}
	for _, id := range strings.Fields(out) {
		if sessionID.MatchString(id) && !slices.Contains(c.order, id) {
			c.order = append(c.order, id)
		}
	}
}

// sortRows puts rows in the list's order and numbers their places: the
// sessions the order names first, as it names them, then the rest in the
// order they started. The caller holds c.mu.
func (c *Core) sortRows(rows []ipc.Session) {
	pos := make(map[string]int, len(c.order))
	for i, id := range c.order {
		pos[id] = i
	}
	slices.SortFunc(rows, func(a, b ipc.Session) int {
		pa, oka := pos[a.ID]
		pb, okb := pos[b.ID]
		switch {
		case oka && okb:
			return cmp.Compare(pa, pb)
		case oka:
			return -1
		case okb:
			return 1
		}
		if n := a.Created.Compare(b.Created); n != 0 {
			return n
		}
		return strings.Compare(a.ID, b.ID)
	})
	for i := range rows {
		rows[i].Order = i
	}
}

// fullOrder is the order as it stands, with every live session in it and
// the closed ones it holds kept in their places. The caller holds c.mu.
func (c *Core) fullOrder() []string {
	closed := map[string]bool{}
	for _, r := range c.closes.list {
		closed[r.ID] = true
	}
	var ids []string
	for _, id := range c.order {
		if c.sessions[id] != nil || closed[id] {
			ids = append(ids, id)
		}
	}
	for _, s := range c.list() {
		if !slices.Contains(ids, s.ID) {
			ids = append(ids, s.ID)
		}
	}
	return ids
}

// setOrder makes ids the order, with each of your groups' sessions kept
// together as the sidebars draw them (groups.go), and keeps it in tmux and
// the layout's copy (layout.go). The caller holds c.mu.
func (c *Core) setOrder(ids []string) {
	ids = c.together(ids)
	c.order = ids
	if err := c.setLayoutOption(optOrder, strings.Join(ids, " ")); err != nil {
		c.log.Warn("order", "err", err)
	}
}

// reorder puts a session just before another in the list, or last. One
// under a lead that goes elsewhere than among those under it comes out
// from under it (leads.go). When that moved it, step is what undoing it
// needs (§4.5), of kind: for a reorder, the sessions that came after it
// before, and those that do now, with the lead it left; for one that only
// came out from under its lead, where it stays, that step's (actLead).
func (c *Core) reorder(a ipc.ReorderArgs) (kind string, step map[string]any, err error) {
	c.mu.Lock()
	defer func() {
		frames := c.changes()
		c.mu.Unlock()
		c.publish(frames)
	}()
	x := c.sessions[a.Session]
	var loose map[string]loosened
	if l := c.leadOf(x); l != "" && (a.Before == "" || !c.crewOf(l)[a.Before] || c.crewOf(a.Session)[a.Before]) {
		loose = c.loosen([]string{a.Session})
	}
	from, was := c.nextOf(a.Session), c.fullOrder()
	err = c.putBefore(a.Session, a.Before)
	switch {
	case err != nil:
	case !slices.Equal(was, c.fullOrder()):
		kind, step = actReorder, map[string]any{"from": from, "to": c.nextOf(a.Session)}
	case loose[a.Session].lead != "":
		// Out from under its lead, where it is.
		l := loose[a.Session].lead
		kind, step = actLead, map[string]any{"from": l, "from_name": c.nameOf(l), "to": ""}
		delete(loose, a.Session)
	}
	c.keepLoose(loose, map[string]map[string]any{a.Session: step})
	return kind, step, err
}

// placeAnchors is how many of the sessions after one a step keeps to find
// its place again by: should some of them go, the first still there will do.
const placeAnchors = 3

// nextOf are the sessions that follow session id in the order, the nearest
// first, placeAnchors of them at most: past those under it (leads.go),
// which go where it goes. The caller holds c.mu.
func (c *Core) nextOf(id string) []string {
	ids := c.fullOrder()
	i := slices.Index(ids, id)
	if i < 0 {
		return []string{}
	}
	crew := c.crewOf(id)
	out := []string{}
	for _, s := range ids[i+1:] {
		if len(out) == placeAnchors {
			break
		}
		if !crew[s] {
			out = append(out, s)
		}
	}
	return out
}

// placeFor is where putting id back by next puts it: in the order without
// it, rest, just before the first of next that rest has, or last.
func placeFor(ids []string, id string, next []string) (rest []string, at int) {
	rest = slices.DeleteFunc(slices.Clone(ids), func(s string) bool { return s == id })
	for _, n := range next {
		if i := slices.Index(rest, n); i >= 0 {
			return rest, i
		}
	}
	return rest, len(rest)
}

// placed reports whether session id is where putting it back by next would
// put it. The caller holds c.mu.
func (c *Core) placed(id string, next []string) bool {
	// Those under it follow it, wherever it goes.
	crew := c.crewOf(id)
	ids := slices.DeleteFunc(c.fullOrder(), func(s string) bool { return crew[s] })
	_, at := placeFor(ids, id, slices.DeleteFunc(slices.Clone(next), func(s string) bool { return crew[s] }))
	return slices.Index(ids, id) == at
}

// putBack puts session id back in the place next names (placeFor), and
// records it as reordered by the user, as undo and redo are the user's.
// The caller holds c.mu.
func (c *Core) putBack(id string, next []string) {
	// Those under it follow it (together), so none of them marks its place.
	crew := c.crewOf(id)
	rest, at := placeFor(c.fullOrder(), id, slices.DeleteFunc(slices.Clone(next), func(s string) bool { return crew[s] }))
	c.setOrder(slices.Insert(rest, at, id))
	if x := c.sessions[id]; x != nil {
		before := ""
		if at < len(rest) {
			before = rest[at]
		}
		c.record(x, event.Event{Source: event.SourceUser, Kind: event.UIReordered, Data: map[string]any{"before": before}})
	}
}

// Action kind of reorder (undo.go): undo puts the session back where it
// was, and redo where the user put it.
const actReorder = "reorder"

func init() {
	registerAction(actReorder, actionKind{verb: "reorder",
		undo: effect{check: checkPlace("from"), do: doPlace("from")},
		redo: effect{check: checkPlace("to"), do: doPlace("to")}})
}

// checkPlace is what makes putting a's session in the place its data keeps
// as k uncertain: that it is closed or gone, or is in that place already.
func checkPlace(k string) func(c *Core, a action) []problem {
	return func(c *Core, a action) []problem {
		x := c.sessions[a.Session]
		if x == nil {
			return notOpen(c, a, "reorder")
		}
		if c.placed(x.id, a.strs(k)) {
			return []problem{alreadyDone(fmt.Sprintf("%q is in that place already.", x.name))}
		}
		return nil
	}
}

// doPlace puts a's session in the place its data keeps as k.
func doPlace(k string) func(c *Core, a action) (action, error) {
	return func(c *Core, a action) (action, error) {
		c.mu.Lock()
		x := c.sessions[a.Session]
		if x == nil {
			c.mu.Unlock()
			return a, ipc.Errorf(ipc.CodeNotFound, "no session %q", a.Session)
		}
		c.putBack(x.id, a.strs(k))
		a.Name = x.name
		frames := c.changes()
		c.mu.Unlock()
		c.publish(frames)
		return a, nil
	}
}

// putBefore puts session id just before session before, or last when
// before is empty. The caller holds c.mu.
func (c *Core) putBefore(id, before string) error {
	x := c.sessions[id]
	if x == nil {
		return ipc.Errorf(ipc.CodeNotFound, "no session %q", id)
	}
	if before != "" && c.sessions[before] == nil {
		return ipc.Errorf(ipc.CodeNotFound, "no session %q", before)
	}
	if before == id {
		return nil
	}
	ids := slices.DeleteFunc(c.fullOrder(), func(s string) bool { return s == id })
	at := len(ids)
	if before != "" {
		at = slices.Index(ids, before)
	}
	c.setOrder(slices.Insert(ids, at, id))
	c.record(x, event.Event{Source: event.SourceUser, Kind: event.UIReordered, Data: map[string]any{"before": before}})
	return nil
}

// placeNew puts session id, just spawned by a, where ui.new_tabs says
// (DESIGN §4.1): last, where the order puts any session it does not name
// yet; first among the rest, just under Pinned; or next, beside the
// session that started it, as a browser opens a tab beside the one it came
// from. That is a.After, the session whose agent spawned it or the one
// selected where it was typed, else the session it is a subtask of or a
// failover from. It goes after that session and the cards it started
// before (afterOpened), so that several it starts stand in the order they
// started, not the other way round; when that session is pinned, first
// among the rest, after the cards it started there; when it is closed or
// there is none, last. It records nothing: a new session is not a move of
// yours. The caller holds c.mu.
func (c *Core) placeNew(id string, a ipc.SpawnArgs) {
	switch c.cfg().UI.NewTabs {
	case "first":
		c.toFirstUnpinned(id)
	case "next":
		from := cmp.Or(a.After, a.Parent, a.Continues)
		x, y := c.sessions[id], c.sessions[from]
		if x == nil || y == nil || from == id {
			return
		}
		ids := slices.DeleteFunc(c.fullOrder(), func(s string) bool { return s == id })
		at := slices.Index(ids, from) + 1
		if y.track.pinned {
			// One of a group of yours goes last in its group, as unpin
			// puts a card there, so several stand in order there too.
			if c.edgeIn(x, true) != "" {
				c.toFirstUnpinned(id)
				return
			}
			at = slices.IndexFunc(ids, func(s string) bool {
				z := c.sessions[s]
				return z != nil && !z.track.pinned && !z.track.parked
			})
			if at < 0 {
				at = len(ids)
			}
		}
		c.setOrder(slices.Insert(ids, c.afterOpened(ids, at, x, from), id))
	}
}

// afterOpened is where new session x goes in ids, the order without it,
// from index at on: after the unbroken run there of the sessions that
// session from started, and those that they started in turn. Chromium puts
// a tab opened from a link the same way, after the tabs the same tab opened
// before it (GetIndexOfLastWebContentsOpenedBy, PROVENANCE.md). A session
// that the list draws apart from x's run (closed, pinned, parked, or in
// another space or group) neither ends the run nor joins it; but a closed
// one that from's family started stays in the family, so the cards it
// started still count, as Chromium hands a closed tab's tabs to its
// opener. The caller holds c.mu.
func (c *Core) afterOpened(ids []string, at int, x *session, from string) int {
	closed := map[string]string{}
	for _, r := range c.closes.list {
		closed[r.ID] = r.Opener
	}
	family := map[string]bool{from: true}
	space, group := c.spaceOf(x), c.groupOf(x)
	end := at
	for i := at; i < len(ids); i++ {
		s := c.sessions[ids[i]]
		if s == nil {
			if opener, ok := closed[ids[i]]; ok && family[opener] {
				family[ids[i]] = true
				end = i + 1
			}
			continue
		}
		if s.track.pinned || s.track.parked || c.spaceOf(s) != space || c.groupOf(s) != group {
			continue
		}
		if !family[s.track.opener] {
			break
		}
		family[s.id] = true
		end = i + 1
	}
	return end
}

// toEnd puts session id last in the list. The caller holds c.mu.
func (c *Core) toEnd(id string) {
	ids := slices.DeleteFunc(c.fullOrder(), func(s string) bool { return s == id })
	c.setOrder(append(ids, id))
}

// park parks a session (on) or unparks it, with those under it, and puts
// it last in the order, so it goes to the end of the group it joins,
// Parked or the rest; or, for a drag across Parked's edge, just before
// a.Before. One under a lead comes out from under it. Parking one that
// is parked already, or unparking one that is not, changes nothing and
// moves nothing. When it changed something, step is what undoing and
// redoing it need (§4.5): the sessions that came after it before, and
// those that do now. It records no step of its own: the op does
// (control.go).
func (c *Core) park(a ipc.ParkArgs, on bool) (step map[string]any, err error) {
	c.mu.Lock()
	defer func() {
		frames := c.changes()
		c.mu.Unlock()
		c.publish(frames)
	}()
	if a.Before != "" && c.sessions[a.Before] == nil {
		return nil, ipc.Errorf(ipc.CodeNotFound, "no session %q", a.Before)
	}
	// Parked or unparked on its own, it comes out from under its lead,
	// which stays (leads.go).
	loose := c.loosen([]string{a.Session})
	defer func() { c.keepLoose(loose, map[string]map[string]any{a.Session: step}) }()
	from := c.nextOf(a.Session)
	// Parking a pinned session unpins it (pin.go).
	unpins := on && c.sessions[a.Session] != nil && c.sessions[a.Session].track.pinned
	changed, err := c.setParked(a.Session, on)
	if !changed {
		return nil, err
	}
	if unpins {
		c.setPinned(a.Session, false)
	}
	if a.Before != "" && a.Before != a.Session {
		c.putBefore(a.Session, a.Before)
	} else {
		c.toEnd(a.Session)
	}
	step = map[string]any{"from": from, "to": c.nextOf(a.Session)}
	if unpins {
		step["pinned"] = true
	}
	return step, nil
}

// setParked parks or unparks session id, with those under it, and reports
// whether that changed anything. The caller holds c.mu.
func (c *Core) setParked(id string, on bool) (bool, error) {
	x := c.sessions[id]
	if x == nil {
		return false, ipc.Errorf(ipc.CodeNotFound, "no session %q", id)
	}
	if x.track.parked == on {
		return false, nil
	}
	kind := event.UIParked
	if !on {
		kind = event.UIUnparked
	}
	// Those under it go with it (leads.go).
	crew := c.crewOf(id)
	c.record(x, event.Event{Source: event.SourceUser, Kind: kind})
	for _, y := range c.sessions {
		if crew[y.id] && y.track.parked != on {
			c.record(y, event.Event{Source: event.SourceUser, Kind: kind})
		}
	}
	return true, nil
}

// Action kinds of park (undo.go).
const (
	actPark   = "park"
	actUnpark = "unpark"
)

// Undoing a park unparks the session in the place it left, and redoing it
// parks it again where the park put it; an unpark the same way round.
func init() {
	registerAction(actPark, actionKind{verb: "park",
		undo: effect{check: checkPark(false), do: doPark(false, "from")},
		redo: effect{check: checkPark(true), do: doPark(true, "to")}})
	registerAction(actUnpark, actionKind{verb: "unpark",
		undo: effect{check: checkPark(true), do: doPark(true, "from")},
		redo: effect{check: checkPark(false), do: doPark(false, "to")}})
}

// checkPark is what makes parking a's session (on), or unparking it,
// uncertain: that it is closed or gone, or already as the step would leave
// it. A new name is no matter; the step takes it (doPark).
func checkPark(on bool) func(c *Core, a action) []problem {
	verb, already := "unpark", "is not parked any more"
	if on {
		verb, already = "park", "is parked already"
	}
	return func(c *Core, a action) []problem {
		x := c.sessions[a.Session]
		if x == nil {
			if _, ok := c.closedRecord(a.Session); ok {
				return []problem{{code: "closed", question: fmt.Sprintf("%q is closed, so there is nothing to %s.", c.nameOf(a.Session), verb), recommend: ipc.ChoiceSkip}}
			}
			return []problem{gone(a)}
		}
		if x.track.parked == on {
			return []problem{{code: "already", question: fmt.Sprintf("%q %s.", x.name, already),
				options: []ipc.ChoiceOption{{Key: ipc.ChoiceSettle, Label: "Leave it as it is and move on",
					Detail: fmt.Sprintf("Nothing needs %sing, so the history moves on as if "+brand.Name+" had %sed it.", verb, verb)}},
				recommend: ipc.ChoiceSettle}}
		}
		return nil
	}
}

// doPark parks a's session (on) or unparks it, and puts it in the place its
// data keeps as k: where the session was before the step (from), or where
// the step put it (to). A step kept from before park and unpark moved a
// session has no place, and the session stays where it is, as it did then.
// It takes the name the session has now.
func doPark(on bool, k string) func(c *Core, a action) (action, error) {
	return func(c *Core, a action) (action, error) {
		c.mu.Lock()
		x := c.sessions[a.Session]
		if x == nil {
			c.mu.Unlock()
			return a, ipc.Errorf(ipc.CodeNotFound, "no session %q", a.Session)
		}
		c.setParked(x.id, on)
		// A park that unpinned the session pins it again when undone, and
		// unpins it again when redone.
		if a.flag("pinned") {
			c.setPinned(x.id, !on)
		}
		if _, ok := a.Data[k]; ok {
			c.putBack(x.id, a.strs(k))
		}
		a.Name = x.name
		frames := c.changes()
		c.mu.Unlock()
		c.publish(frames)
		return a, nil
	}
}
