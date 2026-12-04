package schools

import (
	"math"
	"strings"
	"testing"
)

// politicsCents is dollars to the cent, so sums of them are exact.
func politicsCents(d float64) int64 { return int64(math.Round(d * 100)) }

// TestPoliticsLobbyingAddsUp holds lobbying's figures, as the script that
// summed the reports wrote them, to each other: the eight quarters to the
// two kinds' sums and counts, the filings to the reports and the versions
// replaced, the reports to what they gave, the expenses to their methods,
// each pie's registrants and rest to its kind, and the issue areas to
// their listings.
func TestPoliticsLobbyingAddsUp(t *testing.T) {
	quarters := []string{"2023-1", "2023-2", "2023-3", "2023-4", "2024-1", "2024-2", "2024-3", "2024-4"}
	if len(politicsLobbyingQuarters) != len(quarters) {
		t.Fatalf("%d quarters; want the eight of 2023 and 2024", len(politicsLobbyingQuarters))
	}
	var expenses, income, matched, overlap int64
	var nExp, nInc, nMatched int
	for i, q := range politicsLobbyingQuarters {
		if q.Quarter != quarters[i] {
			t.Errorf("quarter %d is %s; want %s", i, q.Quarter, quarters[i])
		}
		if q.Expenses <= 0 || q.Matched > q.Income || q.Overlap > q.Matched || q.Overlap > q.Expenses || q.MatchedReports > q.IncomeReports || q.ExpenseReports <= 0 {
			t.Errorf("%s: %+v", q.Quarter, q)
		}
		expenses += politicsCents(q.Expenses)
		income += politicsCents(q.Income)
		matched += politicsCents(q.Matched)
		overlap += politicsCents(q.Overlap)
		nExp += q.ExpenseReports
		nInc += q.IncomeReports
		nMatched += q.MatchedReports
	}
	cents := func(what string, got int64, want float64) {
		t.Helper()
		if got != politicsCents(want) {
			t.Errorf("%s: the parts add to %d cents; the whole is %.2f dollars", what, got, want)
		}
	}
	cents("the quarters' expenses", expenses, politicsLobbyingExpenses)
	cents("the quarters' income", income, politicsLobbyingIncome)
	cents("the quarters' matched income", matched, politicsLobbyingMatched)
	cents("the quarters' overlap", overlap, politicsLobbyingOverlap)
	cents("the expenses by method", politicsCents(politicsLobbyingMethodA)+politicsCents(politicsLobbyingMethodB)+politicsCents(politicsLobbyingMethodC), politicsLobbyingExpenses)
	counts := []struct {
		what      string
		got, want int
	}{
		{"the quarters' reports of expenses", nExp, politicsLobbyingExpenseReports},
		{"the quarters' reports of income", nInc, politicsLobbyingIncomeReports},
		{"the quarters' matched reports", nMatched, politicsLobbyingMatchedReports},
		{"the reports and the versions replaced", politicsLobbyingReports + politicsLobbyingReplaced, politicsLobbyingFilings},
		{"the reports by what they gave", politicsLobbyingExpenseReports + politicsLobbyingIncomeReports + politicsLobbyingNoAmount, politicsLobbyingReports},
	}
	for _, c := range counts {
		if c.got != c.want {
			t.Errorf("%s: %d; want %d", c.what, c.got, c.want)
		}
	}
	if politicsLobbyingBehalf >= politicsLobbyingIncome || politicsLobbyingBehalfReports >= politicsLobbyingIncomeReports ||
		politicsLobbyingCoveredLobbyists >= politicsLobbyingLobbyists || politicsLobbyingIssueReports > politicsLobbyingReports {
		t.Errorf("a part is bigger than its whole")
	}

	// Each pie's registrants: largest first, each once, and the five the
	// pie shows and its rest add to the kind's sum, which they are a part
	// of, as are the ten its rest lists.
	registrants := func(kind string, top []politicsRegistrant, count int, sum, others float64) {
		t.Helper()
		if len(top) != politicsLobbyingShown+politicsLobbyingListed || count <= len(top) {
			t.Fatalf("%s: %d named of %d", kind, len(top), count)
		}
		seen := map[int]bool{}
		var shown, listed int64
		for i, r := range top {
			if seen[r.ID] || r.Dollars <= 0 || r.Reports <= 0 || i > 0 && r.Dollars > top[i-1].Dollars {
				t.Errorf("%s: %s (%d) out of order or twice", kind, r.Name, r.ID)
			}
			seen[r.ID] = true
			if i < politicsLobbyingShown {
				shown += politicsCents(r.Dollars)
			} else {
				listed += politicsCents(r.Dollars)
			}
		}
		cents(kind+": the five and the rest", shown+politicsCents(others), sum)
		if listed >= politicsCents(others) {
			t.Errorf("%s: the ten listed come to more than the rest", kind)
		}
	}
	registrants("organizations", politicsLobbyingTopOrganizations, politicsLobbyingOrganizations, politicsLobbyingExpenses, politicsLobbyingOtherOrganizations)
	registrants("firms", politicsLobbyingTopFirms, politicsLobbyingFirms, politicsLobbyingIncome, politicsLobbyingOtherFirms)

	// The issue areas: each once, from the LDA's list, most listed first,
	// adding to the listings.
	seen := map[string]bool{}
	listings := 0
	for i, is := range politicsLobbyingIssues {
		if seen[is.Code] || len(is.Code) != 3 || is.Name == "" || is.Reports <= 0 || is.Reports > politicsLobbyingIssueReports ||
			i > 0 && is.Reports > politicsLobbyingIssues[i-1].Reports {
			t.Errorf("issue area %s: %+v", is.Code, is)
		}
		seen[is.Code] = true
		listings += is.Reports
	}
	if listings != politicsLobbyingListings || len(politicsLobbyingIssues) > politicsLobbyingIssueCodes {
		t.Errorf("%d issue areas listed %d times; want %d listings of up to %d areas", len(politicsLobbyingIssues), listings, politicsLobbyingListings, politicsLobbyingIssueCodes)
	}
}

