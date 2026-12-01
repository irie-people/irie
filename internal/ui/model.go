// Package ui is the sidebar (DESIGN §4.1): a header pinned at the top, the
// List │ Repo tabs, the session list in groups of cards, a status strip or
// details card, and a command bar pinned at the bottom. It is a pure client
// of the core's socket and never calls tmux.
package ui

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
	"unicode"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/ipc"
)

// Backend is what the sidebar asks of the core.
type Backend interface {
	// Input sends what was typed in the command bar, which the core reads
	// and does: a task to start, a status question or a : command (DESIGN
	// §4.2). The sidebar keeps no rules of its own for the words.
	Input(ipc.InputArgs) (ipc.InputResult, error)
	Show(id string, focus bool) error
	// Complete returns the tokens that complete an @ or + token, and for a
	// + token what each profile runs and costs.
	Complete(text string) (ipc.CompleteResult, error)
	// Move carries a session that runs outside Irie on in Irie.
	Move(vendorID, profile string) (ipc.Session, error)
	// Rate rates a session's work good or bad, which teaches the router.
	Rate(id, verdict string) error
	// Close closes a session.
	Close(id string) error
	// Undo and Redo step back and forth through the history; a choice
	// answers a question the core asked.
	Undo(ipc.UndoArgs) (ipc.UndoResult, error)
	Redo(ipc.UndoArgs) (ipc.UndoResult, error)
}

// FrameMsg carries one frame of the core's subscription.
type FrameMsg struct{ Frame ipc.Frame }

// OfflineMsg reports that the core cannot be reached.
type OfflineMsg struct{}

type (
	// inputMsg is what the core made of the command bar's text.
	inputMsg struct {
		r   ipc.InputResult
		err error
	}
	shownMsg     struct{ err error }
	tickMsg      struct{}
	completedMsg struct {
		token      string // what was completed
		items      []string
		notes      []string         // what each item runs and costs, for profiles
		unrunnable []ipc.Unrunnable // local models it names that no task can run on
		err        error
	}
	ratedMsg struct {
		name, verdict string
		err           error
	}
)

type focusArea int

const (
	focusList focusArea = iota
	focusBar
)

type connState int

const (
	connecting connState = iota
	online
	offline
)

const (
	barPrompt   = " › "
	maxBarLines = 8
	// The textarea keeps at most this many lines and silently drops the
	// rest of a longer paste, so such a paste is refused instead.
	maxBarContent = 10000
)

// Options are the model's outside dependencies and settings.
type Options struct {
	Now       func() time.Time
	Home      string // for ~ paths
	RedOnDone bool   // ui.red_on_done: done rows are red, not green
	Theme     string // ui.theme: the palette; "" is rosewater
	// Tips is ui.bar = tips (DESIGN §2.10): the title bar leaves out its
	// words of encouragement.
	Tips bool
}

// Model is the sidebar's Bubble Tea model.
type Model struct {
	backend   Backend
	now       func() time.Time
	home      string
	redOnDone bool
	tips      bool // ui.bar = tips: no tagline in the title bar

	theme    theme      // ui.theme's light and dark sets, or the Mac app's palette once the header says it
	pal      palette    // the one in use
	appTheme *ipc.Theme // the Mac app's palette, as the header last said it
	dark     bool       // the terminal's background is dark, or has not been told
	known    bool       // the terminal has told its background
	asked    int        // ticks that asked for it since the last size change

	width, height int
	conn          connState
	gotSnapshot   bool
	head          ipc.Header // the plan's use and the machine's memory

	sessions []ipc.Session
	view     listView        // how the list groups them (list.go)
	folded   map[string]bool // folded groups, by key; never changed in place
	sel      int             // the selected entry of items(), -1 when the list is empty
	offset   int             // the first entry on screen
	hover    string          // the key of the entry or tab under the pointer
	pending  string
	drag     *drag // what the mouse holds (control.go)

	outside        []ipc.OutsideSession // the Outside Irie group, after the sessions (outside.go)
	outsideProblem string
	moving         bool
	confirming     string    // the outside session a first m asked to move
	confirmedAt    time.Time // when it asked
	thawingAll     time.Time // when a first F asked to thaw them all (control.go)
	closing        string    // the card a first x said has work not landed (close.go)
	closingAt      time.Time // when it said so

	undoLabel, redoLabel string      // what u and U would do next, from the history frame (undo.go)
	menu                 *choiceMenu // a question about an undo or redo, while it waits for an answer

	zen      bool      // this sidebar is in zen (zen.go)
	zenShows string    // the session it said zen shows
	zenSaid  time.Time // when it last said it was in zen

	focus     focusArea
	bar       textarea.Model
	chips     []chip // pastes over chipMin, shown in the bar by their labels
	spawning  bool
	status    string
	statusErr bool
	saidTells map[string]bool // the tells this sidebar has said (sayTells)
}

