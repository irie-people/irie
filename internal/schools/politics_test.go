package schools

import (
	"math"
	"strings"
	"testing"
)

// TestPoliticsMoneyAddsUp holds Politics's money to the FEC's own totals:
// the kinds of PAC to PAC Table 1's 9,233 committees and its receipts to
// the cent, each chamber's parties to Congressional Candidate Table 1's
// chamber, the parties to Presidential Table 1's and Party Table 1's
// totals, the filers of independent expenditures to IE Table 1's total,
// and each total to the millions the statistical summary prints.
func TestPoliticsMoneyAddsUp(t *testing.T) {
	cents := func(what string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 0.005 {
			t.Errorf("%s: %.2f, the table's total %.2f", what, got, want)
		}
	}
	var receipts float64
	count := 0
	for _, p := range append(append([]politicsPAC{}, politicsNonconnected...), politicsSSFs...) {
		receipts += p.Receipts
		count += p.Committees
	}
	cents("the kinds of PAC", receipts, politicsPACReceipts)
	if count != politicsPACCount {
		t.Errorf("the kinds of PAC count %d committees; PAC Table 1 counts %d", count, politicsPACCount)
	}

	var chambers float64
	candidates := 0
	for _, c := range politicsChambers {
		var sum float64
		n := 0
		for _, p := range c.Parties {
			sum += p.Receipts
			n += p.Candidates
		}
		cents(c.Chamber+" by party", sum, c.Receipts)
		if n != c.Candidates {
			t.Errorf("%s by party: %d candidates; the table counts %d", c.Chamber, n, c.Candidates)
		}
		if c.Individuals+c.Committees+c.Own > c.Receipts || c.PACs > c.Committees {
			t.Errorf("%s: its sources come to more than it received", c.Chamber)
		}
		chambers += c.Receipts
		candidates += c.Candidates
	}
	// The summary's own table: 2,152 congressional candidates.
	if candidates != 2152 {
		t.Errorf("%d congressional candidates; the summary counts 2,152", candidates)
	}
	// And what PACs gave them: $57.1 million to the Senate's, $394.3
	// million to the House's.
	if politicsMillions(politicsChambers[0].PACs) != "$394.3 million" || politicsMillions(politicsChambers[1].PACs) != "$57.1 million" {
		t.Errorf("PACs gave the House %s and the Senate %s; the summary says $394.3 and $57.1 million",
			politicsMillions(politicsChambers[0].PACs), politicsMillions(politicsChambers[1].PACs))
	}

	var president float64
	for _, p := range politicsPresident {
		president += p.Receipts
	}
	cents("the presidential candidates by party", president, politicsPresidentTotal)

	// Each party's rows of Presidential Table 1, its candidates by name and
	// its others together, add to the party's receipts to the cent: 14 rows
	// for the Republicans, 5 for the Democrats and 8 for the others, which
	// name 24 of the 109 who filed.
	rows := map[string]int{"Republicans": 14, "Democrats": 5, "Others": 8}
	if len(politicsPresidentCandidates) != len(rows) {
		t.Errorf("candidates for %d parties; the table has %d", len(politicsPresidentCandidates), len(rows))
	}
	filed, named := 0, 0
	for _, p := range politicsPresident {
		cs := politicsPresidentCandidates[p.Party]
		if len(cs) != rows[p.Party] {
			t.Errorf("%s: %d rows; the table prints %d", p.Party, len(cs), rows[p.Party])
		}
		var sum float64
		for _, c := range cs {
			if c.Name == "" || c.Filed < 1 || c.Receipts <= 0 {
				t.Errorf("%s: row %q, %d filed, %.2f", p.Party, c.Name, c.Filed, c.Receipts)
			}
			sum += c.Receipts
			filed += c.Filed
			if c.Filed == 1 {
				named++
			}
		}
		cents("the candidates for President, "+p.Party, sum, p.Receipts)
	}
	if filed != 109 || named != 24 {
		t.Errorf("the table names %d of %d who filed; it names 24 of 109", named, filed)
	}

	var parties float64
	// The summary's table prints each party's total in millions: $1,614.2,
	// $1,121.1 and $10.9.
	printed := map[string]string{"Democratic": "$1,614.2 million", "Republican": "$1,121.1 million", "Other parties": "$10.9 million"}
	for _, p := range politicsParties {
		parties += p.Receipts
		if got := politicsMillions(p.Receipts); got != printed[p.Party] {
			t.Errorf("%s: %s; the summary prints %s", p.Party, got, printed[p.Party])
		}
		// The committees' own receipts count again what they passed among
		// themselves, so they come to more than the party's total.
		own := 0
		for _, c := range p.Committees {
			own += c.Tenths
		}
		if len(p.Committees) > 0 && float64(own)*1e5 <= p.Receipts {
			t.Errorf("%s: its committees' own receipts, %s, come to no more than its total", p.Party, politicsTenths(own))
		}
	}
	cents("the party committees by party", parties, politicsPartyReceipts)

	var independent float64
	for _, x := range politicsIndependent {
		independent += x.Spent
		if x.Name == "Party committees" {
			cents("the parties' independent expenditures, IE Table 1 and Party Table 1", x.Spent, politicsPartyIE)
		}
	}
	cents("the independent expenditures by filer", independent, politicsIndependentTotal)
	if got := politicsMillions(politicsIndependentTotal); got != "$4,426.5 million" {
		t.Errorf("independent expenditures: %s; the summary prints $4,426.5 million", got)
	}

	// The four filers: to the cent from the tables, to the tenth of a
	// million as the summary prints them.
	tables := map[string]float64{"pacs": politicsPACReceipts, "congress": chambers, "parties": politicsPartyReceipts, "president": politicsPresidentTotal}
	for _, f := range politicsFilers {
		cents(f.Name+", the summary and its table", f.Receipts, tables[f.ID])
		if got := politicsMillions(f.Receipts); got != politicsTenths(f.Tenths) {
			t.Errorf("%s: %s; the summary prints %s", f.Name, got, politicsTenths(f.Tenths))
		}
		if f.Spent <= 0 || f.Spent*1e6 > f.Receipts {
			t.Errorf("%s: spent %v million", f.Name, f.Spent)
		}
	}
}

