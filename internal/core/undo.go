package core

// Undo and redo (DESIGN §4.5). Every action the user takes that Irie can
// take back is recorded as a step of one linear history, 100 deep, kept in
// state.json so it survives a restart. A new step clears the redo stack;
// undo and redo themselves record nothing.
//
// A kind of action plugs in with registerAction: what its undo does and what
// its redo does, each an effect with a check and a do. The check says what
// makes the effect uncertain now, such as a session that was renamed, is
// still at work or is gone; then nothing changes, and the core asks the
// user what to do instead of guessing. The answer names the question it
// answers, so a stale one is refused.

import (
	"cmp"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/event"
	"github.com/irie-people/irie/internal/harness"
	"github.com/irie-people/irie/internal/host"
	"github.com/irie-people/irie/internal/ipc"
)

// maxHistory is how many steps the history keeps, undo and redo together.
const maxHistory = 100

// stateVersion is the version of state.json this core writes.
const stateVersion = 1

// Directions.
const (
	dirUndo = "undo"
	dirRedo = "redo"
)

// action is one step of the history: an action the user took, on one
// session, identified by its id and never by its row.
type action struct {
	ID      string         `json:"id"`      // the step's own id, which a question names
	Kind    string         `json:"kind"`    // its actionKind
	Session string         `json:"session"` // the session it acted on
	Name    string         `json:"name"`    // the session's name as the step left it
	Label   string         `json:"label"`   // what the header shows, as `close "api-fix"`
	At      time.Time      `json:"at"`
	Data    map[string]any `json:"data,omitempty"` // what the kind needs to undo it, such as when it closed
	// Moved is when undo or redo last took the step, or settled it: zero
	// until one has. A confirmation says it (confirmChoice).
	Moved time.Time `json:"moved,omitzero"`
	// Batch names the steps taken together, as one close of several
	// sessions: undo and redo take them together (undo).
	Batch string `json:"batch,omitempty"`
}

func (a action) with(k string, v any) action {
	a.Data = maps.Clone(a.Data)
	if a.Data == nil {
		a.Data = map[string]any{}
	}
	if v == nil {
		delete(a.Data, k)
	} else {
		a.Data[k] = v
	}
	return a
}

func (a action) str(k string) string {
	s, _ := a.Data[k].(string)
	return s
}

func (a action) flag(k string) bool {
	b, _ := a.Data[k].(bool)
	return b
}