// New returns a sidebar that talks to b.
func New(b Backend, o Options) Model {
	if o.Now == nil {
		o.Now = time.Now
	}
	bar := textarea.New()
	bar.ShowLineNumbers = false
	bar.CharLimit = 0 // a task has no length cap
	bar.MaxWidth = 0
	bar.MaxHeight = maxBarLines
	// MaxHeight alone would also stop input at that many lines.
	bar.MaxContentHeight = math.MaxInt32
	bar.DynamicHeight = true
	bar.MinHeight = 1
	bar.Placeholder = "What should we work on?"
	bar.SetPromptFunc(lipgloss.Width(barPrompt), func(info textarea.PromptInfo) string {
		if info.LineNumber == 0 {
			return barPrompt
		}
		return strings.Repeat(" ", lipgloss.Width(barPrompt))
	})
	bar.KeyMap.InsertNewline = key.NewBinding(key.WithKeys("shift+enter", "ctrl+j"))
	// The terminal's own cursor, not a drawn one, so a screen magnifier or
	// reader can follow the typing (View places it).
	bar.SetVirtualCursor(false)

	th, ok := themes[o.Theme]
	if !ok {
		th = themes[defaultTheme]
	}
	// Parked starts folded, so a session parked goes out of sight.
	folded := map[string]bool{parkedKey: true}
	m := Model{backend: b, now: o.Now, home: o.Home, redOnDone: o.RedOnDone, tips: o.Tips, theme: th, folded: folded, sel: -1, focus: focusBar, bar: bar}
	m.setDark(true)
	m.bar.Focus()
	return m
}

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return tickMsg{} })
}

// andBackground is next and a request for the terminal's background colour,
// which comes back as a tea.BackgroundColorMsg. It is never inlined, so its
// command has one address, by which the tests find it. tea.Batch's command
// has another address wherever the compiler inlines it, and where it does
// changes from one Go release to the next.
//
//go:noinline
func andBackground(next tea.Cmd) tea.Cmd {
	return func() tea.Msg { return tea.BatchMsg{next, tea.RequestBackgroundColor} }
}

func (m Model) Init() tea.Cmd { return andBackground(tick()) }

func (m *Model) setFocus(f focusArea) {
	m.focus = f
	if f == focusBar {
		m.bar.Focus()
	} else {
		m.bar.Blur()
	}
}

func (m *Model) setStatus(s string, isErr bool) { m.status, m.statusErr = s, isErr }

func (m Model) index(id string) int {
	return slices.IndexFunc(m.sessions, func(s ipc.Session) bool { return s.ID == id })
}

func before(a, b ipc.Session) bool {
	if !a.Created.Equal(b.Created) {
		return a.Created.Before(b.Created)
	}
	return a.ID < b.ID
}

// sayTells says in the status line each tell the header carries that
// this sidebar has not said yet (ipc.Tell), the newest last. It leaves it
// standing for the Mac app, which shows it as a notice and says it did.
func (m *Model) sayTells() {
	for _, t := range m.head.Tells {
		if m.saidTells[t.ID] {
			continue
		}
		if m.saidTells == nil {
			m.saidTells = map[string]bool{}
		}
		m.saidTells[t.ID] = true
		m.setStatus(t.Text, t.Level == "warn")
	}
}

