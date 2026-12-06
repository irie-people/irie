package ipc

// Leads (DESIGN §4.1, "Under a lead"): a session may go under another of
// the same machine's sessions, its lead, and a sidebar draws it under the
// lead's card, a step in, as it draws the lead's helpers, though it is a
// session of its own. A session an agent starts goes under that agent's
// session. A row says its lead as Lead while the lead is open and in the
// same place: the same space, Pinned or Parked with it, else the same
// group. Those under a lead come just after it in the list's one order,
// each with those under it.
const OpLead = "lead"

// MaxLeadDepth is how many leads deep a session may be: one under a lead at
// the top is one deep.
const MaxLeadDepth = 4

// LeadArgs put Sessions under session Lead, or with Lead "" take them out
// from under their leads. Under a lead, each goes in the lead's place, its
// group and Pinned or Parked with it, with the sessions under it: last
// among those under the lead, or just before session Before or just after
// session After of them. Taken out, each stays in the lead's place, just
// after the lead and those under it, or just before Before or after After.
// A lead never goes under one of its own sessions, nor past MaxLeadDepth,
// nor under a session of another space or machine. It is one step of the
// history, which one undo takes back.
type LeadArgs struct {
	Sessions []string `json:"sessions"`
	Lead     string   `json:"lead,omitempty"`
	Before   string   `json:"before,omitempty"`
	After    string   `json:"after,omitempty"`
}

// LeadResult lists the sessions the op put under Lead or took out, and how
// many steps of the history it took: none when it changed nothing.
type LeadResult struct {
	Sessions []string `json:"sessions,omitempty"`
	Steps    int      `json:"steps,omitempty"`
}
