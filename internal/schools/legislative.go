package schools

import (
	"fmt"
	"sort"
	"strings"
)

// The Legislative branch's pies (docs/proposals/american-pie.md): the
// House's seats by where they are and who holds them, the Senate's by the
// people their states hold, and what became of the 118th Congress's
// bills. The figures are congress.go's.

func init() {
	built["Legislative branch"] = legislative
	pieSources = append(pieSources, congressSources...)
}

func legislative() *Node {
	n := &Node{ID: "legislative-branch", Name: "Legislative branch", Unit: "subjects",
		Figure: "Congress: " + num(HouseSeats+SenateSeats) + " voting seats",
		Title:  "The Legislative branch: Congress",
		About:  "\"All legislative Powers herein granted shall be vested in a Congress of the United States, which shall consist of a Senate and House of Representatives.\" (the Constitution, Article I, Section 1). Its pies: the House's 435 voting seats, by where they are and who holds them; the Senate's 100, by the people their states hold; and what became of the bills of the 118th Congress, the last to have run its two years.",
	}
	n.Parts = []*Node{house(n.ID), senate(n.ID), laws118(n.ID)}
	for _, p := range n.Parts {
		p.Value = 1
	}
	return n
}

// house is the House's 435 voting seats by the Census Bureau's divisions,
// each division a pie of its states, and each state whose seats are split
// a pie of who holds them.
func house(parent string) *Node {
	n := &Node{ID: parent + "/house", Name: "The House", Unit: "seats",
		Figure: num(HouseSeats) + " voting seats",
		Title:  "The House's 435 voting seats, by the Census Bureau's divisions",
		About:  fmt.Sprintf("\"Representatives shall be apportioned among the several States according to their respective numbers, counting the whole number of persons in each State, excluding Indians not taxed.\" (the Fourteenth Amendment, Section 2). The 2020 census divided the seats among the 50 states using \"the existing size of the U.S. House of Representatives (435 members) and the Method of Equal Proportions\". The Clerk's list also names %d members outside the 435: the delegates of the District of Columbia, Guam, the Northern Mariana Islands, the Virgin Islands and American Samoa, and Puerto Rico's Resident Commissioner.", Delegates),
		Source: "census-apportionment-2020", Where: "Table 1 and its footnote 2",
		More: []string{"census-divisions", "clerk-members"},
	}
	for _, m := range DelegateMembers {
		role := m.District
		if role == "Delegate" {
			role = "delegate"
		}
		n.List = append(n.List, fmt.Sprintf("%s (%s): %s, %s", m.State, role, m.Name, partyOf(m).one))
	}
	for _, d := range Divisions {
		var ss []StateSeats
		for _, s := range States {
			if DivisionOf(s.State) == d.Name {
				ss = append(ss, s)
			}
		}
		if len(ss) == 0 {
			continue
		}
		in, held, names := 0, Party{}, []string{}
		for _, s := range ss {
			in += s.Seats
			held = held.plus(s.House)
			names = append(names, s.State)
		}
		dn := &Node{ID: n.ID + "/" + slug(d.Name), Name: d.Name, Value: float64(in), Unit: "seats",
			Figure: seats(in) + ": " + partyText(held),
			Title:  "The " + d.Name + " division's " + seats(in) + " in the House, by state",
			About:  strings.Join(names, ", ") + ": the states of the Census Bureau's " + d.Name + " division, by their seats in the House, with who holds them.",
			Source: "census-apportionment-2020", Where: "Table 1", More: []string{"census-divisions", "clerk-members"}}
		for _, s := range ss {
			dn.Parts = append(dn.Parts, houseState(dn.ID, s))
		}
		sortParts(dn.Parts)
		n.Parts = append(n.Parts, dn)
	}
	sortParts(n.Parts)
	n.Also = []*Node{byParty(n.ID, "House", HouseSeats, HouseHeld, func(s StateSeats) Party { return s.House })}
	return n
}