// strs is a list of strings in a's data, as kept in memory or as read back
// from state.json.
func (a action) strs(k string) []string {
	switch v := a.Data[k].(type) {
	case []string:
		return v
	case []any:
		out := make([]string, 0, len(v))
		for _, e := range v {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

// history is the undo and redo stacks, the next step to take last in each.
type history struct {
	Undo []action `json:"undo"`
	Redo []action `json:"redo"`
}

// stack is the stack dir takes from, and other the one it puts on.
func (h *history) stack(dir string) (from, to *[]action) {
	if dir == dirUndo {
		return &h.Undo, &h.Redo
	}
	return &h.Redo, &h.Undo
}

// push records a new step: it clears the redo stack and drops the oldest
// step past maxHistory.
func (h *history) push(a action) {
	h.Undo = append(h.Undo, a)
	if n := len(h.Undo) - maxHistory; n > 0 {
		h.Undo = slices.Delete(h.Undo, 0, n)
	}
	h.Redo = nil
}

// top is the step dir takes next.
func (h *history) top(dir string) (action, bool) {
	from, _ := h.stack(dir)
	if len(*from) == 0 {
		return action{}, false
	}
	return (*from)[len(*from)-1], true
}

// finish moves the step id, which dir has just taken, onto the other stack
// as a. When a new step came in meanwhile, id is no longer next: it leaves
// the history, which stays linear. It reports whether the step moved.
func (h *history) finish(dir, id string, a action) bool {
	from, to := h.stack(dir)
	if t, ok := h.top(dir); ok && t.ID == id {
		*from = (*from)[:len(*from)-1]
		*to = append(*to, a)
		if n := len(h.Undo) + len(h.Redo) - maxHistory; n > 0 {
			*to = slices.Delete(*to, 0, min(n, len(*to)))
		}
		return true
	}
	h.drop(dir, id)
	return false
}

// drop takes the step id out of dir's stack, and reports whether it was there.
func (h *history) drop(dir, id string) bool {
	from, _ := h.stack(dir)
	n := len(*from)
	*from = slices.DeleteFunc(*from, func(a action) bool { return a.ID == id })
	return len(*from) < n
}

// labels are what the header shows: the next undo and redo, or "".
func (h *history) labels() (undo, redo string) {
	return h.label(dirUndo), h.label(dirRedo)
}

// label is what the header shows for what dir takes next: its step's
// label, or for a batch its own label, or one its kind gives from the
// names of its sessions, `freeze "a", "b" and "c"`, or the verb and how
// many sessions, `close 6 sessions`; "" when there is nothing to take.
func (h *history) label(dir string) string {
	a, ok := h.top(dir)
	if !ok {
		return ""
	}
	n := h.batched(dir)
	if n < 2 {
		return a.Label
	}
	// A batch that says what it did, as `ungroup "Work"`, says it.
	if l, _ := a.Data["batch_label"].(string); l != "" {
		return l
	}
	k, known := actionKinds[a.Kind]
	if known && k.batch != nil {
		return k.batch(h.batchNames(dir, n))
	}
	verb := a.Kind
	if known {
		verb = k.verb
	}
	return fmt.Sprintf("%s %d sessions", verb, n)
}

// batchNames are the names of the n steps at the top of dir's stack, in
// the order they were taken: undo took them from the top down, so the redo
// stack holds them the other way round.
func (h *history) batchNames(dir string, n int) []string {
	from, _ := h.stack(dir)
	top := (*from)[len(*from)-n:]
	names := make([]string, len(top))
	for i, a := range top {
		names[i] = a.Name
	}
	if dir == dirRedo {
		slices.Reverse(names)
	}
	return names
}

// namesLabel is a label that names its sessions, as `freeze "a", "b" and
// "c"`. Past four it names the first three and counts the rest, `freeze
// "a", "b", "c" and 4 more`, so that it still fits a menu.
func namesLabel(verb string, names []string) string {
	if len(names) == 0 {
		return verb
	}
	return verb + " " + namesList(names)
}

// namesList names sessions as a label does: `"a", "b" and "c"`, and past
// four the first three and how many more.
func namesList(names []string) string {
	q := make([]string, 0, len(names))
	for _, n := range names {
		q = append(q, fmt.Sprintf("%q", n))
	}
	if len(q) > 4 {
		q = append(q[:3], fmt.Sprintf("%d more", len(names)-3))
	}
	if len(q) < 2 {
		return strings.Join(q, "")
	}
	return strings.Join(q[:len(q)-1], ", ") + " and " + q[len(q)-1]
}

// batched is how many steps at the top of dir's stack share the batch of
// the step there: 1 for a step taken on its own, 0 for none.
func (h *history) batched(dir string) int {
	from, _ := h.stack(dir)
	t, ok := h.top(dir)
	switch {
	case !ok:
		return 0
	case t.Batch == "":
		return 1
	}
	n := 0
	for i := len(*from) - 1; i >= 0 && (*from)[i].Batch == t.Batch; i-- {
		n++
	}
	return n
}

// stateFile is state.json: the history, and a thaw of several under way
// (freeze.go). Keys this version does not know, such as a later version's,
// are kept as they are.
type stateFile struct {
	hist  history
	thaws thawQueue
	extra map[string]json.RawMessage
}

// stateThawing is state.json's key for a thaw of several under way.
const stateThawing = "thawing"

// readState reads state.json. A missing file is an empty history; so are
// missing stacks, as in a file from before undo. A file that is not JSON is
// moved aside to state.json.bad and the history starts empty.
func readState(path string) (stateFile, error) {
	st := stateFile{extra: map[string]json.RawMessage{}}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return st, nil
	}
	if err != nil {
		return st, err
	}
	if err := json.Unmarshal(b, &st.extra); err != nil {
		os.Rename(path, path+".bad")
		return stateFile{extra: map[string]json.RawMessage{}}, fmt.Errorf("%s is not JSON, so it was moved to %s.bad: %v", path, path, err)
	}
	var problems []string
	for _, k := range []string{dirUndo, dirRedo} {
		raw, ok := st.extra[k]
		delete(st.extra, k)
		if !ok || string(raw) == "null" {
			continue
		}
		var list []action
		if err := json.Unmarshal(raw, &list); err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", k, err))
			continue
		}
		list = slices.DeleteFunc(list, func(a action) bool { return a.ID == "" || a.Kind == "" })
		if k == dirUndo {
			st.hist.Undo = list
		} else {
			st.hist.Redo = list
		}
	}
	if raw, ok := st.extra[stateThawing]; ok {
		delete(st.extra, stateThawing)
		if err := json.Unmarshal(raw, &st.thaws); err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", stateThawing, err))
			st.thaws = thawQueue{}
		}
	}
	delete(st.extra, "version")
	if n := len(st.hist.Undo) - maxHistory; n > 0 {
		st.hist.Undo = st.hist.Undo[n:]
	}
	if n := len(st.hist.Undo) + len(st.hist.Redo) - maxHistory; n > 0 {
		st.hist.Redo = st.hist.Redo[min(n, len(st.hist.Redo)):]
	}
	if problems != nil {
		return st, fmt.Errorf("%s: a stack could not be read and starts empty: %s", path, strings.Join(problems, "; "))
	}
	return st, nil
}

// writeState writes state.json atomically.
func writeState(path string, st stateFile) error {
	out := map[string]any{}
	for k, v := range st.extra {
		out[k] = v
	}
	undo, redo := st.hist.Undo, st.hist.Redo
	if undo == nil {
		undo = []action{}
	}
	if redo == nil {
		redo = []action{}
	}
	out["version"], out[dirUndo], out[dirRedo] = stateVersion, undo, redo
	if len(st.thaws.IDs) > 0 {
		out[stateThawing] = st.thaws
	}
	return writeJSON(path, out)
}

