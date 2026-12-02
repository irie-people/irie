package schools

import (
	"strings"
	"testing"
)

// TestTheSeatsAddUp: the states' people and House seats make the census
// table's printed totals, and their seats gained and lost balance; every
// state's House seats are each held or vacant on the Clerk's list, and it
// has two senators on the Senate's; who holds them adds up to the lists'
// counts; and every note is where its seats are.
func TestTheSeatsAddUp(t *testing.T) {
	if len(States) != 50 || 2*len(States) != SenateSeats {
		t.Fatalf("%d states", len(States))
	}
	var people, seats, change int
	var house, senate Party
	seen := map[string]bool{}
	for _, s := range States {
		if seen[s.State] {
			t.Errorf("%s twice", s.State)
		}
		seen[s.State] = true
		people += s.People
		seats += s.Seats
		change += s.Change
		if s.Seats < 1 || s.House.Total() != s.Seats {
			t.Errorf("%s: %d seats, %+v held", s.State, s.Seats, s.House)
		}
		if s.Senate.Total() != 2 {
			t.Errorf("%s: senators %+v", s.State, s.Senate)
		}
		if DivisionOf(s.State) == "" {
			t.Errorf("%s: in no division", s.State)
		}
		house, senate = house.plus(s.House), senate.plus(s.Senate)
	}
	if people != ApportionmentPopulation || seats != HouseSeats || change != 0 {
		t.Errorf("people %d, seats %d, change %d; the table prints %d and %d", people, seats, change, ApportionmentPopulation, HouseSeats)
	}
	if house != HouseHeld || senate != SenateHeld {
		t.Errorf("held: House %+v, Senate %+v; the lists count %+v and %+v", house, senate, HouseHeld, SenateHeld)
	}
	if HouseHeld.Total() != HouseSeats || SenateHeld.Total() != SenateSeats {
		t.Errorf("the lists' counts: House %d, Senate %d", HouseHeld.Total(), SenateHeld.Total())
	}
	for _, x := range SeatNotes {
		var h *holder
		for i := range holderKinds {
			if holderKinds[i].id == x.Holder {
				h = &holderKinds[i]
			}
		}
		found := false
		for _, s := range States {
			p := s.House
			if x.Chamber == "Senate" {
				p = s.Senate
			}
			if s.State == x.State && h != nil && h.of(p) > 0 {
				found = true
			}
		}
		if !found || !strings.HasPrefix(x.Note, "One of "+x.State) && !strings.HasPrefix(x.Note, x.State+"'s") {
			t.Errorf("note %+v: no such seat", x)
		}
	}
}

// TestTheBillsAddUp: the 118th Congress's laws by kind are its 274 public
// laws, and no kind has more laws than were introduced.
func TestTheBillsAddUp(t *testing.T) {
	laws := 0
	for _, m := range Measures118 {
		if m.Laws < 0 || m.Laws > m.Introduced {
			t.Errorf("%+v", m)
		}
		laws += m.Laws
	}
	if laws != Laws118 {
		t.Errorf("%d laws; Congress.gov lists %d", laws, Laws118)
	}
}

