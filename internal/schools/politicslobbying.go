package schools

import "fmt"

// Lobbying, in Politics: what organizations reported spending to lobby for
// themselves, and what lobbying firms reported receiving from their
// clients, in the eight quarters of 2023 and 2024, under the Lobbying
// Disclosure Act. LDA.gov publishes every quarterly report (LD-2) and
// prints no total, so the figures are our sums of the reports, read
// through its API and summed by the rules the card states;
// politicslobbyingfigures.go holds what the script that summed them
// found. The two kinds are shown side by side, not added: an
// organization's expenses include what it paid lobbying firms, which the
// firms report again as income, and only the client's name ties the two.
// The firms and organizations are named as they filed; the lobbyists, who
// are persons, are counted and not named (AGENTS.md).

// politicsLobbyingQuarter is a quarter's sums, in dollars, of the reports
// that count, each report by its latest version: line 13, the
// organizations' expenses; line 12, the firms' income; and the part of
// that income from clients matched by name to an organization's own
// expenses for the quarter, and of that the overlap's floor, no more for
// each organization than the expenses it reported; with how many reports
// gave each.
type politicsLobbyingQuarter struct {
	Quarter                                       string
	Expenses, Income, Matched, Overlap            float64
	ExpenseReports, IncomeReports, MatchedReports int
}

// politicsRegistrant is a registrant named as on its latest report, by its
// registrant id, with what it reported and in how many reports.
type politicsRegistrant struct {
	Name    string
	ID      int
	Dollars float64
	Reports int
}

// politicsLobbyingIssue is a general issue area, by the LDA's code and
// name, with how many reports list it.
type politicsLobbyingIssue struct {
	Code, Name string
	Reports    int
}

// The words the card quotes: the law's for what each kind of registrant
// reports (2 U.S.C. 1604(b)(3) and (4)); the LD-2's line 9, for an
// amendment; and the LDA's guidance on the rounding, on what an
// organization's expenses take in, and on a lobbyist's covered positions.
const (
	politicsLobbyingFirmLaw     = "a good faith estimate of the total amount of all income from the client"
	politicsLobbyingOrgLaw      = "a good faith estimate of the total expenses that the registrant and its employees incurred in connection with lobbying activities during the quarterly period"
	politicsLobbyingAmends      = "a previously filed version of this report"
	politicsLobbyingRounding    = "rounded to the nearest $10,000"
	politicsLobbyingGuidance    = "all payments to retained lobby firms or outside entities"
	politicsLobbyingCoveredRule = "previous covered executive or legislative branch positions held within twenty (20) years of first acting as a lobbyist for a client"
)

// How many registrants and issue areas each pie names with a slice of
// their own, and how many more the rest's card lists.
const (
	politicsLobbyingShown  = 5
	politicsLobbyingListed = 10
)

// politicsLobbyingYear is a kind's sum for a year, "2023" or "2024".
func politicsLobbyingYear(year string, kind func(q politicsLobbyingQuarter) float64) float64 {
	var sum float64
	for _, q := range politicsLobbyingQuarters {
		if q.Quarter[:4] == year {
			sum += kind(q)
		}
	}
	return sum
}