// loadState reads the history at start.
func (c *Core) loadState() {
	st, err := readState(c.paths.StateFile())
	if err != nil {
		c.log.Warn("state.json", "err", err)
	}
	c.steps = st
}

// saveState writes the history. The caller holds c.mu.
func (c *Core) saveState() {
	if err := writeState(c.paths.StateFile(), c.steps); err != nil {
		c.log.Warn("state.json", "err", err)
	}
}

// actionKind is one kind of undoable action: the verb of its label, and
// what its undo and its redo do. A kind whose label needs more than the
// verb and the session's name, such as rename's two names, gives label.
// One whose steps are taken together, as freezing them all, gives batch:
// the label of such a batch, from the names of its sessions in the order
// they were taken; without it the batch says how many, `close 6 sessions`.
type actionKind struct {
	verb       string
	label      func(a action) string
	batch      func(names []string) string
	undo, redo effect
	// noPoll says its checks and effects read nothing tmux holds, as
	// Gabriel's night tuning's, so undo takes its steps without reading
	// the registry first.
	noPoll bool
}

// labelOf is what the header shows for step a of kind k.
func (k actionKind) labelOf(a action) string {
	if k.label != nil {
		return k.label(a)
	}
	return label(k.verb, a.Name)
}

// effect is what one direction of an action does.
type effect struct {
	// check lists what makes the effect uncertain now, the most pressing
	// first; none when it can go ahead. The caller holds c.mu.
	check func(c *Core, a action) []problem
	// do takes the effect, without c.mu, and returns the step as it then
	// stands, such as the session's new name. On an error nothing changed.
	do func(c *Core, a action) (action, error)
	// note, when set, is what a confirmation adds about taking the
	// effect, such as what waking a cold conversation costs; "" for
	// nothing. The caller holds c.mu.
	note func(c *Core, a action) string
}

// problem is one reason an effect is uncertain, and what the user may do
// about it besides skipping the step or cancelling.
type problem struct {
	code      string             // stable, such as "busy"; a question's id names it
	question  string             // one line, in plain words
	options   []ipc.ChoiceOption // keys ChoiceApply or ChoiceSettle
	recommend string             // the safest key, which is offered first
}

// actionKinds are the kinds of action the history knows, by name.
var actionKinds = map[string]actionKind{}

// registerAction adds a kind of undoable action. An action registers its
// kind here, as park does (order.go), and calls recordAction once it has
// been done; undo, redo, questions, state.json and the header follow.
func registerAction(kind string, k actionKind) {
	if _, dup := actionKinds[kind]; dup {
		panic("core: action kind registered twice: " + kind)
	}
	actionKinds[kind] = k
}

// Action kinds of sessions: start (spawn), close and reopen.
const (
	actSpawn  = "spawn"
	actClose  = "close"
	actReopen = "reopen"
)

func init() {
	closeEff := effect{check: checkClose, do: doClose}
	reopenEff := effect{check: checkReopen, do: doReopen, note: reopenPrice}
	registerAction(actSpawn, actionKind{verb: "start", undo: closeEff, redo: reopenEff})
	registerAction(actClose, actionKind{verb: "close", undo: reopenEff, redo: closeEff})
	registerAction(actReopen, actionKind{verb: "reopen", undo: closeEff, redo: reopenEff})
}

func label(verb, name string) string { return fmt.Sprintf("%s %q", verb, name) }

func newActionID() string {
	var b [6]byte
	rand.Read(b[:])
	return "a" + hex.EncodeToString(b[:])
}

// recordAction records that the user took an action of kind on session id,
// now done, and tells clients the history changed. It never runs for what
// undo and redo do.
func (c *Core) recordAction(kind, id string, data map[string]any) {
	c.recordSteps(kind, []string{id}, data)
}

// recordSteps records that the user took an action of kind on each of the
// sessions ids at once, now done: a step for each, which for more than one
// share a batch, so that undo and redo take them together. It never runs
// for what undo and redo do.
func (c *Core) recordSteps(kind string, ids []string, data map[string]any) {
	c.recordEach(kind, ids, func(string) map[string]any { return maps.Clone(data) })
}

// recordEach is recordSteps with data of each session's own.
func (c *Core) recordEach(kind string, ids []string, data func(id string) map[string]any) {
	steps := make([]takenStep, len(ids))
	for i, id := range ids {
		steps[i] = takenStep{kind: kind, session: id, data: data(id)}
	}
	c.recordTaken(steps)
}

// takenStep is one step of what the user took at once: its kind, the
// session it acted on, and what undoing it needs.
type takenStep struct {
	kind, session string
	data          map[string]any
}