// TestTheLegislativeBranch: its pies say what the figures do. The House's
// divisions hold its 435 seats and every split state its own; the
// Senate's fifths hold the 50 states' people, ten states each, with the
// shares its card gives; the laws pie holds every measure introduced; and
// each chamber's seats by party add up to the chamber.
func TestTheLegislativeBranch(t *testing.T) {
	n := legislative()
	if len(n.Parts) != 3 {
		t.Fatalf("%d pies", len(n.Parts))
	}
	sum := func(ps []*Node) (v float64) {
		for _, p := range ps {
			v += p.Value
		}
		return v
	}
	h, s, l := n.Parts[0], n.Parts[1], n.Parts[2]
	if sum(h.Parts) != HouseSeats || len(h.Parts) != len(Divisions) {
		t.Errorf("the House: %v seats in %d divisions", sum(h.Parts), len(h.Parts))
	}
	for _, d := range h.Parts {
		if sum(d.Parts) != d.Value {
			t.Errorf("%s: %v seats in its states, %v its own", d.ID, sum(d.Parts), d.Value)
		}
		for _, st := range d.Parts {
			if len(st.Parts) > 0 && sum(st.Parts) != st.Value {
				t.Errorf("%s: %v held, %v seats", st.ID, sum(st.Parts), st.Value)
			}
		}
	}
	if sum(s.Parts) != ApportionmentPopulation || len(s.Parts) != 5 {
		t.Errorf("the Senate: %v people in %d fifths", sum(s.Parts), len(s.Parts))
	}
	for _, f := range s.Parts {
		if len(f.Parts) != 10 || sum(f.Parts) != f.Value {
			t.Errorf("%s: %d states, %v people of %v", f.ID, len(f.Parts), sum(f.Parts), f.Value)
		}
	}
	// Every seat is named on its state's card, or on its holder's, and
	// every senator on their state's.
	for _, d := range h.Parts {
		for _, st := range d.Parts {
			named := len(st.List)
			for _, p := range st.Parts {
				if float64(len(p.List)) != p.Value {
					t.Errorf("%s: %d named of %v seats", p.ID, len(p.List), p.Value)
				}
				named += len(p.List)
			}
			if float64(named) != st.Value {
				t.Errorf("%s: %d named of %v seats", st.ID, named, st.Value)
			}
		}
	}
	if len(h.List) != Delegates {
		t.Errorf("the House's card names %d delegates of %d", len(h.List), Delegates)
	}
	for _, f := range s.Parts {
		for _, st := range f.Parts {
			if len(st.List) != 2 {
				t.Errorf("%s: %d senators named", st.ID, len(st.List))
			}
		}
	}
	// The shares the research found: the 10 largest states, the 10
	// smallest and the 25 smallest.
	for _, want := range []string{"hold 54.2% of the people", "hold 2.9%", "hold 16.2%"} {
		if !strings.Contains(s.About, want) {
			t.Errorf("the Senate's card lacks %q: %s", want, s.About)
		}
	}
	introduced := 0
	for _, m := range Measures118 {
		introduced += m.Introduced
	}
	if sum(l.Parts) != float64(introduced) {
		t.Errorf("the laws: %v of %d", sum(l.Parts), introduced)
	}
	for _, c := range []*Node{h, s} {
		if len(c.Also) != 1 {
			t.Fatalf("%s: %d other pies", c.ID, len(c.Also))
		}
	}
	if sum(h.Also[0].Parts) != HouseSeats || sum(s.Also[0].Parts) != SenateSeats {
		t.Errorf("by party: House %v, Senate %v", sum(h.Also[0].Parts), sum(s.Also[0].Parts))
	}
}

// TestTheMembersFillTheSeats holds the members named to the seats: each
// state's members by party are its seats by who holds them, its vacancies
// its vacant seats, and every seat is named once.
func TestTheMembersFillTheSeats(t *testing.T) {
	type key struct {
		state string
		party byte
	}
	house, senate, vacant := map[key]int{}, map[key]int{}, map[string]int{}
	seen := map[string]bool{}
	for _, ms := range [][]Member{Representatives, HouseVacancies} {
		for _, m := range ms {
			seat := m.State + " " + m.District
			if seen[seat] || m.District == "" {
				t.Errorf("the House's %q is named twice, or has no district", seat)
			}
			seen[seat] = true
			if m.Name == "" {
				vacant[m.State]++
			} else {
				house[key{m.State, m.Party}]++
			}
		}
	}
	names := map[string]bool{}
	for _, m := range append(append([]Member(nil), Senators...), DelegateMembers...) {
		if m.Name == "" || names[m.Name] {
			t.Errorf("%q in %s is empty, or named twice", m.Name, m.State)
		}
		names[m.Name] = true
		partyOf(m)
	}
	for _, m := range Senators {
		senate[key{m.State, m.Party}]++
	}
	for _, s := range States {
		for _, p := range []struct {
			party      byte
			house, sen int
		}{{'R', s.House.R, s.Senate.R}, {'D', s.House.D, s.Senate.D}, {'I', s.House.I, s.Senate.I}} {
			if got := house[key{s.State, p.party}]; got != p.house {
				t.Errorf("%s: %d of the House's members named with party %c, %d seats", s.State, got, p.party, p.house)
			}
			if got := senate[key{s.State, p.party}]; got != p.sen {
				t.Errorf("%s: %d senators named with party %c, %d seats", s.State, got, p.party, p.sen)
			}
		}
		if vacant[s.State] != s.House.Vacant {
			t.Errorf("%s: %d vacancies named, %d seats vacant", s.State, vacant[s.State], s.House.Vacant)
		}
	}
	if n := len(Representatives) + len(HouseVacancies); n != HouseSeats {
		t.Errorf("the House: %d seats named of %d", n, HouseSeats)
	}
	if len(Senators) != SenateSeats || len(DelegateMembers) != Delegates {
		t.Errorf("%d senators named of %d, %d delegates of %d", len(Senators), SenateSeats, len(DelegateMembers), Delegates)
	}
}