func (m *Model) apply(f ipc.Frame) {
	// The selection stays on what it is on. Entries that come and go above
	// the screen leave it as it is: the first entry on screen stays first,
	// unless it moved to another group.
	selected, top, topGroup := "", "", ""
	if items := m.items(); len(items) > 0 {
		if m.sel >= 0 && m.sel < len(items) {
			selected = items[m.sel].key
		}
		if m.offset < len(items) {
			top, topGroup = items[m.offset].key, items[m.offset].group.key
		}
	}
	switch f.T {
	case ipc.FrameOutside:
		m.setOutside(f)
	case ipc.FrameHeader:
		if f.Header != nil {
			m.head = *f.Header
			m.takeTheme(m.head.Theme)
			m.sayTells()
		}
		return
	case ipc.FrameHistory:
		m.undoLabel, m.redoLabel = f.Undo, f.Redo
		return
	case ipc.FrameSnapshot:
		m.sessions = slices.Clone(f.Sessions)
		if f.Header != nil {
			m.head = *f.Header
			m.takeTheme(m.head.Theme)
			m.sayTells()
		}
		if !m.gotSnapshot && len(m.sessions) > 0 && m.bar.Value() == "" {
			m.setFocus(focusList)
		}
		m.gotSnapshot = true
	case ipc.FrameUpsert:
		if f.Session == nil {
			return
		}
		if i := m.index(f.Session.ID); i >= 0 {
			m.sessions[i] = *f.Session
		} else {
			i := slices.IndexFunc(m.sessions, func(s ipc.Session) bool { return before(*f.Session, s) })
			if i < 0 {
				i = len(m.sessions)
			}
			m.sessions = slices.Insert(m.sessions, i, *f.Session)
		}
	case ipc.FrameRemove:
		i := m.index(f.ID)
		if i < 0 {
			return
		}
		m.sessions = slices.Delete(m.sessions, i, i+1)
	}
	// Rows keep the core's one order (control.go).
	m.sortByOrder()
	items := m.items()
	// The selection follows its entry; when that went, it moves to the next.
	if i := keyIndex(items, selected); i >= 0 {
		m.sel = i
	}
	// Only the row of a task started here scrolls into view. Nothing else
	// the core sends moves the list, so it holds still while you read it.
	reveal := false
	if m.pending != "" && m.index(m.pending) >= 0 {
		m.unfoldFor(m.pending)
		items = m.items()
		m.sel, m.pending, reveal = m.sessionIndex(m.pending), "", true
	}
	if m.sel < 0 && len(items) > 0 {
		m.sel = firstSession(items)
	}
	if i := keyIndex(items, top); i >= 0 && items[i].group.key == topGroup {
		m.offset = i
	}
	if reveal {
		m.reveal()
	} else {
		m.clamp()
	}
}

func (m Model) showCmd(focus bool) tea.Cmd {
	s, ok := m.selSession()
	if !ok {
		return nil
	}
	id, b := s.ID, m.backend
	return func() tea.Msg { return shownMsg{err: b.Show(id, focus)} }
}