// recordTaken records steps the user took at once, now done, of one kind
// or several, as a group op moves sessions and groups together: for more
// than one they share a batch, so that undo and redo take them together.
// It never runs for what undo and redo do.
func (c *Core) recordTaken(steps []takenStep) {
	steps = slices.DeleteFunc(slices.Clone(steps), func(s takenStep) bool {
		if _, ok := actionKinds[s.kind]; !ok {
			c.log.Warn("history: unknown action kind", "kind", s.kind)
			return true
		}
		return false
	})
	if len(steps) == 0 {
		return
	}
	batch := ""
	if len(steps) > 1 {
		batch = newActionID()
	}
	c.mu.Lock()
	at := time.Now().UTC().Truncate(time.Millisecond)
	for _, s := range steps {
		a := action{ID: newActionID(), Kind: s.kind, Session: s.session, Name: c.nameOf(s.session), At: at, Data: s.data, Batch: batch}
		if r, ok := c.closedRecord(s.session); ok && c.sessions[s.session] == nil {
			a = a.with("closed", r.Closed.Format(time.RFC3339Nano))
		}
		a.Label = actionKinds[s.kind].labelOf(a)
		c.steps.hist.push(a)
	}
	c.saveState()
	// What changed the organisation is a version of the sidebar's chain,
	// taken once state.json is written (chain.go).
	if what, ok := orgWhat(steps); ok {
		c.noteOrg(what)
	}
	c.mu.Unlock()
	c.publishHistory()
}

// nameOf is a session's name, open or closed; its id when Irie has neither.
// The caller holds c.mu.
func (c *Core) nameOf(id string) string {
	if x := c.sessions[id]; x != nil {
		return x.name
	}
	if r, ok := c.closedRecord(id); ok {
		return r.Name
	}
	return id
}

// closedRecord is session id's closed record. The caller holds c.mu.
func (c *Core) closedRecord(id string) (closedRecord, bool) {
	for _, r := range c.closes.list {
		if r.ID == id {
			return r, true
		}
	}
	return closedRecord{}, false
}

// whereIs says whether session id is open, closed or gone. The caller holds
// c.mu.
func (c *Core) whereIs(id string) string {
	if c.sessions[id] != nil {
		return "open"
	}
	if _, ok := c.closedRecord(id); ok {
		return "closed"
	}
	return "gone"
}

// publishHistory tells every subscriber that sees the whole list that the
// history changed.
func (c *Core) publishHistory() {
	c.mu.Lock()
	subs := slices.Collect(maps.Keys(c.subs))
	c.mu.Unlock()
	for _, s := range subs {
		s.noteHistory()
	}
}

// historyFrame is what clients hear of the history. The caller holds c.mu.
func (c *Core) historyFrame() ipc.Frame {
	u, r := c.steps.hist.labels()
	return ipc.Frame{T: ipc.FrameHistory, Undo: u, Redo: r}
}

// choiceID names a question: the step, the direction, and the problems
// accepted so far with the one asked last.
func choiceID(a action, dir string, codes []string) string {
	return a.ID + ":" + dir + ":" + strings.Join(codes, "+")
}

func parseChoiceID(s string) (id, dir string, codes []string, ok bool) {
	parts := strings.SplitN(s, ":", 3)
	if len(parts) != 3 || parts[0] == "" || parts[2] == "" {
		return "", "", nil, false
	}
	return parts[0], parts[1], strings.Split(parts[2], "+"), true
}

// firstOpen is the first problem not accepted.
func firstOpen(ps []problem, accepted []string) *problem {
	for i := range ps {
		if !slices.Contains(accepted, ps[i].code) {
			return &ps[i]
		}
	}
	return nil
}

// choice is the question p asks about step a: its own options, then skip
// and cancel, the recommended one first.
func choice(a action, dir string, accepted []string, p problem) *ipc.Choice {
	again := "u"
	if dir == dirRedo {
		again = "U"
	}
	opts := append(slices.Clone(p.options),
		ipc.ChoiceOption{Key: ipc.ChoiceSkip, Label: "Skip this one (drop it from history)",
			Detail: fmt.Sprintf("Leaves everything as it is and takes %s out of the history, so %s moves on to the next step.", a.Label, again)},
		ipc.ChoiceOption{Key: ipc.ChoiceCancel, Label: "Cancel (change nothing)",
			Detail: "Leaves everything as it is, the history too."})
	rec := p.recommend
	if rec == "" {
		rec = ipc.ChoiceCancel
	}
	slices.SortStableFunc(opts, func(x, y ipc.ChoiceOption) int {
		switch {
		case x.Key == rec && y.Key != rec:
			return -1
		case y.Key == rec && x.Key != rec:
			return 1
		}
		return 0
	})
	for i := range opts {
		opts[i].Recommended = opts[i].Key == rec
	}
	return &ipc.Choice{ID: choiceID(a, dir, append(slices.Clone(accepted), p.code)), Question: p.question, Options: opts}
}

func offers(p *problem, key string) bool {
	return slices.ContainsFunc(p.options, func(o ipc.ChoiceOption) bool { return o.Key == key })
}

// confirmCode names the question UndoArgs.Confirm asks, which is about no
// problem: only whether to take the step.
const confirmCode = "confirm"