// TestPoliticsTopCampaigns holds the campaigns named for each chamber to
// the FEC's rankings (Congressional Candidate Tables 6a and 8a): ten
// each, in order of what they received, within the chamber's total. The
// House's three marked campaigns, its members who ran for the Senate, are
// among the Senate's ten with the same receipts, and each chamber's card
// lists its ten.
func TestPoliticsTopCampaigns(t *testing.T) {
	for _, c := range politicsChambers {
		top, _ := politicsTop(c.Chamber)
		if len(top) != 10 {
			t.Errorf("%s: %d campaigns named; the card says ten", c.Chamber, len(top))
		}
		var sum float64
		for i, x := range top {
			if x.Name == "" || x.State == "" || x.Party == "" || x.Receipts <= 0 || (x.District == "") != (c.Chamber == "Senate") {
				t.Errorf("%s: campaign %d, %+v", c.Chamber, i+1, x)
			}
			if i > 0 && x.Receipts > top[i-1].Receipts {
				t.Errorf("%s: %s received more than the campaign ranked before it", c.Chamber, x.Name)
			}
			sum += x.Receipts
		}
		if sum >= c.Receipts {
			t.Errorf("%s: its ten received %.2f of its %.2f", c.Chamber, sum, c.Receipts)
		}
	}
	senate := map[string]float64{}
	for _, x := range politicsSenateTop {
		senate[x.Name] = x.Receipts
		if x.Gone {
			t.Errorf("%s: the Senate's table marks no campaign", x.Name)
		}
	}
	gone := 0
	for _, x := range politicsHouseTop {
		if x.Gone {
			gone++
			if r, ok := senate[x.Name]; !ok || r != x.Receipts {
				t.Errorf("%s: marked in the House's table, but not among the Senate's ten with %.2f", x.Name, x.Receipts)
			}
		}
	}
	if gone != 3 {
		t.Errorf("%d House campaigns marked; Table 8a marks three of its ten", gone)
	}
	cards := 0
	walk(politics(), nil, func(n, parent *Node) {
		for _, c := range politicsChambers {
			if n.ID != "politics/money/congress/"+slug(c.Chamber) {
				continue
			}
			cards++
			top, _ := politicsTop(c.Chamber)
			if len(n.List) != len(top) {
				t.Errorf("%s: its card lists %d campaigns", c.Chamber, len(n.List))
				continue
			}
			for i, line := range n.List {
				if !strings.HasPrefix(line, top[i].Name) || !strings.HasSuffix(line, politicsMillions(top[i].Receipts)) {
					t.Errorf("%s: line %d, %q", c.Chamber, i+1, line)
				}
			}
		}
		if parent != nil && parent.ID == "politics/money/president" && len(n.Parts) != len(politicsPresidentCandidates[n.Name]) {
			t.Errorf("%s: %d slices for its %d rows", n.ID, len(n.Parts), len(politicsPresidentCandidates[n.Name]))
		}
	})
	if cards != 2 {
		t.Errorf("%d chambers' cards", cards)
	}
}