// pick selects the session with id, once its row is in, unfolding its
// group, and scrolls it into view; else it waits for it.
func (m *Model) pick(id string) {
	m.pending = id
	if m.index(id) >= 0 {
		m.unfoldFor(id)
		m.moveTo(m.sessionIndex(id))
		m.pending = ""
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case pingMsg:
		// The loop is here: the answer goes out on a goroutine of its own.
		return m, func() tea.Msg { msg.answer(msg.n); return nil }
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.bar.MaxHeight = m.maxBar()
		m.bar.SetWidth(m.barWidth())
		m.reveal()
		// A new size may be a client of another terminal attaching.
		m.asked = 0
		return m, tea.RequestBackgroundColor
	case tea.BackgroundColorMsg:
		m.known = true
		m.setDark(msg.IsDark())
	case tickMsg:
		renew := m.zenRenew()
		if !m.known && m.asked < askBackground {
			m.asked++
			return m, tea.Batch(andBackground(tick()), renew)
		}
		return m, tea.Batch(tick(), renew)
	case FrameMsg:
		m.conn = online
		m.apply(msg.Frame)
		m.zenFollow()
	case zenMsg:
		if msg.err != nil {
			m.setStatus("zen: "+msg.err.Error(), true)
		}
	case OfflineMsg:
		m.conn = offline
	case inputMsg:
		// inputDone changes m, so it runs before m is returned.
		cmd := m.inputDone(msg)
		return m, cmd
	case shownMsg:
		if msg.err != nil {
			m.setStatus(msg.err.Error(), true)
		}
	case movedMsg:
		m.moved(msg)
	case closedMsg:
		m.closedDone(msg)
	case landedMsg:
		// The call changes m, so it comes before m is returned.
		cmd := m.landedDone(msg)
		return m, cmd
	case undoneMsg:
		m.undone(msg)
	case completedMsg:
		m.completed(msg)
	case ratedMsg:
		if msg.err != nil {
			m.setStatus(msg.err.Error(), true)
		} else {
			m.setStatus(fmt.Sprintf("rated %s %s; the router learns from it", msg.name, msg.verdict), false)
		}
	case tea.PasteMsg:
		if m.focus != focusBar {
			m.setFocus(focusBar)
		}
		if len(msg.Content) > chipMin {
			c := newChip(msg.Content)
			m.chips = append(m.chips, c)
			m.bar.InsertString(c.label)
			m.clamp()
			return m, nil
		}
		if n := strings.Count(m.bar.Value(), "\n") + strings.Count(msg.Content, "\n") + 1; n > maxBarContent {
			m.setStatus(fmt.Sprintf("paste too long for the command bar (%d lines); save it to a file and name the file in the task", n), true)
			return m, nil
		}
		var cmd tea.Cmd
		m.bar, cmd = m.bar.Update(msg)
		m.clamp()
		return m, cmd
	case tea.MouseWheelMsg:
		if m.zen {
			break // zen's one card doesn't scroll
		}
		switch msg.Button {
		case tea.MouseWheelUp:
			m.scroll(-1)
		case tea.MouseWheelDown:
			m.scroll(1)
		}
		m.hover = m.hoverAt(msg.X, msg.Y)
	case tea.MouseMotionMsg:
		if m.zen {
			break
		}
		// With the button held the pointer carries what it took hold of;
		// else it lights what it is over.
		if msg.Button == tea.MouseLeft && m.drag != nil {
			m.hover = ""
			m.dragTo(msg.Y)
			// Held on the list's edge, it scrolls the list (control.go).
			return m, m.holdAt(msg.Y)
		}
		m.hover = m.hoverAt(msg.X, msg.Y)
	case tea.BlurMsg:
		m.hover = ""
	case tea.MouseClickMsg:
		if msg.Button != tea.MouseLeft || m.menu != nil {
			break
		}
		if m.zen {
			// In zen a click goes only to the command bar.
			if msg.Y >= m.barTop()-b2i(m.tabbed()) {
				m.setFocus(focusBar)
			}
			break
		}
		m.confirming, m.thawingAll, m.closing = "", time.Time{}, ""
		if v, ok := tabAt(msg.X); ok && m.tabbed() && msg.Y == m.tabsTop() {
			m.setView(v)
			break
		}
		if i, _, ok := m.at(msg.Y); ok {
			// The press takes hold of what it is on. The release opens it,
			// as a click does, or drops a card a drag carried (control.go).
			m.press(i)
			m.drag.down, m.drag.row = msg.Y, msg.Y
			return m, nil
		}
		if msg.Y >= m.barTop()-b2i(m.tabbed()) {
			m.setFocus(focusBar)
		}
	case tea.MouseReleaseMsg:
		if m.zen {
			break
		}
		return m.release(msg.Y)
	case controlledMsg:
		m.controlled(msg)
	case dragScrollMsg:
		return m, m.dragScroll(msg.d)
	case tea.KeyPressMsg:
		if m.menu != nil {
			return m.menuKey(msg)
		}
		if m.focus == focusBar {
			return m.barKey(msg)
		}
		return m.listKey(msg)
	}
	return m, nil
}