// confirmChoice asks whether dir should take step a, next under label,
// which for the first step of a batch is the batch's: when the step was
// taken, or last undone or redone, what the other way does, and what eff's
// note adds. Apply, recommended, takes it; cancel changes nothing. The
// caller holds c.mu.
func (c *Core) confirmChoice(a action, dir, label string, eff effect, now time.Time) *ipc.Choice {
	verb, then := "Undo", "Redo does it again."
	when, at := "Done", a.At
	if !a.Moved.IsZero() {
		when, at = "Redone", a.Moved
	}
	if dir == dirRedo {
		verb, then = "Redo", "Undo takes it back again."
		when, at = "Undone", a.Moved
	}
	detail := then
	if !at.IsZero() {
		detail = when + " " + ago(now.Sub(at)) + ". " + then
	}
	if eff.note != nil {
		if n := eff.note(c, a); n != "" {
			detail += " " + n
		}
	}
	return &ipc.Choice{
		ID:       choiceID(a, dir, []string{confirmCode}),
		Question: verb + " " + label + "?",
		Options: []ipc.ChoiceOption{
			{Key: ipc.ChoiceApply, Label: verb, Detail: detail, Recommended: true},
			{Key: ipc.ChoiceCancel, Label: "Cancel", Detail: "Leaves everything as it is, the history too."},
		},
		Confirm: true,
	}
}

// ago says roughly how long ago d was: just now, 12 minutes ago, 3 hours
// ago, 2 days ago.
func ago(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return counted(int(d/time.Minute), "minute") + " ago"
	case d < 48*time.Hour:
		return counted(int(d/time.Hour), "hour") + " ago"
	}
	return counted(int(d/(24*time.Hour)), "day") + " ago"
}

// reopenPrice is what a confirmation of a reopen adds: what the session's
// next turn costs once its prompt cache has run out, or "". The caller
// holds c.mu.
func reopenPrice(c *Core, a action) string {
	r, ok := c.closedRecord(a.Session)
	if !ok || c.sessions[a.Session] != nil {
		return ""
	}
	return strings.TrimSpace(c.reopenNote(r, time.Now()))
}

// undo undoes or redoes, by dir, the next step of the history (DESIGN
// §4.5), and with it the rest of its batch: steps taken together, as one
// close of several sessions, go back together, under the batch's label.
// A question about one of them stops there, with the rest still next, so
// that once it is answered the same undo goes on with them.
func (c *Core) undo(dir string, a ipc.UndoArgs) (ipc.UndoResult, error) {
	c.mu.Lock()
	first, _ := c.steps.hist.top(dir)
	label := c.steps.hist.label(dir)
	c.mu.Unlock()
	res, err := c.undoStep(dir, a)
	// What the steps taken changed of the organisation is one version of
	// the sidebar's chain, once they are all taken (chain.go).
	what := ipc.ChainWhat{Do: dir}
	took := func(s action, did string) {
		if (did == ipc.DidUndo || did == ipc.DidRedo) && orgKinds[s.Kind] {
			what.Of = cmp.Or(what.Of, s.Kind)
			what = withStep(what, s.Kind, s.Session, s.Data)
		}
	}
	took(first, res.Did)
	for first.Batch != "" && err == nil && moved(res.Did) {
		c.mu.Lock()
		next, ok := c.steps.hist.top(dir)
		c.mu.Unlock()
		if !ok || next.Batch != first.Batch {
			break
		}
		res, err = c.undoStep(dir, ipc.UndoArgs{})
		took(next, res.Did)
	}
	if first.Batch != "" && err == nil && moved(res.Did) {
		res.Label = label
	}
	if what.Of != "" {
		c.mu.Lock()
		c.noteOrg(what)
		c.mu.Unlock()
	}
	return res, err
}

// moved reports whether a step left the stack it was on: it was taken,
// counted as taken, or skipped.
func moved(did string) bool {
	switch did {
	case ipc.DidUndo, ipc.DidRedo, ipc.DidSettle, ipc.DidSkip:
		return true
	}
	return false
}