// politicsLobbying is the two kinds side by side, the organizations' own
// expenses and the firms' income, each a pie of the five registrants that
// reported the most and the rest; and, as another pie, the issue areas
// the reports list.
func politicsLobbying(parent string) *Node {
	n := &Node{ID: parent + "/lobbying", Name: "Lobbying", Unit: "dollars",
		Figure: "What lobbying cost and earned, 2023–24, as reported",
		Whole:  "What two kinds of registrant reported; the LDA prints no total of them",
		Title:  "What organizations spent lobbying for themselves, and what lobbying firms received, 2023 and 2024",
		About: fmt.Sprintf("Under the Lobbying Disclosure Act, a lobbying firm reports each quarter, for each client, \"%s\" (2 U.S.C. 1604(b)(3)), and an organization that lobbies for itself \"%s\" (1604(b)(4)). The Secretary of the Senate and the Clerk of the House publish every report on LDA.gov and print no total. These are our sums of the reports of the eight quarters of 2023 and 2024, read through LDA.gov's API on 2 December 2026: organizations reported %s of their own lobbying expenses, in %s reports, and firms %s of income from their clients, in %s. The reports list %s lobbyists, counted by the LDA's ids, which are each registrant's own, so one who lobbied for two registrants counts twice; %s of them were listed with \"%s\", as the LDA's guidance puts what the form asks.",
			politicsLobbyingFirmLaw, politicsLobbyingOrgLaw,
			politicsMillions(politicsLobbyingExpenses), num(politicsLobbyingExpenseReports),
			politicsMillions(politicsLobbyingIncome), num(politicsLobbyingIncomeReports),
			num(politicsLobbyingLobbyists), num(politicsLobbyingCoveredLobbyists), politicsLobbyingCoveredRule),
		Note: fmt.Sprintf("Our sums, not figures the LDA prints, by these rules. Each amount is a good faith estimate \"%s\", in the LDA's guidance's words; a report of less than $5,000, or of no lobbying, gives none and adds nothing, as %s of the %s reports did. Where a report has more than one version, as when a filing amends \"%s\" (the form's line 9) or the same report was filed twice, the version posted last counts; %s versions were replaced. The two kinds are not added, because they overlap: an organization's expenses include, in the guidance's words, \"%s\", and the firms report the same payments as income. Only the client's name ties a firm's report to the client's own. Matched by name as filed, case, punctuation and endings such as Inc. and LLC aside, %s of the firms' income, in %s reports, came from clients that reported their own expenses for the same quarter, so at least %s of it, no more for each client than the expenses it reported, is also in the organizations' own expenses. Names spelled otherwise, as with \"and subsidiaries\" added or a former name kept, and companies that report apart from their parents aren't matched, so more is in both, by an amount the reports don't show. Each kind also counts some money twice by itself: a firm hired by another reports its share of a fee that the other reports whole (firms' reports for clients named \"on behalf of\" another came to %s), and an organization counts the part of its dues that an association spends on lobbying, which the association reports too. A lobbyist's covered positions need be listed only once for a client, so those listed only before 2023 aren't counted.",
			politicsLobbyingRounding, num(politicsLobbyingNoAmount), num(politicsLobbyingReports),
			politicsLobbyingAmends, num(politicsLobbyingReplaced), politicsLobbyingGuidance,
			politicsMillions(politicsLobbyingMatched), num(politicsLobbyingMatchedReports), politicsMillions(politicsLobbyingOverlap),
			politicsMillions(politicsLobbyingBehalf)),
		Source: "politics-lda-filings", Where: "lines 12, 13 and 18 of every report",
		More: []string{"politics-usc-1604", "politics-lda-form", "politics-lda-guidance", "politics-lda-amendments"},
	}
	expenses := func(q politicsLobbyingQuarter) float64 { return q.Expenses }
	income := func(q politicsLobbyingQuarter) float64 { return q.Income }
	orgs := politicsLobbyingPie(n.ID+"/organizations", "Organizations, for themselves", politicsLobbyingExpenses,
		politicsLobbyingOrganizations, "organizations", "line 13", politicsLobbyingOtherOrganizations, politicsLobbyingTopOrganizations)
	orgs.Title = "What organizations reported spending to lobby for themselves, 2023 and 2024"
	orgs.About = fmt.Sprintf("The expenses that %s organizations reported of their own lobbying (line 13), %s in 2023 and %s in 2024: their staff's time, their overhead, and what they paid lobbying firms and others. An organization may count them by the tax code's definitions instead of the LDA's (2 U.S.C. 1610), and then, in the LDA's guidance's words, \"may not subtract lobbying expenses for lobbying state and local officials and grassroots lobbying\": %s of the sum was reported so.",
		num(politicsLobbyingOrganizations), politicsMillions(politicsLobbyingYear("2023", expenses)), politicsMillions(politicsLobbyingYear("2024", expenses)),
		politicsMillions(politicsLobbyingMethodB+politicsLobbyingMethodC))
	orgs.More = []string{"politics-lda-guidance"}
	firms := politicsLobbyingPie(n.ID+"/firms", "Lobbying firms, for clients", politicsLobbyingIncome,
		politicsLobbyingFirms, "firms", "line 12", politicsLobbyingOtherFirms, politicsLobbyingTopFirms)
	firms.Title = "What lobbying firms reported receiving from their clients, 2023 and 2024"
	firms.About = fmt.Sprintf("The income that %s registrants reported from their clients (line 12), %s in 2023 and %s in 2024. At least %s of it is also in the organizations' own expenses: the income from clients matched by name to their own reports of expenses for the same quarter, %s in %s reports, no more for each client than it reported.",
		num(politicsLobbyingFirms), politicsMillions(politicsLobbyingYear("2023", income)), politicsMillions(politicsLobbyingYear("2024", income)),
		politicsMillions(politicsLobbyingOverlap), politicsMillions(politicsLobbyingMatched), num(politicsLobbyingMatchedReports))
	n.Parts = []*Node{orgs, firms}
	sortParts(n.Parts)
	n.Also = []*Node{politicsLobbyingIssuesNode(n.ID)}
	return n
}