// houseState is a state's seats in the House: a pie of who holds them
// when they are split, a slice of one colour when they are not.
func houseState(parent string, s StateSeats) *Node {
	n := &Node{ID: parent + "/" + slug(s.State), Name: s.State, Value: float64(s.Seats),
		Figure: seats(s.Seats) + ": " + partyText(s.House),
		About:  fmt.Sprintf("%s's seats in the House by the 2020 census: %s, %s. Who held them on the Clerk's list: %s.", s.State, seats(s.Seats), change(s.Change), partyText(s.House)),
		Source: "clerk-members", More: []string{"census-apportionment-2020"}}
	hs := holders(s.House)
	if len(hs) < 2 {
		n.About = join(n.About, seatNotes("House", s.State, ""))
		n.List = houseSeats(s.State, "")
		return n
	}
	n.Unit, n.Title = "seats", s.State+"'s "+seats(s.Seats)+" in the House, by who holds them"
	for _, h := range hs {
		n.Parts = append(n.Parts, &Node{ID: n.ID + "/" + h.id, Name: h.name, Value: float64(h.n), Figure: seats(h.n),
			About: seatNotes("House", s.State, h.id), List: houseSeats(s.State, h.id), Source: "clerk-members"})
	}
	return n
}

// fifths are the states in five groups of ten by their people, the
// largest first, for the Senate's pie.
var fifths = []struct{ name, title string }{
	{"The 10 largest", "The 10 largest states, by their people"},
	{"11th to 20th", "The 11th to 20th largest states, by their people"},
	{"21st to 30th", "The 21st to 30th largest states, by their people"},
	{"31st to 40th", "The 31st to 40th largest states, by their people"},
	{"The 10 smallest", "The 10 smallest states, by their people"},
}

// senate is the Senate's 100 seats by the people their states hold: the
// states in fifths, ten states and twenty senators each, by their people.
func senate(parent string) *Node {
	ss := append([]StateSeats(nil), States...)
	sort.SliceStable(ss, func(i, j int) bool { return ss[i].People > ss[j].People })
	share := func(g []StateSeats) string { return pct(people(g), ApportionmentPopulation) }
	n := &Node{ID: parent + "/senate", Name: "The Senate", Unit: "people",
		Figure: fmt.Sprintf("%d seats, 2 for each state", SenateSeats),
		Whole:  num(ApportionmentPopulation) + " people in the 50 states",
		Title:  "The Senate's 100 seats, by the people their states hold",
		About: fmt.Sprintf("\"The Senate of the United States shall be composed of two Senators from each State, elected by the people thereof, for six years; and each Senator shall have one vote.\" (the Seventeenth Amendment). So every state has two senators, whatever its people. The 10 largest states, with 20 senators, hold %s of the people the 2020 census counted in the 50 states; the 10 smallest, with 20 too, hold %s. The 25 smallest, with half the Senate's seats, hold %s.",
			share(ss[:10]), share(ss[40:]), share(ss[25:])),
		Source: "census-apportionment-2020", Where: "Table 1: the apportionment population of 1 April 2020",
		More: []string{"senate-members"},
	}
	for i, f := range fifths {
		g := ss[i*10 : (i+1)*10]
		held, names := Party{}, []string{}
		for _, s := range g {
			held = held.plus(s.Senate)
			names = append(names, s.State)
		}
		fn := &Node{ID: n.ID + "/" + slug(f.name), Name: f.name, Value: float64(people(g)), Unit: "people",
			Figure: "20 senators, " + num(people(g)) + " people",
			Title:  f.title,
			About:  fmt.Sprintf("%s: %s of the 50 states' people, with 20 of the Senate's 100 seats, held by %s.", strings.Join(names, ", "), share(g), partyText(held)),
			Source: "census-apportionment-2020", Where: "Table 1", More: []string{"senate-members"}}
		for _, s := range g {
			fn.Parts = append(fn.Parts, &Node{ID: fn.ID + "/" + slug(s.State), Name: s.State, Value: float64(s.People),
				Figure: num(s.People) + " people; 2 senators: " + partyText(s.Senate),
				About: join(fmt.Sprintf("%s: %s people by the 2020 census, %s of the 50 states', with 2 of the Senate's 100 seats and %d of the House's 435. Its senators on the Senate's list: %s.",
					s.State, num(s.People), pct(s.People, ApportionmentPopulation), s.Seats, partyText(s.Senate)), seatNotes("Senate", s.State, "")),
				List:   senators(s.State),
				Source: "census-apportionment-2020", Where: "Table 1", More: []string{"senate-members"}})
		}
		n.Parts = append(n.Parts, fn)
	}
	n.Also = []*Node{byParty(n.ID, "Senate", SenateSeats, SenateHeld, func(s StateSeats) Party { return s.Senate })}
	return n
}