// undoStep undoes or redoes, by dir, the next step of the history. One at
// a time: a second waits for the first. When the step is uncertain nothing
// changes and the result asks what to do; a.Choice answers such a
// question. A failed effect leaves the history as it was.
func (c *Core) undoStep(dir string, a ipc.UndoArgs) (ipc.UndoResult, error) {
	c.undoMu.Lock()
	defer c.undoMu.Unlock()
	if (a.Choice == "") != (a.ChoiceID == "") {
		return ipc.UndoResult{}, ipc.Errorf(ipc.CodeBadArgs, "a choice needs the id of the question it answers, and the id a choice")
	}
	c.mu.Lock()
	unlock := func() { c.mu.Unlock() }
	top, ok := c.steps.hist.top(dir)
	if !ok {
		unlock()
		return ipc.UndoResult{}, ipc.Errorf(ipc.CodeNotFound, "nothing to %s", dir)
	}
	// The checks read the registry as tmux has it now. Should tmux not
	// answer, they read it as last seen, and the effect itself fails. A
	// kind that reads nothing tmux holds, such as Gabriel's night tuning,
	// skips it.
	if !actionKinds[top.Kind].noPoll {
		if err := c.refresh(); err != nil {
			c.log.Warn("history: poll", "err", err)
		}
	}
	res := ipc.UndoResult{Label: top.Label}
	var accepted []string
	asked := ""
	if a.ChoiceID != "" {
		id, d, codes, ok := parseChoiceID(a.ChoiceID)
		if !ok || id != top.ID || d != dir {
			unlock()
			return res, ipc.Errorf(ipc.CodeStale, "the history changed since "+brand.Name+" asked, so nothing was done; press %s again", map[string]string{dirUndo: "u", dirRedo: "U"}[dir])
		}
		accepted, asked = codes[:len(codes)-1], codes[len(codes)-1]
	}
	kind, known := actionKinds[top.Kind]
	eff := kind.undo
	if dir == dirRedo {
		eff = kind.redo
	}
	var probs []problem
	if !known {
		probs = []problem{{code: "unknown", question: fmt.Sprintf("This version of "+brand.Name+" cannot %s %s.", dir, top.Label), recommend: ipc.ChoiceSkip}}
	} else {
		probs = eff.check(c, top)
	}
	// Only a problem the user could go ahead past counts as accepted.
	accepted = slices.DeleteFunc(accepted, func(code string) bool {
		i := slices.IndexFunc(probs, func(p problem) bool { return p.code == code })
		return i < 0 || !offers(&probs[i], ipc.ChoiceApply)
	})
	p := firstOpen(probs, accepted)
	before := c.whereIs(top.Session)

	ask := func(p *problem, accepted []string) (ipc.UndoResult, error) {
		unlock()
		res.Did, res.Choice = ipc.DidAsk, choice(top, dir, accepted, *p)
		return res, nil
	}
	switch {
	case a.Choice == ipc.ChoiceCancel:
		unlock()
		res.Did = ipc.DidCancel
		return res, nil
	case a.Choice == ipc.ChoiceSkip:
		c.steps.hist.drop(dir, top.ID)
		c.saveState()
		unlock()
		c.publishHistory()
		c.log.Info("history: skipped", "dir", dir, "action", top.Label)
		res.Did = ipc.DidSkip
		return res, nil
	case a.Choice == ipc.ChoiceSettle:
		if p == nil || p.code != asked || !offers(p, ipc.ChoiceSettle) {
			if p != nil {
				return ask(p, accepted)
			}
			unlock()
			return res, ipc.Errorf(ipc.CodeStale, "things changed since "+brand.Name+" asked, so nothing was done; press %s again", map[string]string{dirUndo: "u", dirRedo: "U"}[dir])
		}
		settled := top
		settled.Moved = time.Now().UTC().Truncate(time.Millisecond)
		c.steps.hist.finish(dir, top.ID, settled)
		c.saveState()
		c.journalStep(dir, top, before, before, ipc.ChoiceSettle)
		// Taken as done, its session is under the lead it was then, too.
		var frames []ipc.Frame
		releaded := c.relead(dir, top)
		if c.reseat(dir, top) || releaded {
			frames = c.changes()
		}
		unlock()
		c.publish(frames)
		c.publishHistory()
		res.Did = ipc.DidSettle
		return res, nil
	case a.Choice == ipc.ChoiceApply:
		if p != nil && p.code == asked && offers(p, ipc.ChoiceApply) {
			accepted = append(accepted, asked)
			p = firstOpen(probs, accepted)
		}
		if p != nil {
			return ask(p, accepted)
		}
	case a.Choice != "":
		unlock()
		return res, ipc.Errorf(ipc.CodeBadArgs, "unknown choice %q", a.Choice)
	case p != nil:
		return ask(p, nil)
	case a.Confirm:
		// Certain, but asked to confirm first: the question names the step
		// as the header does, a batch by its own label.
		res.Label = c.steps.hist.label(dir)
		res.Did, res.Choice = ipc.DidAsk, c.confirmChoice(top, dir, res.Label, eff, time.Now())
		unlock()
		return res, nil
	}
	// A step that took its session out from under its lead puts it back
	// under it first, so that it goes back among those under it, or takes
	// it out again before it moves (leads.go).
	var frames []ipc.Frame
	if c.relead(dir, top) {
		frames = c.changes()
	}
	unlock()
	c.publish(frames)

	done, err := eff.do(c, top)
	if err != nil {
		c.log.Warn("history", "dir", dir, "action", top.Label, "err", err)
		if frames != nil {
			c.mu.Lock()
			c.relead(map[string]string{dirUndo: dirRedo, dirRedo: dirUndo}[dir], top)
			frames = c.changes()
			c.mu.Unlock()
			c.publish(frames)
		}
		return res, err
	}
	c.mu.Lock()
	// Back under its lead, where it was among those under it.
	frames = nil
	if c.reseat(dir, done) {
		frames = c.changes()
	}
	done.Label = kind.labelOf(done)
	done.Moved = time.Now().UTC().Truncate(time.Millisecond)
	c.steps.hist.finish(dir, top.ID, done)
	c.saveState()
	c.journalStep(dir, done, before, c.whereIs(top.Session), a.Choice)
	c.mu.Unlock()
	c.publish(frames)
	c.publishHistory()
	c.log.Info("history", "dir", dir, "action", done.Label)
	res.Label, res.Did = done.Label, ipc.DidUndo
	if dir == dirRedo {
		res.Did = ipc.DidRedo
	}
	return res, nil
}