// politicsLobbyingPie is a pie of the registrants that reported the most
// and the rest of a sum, which its card lists the next ten of: count
// registrants of a kind ("organizations") that report on a line of the
// form, the rest's sum as the script wrote it.
func politicsLobbyingPie(id, name string, sum float64, count int, kind, line string, others float64, top []politicsRegistrant) *Node {
	where := line + " of every report, by registrant"
	n := &Node{ID: id, Name: name, Value: sum, Unit: "dollars",
		Figure: politicsMillions(sum) + ", " + num(count) + " " + kind,
		Source: "politics-lda-filings", Where: where}
	for _, r := range top[:politicsLobbyingShown] {
		n.Parts = append(n.Parts, &Node{ID: id + "/" + slug(r.Name), Name: r.Name, Value: r.Dollars,
			Figure: politicsMillions(r.Dollars),
			About:  fmt.Sprintf("%s in %s reports, as registrant %d.", politicsMillions(r.Dollars), num(r.Reports), r.ID),
			Source: "politics-lda-filings", Where: where})
	}
	rest := &Node{ID: id + "/others", Name: fmt.Sprintf("The other %s %s", num(count-politicsLobbyingShown), kind), Value: others,
		Figure: politicsMillions(others),
		About:  fmt.Sprintf("The rest: the sum less the five that reported the most. The next %s:", politicsWord(politicsLobbyingListed)),
		Source: "politics-lda-filings", Where: where}
	for _, r := range top[politicsLobbyingShown : politicsLobbyingShown+politicsLobbyingListed] {
		rest.List = append(rest.List, r.Name+": "+politicsMillions(r.Dollars))
	}
	n.Parts = append(n.Parts, rest)
	return n
}

// politicsLobbyingIssuesNode is the general issue areas the reports list,
// by how many reports list each: the five listed the most and the rest.
func politicsLobbyingIssuesNode(parent string) *Node {
	n := &Node{ID: parent + "/issues", Name: "The issues", Value: politicsLobbyingListings, Unit: "listings",
		Figure: num(politicsLobbyingListings) + " listings in " + num(politicsLobbyingIssueReports) + " reports",
		Title:  "The issues lobbied on in 2023 and 2024, by how many reports list them",
		About:  fmt.Sprintf("A report lists each general issue area its lobbying for the client touched (line 15), from the LDA's list of %s. The %s reports that list any list %s areas between them, and a report counts once for each area it lists.", num(politicsLobbyingIssueCodes), num(politicsLobbyingIssueReports), num(politicsLobbyingListings)),
		Note:   "The areas are counted by reports, not dollars: a report gives one amount for all the areas it lists.",
		Source: "politics-lda-filings", Where: "line 15 of every report",
		More: []string{"politics-lda-issues", "politics-lda-form"}}
	rest := politicsLobbyingListings
	for _, is := range politicsLobbyingIssues[:politicsLobbyingShown] {
		n.Parts = append(n.Parts, &Node{ID: n.ID + "/" + slug(is.Code), Name: is.Name, Value: float64(is.Reports),
			Figure: num(is.Reports) + " reports", About: fmt.Sprintf("Code %s, listed in %s reports.", is.Code, num(is.Reports)),
			Source: "politics-lda-filings", Where: n.Where})
		rest -= is.Reports
	}
	others := &Node{ID: n.ID + "/others", Name: fmt.Sprintf("The other %s areas", num(len(politicsLobbyingIssues)-politicsLobbyingShown)), Value: float64(rest),
		Figure: num(rest) + " listings",
		About:  fmt.Sprintf("The next %s:", politicsWord(politicsLobbyingListed)),
		Source: "politics-lda-filings", Where: n.Where}
	for _, is := range politicsLobbyingIssues[politicsLobbyingShown : politicsLobbyingShown+politicsLobbyingListed] {
		others.List = append(others.List, fmt.Sprintf("%s (%s): %s reports", is.Name, is.Code, num(is.Reports)))
	}
	n.Parts = append(n.Parts, others)
	return n
}