// TestPoliticsVotersAddUp holds the vote to the Census Bureau's tables,
// which are in thousands and "may not sum to totals due to rounding": the
// voters, those who did not and those who gave no answer to the citizens
// within a thousand, the ages likewise to the citizens and the voters,
// each printed percentage to its numbers, and the reasons and methods to
// a hundred percent.
func TestPoliticsVotersAddUp(t *testing.T) {
	near := func(what string, got, want, by int) {
		t.Helper()
		if d := got - want; d > by || d < -by {
			t.Errorf("%s: %d thousand; the table's total %d thousand", what, got, want)
		}
	}
	share := func(what string, part, whole int, printed float64) {
		t.Helper()
		// Rounded thousands move a share by less than a hundredth of a
		// point beyond the printed figure's own rounding.
		if got := 100 * float64(part) / float64(whole); math.Abs(got-printed) > 0.06 {
			t.Errorf("%s: %.2f%%; the table prints %.1f%%", what, got, printed)
		}
	}
	near("voted, did not, no answer", politicsVoted+politicsNotVoted+politicsNoAnswer, politicsCitizens, 1)
	share("voted", politicsVoted, politicsCitizens, politicsVotedPct)
	share("did not vote", politicsNotVoted, politicsCitizens, politicsNotVotedPct)
	share("no answer", politicsNoAnswer, politicsCitizens, politicsNoAnswerPct)
	share("registered", politicsRegistered, politicsCitizens, politicsRegisteredPct)
	share("voted, of all of 18 and over", politicsVoted, politicsAdults, politicsAdultsVotedPct)
	if politicsReasonsAsked >= politicsNotVoted || politicsRegistered >= politicsCitizens {
		t.Errorf("more asked why than did not vote, or more registered than citizens")
	}

	citizens, voted := 0, 0
	for _, a := range politicsAges {
		citizens += a.Citizens
		voted += a.Voted
		share("aged "+a.Ages, a.Voted, a.Citizens, a.Pct)
	}
	near("the ages' citizens", citizens, politicsCitizens, 1)
	near("the ages' voters", voted, politicsVoted, 1)
	for _, r := range politicsRaces {
		share(r.Group, r.Voted, r.Citizens, r.Pct)
		if r.Citizens >= politicsCitizens {
			t.Errorf("%s: more citizens than all", r.Group)
		}
	}

	hundred := func(what string, sum float64, by float64) {
		t.Helper()
		if math.Abs(sum-100) > by {
			t.Errorf("%s: %.1f%%, not a hundred", what, sum)
		}
	}
	var methods, reasons float64
	for _, m := range politicsMethods {
		methods += m.Pct
	}
	for _, r := range politicsReasons {
		reasons += r.Pct
	}
	hundred("how they voted", methods, 0.2)
	hundred("why they didn't", reasons, 0.3)
}

// TestPoliticsPies: each of Politics's four pies is the sum of its
// slices, to the cent in dollars, within the Census Bureau's rounding in
// people, and within the rounding of its percentages in percent.
func TestPoliticsPies(t *testing.T) {
	root := politics()
	if root.ID != slug("Politics") || len(root.Parts) != 4 {
		t.Fatalf("Politics: %q with %d pies", root.ID, len(root.Parts))
	}
	by := map[string]float64{"dollars": 0.01, "people": 1000, "percent": 0.3, "listings": 0}
	walk(root, nil, func(n, parent *Node) {
		if len(n.Parts) == 0 || n.Unit == "subjects" {
			return
		}
		var sum float64
		for _, p := range n.Parts {
			sum += p.Value
		}
		want := n.Value
		switch n.ID {
		case "politics/independent-spending":
			want = politicsIndependentTotal
		case "politics/voters":
			want = politicsCitizens * 1000
		case "politics/money", "politics/lobbying":
			// The four filers, which the FEC prints no total of; the two
			// kinds of lobbying report, side by side, which overlap.
			return
		}
		tol, ok := by[n.Unit]
		if !ok {
			t.Errorf("%s: unit %q", n.ID, n.Unit)
			return
		}
		if math.Abs(sum-want) > tol {
			t.Errorf("%s: its slices come to %.2f, its whole %.2f", n.ID, sum, want)
		}
	})
}