// journalStep records an undo or redo in the journal, with what the session
// was before and after: open, closed or gone. The caller holds c.mu.
func (c *Core) journalStep(dir string, a action, before, after, choice string) {
	kind := event.UIUndo
	if dir == dirRedo {
		kind = event.UIRedo
	}
	e := event.Event{Source: event.SourceUser, Kind: kind, Data: map[string]any{
		"action": a.Kind, "label": a.Label, "before": before, "after": after,
	}}
	if choice != "" {
		e.Data["choice"] = choice
	}
	if x := c.sessions[a.Session]; x != nil {
		c.record(x, e)
		return
	}
	// A step of no one session, as a restore of the sidebar's chain or
	// Gabriel's night tuning, has no session's journal to go in: the chain
	// keeps a restore (chain.go), and Gabriel's note the tuning (gabtune.go).
	if a.Session == "" {
		return
	}
	// A closed session's events name the harness it ran.
	e.Session, e.Harness = a.Session, "irie"
	if spec, err := host.ReadSpec(c.paths.SpecFile(a.Session)); err == nil && spec.Harness != "" {
		e.Harness = spec.Harness
	}
	var err error
	if e, err = c.journal.Append(e); err != nil {
		c.log.Warn("journal", "kind", e.Kind, "err", err)
	}
	for s := range c.subs {
		s.event(e)
	}
}

// busy reports whether a row's agent is at work or waits on the user.
func busy(state string) bool {
	return state == ipc.StateWorking || state == ipc.StateNeedsYou || state == ipc.StateStalled
}

// checkClose is what makes closing a's session uncertain.
func checkClose(c *Core, a action) []problem {
	x := c.sessions[a.Session]
	if x == nil {
		if _, ok := c.closedRecord(a.Session); ok {
			return []problem{{code: "closed", question: fmt.Sprintf("%q is closed already.", c.nameOf(a.Session)),
				options: []ipc.ChoiceOption{{Key: ipc.ChoiceSettle, Label: "Leave it closed and move on",
					Detail: "Nothing needs closing, so the history moves on as if " + brand.Name + " had closed it."}},
				recommend: ipc.ChoiceSettle}}
		}
		return []problem{gone(a)}
	}
	var ps []problem
	if x.name != a.Name {
		ps = append(ps, problem{code: "renamed", question: fmt.Sprintf("%q is called %q now.", a.Name, x.name),
			options: []ipc.ChoiceOption{{Key: ipc.ChoiceApply, Label: fmt.Sprintf("Close %q anyway", x.name),
				Detail: "Ends its agent. Its folder and conversation stay, so it can be reopened."}},
			recommend: ipc.ChoiceApply})
	}
	// A frozen session is judged by what it was doing when it froze.
	state := x.wire().State
	frozen := state == ipc.StateFrozen
	if frozen {
		state = x.track.live()
	}
	if busy(state) {
		var what string
		switch {
		case frozen && state == ipc.StateWorking:
			what = "is frozen in the middle of its work"
		case frozen:
			what = "is frozen while it waits for you"
		case state == ipc.StateWorking:
			what = "is still at work"
		default:
			what = "is waiting for you"
		}
		ps = append(ps, problem{code: "busy", question: fmt.Sprintf("%q %s.", x.name, what),
			options: []ipc.ChoiceOption{{Key: ipc.ChoiceApply, Label: "Close it now",
				Detail: "Stops its agent mid-task. Its folder and conversation stay, so it can be reopened and carry on."}},
			recommend: ipc.ChoiceCancel})
	} else if subs, ok := x.subsAtWork(); ok && (state == ipc.StateDone || state == ipc.StateIdle) {
		// Its turn is over, but closing it ends the helpers and teammates
		// it waits on too.
		what := "waits on " + subs.Words() + " still at work"
		if frozen {
			what = "is frozen while it waits on " + subs.Words()
		}
		ps = append(ps, problem{code: "busy", question: fmt.Sprintf("%q %s.", x.name, what),
			options: []ipc.ChoiceOption{{Key: ipc.ChoiceApply, Label: "Close it now",
				Detail: "Stops them mid-task. Its folder and conversation stay, so it can be reopened."}},
			recommend: ipc.ChoiceCancel})
	}
	return ps
}

func gone(a action) problem {
	return problem{code: "gone", question: fmt.Sprintf("%q is gone: "+brand.Name+" no longer has it, open or closed.", a.Name), recommend: ipc.ChoiceSkip}
}

// notOpen is what makes a step about an open session uncertain when its
// session is not open: closed, so there is nothing to verb, or gone. The
// caller holds c.mu.
func notOpen(c *Core, a action, verb string) []problem {
	if _, ok := c.closedRecord(a.Session); ok {
		return []problem{{code: "closed", question: fmt.Sprintf("%q is closed, so there is nothing to %s.", c.nameOf(a.Session), verb), recommend: ipc.ChoiceSkip}}
	}
	return []problem{gone(a)}
}