// TestPoliticsLobbyingPies: the pie sets the two kinds side by side at
// their sums, every pie under it adds to its whole, and the card states
// the rules the sums follow, in the words of the law, the form and the
// guidance.
func TestPoliticsLobbyingPies(t *testing.T) {
	n := politicsLobbying("politics")
	if len(n.Parts) != 2 || len(n.Also) != 1 {
		t.Fatalf("lobbying: %d slices, %d other pies", len(n.Parts), len(n.Also))
	}
	sums := map[string]float64{"politics/lobbying/organizations": politicsLobbyingExpenses, "politics/lobbying/firms": politicsLobbyingIncome}
	for _, p := range n.Parts {
		if want, ok := sums[p.ID]; !ok || p.Value != want {
			t.Errorf("%s: %.2f", p.ID, p.Value)
		}
	}
	walk(n, nil, func(m, parent *Node) {
		if len(m.Parts) == 0 || m == n {
			return
		}
		if len(m.Parts) > 6 {
			t.Errorf("%s: %d slices", m.ID, len(m.Parts))
		}
		var sum int64
		for _, p := range m.Parts {
			sum += politicsCents(p.Value)
		}
		if sum != politicsCents(m.Value) {
			t.Errorf("%s: its slices come to %d cents, its whole %.2f", m.ID, sum, m.Value)
		}
	})
	for _, q := range []string{politicsLobbyingFirmLaw, politicsLobbyingOrgLaw, "1604(b)(3)", "1604(b)(4)", politicsLobbyingCoveredRule,
		politicsMillions(politicsLobbyingExpenses), politicsMillions(politicsLobbyingIncome), num(politicsLobbyingLobbyists)} {
		if !strings.Contains(n.About, q) {
			t.Errorf("the card's about leaves out %q", q)
		}
	}
	for _, q := range []string{"not figures the LDA prints", politicsLobbyingRounding, "less than $5,000", politicsLobbyingAmends,
		"the version posted last counts", politicsLobbyingGuidance, politicsMillions(politicsLobbyingMatched), "at least " + politicsMillions(politicsLobbyingOverlap), "by name"} {
		if !strings.Contains(n.Note, q) {
			t.Errorf("the card's note leaves out %q", q)
		}
	}
}
