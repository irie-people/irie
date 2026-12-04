package schools

import (
	"fmt"
	"strings"
	"testing"
)

// TestTheRaceCountsAddUp: the 2020 census's people by race make Table
// P1's printed totals, at each step: one race, two or more races by how
// many, two races by the pair. Table P2's people by Hispanic origin make
// the same total, and its people not Hispanic by race make its own. The
// estimates for 2025 make their table's total by race, by Hispanic origin,
// and in each race Hispanic and not Hispanic make the race.
func TestTheRaceCountsAddUp(t *testing.T) {
	if raceSum(Race2020) != RaceOneRace2020 || RaceOneRace2020+RaceTwoOrMore2020 != RaceTotal2020 {
		t.Errorf("P1: %d of one race, %d of two or more, of %d", raceSum(Race2020), RaceTwoOrMore2020, RaceTotal2020)
	}
	if raceSum(RaceByCount2020) != RaceTwoOrMore2020 || RaceByCount2020[0].People != RaceTwoRaces2020 {
		t.Errorf("P1: two or more races by how many, %d of %d", raceSum(RaceByCount2020), RaceTwoOrMore2020)
	}
	if raceSum(RacePairs2020) != RaceTwoRaces2020 || len(RacePairs2020) != 15 {
		t.Errorf("P1: %d pairs, %d people of %d", len(RacePairs2020), raceSum(RacePairs2020), RaceTwoRaces2020)
	}
	// Every pair is two of the six races, and each pair once.
	races := map[string]bool{}
	for _, r := range Race2020 {
		races[strings.TrimSuffix(r.Label, " alone")] = true
	}
	pairs := map[string]bool{}
	for _, p := range RacePairs2020 {
		two := strings.Split(p.Label, "; ")
		if len(two) != 2 || !races[two[0]] || !races[two[1]] || two[0] == two[1] || pairs[p.Label] {
			t.Errorf("P1: the pair %q", p.Label)
		}
		pairs[p.Label] = true
	}
	if RaceHispanic2020+RaceNotHispanic2020 != RaceTotal2020 {
		t.Errorf("P2: %d and %d, of %d", RaceHispanic2020, RaceNotHispanic2020, RaceTotal2020)
	}
	if raceSum(RaceNotHispanicByRace2020) != RaceNotHispanicOneRace2020 || RaceNotHispanicOneRace2020+RaceNotHispanicTwoOrMore2020 != RaceNotHispanic2020 {
		t.Errorf("P2: not Hispanic, %d of one race and %d of two or more, of %d", raceSum(RaceNotHispanicByRace2020), RaceNotHispanicTwoOrMore2020, RaceNotHispanic2020)
	}
	for i, r := range RaceNotHispanicByRace2020 {
		if r.Label != Race2020[i].Label || r.People > Race2020[i].People {
			t.Errorf("P2: %+v, but P1 counts %+v", r, Race2020[i])
		}
	}
	if raceSum(Race2025) != RaceTotal2025 || raceSum(RaceHispanic2025ByRace) != RaceHispanic2025 ||
		raceSum(RaceNotHispanic2025ByRace) != RaceNotHispanic2025 || RaceHispanic2025+RaceNotHispanic2025 != RaceTotal2025 {
		t.Errorf("2025: %d by race, %d Hispanic, %d not, of %d", raceSum(Race2025), raceSum(RaceHispanic2025ByRace), raceSum(RaceNotHispanic2025ByRace), RaceTotal2025)
	}
	for i, r := range Race2025 {
		h, n := RaceHispanic2025ByRace[i], RaceNotHispanic2025ByRace[i]
		if h.Label != r.Label || n.Label != r.Label || h.People+n.People != r.People {
			t.Errorf("2025: %+v, but %+v and %+v", r, h, n)
		}
	}
}

// TestTheRaceQuestion: the eras hold the 24 censuses from 1790 to 2020,
// every tenth year, in order, each line beginning with its year, and the
// standard has seven minimum categories, one of them new.
func TestTheRaceQuestion(t *testing.T) {
	year := 1790
	for _, e := range RaceEras {
		first, last := 0, 0
		for _, c := range e.Censuses {
			if !strings.HasPrefix(c, fmt.Sprintf("%d: ", year)) {
				t.Errorf("%s: %q, but the census of %d comes next", e.ID, c, year)
			}
			if first == 0 {
				first = year
			}
			last = year
			year += 10
		}
		if e.ID != fmt.Sprintf("%d-%d", first, last) || !strings.HasPrefix(e.Name, fmt.Sprintf("%d–%d: ", first, last)) {
			t.Errorf("%s (%s) holds %d to %d", e.ID, e.Name, first, last)
		}
	}
	if year != 2030 {
		t.Errorf("the censuses run to %d", year-10)
	}
	added := 0
	for i, c := range RaceStandard2024 {
		if c.New {
			added++
			if c.Name != "Middle Eastern or North African" {
				t.Errorf("new in 2024: %s", c.Name)
			}
		}
		if i > 0 && RaceStandard2024[i-1].Name >= c.Name {
			t.Errorf("the standard lists %s after %s", c.Name, RaceStandard2024[i-1].Name)
		}
	}
	if len(RaceStandard2024) != 7 || added != 1 {
		t.Errorf("%d minimum categories, %d new", len(RaceStandard2024), added)
	}
}

// TestRace: Race's pies hold their tables' totals, their cards print
// them, and every pie counts its slices in its parent's unit.
func TestRace(t *testing.T) {
	n := race()
	if len(n.Parts) != 4 || n.ID != slug(n.Name) {
		t.Fatalf("%s: %d pies", n.ID, len(n.Parts))
	}
	sum := func(ps []*Node) (v float64) {
		for _, p := range ps {
			v += p.Value
		}
		return v
	}
	c20, e25, q, std := n.Parts[0], n.Parts[1], n.Parts[2], n.Parts[3]
	walk(n, nil, func(x, parent *Node) {
		// Race's four pies count in units of their own; every pie under
		// them holds its slice of its parent.
		if len(x.Parts) > 0 && parent != nil && parent != n && sum(x.Parts) != x.Value {
			t.Errorf("%s: its slices hold %v, it %v", x.ID, sum(x.Parts), x.Value)
		}
	})
	for _, c := range []struct {
		pie   *Node
		total int
	}{
		{c20, RaceTotal2020}, {c20.Also[0], RaceTotal2020}, {e25, RaceTotal2025}, {e25.Also[0], RaceTotal2025},
	} {
		if sum(c.pie.Parts) != float64(c.total) {
			t.Errorf("%s: %v people, the table %d", c.pie.ID, sum(c.pie.Parts), c.total)
		}
		if !strings.Contains(c.pie.Figure+" "+c.pie.Whole, num(c.total)) {
			t.Errorf("%s: its card reads %q", c.pie.ID, c.pie.Figure)
		}
	}
	if sum(q.Parts) != 24 || q.Figure != "24 censuses" {
		t.Errorf("the question: %v censuses, %q", sum(q.Parts), q.Figure)
	}
	if sum(std.Parts) != 7 || len(std.Parts) != 2 || len(std.Parts[0].Parts) != 6 {
		t.Errorf("the standard: %v categories", sum(std.Parts))
	}
	for _, want := range []string{num(RaceTotal2020), "1790 to 2020", "sociopolitical constructs"} {
		if !strings.Contains(n.About, want) {
			t.Errorf("Race's card lacks %q", want)
		}
	}
	if !strings.Contains(q.Note, RaceProposedRule) || !strings.Contains(q.Note, "10 September 2026") {
		t.Errorf("the question's note: %s", q.Note)
	}
}