// byParty is a chamber's seats by who holds them, each slice listing the
// states where it holds seats, the most first.
func byParty(parent, chamber string, total int, held Party, of func(StateSeats) Party) *Node {
	src := map[string]string{"House": "clerk-members", "Senate": "senate-members"}[chamber]
	n := &Node{ID: parent + "/by-party", Name: "By party", Unit: "seats", Value: float64(total),
		Figure: seats(total) + ": " + partyText(held),
		Title:  "Who holds the " + chamber + "'s " + seats(total) + ", by party",
		About:  "The " + chamber + "'s seats by who held them on its own list of 30 November 2026. Each slice lists the states where it holds seats, the most first.",
		Source: src}
	for _, h := range holders(held) {
		p := &Node{ID: n.ID + "/" + h.id, Name: h.name, Value: float64(h.n), Figure: seats(h.n),
			About: seatNotes(chamber, "", h.id), Source: src}
		type count struct {
			state string
			n     int
		}
		var in []count
		for _, s := range States {
			if k := h.of(of(s)); k > 0 {
				in = append(in, count{s.State, k})
			}
		}
		sort.SliceStable(in, func(i, j int) bool { return in[i].n > in[j].n })
		for _, c := range in {
			p.List = append(p.List, c.state+": "+seats(c.n))
		}
		n.Parts = append(n.Parts, p)
	}
	return n
}

// laws118 is what became of the 118th Congress's bills and joint
// resolutions: law or not, each by the chamber it began in, each chamber
// by kind.
func laws118(parent string) *Node {
	in, law := 0, 0
	for _, m := range Measures118 {
		in += m.Introduced
		law += m.Laws
	}
	n := &Node{ID: parent + "/laws", Name: "The laws", Unit: "measures",
		Figure: num(law) + " of " + num(in) + " became law",
		Title:  "What became of the 118th Congress's " + num(in) + " bills and joint resolutions",
		About: fmt.Sprintf("The 118th Congress met in 2023 and 2024. Its members introduced %s bills and joint resolutions, the measures that can become law, and %s became law, %s: public laws 118-1 to 118-%d. The 119th Congress's own count comes once its terms end, \"at noon on the 3d day of January\" (the Twentieth Amendment), in 2027.",
			num(in), num(law), pct(law, in), Laws118),
		Source: "congress-gov-118", Where: "its counts of the bills and joint resolutions introduced, and its list of public laws"}
	became := measures(n.ID+"/became-law", "Became law", "laws", func(introduced, laws int) int { return laws })
	became.Figure = num(law) + " public laws"
	notLaw := measures(n.ID+"/not-law", "Did not become law", "bills and joint resolutions that did not become law", func(introduced, laws int) int { return introduced - laws })
	n.Parts = []*Node{notLaw, became}
	sortParts(n.Parts)
	return n
}

// measures is a pie of the measures count counts, by the chamber each
// began in, each chamber a pie of its bills and joint resolutions where it
// has both.
func measures(id, name, what string, count func(introduced, laws int) int) *Node {
	n := &Node{ID: id, Name: name, Unit: "measures", Source: "congress-gov-118"}
	total := 0
	for _, chamber := range []string{"House", "Senate"} {
		c := &Node{ID: id + "/" + slug(chamber), Name: "Began in the " + chamber, Source: "congress-gov-118"}
		var kinds []string
		sum := 0
		for _, m := range Measures118 {
			if m.Chamber != chamber {
				continue
			}
			k := count(m.Introduced, m.Laws)
			if k == 0 {
				continue
			}
			sum += k
			kinds = append(kinds, num(k)+" "+m.Kind)
			c.Parts = append(c.Parts, &Node{ID: c.ID + "/" + slug(m.Kind), Name: strings.ToUpper(m.Kind[:1]) + m.Kind[1:],
				Value: float64(k), Figure: num(k) + " " + m.Kind, Source: "congress-gov-118"})
		}
		c.Value, c.Figure = float64(sum), strings.Join(kinds, " and ")
		c.About = fmt.Sprintf("Of the 118th Congress's %s, %s began in the %s: %s.", what, num(sum), chamber, c.Figure)
		if len(c.Parts) < 2 {
			c.Parts = nil
		} else {
			c.Unit, c.Title = "measures", fmt.Sprintf("The %s of its %s that began in the %s, by kind", num(sum), what, chamber)
			sortParts(c.Parts)
		}
		total += sum
		n.Parts = append(n.Parts, c)
	}
	sortParts(n.Parts)
	n.Value, n.Figure = float64(total), num(total)+" measures"
	n.Title = fmt.Sprintf("The 118th Congress's %s %s, by the chamber each began in", num(total), what)
	return n
}