// alreadyDone is the problem of a step whose session is already as the
// step would leave it: settling moves the history on.
func alreadyDone(question string) problem {
	return problem{code: "already", question: question,
		options: []ipc.ChoiceOption{{Key: ipc.ChoiceSettle, Label: "Leave it as it is and move on",
			Detail: "Nothing needs doing, so the history moves on as if " + brand.Name + " had done it."}},
		recommend: ipc.ChoiceSettle}
}

// doClose closes a's session the way the close op does, and notes when.
func doClose(c *Core, a action) (action, error) {
	if _, err := c.close(ipc.CloseArgs{Session: a.Session}); err != nil {
		return a, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if r, ok := c.closedRecord(a.Session); ok {
		a = a.with("closed", r.Closed.Format(time.RFC3339Nano))
	}
	return a, nil
}

// checkReopen is what makes reopening a's session uncertain: whether it
// can come back at all, and whether it would come back as it went.
func checkReopen(c *Core, a action) []problem {
	if x := c.sessions[a.Session]; x != nil {
		return []problem{{code: "open", question: fmt.Sprintf("%q is open already.", x.name),
			options: []ipc.ChoiceOption{{Key: ipc.ChoiceSettle, Label: "Leave it open and move on",
				Detail: "Nothing needs reopening, so the history moves on as if " + brand.Name + " had reopened it."}},
			recommend: ipc.ChoiceSettle}}
	}
	r, ok := c.closedRecord(a.Session)
	if !ok {
		return []problem{gone(a)}
	}
	cannot := func(code, why string) []problem {
		return []problem{{code: code, question: fmt.Sprintf("%q cannot come back: %s.", r.Name, why), recommend: ipc.ChoiceSkip}}
	}
	spec, err := host.ReadSpec(c.paths.SpecFile(r.ID))
	if err != nil {
		return cannot("no-spec", brand.Name+" lost how it ran")
	}
	if fi, err := os.Stat(spec.Cwd); (err != nil || !fi.IsDir()) && !c.restorable(spec) {
		return cannot("no-folder", fmt.Sprintf("its folder %s is gone", spec.Cwd))
	}
	profile, ok := c.profile(spec.Profile)
	if !ok {
		return cannot("no-profile", fmt.Sprintf("its profile +%s is gone", spec.Profile))
	}
	var ps []problem
	// What its next turn costs once it is back, when its cache has run out.
	price := c.reopenNote(r, time.Now())
	if when, err := time.Parse(time.RFC3339Nano, a.str("closed")); err == nil && !when.Equal(r.Closed) {
		ps = append(ps, problem{code: "changed", question: fmt.Sprintf("%q was reopened and closed again since.", r.Name),
			options:   []ipc.ChoiceOption{{Key: ipc.ChoiceApply, Label: "Reopen it anyway", Detail: "Brings back the session as it was closed last." + price}},
			recommend: ipc.ChoiceApply})
	}
	if c.names(nil)[r.Name] {
		n := unique(r.Name, c.names(nil))
		ps = append(ps, problem{code: "name-taken", question: fmt.Sprintf("Another session is called %q now.", r.Name),
			options:   []ipc.ChoiceOption{{Key: ipc.ChoiceApply, Label: fmt.Sprintf("Reopen it as %q", n), Detail: fmt.Sprintf("Brings it back in its own row under the name %q.", n) + price}},
			recommend: ipc.ChoiceApply})
	}
	h, herr := harnessFor(profile.Harness)
	_, resumes := h.(harness.Resumer)
	if !r.Resume || herr != nil || !resumes {
		if _, err := os.Stat(c.paths.TaskFile(r.ID)); err != nil {
			return cannot("no-task", "it has no conversation to carry on and its task is gone")
		}
		if herr == nil && resumes {
			ps = append(ps, problem{code: "fresh", question: fmt.Sprintf("%q never got going, so there is no conversation to carry on.", r.Name),
				options:   []ipc.ChoiceOption{{Key: ipc.ChoiceApply, Label: "Start its task again", Detail: "Runs its task from the start in the same folder, as a new conversation."}},
				recommend: ipc.ChoiceApply})
		} else {
			ps = append(ps, problem{code: "fresh", question: fmt.Sprintf("%q runs an agent that cannot carry its conversation on.", r.Name),
				options:   []ipc.ChoiceOption{{Key: ipc.ChoiceApply, Label: "Start its task again", Detail: "Its agent starts the task over and remembers nothing of its last run."}},
				recommend: ipc.ChoiceCancel})
		}
	}
	return ps
}

// doReopen reopens a's session the way the reopen op does: it waits for its
// old agent to end first.
func doReopen(c *Core, a action) (action, error) {
	s, err := c.reopen(ipc.ReopenArgs{Session: a.Session})
	if err != nil {
		return a, err
	}
	a.Name = s.Name
	return a.with("closed", nil), nil
}