func (m Model) listKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	m.setStatus("", false)
	if m.zen {
		return m.zenKeys(msg)
	}
	if msg.String() != "m" {
		m.confirming = "" // any other key cancels a move
	}
	if msg.String() != "F" {
		m.thawingAll = time.Time{} // and a thaw of them all
	}
	if msg.String() != "x" {
		m.closing = "" // and a close of work not landed
	}
	switch msg.String() {
	case "up", "k":
		m.moveTo(m.sel - 1)
	case "down", "j":
		m.moveTo(m.sel + 1)
	case "pgup":
		m.moveTo(m.sel - max(1, m.visible(m.items())))
	case "pgdown":
		m.moveTo(m.sel + max(1, m.visible(m.items())))
	case "home":
		m.moveTo(0)
	case "end":
		m.moveTo(m.rowCount() - 1)
	case "enter", "space":
		cmd := m.open(msg.String() == "enter")
		return m, cmd
	case "v":
		m.setView(1 - m.view)
	case "m":
		cmd := m.moveSelected()
		return m, cmd
	case "f", "F":
		return m.freezeKey(msg.String() == "F")
	case "!":
		return m.promoteKey("")
	case "z":
		return m.parkKey()
	case "Z":
		m.foldParked()
	case "r":
		// The name is edited in the command bar, with its keys and the
		// terminal's own cursor; Enter renames, Esc keeps the name.
		s, ok := m.selSession()
		if !ok {
			m.setStatus("select one of "+brand.Name+"'s sessions to rename it", true)
			break
		}
		m.setFocus(focusBar)
		m.bar.SetValue(":rename " + s.Name)
		m.clamp()
		m.setStatus("Enter renames it, Esc keeps its name", false)
	case "x":
		cmd := m.closeSelected()
		return m, cmd
	case "u":
		return m, m.undoCmd(dirUndo, "", "")
	case "U":
		return m, m.undoCmd(dirRedo, "", "")
	case "+":
		return m, m.rateCmd(ipc.Good)
	case "-":
		return m, m.rateCmd(ipc.Bad)
	case "~":
		return m.zenKey()
	case "tab":
		m.setFocus(focusBar)
	case ":":
		m.setFocus(focusBar)
		m.bar.SetValue(":")
	}
	return m, nil
}

func (m Model) barKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		if m.spawning {
			return m, nil
		}
		// The core reads the words, with what is selected for a : command
		// to act on, and long pastes go as they were pasted.
		in := ipc.InputArgs{Text: m.bar.Value(), Pastes: pastes(m.chips)}
		if s, ok := m.selSession(); ok {
			in.Session = s.ID
		}
		if o, ok := m.selOutside(); ok {
			in.Outside = o.Key()
		}
		// A header of one of your groups, for :nest and :ungroup.
		if it, ok := m.selected(); ok && it.kind == itemGroup && it.group.user != "" && !it.group.bare {
			in.Group = it.group.user
		}
		m.spawning = true
		if first, _, _ := strings.Cut(strings.TrimSpace(in.Text), "\n"); !strings.HasPrefix(first, ":") {
			m.setStatus("starting…", false)
		}
		b := m.backend
		return m, func() tea.Msg {
			r, err := b.Input(in)
			return inputMsg{r: r, err: err}
		}
	case "esc":
		m.bar.Reset()
		m.chips = nil
		m.setStatus("", false)
		m.setFocus(focusList)
		return m, nil
	case "tab":
		word, _, ok := m.wordAtCursor()
		if !ok || word == "" || !strings.ContainsAny(word[:1], "@+") {
			return m, nil
		}
		b := m.backend
		return m, func() tea.Msg {
			r, err := b.Complete(word)
			return completedMsg{token: word, items: r.Items, notes: r.Notes, unrunnable: r.Unrunnable, err: err}
		}
	}
	// As the bar grows the list shows fewer rows, but the rows it shows stay
	// where they are, even when the selected one drops out of sight.
	var cmd tea.Cmd
	m.bar, cmd = m.bar.Update(msg)
	m.clamp()
	return m, cmd
}

// rateCmd rates the selected session. A row outside Irie has nothing to
// rate.
func (m Model) rateCmd(verdict string) tea.Cmd {
	s, ok := m.selSession()
	if !ok {
		return nil
	}
	b := m.backend
	return func() tea.Msg { return ratedMsg{name: s.Name, verdict: verdict, err: b.Rate(s.ID, verdict)} }
}