// A holder is who holds seats: a party, independents, or no one.
type holder struct {
	id, name, one, many string
	of                  func(Party) int
}

var holderKinds = []holder{
	{"republicans", "Republicans", "Republican", "Republicans", func(p Party) int { return p.R }},
	{"democrats", "Democrats", "Democrat", "Democrats", func(p Party) int { return p.D }},
	{"independents", "Independents", "independent", "independents", func(p Party) int { return p.I }},
	{"vacant", "Vacant", "vacant", "vacant", func(p Party) int { return p.Vacant }},
}

// holding is a holder with the seats it holds.
type holding struct {
	holder
	n int
}

// holders are who hold a Party's seats, the most first.
func holders(p Party) []holding {
	var out []holding
	for _, h := range holderKinds {
		if n := h.of(p); n > 0 {
			out = append(out, holding{h, n})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].n > out[j].n })
	return out
}

// partyText says who holds the seats: "43 Democrats, 8 Republicans, 1
// independent".
func partyText(p Party) string {
	var out []string
	for _, h := range holders(p) {
		w := h.many
		if h.n == 1 {
			w = h.one
		}
		out = append(out, fmt.Sprintf("%d %s", h.n, w))
	}
	return strings.Join(out, ", ")
}

func (p Party) plus(q Party) Party {
	return Party{R: p.R + q.R, D: p.D + q.D, I: p.I + q.I, Vacant: p.Vacant + q.Vacant}
}

// seatNotes are the notes on a chamber's seats, for a state and a holder,
// "" matching any.
func seatNotes(chamber, state, holder string) string {
	var out []string
	for _, x := range SeatNotes {
		if x.Chamber == chamber && (state == "" || x.State == state) && (holder == "" || x.Holder == holder) {
			out = append(out, x.Note)
		}
	}
	return strings.Join(out, " ")
}

// partyOf is the holder a member counts under: their party, or vacant
// for a vacant seat.
func partyOf(m Member) holder {
	id := map[byte]string{'R': "republicans", 'D': "democrats", 'I': "independents", 0: "vacant"}[m.Party]
	for _, h := range holderKinds {
		if h.id == id {
			return h
		}
	}
	panic(fmt.Sprintf("no holder for %s's party %q", m.Name, m.Party))
}

// houseSeats names a state's House seats held by the holder id, or all
// of them for "", in the Clerk's order: "1st district: Barry Moore",
// "At large: …", "20th district: vacant".
func houseSeats(state, id string) []string {
	var out []string
	for _, ms := range [][]Member{Representatives, HouseVacancies} {
		for _, m := range ms {
			if m.State != state || (id != "" && partyOf(m).id != id) {
				continue
			}
			d := m.District + " district"
			if m.District == "At Large" {
				d = "At large"
			}
			who := m.Name
			if who == "" {
				who = "vacant"
			}
			out = append(out, d+": "+who)
		}
	}
	return out
}

// senators names a state's senators: "Angus S. King, Jr., independent".
func senators(state string) []string {
	var out []string
	for _, m := range Senators {
		if m.State == state {
			out = append(out, m.Name+", "+partyOf(m).one)
		}
	}
	return out
}

// seats says n seats: "1 seat", "52 seats".
func seats(n int) string {
	if n == 1 {
		return "1 seat"
	}
	return num(n) + " seats"
}

// change says how a state's seats changed against the 2010 census's.
func change(c int) string {
	switch {
	case c > 0:
		return fmt.Sprintf("%d more than by the 2010 census", c)
	case c < 0:
		return fmt.Sprintf("%d fewer than by the 2010 census", -c)
	}
	return "as many as by the 2010 census"
}

// people is the states' people, together.
func people(ss []StateSeats) int {
	n := 0
	for _, s := range ss {
		n += s.People
	}
	return n
}

// pct is a of b as a percentage, to a tenth.
func pct(a, b int) string {
	return fmt.Sprintf("%.1f%%", 100*float64(a)/float64(b))
}

// join puts sentences together, leaving out the empty.
func join(ss ...string) string {
	var out []string
	for _, s := range ss {
		if s != "" {
			out = append(out, s)
		}
	}
	return strings.Join(out, " ")
}

// num writes n with a comma between each three digits.
func num(n int) string { return commas(int64(n)) }
