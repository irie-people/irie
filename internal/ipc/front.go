package ipc

// The front door (DESIGN §4.25): with an orchestrator, a named agent with
// front = true, each plain task typed in a task bar goes to the agent's
// session first, as words with an id. The agent hands the words on by
// that id, so what arrives is exactly what the user typed, and the user
// can move a request elsewhere in one step.

// OpForward is an addition to the ops of DESIGN §2.4: it hands on words
// that came through the front door, by their id, to a session, as send
// types a message, or to a new session, as spawn starts one. The text is
// the user's, copied from the record, and counts as theirs where it
// arrives. It refuses words that did not come through the front door, and
// words already handed on, started or moved.
const OpForward = "forward"

// ForwardArgs say which words go where. To is a session, by its id or
// name, or "new". For a new session, Profile, Repo (with InPlace), Space
// and Lead stand in for the task bar's; each left empty keeps what the
// task bar sent. Why is the agent's one line on why, for the notice.
type ForwardArgs struct {
	Words   string `json:"words"`
	To      string `json:"to"`
	Profile string `json:"profile,omitempty"`
	Repo    string `json:"repo,omitempty"`
	InPlace bool   `json:"in_place,omitempty"`
	Space   string `json:"space,omitempty"`
	Lead    string `json:"lead,omitempty"`
	Why     string `json:"why,omitempty"`
	// From is the session whose agent hands the words on, which irie ctl
	// forward gives from its environment: only the session the words went
	// to may. "" is the user's own hand.
	From string `json:"from,omitempty"`
}

// ForwardResult names the session that took the words.
type ForwardResult struct {
	Session Session `json:"session"`
}

// ForwardTo is ForwardArgs.To for a new session.
const ForwardTo = "new"

// OpReroute is an addition to the ops of DESIGN §2.4: it moves a request
// that came through the front door to another session, or to a new one,
// as forward hands words on, and tells whoever had it. A move is the
// user's own routing, which teaches the orchestrator, so only the user
// moves: the core refuses an agent's call, asked for or typed.
const OpReroute = "reroute"

// RerouteArgs say which request goes where. The request is the words of
// that id, else the one last handed to Session: the session it went to,
// or the orchestrator's while that holds it still. To, Profile, Repo,
// InPlace, Space and Lead are as ForwardArgs'.
type RerouteArgs struct {
	Words   string `json:"words,omitempty"`
	Session string `json:"session,omitempty"`
	To      string `json:"to"`
	Profile string `json:"profile,omitempty"`
	Repo    string `json:"repo,omitempty"`
	InPlace bool   `json:"in_place,omitempty"`
	Space   string `json:"space,omitempty"`
	Lead    string `json:"lead,omitempty"`
}

// RerouteResult says where the request went, and who had it: Left names
// the session it left, or the orchestrator that held it, and Untold why
// that one could not be told, when it could not.
type RerouteResult struct {
	Words   string  `json:"words"`
	Title   string  `json:"title"`
	Session Session `json:"session"`
	Left    string  `json:"left,omitempty"`
	Untold  string  `json:"untold,omitempty"`
}