// inputDone shows what the core made of the bar's text. The bar empties,
// but for :route, whose task stays to be changed or started. A question's
// answer leaves the keyboard in the bar; anything else selects the session
// it started or acted on, shows a tool session with the keyboard, or opens
// the core's question when it asks one.
func (m *Model) inputDone(msg inputMsg) tea.Cmd {
	m.spawning = false
	if msg.err != nil {
		m.setStatus(msg.err.Error(), true)
		return nil
	}
	r := msg.r
	if r.Op != ipc.OpRoute {
		m.bar.Reset()
		m.chips = nil
	}
	switch r.Did {
	case ipc.InputAnswered:
		m.setStatus(r.Text, false)
		return nil
	case ipc.InputAsked:
		m.setFocus(focusList)
		m.undone(undoneMsg{dir: r.Op, r: ipc.UndoResult{Did: ipc.DidAsk, Label: r.Text, Choice: r.Choice}})
		return nil
	}
	m.setFocus(focusList)
	m.setStatus(r.Text, false)
	if r.Session == nil {
		return nil
	}
	m.pick(r.Session.ID)
	if !r.Show {
		return nil
	}
	id, b := r.Session.ID, m.backend
	return func() tea.Msg { return shownMsg{err: b.Show(id, true)} }
}

// wordAtCursor returns the part before the cursor of the word it is in,
// and the column where that word starts. Tokens live on the first line, so
// ok is false on the others.
func (m Model) wordAtCursor() (word string, start int, ok bool) {
	if m.bar.Line() != 0 {
		return "", 0, false
	}
	first, _, _ := strings.Cut(m.bar.Value(), "\n")
	line := []rune(first)
	col := min(m.bar.Column(), len(line))
	start = col
	for start > 0 && !unicode.IsSpace(line[start-1]) {
		start--
	}
	return string(line[start:col]), start, true
}

// completed applies Tab's answer, unless the bar has moved on: one
// candidate replaces the token, and the status strip says what a profile
// runs and costs; several complete their common start and are listed in
// the status strip. Local models no task can run on are never completed:
// the strip names them after the others, and alone says why.
func (m *Model) completed(msg completedMsg) {
	word, start, ok := m.wordAtCursor()
	if !ok || word != msg.token {
		return
	}
	var cannot []string
	for _, u := range msg.unrunnable {
		cannot = append(cannot, u.Item)
	}
	switch {
	case msg.err != nil:
		m.setStatus(msg.err.Error(), true)
	case len(msg.items) == 0 && len(msg.unrunnable) == 1:
		m.setStatus(msg.unrunnable[0].Item+" cannot run a task: "+msg.unrunnable[0].Note, false)
	case len(msg.items) == 0 && len(cannot) > 0:
		m.setStatus("no task can run on "+strings.Join(cannot, "  "), false)
	case len(msg.items) == 0:
		m.setStatus("no match for "+word, false)
	case len(msg.items) == 1:
		// A directory leaves the cursor in the path, for the next part.
		m.replaceWord(start, word, msg.items[0], !strings.HasSuffix(msg.items[0], "/"))
		note := ""
		if len(msg.notes) == 1 {
			note = msg.notes[0]
		}
		m.setStatus(note, false)
	default:
		if p := commonPrefix(msg.items); len([]rune(p)) > len([]rune(word)) {
			m.replaceWord(start, word, p, false)
		}
		status := strings.Join(msg.items, "  ")
		if len(cannot) > 0 {
			status += "  · cannot run: " + strings.Join(cannot, "  ")
		}
		m.setStatus(status, false)
	}
}

// replaceWord puts repl in place of the first line's word at start, with a
// space after it when space is set and none follows, and moves the cursor
// to its end.
func (m *Model) replaceWord(start int, word, repl string, space bool) {
	lines := strings.Split(m.bar.Value(), "\n")
	line := []rune(lines[0])
	tail := line[start+len([]rune(word)):]
	if space && (len(tail) == 0 || !unicode.IsSpace(tail[0])) {
		repl += " "
	}
	lines[0] = string(line[:start]) + repl + string(tail)
	m.bar.SetValue(strings.Join(lines, "\n"))
	m.bar.MoveToBegin()
	m.bar.SetCursorColumn(start + len([]rune(repl)))
	m.clamp()
}

func commonPrefix(items []string) string {
	p := []rune(items[0])
	for _, s := range items[1:] {
		r := []rune(s)
		n := 0
		for n < len(p) && n < len(r) && p[n] == r[n] {
			n++
		}
		p = p[:n]
	}
	return string(p)
}
