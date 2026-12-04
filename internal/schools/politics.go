package schools

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/irie-people/irie/internal/brand"
)

// Politics, American Pie's slice (docs/proposals/american-pie.md): the
// money of the last federal election cycle to have run its course, 2023
// and 2024, as the Federal Election Commission's statistical summary and
// the tables behind it count it; what was spent for or against
// candidates by those acting independently of them; and who voted in
// November 2024, as the Census Bureau's survey counts it; and lobbying in
// the same two years, summed from its quarterly reports
// (politicslobbying.go). Candidates are named in their public roles, as
// the FEC's tables name them (AGENTS.md): the candidates for President by
// party, and the ten campaigns for each chamber of Congress that received
// the most. The rest are counted, by office, party and kind of committee.

func init() {
	built["Politics"] = politics
	pieSources = append(pieSources, politicsSources...)
}

// politicsFilers are the four kinds of filer in the FEC's summary of the
// 24 months from 1 January 2023 to 31 December 2024: what each received,
// to the cent from the tables behind the summary, and in millions to a
// tenth as the summary prints it, times ten.
var politicsFilers = []struct {
	ID, Name string
	Receipts float64
	Tenths   int
	// Spent is what they disbursed, in millions as the summary prints it.
	Spent float64
}{
	{"pacs", "PACs", 15744146959.94, 157441, 15520.3},
	{"congress", "Congressional races", 3801468336.54, 38015, 3704.2},
	{"parties", "Party committees", 2746125968.30, 27461, 2646.3},
	{"president", "Presidential race", 2012029140.50, 20120, 1796.7},
}

// politicsPAC is a kind of PAC in the FEC's PAC Table 1: how many filed
// reports and what they received.
type politicsPAC struct {
	Name       string
	Committees int
	Receipts   float64
	About      string
}

// politicsNonconnected are the nonconnected PACs, and politicsSSFs the
// separate segregated funds, by kind (PAC Table 1).
var (
	politicsNonconnected = []politicsPAC{
		{"Hybrid PACs", 898, 8087989895.00, "Committees with non-contribution accounts, in the FEC's words. One bank account takes unlimited contributions \"from individuals, corporations, labor organizations, and other political committees\" for the same purposes as a super PAC's; another, held to the law's limits and its bans on some sources, may give to candidates. The FEC counts what both accounts received."},
		{"Super PACs", 2526, 5096944360.54, "Independent expenditure-only political committees: in the FEC's words, committees that \"may receive unlimited contributions from individuals, corporations, and labor organizations for the purpose of financing independent expenditures and other independent political activity\"."},
		{"Leadership PACs", 838, 857417424.69, "Committees set up, paid for or run by a candidate or a federal officeholder, apart from their own campaign committees. Like other multicandidate PACs, in the FEC's words, a leadership PAC \"may contribute up to $5,000 per election to a federal candidate committee\"."},
		{"Other nonconnected PACs", 1860, 543592654.89, "The nonconnected PACs of no other kind the FEC counts apart."},
	}
	politicsSSFs = []politicsPAC{
		{"Labor", 265, 402420235.82, "Funds whose connected organization is a labor organization."},
		{"Corporate", 1677, 390478169.16, "Funds whose connected organization is a corporation."},
		{"Membership", 317, 176016199.20, "Funds whose connected organization is a membership organization."},
		{"Trade", 722, 169991708.19, "Funds whose connected organization is a trade association."},
		{"Corporations without stock", 81, 10932723.79, "Funds whose connected organization is a corporation without capital stock."},
		{"Cooperative", 49, 8363588.66, "Funds whose connected organization is a cooperative."},
	}
)

// PAC Table 1's printed totals: the PACs that filed, and what they
// received.
const (
	politicsPACCount    = 9233
	politicsPACReceipts = 15744146959.94
)

// politicsParty is a party's candidates, or committees, and what they
// received.
type politicsParty struct {
	Party      string
	Candidates int
	Receipts   float64
}

// politicsChamber is the candidates for a chamber in 2023 and 2024
// (Congressional Candidate Tables 1 to 3): how many filed, what they
// received, and where it came from: individuals, other committees, and
// the candidates themselves as contributions and loans; PACs is what
// PACs gave them (PAC Table 2), part of what other committees gave.
type politicsChamber struct {
	Chamber                            string
	Candidates                         int
	Receipts                           float64
	Individuals, Committees, Own, PACs float64
	Parties                            []politicsParty
	About                              string
}

var politicsChambers = []politicsChamber{
	{"House", 1886, 2292324631.67, 1392048135.38, 431914312.16, 249056288.99, 394329870.63, []politicsParty{
		{"Democrats", 865, 1268910286.21},
		{"Republicans", 926, 1003374819.13},
		{"Others", 95, 20039526.33},
	}, "The figures count the special elections of 2023 and 2024 in eleven districts."},
	{"Senate", 266, 1509143704.87, 1057331319.99, 65426413.25, 193661346.37, 57059650.42, []politicsParty{
		{"Democrats", 98, 930495855.56},
		{"Republicans", 131, 538659462.30},
		{"Others", 37, 39988387.01},
	}, "The figures count the special election of 2024 for California's seat."},
}

// politicsPresident is what the presidential candidates' committees
// received through 31 December 2024, by party (Presidential Table 1), and
// politicsPresidentTotal the table's grand total.
var politicsPresident = []politicsParty{
	{"Democrats", 0, 1189982654.45},
	{"Republicans", 0, 732618353.47},
	{"Others", 0, 89428132.58},
}

const politicsPresidentTotal = 2012029140.50

// politicsCandidate is a row of Presidential Table 1: a candidate, named
// as the table prints the name, or its row for a party's others; Filed is
// how many candidates the row holds, and Receipts what their committees
// received.
type politicsCandidate struct {
	Name     string
	Filed    int
	Receipts float64
}

// politicsPresidentCandidates are Presidential Table 1's rows by party, in
// its order: the candidates it itemizes, and each party's others, whom it
// counts together.
var politicsPresidentCandidates = map[string][]politicsCandidate{
	"Republicans": {
		{"Binkley, Ryan", 1, 11884131.37},
		{"Burgum, Doug", 1, 18007928.85},
		{"Christie, Chris", 1, 7628084.62},
		{"DeSantis, Ron", 1, 39577786.91},
		{"Elder, Larry", 1, 1376324.53},
		{"Haley, Nikki", 1, 58378347.50},
		{"Hurd, William", 1, 1451894.03},
		{"Hutchinson, W. Asa", 1, 1587081.91},
		{"Pence, Mike", 1, 7150753.11},
		{"Ramaswamy, Vivek", 1, 66197196.43},
		{"Scott, Timothy E.", 1, 10454443.73},
		{"Suarez, Francis", 1, 1806021.32},
		{"Trump, Donald J.", 1, 474871587.30},
		{"Other Republican candidates (29)", 29, 32246771.86},
	},
	"Democrats": {
		{"Harris, Kamala", 1, 1175189102.91},
		{"Phillips, Dean", 1, 7670314.82},
		{"Uygur, Cenk", 1, 547713.67},
		{"Williamson, Marianne", 1, 5404966.53},
		{"Other Democratic candidates (10)", 10, 1170556.52},
	},
	"Others": {
		{"Ayyadurai, Shiva Dr.", 1, 169036.35},
		{"de la Cruz, Claudia", 1, 387646.26},
		{"Kennedy, Robert F Jr.", 1, 67278247.27},
		{"Oliver, Chase Russell", 1, 481989.85},
		{"Stein, Jill", 1, 3535402.25},
		{"Terry, Randal Allan", 1, 596542.73},
		{"West, Cornel", 1, 1398321.09},
		{"Other candidates (46)", 46, 15580946.78},
	},
}

// Presidential Table 1's notes, in the FEC's words: whom it itemizes, and
// the committee renamed on 21 July 2024, which its row for Harris, Kamala
// counts.
const (
	politicsItemized = "Only presidential candidates who have raised or spent more than $100,000 (outside of his or her personal funds) are itemized on this table."
	politicsRenamed  = "This figure includes activity predating the renaming of the Biden for President committee (C00703975) on July 21, 2024, to Harris for President."
)

// politicsCampaign is a campaign the FEC ranks by receipts, as its table
// prints it: the candidate's name, state, district for the House, and
// party. Gone is the table's asterisk, politicsGone.
type politicsCampaign struct {
	Name, State, District, Party string
	Gone                         bool
	Receipts                     float64
}

// politicsSenateTop are the ten Senate campaigns that received the most in
// 2023 and 2024 (Congressional Candidate Table 6a), and politicsHouseTop
// the House's ten (Table 8a), in the FEC's order.
var (
	politicsSenateTop = []politicsCampaign{
		{"BROWN, SHERROD", "OH", "", "Democratic Party", false, 96530240.72},
		{"ALLRED, COLIN", "TX", "", "Democratic Party", false, 94674182.67},
		{"TESTER, R. JON", "MT", "", "Democratic Party", false, 93570122.72},
		{"CRUZ, RAFAEL EDWARD  TED", "TX", "", "Republican Party", false, 74050030.94},
		{"GALLEGO, RUBEN", "AZ", "", "Democratic Party", false, 64657199.96},
		{"TRONE, DAVID", "MD", "", "Democratic Party", false, 63833136.59},
		{"CASEY, ROBERT P. JR.", "PA", "", "Democratic Party", false, 58147601.15},
		{"SLOTKIN, ELISSA", "MI", "", "Democratic Party", false, 51937060.20},
		{"BALDWIN, TAMMY", "WI", "", "Democratic Party", false, 50228545.14},
		{"SCHIFF, ADAM", "CA", "", "Democratic Party", false, 48145896.78},
	}
	politicsHouseTop = []politicsCampaign{
		{"GALLEGO, RUBEN", "AZ", "03", "Democratic Party", true, 64657199.96},
		{"TRONE, DAVID", "MD", "06", "Democratic Party", true, 63833136.59},
		{"SCHIFF, ADAM", "CA", "30", "Democratic Party", true, 48145896.78},
		{"JEFFRIES, HAKEEM", "NY", "08", "Democratic Party", false, 22977197.34},
		{"JOHNSON, JAMES MICHAEL", "LA", "04", "Republican Party", false, 19867069.39},
		{"VINDMAN, YEVGENY 'EUGENE'", "VA", "07", "Democratic Party", false, 18096189.51},
		{"FRISCH, ADAM", "CO", "03", "Democratic Party", false, 17188573.07},
		{"MCCARTHY, KEVIN", "CA", "20", "Republican Party", false, 15739441.84},
		{"STEFANIK, ELISE M.", "NY", "21", "Republican Party", false, 15467577.50},
		{"OCASIO-CORTEZ, ALEXANDRIA", "NY", "14", "Democratic Party", false, 15299235.57},
	}
)

// politicsGone is Table 8a's note on the campaigns it marks with an
// asterisk, in the FEC's words.
const politicsGone = "This individual is no longer a candidate seeking election to this office."

// politicsCommittee is a party committee's own receipts in millions, to a
// tenth, times ten, as the summary's table prints them.
type politicsCommittee struct {
	Name   string
	Tenths int
}

// politicsParties are the party committees' receipts of federal funds by
// party (Party Table 1), counting once the money each party's committees
// passed among themselves, with each committee's own receipts from the
// summary's table, which count it again.
var politicsParties = []struct {
	Party      string
	Receipts   float64
	Committees []politicsCommittee
	About      string
}{
	{"Democratic", 1614170584.43, []politicsCommittee{
		{"State and local Democratic party committees, federal funds", 6942},
		{"Democratic National Committee", 6836},
		{"Democratic Congressional Campaign Committee", 3399},
		{"Democratic Senatorial Campaign Committee", 2755},
	}, "The Democratic National Committee, the party's Senate and House campaign committees, and its state and local committees' federal funds."},
	{"Republican", 1121104532.16, []politicsCommittee{
		{"Republican National Committee", 4758},
		{"State and local Republican party committees, federal funds", 3859},
		{"National Republican Senatorial Committee", 2965},
		{"National Republican Congressional Committee", 2363},
	}, "The Republican National Committee, the party's Senate and House campaign committees, and its state and local committees' federal funds."},
	{"Other parties", 10850851.71, nil, "The Libertarian National Committee, the Libertarian National Congressional Committee, the Green Party of the United States, the Green Senatorial Campaign Committee, the Constitution Party National Committee and the Reform Party of the United States of America, as the FEC's summary lists them."},
}

// Party Table 1's printed totals: the party committees' receipts of
// federal funds, what individuals gave them, and what they spent
// independently, which IE Table 1 prints too.
const (
	politicsPartyReceipts    = 2746125968.30
	politicsPartyIndividuals = 1192087196.37
	politicsPartyIE          = 177543412.98
)

// politicsIndependent are the independent expenditures reported for the
// elections of 2023 and 2024, by who made them (IE Table 1), and
// politicsIndependentTotal the table's total.
var politicsIndependent = []struct {
	Name  string
	Spent float64
	About string
}{
	{"Super PACs", 2723830839.90, "Independent expenditure-only political committees."},
	{"Hybrid PACs", 1372324217.15, "Political committees with non-contribution accounts."},
	{"Party committees", 177543412.98, "The national, state and local party committees."},
	{"Persons other than committees", 85991217.39, "Independent expenditures reported by persons other than political committees, such as individuals and groups."},
	{"Other PACs", 66858359.16, "PACs that are neither super PACs nor hybrid PACs."},
}

const politicsIndependentTotal = 4426548046.58

// politicsIEDefinition is the law's definition of an independent
// expenditure, 52 U.S.C. 30101(17), word for word from the 2024 edition
// of the Code on govinfo, checked against Cornell's Legal Information
// Institute's copy.
const politicsIEDefinition = "an expenditure by a person— (A) expressly advocating the election or defeat of a clearly identified candidate; and (B) that is not made in concert or cooperation with or at the request or suggestion of such candidate, the candidate's authorized political committee, or their agents, or a political party committee or its agents."

// The Census Bureau's count of the citizens of 18 and over in November
// 2024, in thousands, with the percentages it prints (Tables 1 and 2):
// what they said of voting, and of registering.
const (
	politicsAdults         = 260363
	politicsAdultsVotedPct = 59.3
	politicsCitizens       = 236138
	politicsVoted          = 154308
	politicsVotedPct       = 65.3
	politicsNotVoted       = 48480
	politicsNotVotedPct    = 20.5
	politicsNoAnswer       = 33351
	politicsNoAnswerPct    = 14.1
	politicsRegistered     = 173854
	politicsRegisteredPct  = 73.6
	politicsReasonsAsked   = 18161
)

// politicsAges are the citizens of 18 and over by age, and those who said
// they voted, in thousands, with the percentage the Bureau prints (Table
// 2, all races, both sexes).
var politicsAges = []struct {
	Ages            string
	Citizens, Voted int
	Pct             float64
}{
	{"18 to 24", 27548, 13150, 47.7},
	{"25 to 44", 77192, 46488, 60.2},
	{"45 to 64", 73404, 51354, 70.0},
	{"65 to 74", 33753, 25389, 75.2},
	{"75 and over", 24242, 17928, 74.0},
}

// politicsRaces are Table 2's groups by race and Hispanic origin, which
// overlap, since Hispanic people may be of any race: citizens of 18 and
// over and those who said they voted, in thousands, with its percentage.
var politicsRaces = []struct {
	Group           string
	Citizens, Voted int
	Pct             float64
}{
	{"White alone, not Hispanic", 154575, 108919, 70.5},
	{"Black alone", 31221, 18612, 59.6},
	{"Asian alone", 12775, 7288, 57.1},
	{"Hispanic, of any race", 32765, 16573, 50.6},
}

// politicsMethods are how those who voted said they did, in percent
// (Table 14).
var politicsMethods = []struct {
	Method string
	Pct    float64
}{
	{"In person on Election Day", 39.6},
	{"In person before Election Day", 30.7},
	{"By mail", 29.0},
	{"Don't know or refused", 0.7},
}

// politicsReasons are why the registered citizens who did not vote said
// they didn't, in percent (Table 10).
var politicsReasons = []struct {
	Reason string
	Pct    float64
}{
	{"Not interested", 19.7},
	{"Too busy, conflicting schedule", 17.8},
	{"Did not like candidates or campaign issues", 14.7},
	{"Illness or disability", 12.4},
	{"Other reason", 12.2},
	{"Out of town", 7.4},
	{"Forgot to vote", 4.1},
	{"Registration problems", 3.6},
	{"Don't know or refused", 3.1},
	{"Inconvenient polling place", 2.4},
	{"Transportation problems", 2.2},
	{"Bad weather conditions", 0.3},
}

func politics() *Node {
	n := &Node{ID: "politics", Name: "Politics", Unit: "subjects",
		Figure: "The 2024 elections and lobbying: the money and the vote",
		Title:  "Politics: the money and the vote of the 2024 elections, and lobbying",
		About:  "What the federal government's own records say of the last federal elections to have run their two-year cycle, 2023 and 2024, and of lobbying in those two years. The Federal Election Commission's statistical summary of 23 April 2025, and the tables behind it, count what the candidates for President, the Senate and the House, the parties and the political action committees received, as they reported it, and what others spent for or against candidates on their own. The Census Bureau's survey of November 2024 counts who voted, by what citizens said. Lobbying firms and organizations that lobby for themselves report what lobbying earned and cost them each quarter under the Lobbying Disclosure Act; the Secretary of the Senate and the Clerk of the House, who publish the reports, print no total of them, so we sum them, each kind apart.",
		Source: "politics-fec-summary", More: []string{"politics-census-2024", "politics-lda-filings"},
	}
	n.Parts = []*Node{politicsMoney(n.ID), politicsIndependentNode(n.ID), politicsVoters(n.ID), politicsLobbying(n.ID)}
	for _, p := range n.Parts {
		p.Value = 1
	}
	return n
}

// politicsMoney is what each kind of filer received in 2023 and 2024,
// each kind a pie of its own.
func politicsMoney(parent string) *Node {
	var sum float64
	for _, f := range politicsFilers {
		sum += f.Receipts
	}
	n := &Node{ID: parent + "/money", Name: "The money", Unit: "dollars",
		Figure: "What candidates, parties and PACs received, 2023–24",
		Whole:  "What four kinds of filer received; the FEC prints no total of them",
		Title:  "What the committees of the 2024 elections received, 2023 and 2024, by kind",
		About:  fmt.Sprintf("What the committees that report to the Federal Election Commission received in the 24 months from 1 January 2023 to 31 December 2024: the political action committees, the candidates for the Senate and the House, the national, state and local party committees, and the candidates for President. They spent, in that order, %s, %s, %s and %s. "+brand.Name+" People's Markets map shows the political donations of the largest companies' directors, from the FEC's records as LittleSis keeps them.", politicsMillions(politicsFilers[0].Spent*1e6), politicsMillions(politicsFilers[1].Spent*1e6), politicsMillions(politicsFilers[2].Spent*1e6), politicsMillions(politicsFilers[3].Spent*1e6)),
		Note:   "The FEC prints no total of the four. Money one committee gives another, as when a PAC gives to a candidate or a candidate's committee to a party, is counted again by the committee that receives it, so the slices' sum counts some dollars twice.",
		Source: "politics-fec-summary", Where: "its first table, receipts from 1 January 2023 to 31 December 2024, to the cent from the tables behind it",
		More: []string{"politics-markets"},
	}
	n.Parts = []*Node{politicsPACs(n.ID), politicsCongress(n.ID), politicsPartyNode(n.ID), politicsPresidentNode(n.ID)}
	sortParts(n.Parts)
	return n
}

// politicsPACs is the PACs' receipts by kind: the nonconnected kinds, and
// the separate segregated funds as one slice that opens into theirs.
func politicsPACs(parent string) *Node {
	n := &Node{ID: parent + "/pacs", Name: politicsFilers[0].Name, Value: politicsPACReceipts, Unit: "dollars",
		Figure: politicsMillions(politicsPACReceipts) + ", " + num(politicsPACCount) + " PACs",
		Title:  "What the " + num(politicsPACCount) + " PACs received, 2023 and 2024, by kind",
		About:  "The political action committees that filed reports in 2023 and 2024, by kind, as the FEC sorts them: separate segregated funds, which in its words \"have connected organizations such as corporations or labor organizations that establish, administer or raise money on their behalf\", and nonconnected committees, which have no such organization.",
		Source: "politics-fec-pac", Where: "PAC Table 1", More: []string{"politics-fec-summary"},
	}
	for _, p := range politicsNonconnected {
		n.Parts = append(n.Parts, politicsPACNode(n.ID, p))
	}
	ssf := &Node{ID: n.ID + "/separate-segregated-funds", Name: "Separate segregated funds", Unit: "dollars",
		Title: "The separate segregated funds, by their connected organizations", Source: "politics-fec-pac", Where: "PAC Table 1"}
	count := 0
	for _, p := range politicsSSFs {
		ssf.Parts = append(ssf.Parts, politicsPACNode(ssf.ID, p))
		ssf.Value += p.Receipts
		count += p.Committees
	}
	ssf.Figure = politicsMillions(ssf.Value) + ", " + num(count) + " PACs"
	ssf.About = fmt.Sprintf("PACs with a connected organization that sets them up, runs them or raises their money, by the kind of organization: %s funds, which together received %s.", num(count), politicsMillions(ssf.Value))
	sortParts(ssf.Parts)
	n.Parts = append(n.Parts, ssf)
	sortParts(n.Parts)
	return n
}

func politicsPACNode(parent string, p politicsPAC) *Node {
	return &Node{ID: parent + "/" + slug(p.Name), Name: p.Name, Value: p.Receipts,
		Figure: politicsMillions(p.Receipts) + ", " + num(p.Committees) + " PACs",
		About:  join(p.About, num(p.Committees)+" filed reports."), Source: "politics-fec-pac", Where: "PAC Table 1"}
}

// politicsCongress is the House and Senate candidates' receipts, each
// chamber a pie by party that lists the ten campaigns that received the
// most.
func politicsCongress(parent string) *Node {
	n := &Node{ID: parent + "/congress", Name: politicsFilers[1].Name, Unit: "dollars",
		Title:  "What the candidates for Congress received, 2023 and 2024, by chamber",
		Source: "politics-fec-congressional", Where: "Congressional Candidate Table 1",
		More: []string{"politics-fec-summary", "politics-fec-pac-candidates", "politics-fec-house-campaigns", "politics-fec-senate-campaigns"}}
	count := 0
	for _, c := range politicsChambers {
		cn := &Node{ID: n.ID + "/" + slug(c.Chamber), Name: c.Chamber, Value: c.Receipts, Unit: "dollars",
			Figure: politicsMillions(c.Receipts) + ", " + num(c.Candidates) + " candidates",
			Title:  "What the " + c.Chamber + " candidates received, 2023 and 2024, by party",
			About: join(fmt.Sprintf("The committees of the %s candidates that reported money in 2023 and 2024 received %s, including %s from individuals, %s from other committees, %s of it from PACs, and %s from the candidates themselves as contributions and loans.",
				num(c.Candidates), politicsMillions(c.Receipts), politicsMillions(c.Individuals), politicsMillions(c.Committees), politicsMillions(c.PACs), politicsMillions(c.Own)), c.About),
			Source: "politics-fec-congressional", Where: "Congressional Candidate Table 1, " + c.Chamber,
			More: []string{"politics-fec-pac-candidates"}}
		top, source := politicsTop(c.Chamber)
		cn.About = join(cn.About, "Listed: the "+politicsWord(len(top))+" campaigns that received the most, as the FEC ranks them.")
		cn.More = append([]string{source}, cn.More...)
		gone := 0
		for _, t := range top {
			cn.List = append(cn.List, politicsCampaignLine(t))
			if t.Gone {
				gone++
			}
		}
		if gone > 0 {
			cn.Note = fmt.Sprintf("Marked *: in the FEC's words, \"%s\" The %s so marked ran for the Senate in 2024, and are among the Senate's %s too.", politicsGone, politicsWord(gone), politicsWord(len(politicsSenateTop)))
		}
		for _, p := range c.Parties {
			cn.Parts = append(cn.Parts, &Node{ID: cn.ID + "/" + slug(p.Party), Name: p.Party, Value: p.Receipts,
				Figure: politicsMillions(p.Receipts) + ", " + num(p.Candidates) + " candidates",
				About:  politicsPartyAbout(p.Party, num(p.Candidates)+" "+c.Chamber+" candidates"),
				Source: "politics-fec-congressional", Where: cn.Where})
		}
		sortParts(cn.Parts)
		n.Parts = append(n.Parts, cn)
		n.Value += c.Receipts
		count += c.Candidates
	}
	n.Figure = politicsMillions(n.Value) + ", " + num(count) + " candidates"
	n.About = fmt.Sprintf("The %s committees of candidates for the House and the Senate that reported money in 2023 and 2024 received %s and spent %s.", num(count), politicsMillions(n.Value), politicsMillions(politicsFilers[1].Spent*1e6))
	var twice float64
	var who []string
	for _, t := range politicsHouseTop {
		if t.Gone {
			twice += t.Receipts
			who = append(who, t.Name)
		}
	}
	n.Note = fmt.Sprintf("The FEC's tables list some candidates more than once, each time with the same receipts, and the tables' totals count each listing. Both chambers' totals count the %s of the %s House members who ran for the Senate in 2024: %s. Others are counted more than once with smaller sums.", politicsMillions(twice), politicsWord(len(who)), strings.Join(who, "; "))
	sortParts(n.Parts)
	return n
}

// politicsPartyAbout says whose committees a party's slice holds.
func politicsPartyAbout(party, who string) string {
	if party == "Others" {
		return "The committees of the " + who + " who ran neither as Democrats nor as Republicans, for another party or none."
	}
	return "The committees of the " + who + " who ran as " + party + "."
}

// politicsPartyNode is the party committees' receipts by party, each
// party's slice listing its committees' own.
func politicsPartyNode(parent string) *Node {
	n := &Node{ID: parent + "/parties", Name: politicsFilers[2].Name, Value: politicsPartyReceipts, Unit: "dollars",
		Figure: politicsMillions(politicsPartyReceipts) + " in federal funds",
		Title:  "What the party committees received, 2023 and 2024, by party",
		About:  fmt.Sprintf("The national, state and local party committees received %s in federal funds in 2023 and 2024, counting once the money each party's committees passed among themselves, and spent %s. Individuals gave %s of it; the most one could give a national party committee in the cycle was $41,300 a year.", politicsMillions(politicsPartyReceipts), politicsMillions(politicsFilers[2].Spent*1e6), politicsMillions(politicsPartyIndividuals)),
		Source: "politics-fec-party", Where: "Party Table 1", More: []string{"politics-fec-summary"},
	}
	for _, p := range politicsParties {
		pn := &Node{ID: n.ID + "/" + slug(p.Party), Name: p.Party, Value: p.Receipts,
			Figure: politicsMillions(p.Receipts), About: p.About,
			Source: "politics-fec-party", Where: "Party Table 1", More: []string{"politics-fec-summary"}}
		for _, c := range p.Committees {
			pn.List = append(pn.List, c.Name+": "+politicsTenths(c.Tenths))
		}
		if len(p.Committees) > 0 {
			pn.Note = "Each committee's own receipts, listed as the FEC's summary gives them, add to more than the party's total, which counts once the money its committees passed among themselves."
		}
		n.Parts = append(n.Parts, pn)
	}
	sortParts(n.Parts)
	return n
}

// politicsPresidentNode is the presidential candidates' receipts by party.
func politicsPresidentNode(parent string) *Node {
	n := &Node{ID: parent + "/president", Name: politicsFilers[3].Name, Value: politicsPresidentTotal, Unit: "dollars",
		Figure: politicsMillions(politicsPresidentTotal),
		Title:  "What the candidates for President received through 2024, by party",
		Source: "politics-fec-presidential", Where: "Presidential Table 1", More: []string{"politics-fec-summary"},
	}
	filed, named := 0, 0
	for _, p := range politicsPresident {
		pn := &Node{ID: n.ID + "/" + slug(p.Party), Name: p.Party, Value: p.Receipts, Unit: "dollars", Figure: politicsMillions(p.Receipts),
			Title: "What the " + politicsKind(p.Party) + "candidates for President received through 2024, by candidate",
			About: politicsPartyAbout(p.Party, "presidential candidates"), Source: "politics-fec-presidential", Where: "Presidential Table 1"}
		for _, c := range politicsPresidentCandidates[p.Party] {
			cn := &Node{ID: pn.ID + "/" + slug(c.Name), Name: c.Name, Value: c.Receipts, Figure: politicsDollars(c.Receipts),
				Source: "politics-fec-presidential", Where: "Presidential Table 1"}
			switch {
			case c.Filed > 1:
				who := "other " + politicsKind(p.Party) + "candidates who filed reports"
				if p.Party == "Others" {
					who = "other candidates who filed reports, of other parties or none"
				}
				cn.About = fmt.Sprintf("The %s %s, counted together: the table names only those who raised or spent more than $100,000 of others' money.", num(c.Filed), who)
			case c.Name == "Harris, Kamala":
				cn.About = "In the FEC's words: \"" + politicsRenamed + "\""
			}
			if c.Filed == 1 {
				named++
			}
			filed += c.Filed
			pn.Parts = append(pn.Parts, cn)
		}
		sortParts(pn.Parts)
		n.Parts = append(n.Parts, pn)
	}
	n.About = fmt.Sprintf("The committees of the candidates for President received %s from 1 January 2023 to 31 December 2024 and spent %s. %s people filed reports as candidates, and the FEC's table names %s of them; in its words, \"%s\"", politicsMillions(politicsPresidentTotal), politicsMillions(politicsFilers[3].Spent*1e6), num(filed), num(named), politicsItemized)
	sortParts(n.Parts)
	return n
}

// politicsIndependentNode is the independent expenditures of 2023 and
// 2024, by who made them.
func politicsIndependentNode(parent string) *Node {
	n := &Node{ID: parent + "/independent-spending", Name: "Independent spending", Unit: "dollars",
		Figure: politicsMillions(politicsIndependentTotal) + " for or against candidates",
		Title:  "Independent expenditures for the elections of 2023 and 2024, by who made them",
		About:  "An independent expenditure, in the law's words, is \"" + politicsIEDefinition + "\" (52 U.S.C. 30101(17)). Those reported to the FEC for the presidential and congressional elections of 2023 and 2024 came to " + politicsMillions(politicsIndependentTotal) + ", by who made them.",
		Source: "politics-fec-ie", Where: "Independent Expenditure Table 1", More: []string{"politics-usc-30101", "politics-fec-summary"},
	}
	for _, x := range politicsIndependent {
		n.Parts = append(n.Parts, &Node{ID: n.ID + "/" + slug(x.Name), Name: x.Name, Value: x.Spent,
			Figure: politicsMillions(x.Spent), About: x.About, Source: "politics-fec-ie", Where: "Independent Expenditure Table 1"})
	}
	sortParts(n.Parts)
	return n
}

// politicsVoters is the citizens of 18 and over in November 2024 by what
// they said of voting: those who voted open by age, those who did not
// into why, where they were registered.
func politicsVoters(parent string) *Node {
	n := &Node{ID: parent + "/voters", Name: "The vote", Unit: "people",
		Figure: politicsPeople(politicsVoted) + " voted, " + politicsPct(politicsVotedPct) + " of citizens",
		Whole:  num(politicsCitizens*1000) + " citizens of 18 and over",
		Title:  "The citizens of 18 and over in November 2024, by whether they voted",
		About: fmt.Sprintf("After each November election the Census Bureau's Current Population Survey asks its sample of households who voted. In November 2024, %s of the %s citizens of 18 and over said they had voted, %s; %s said they were registered, %s. Of all %s people of 18 and over, citizens or not, %s voted.",
			num(politicsVoted*1000), num(politicsCitizens*1000), politicsPct(politicsVotedPct), num(politicsRegistered*1000), politicsPct(politicsRegisteredPct), num(politicsAdults*1000), politicsPct(politicsAdultsVotedPct)),
		Note:   "A survey, not a count of ballots: what people said, with the margins of error the Bureau prints beside each figure. Its figures are rounded to thousands, and \"may not sum to totals due to rounding\".",
		Source: "politics-census-2024", Where: "Tables 1 and 2",
	}
	voted := &Node{ID: n.ID + "/voted", Name: "Voted", Value: politicsVoted * 1000, Unit: "people",
		Figure: politicsPeople(politicsVoted) + ", " + politicsPct(politicsVotedPct),
		Title:  "Those who voted in November 2024, by age",
		About:  "The citizens who said they voted, by age, with the share of each age's citizens who did. By race and Hispanic origin, as the Bureau groups them; the groups overlap, since Hispanic people may be of any race, so they make no pie:",
		Source: "politics-census-2024", Where: "Table 2, all races and by race"}
	for _, a := range politicsAges {
		voted.Parts = append(voted.Parts, &Node{ID: voted.ID + "/" + slug(a.Ages), Name: a.Ages, Value: float64(a.Voted * 1000),
			Figure: politicsPeople(a.Voted) + " voted, " + politicsPct(a.Pct),
			About:  fmt.Sprintf("Of the %s citizens aged %s, %s said they voted: %s.", num(a.Citizens*1000), a.Ages, num(a.Voted*1000), politicsPct(a.Pct)),
			Source: "politics-census-2024", Where: "Table 2, all races"})
	}
	for _, r := range politicsRaces {
		voted.List = append(voted.List, fmt.Sprintf("%s: %s of %s citizens voted, %s", r.Group, num(r.Voted*1000), num(r.Citizens*1000), politicsPct(r.Pct)))
	}
	how := &Node{ID: voted.ID + "/how", Name: "How they voted", Value: 100, Unit: "percent",
		Figure: num(politicsVoted*1000) + " voters",
		Title:  "How those who voted in November 2024 said they did",
		About:  "Of those who said they voted, how they said they did, in percent.",
		Source: "politics-census-2024", Where: "Table 14"}
	for _, m := range politicsMethods {
		how.Parts = append(how.Parts, &Node{ID: how.ID + "/" + slug(m.Method), Name: m.Method, Value: m.Pct,
			Figure: politicsPct(m.Pct), Source: "politics-census-2024", Where: "Table 14"})
	}
	voted.Also = []*Node{how}

	notVoted := &Node{ID: n.ID + "/did-not-vote", Name: "Did not vote", Value: politicsNotVoted * 1000,
		Figure: politicsPeople(politicsNotVoted) + ", " + politicsPct(politicsNotVotedPct),
		About:  "The citizens who said they did not vote, registered or not.",
		Source: "politics-census-2024", Where: "Table 1"}
	why := &Node{ID: notVoted.ID + "/why", Name: "Why not", Value: 100, Unit: "percent",
		Figure: num(politicsReasonsAsked*1000) + " registered citizens asked",
		Title:  "Why registered citizens who did not vote said they didn't",
		About:  fmt.Sprintf("The survey asks why only those who said they were registered and did not vote: %s people. Their reasons, in percent.", num(politicsReasonsAsked*1000)),
		Source: "politics-census-2024", Where: "Table 10"}
	for _, r := range politicsReasons {
		why.Parts = append(why.Parts, &Node{ID: why.ID + "/" + slug(r.Reason), Name: r.Reason, Value: r.Pct,
			Figure: politicsPct(r.Pct), Source: "politics-census-2024", Where: "Table 10"})
	}
	notVoted.Also = []*Node{why}

	noAnswer := &Node{ID: n.ID + "/no-answer", Name: "No answer", Value: politicsNoAnswer * 1000,
		Figure: politicsPeople(politicsNoAnswer) + ", " + politicsPct(politicsNoAnswerPct),
		About:  "In the Bureau's words, \"'No response to voting' includes those who were not asked if they voted as well as those who responded 'Don't Know,' and 'Refused.'\"",
		Source: "politics-census-2024", Where: "Table 1, its note 2"}
	n.Parts = []*Node{voted, notVoted, noAnswer}
	return n
}

// politicsTop is a chamber's campaigns that received the most, as the FEC
// ranks them, and the table that ranks them.
func politicsTop(chamber string) ([]politicsCampaign, string) {
	if chamber == "House" {
		return politicsHouseTop, "politics-fec-house-top"
	}
	return politicsSenateTop, "politics-fec-senate-top"
}

// politicsCampaignLine is a ranked campaign as a chamber's card lists it:
// "BROWN, SHERROD (OH, Democratic Party): $96.5 million", the House's with
// the district, and an asterisk where the FEC marks one.
func politicsCampaignLine(t politicsCampaign) string {
	name, place := t.Name, t.State
	if t.Gone {
		name += "*"
	}
	if t.District != "" {
		place += "-" + t.District
	}
	return name + " (" + place + ", " + t.Party + "): " + politicsMillions(t.Receipts)
}

// politicsKind is a party's candidates' kind, as a title says it:
// "Republican ", "Democratic " or "other ".
func politicsKind(party string) string {
	switch party {
	case "Republicans":
		return "Republican "
	case "Democrats":
		return "Democratic "
	}
	return "other "
}

// politicsWord writes a count from one to ten as a word, and a larger one
// in figures.
func politicsWord(n int) string {
	if n >= 1 && n <= 10 {
		return [...]string{"one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten"}[n-1]
	}
	return num(n)
}

// politicsDollars writes dollars as millions to a tenth, and below a
// million to the dollar, as the pie's table does: "$474.9 million",
// "$547,714".
func politicsDollars(d float64) string {
	if d < 1e6 {
		return "$" + commas(int64(math.Round(d)))
	}
	return politicsMillions(d)
}

// politicsMillions writes dollars as millions to a tenth, as the FEC's
// summary prints them: "$15,744.1 million".
func politicsMillions(dollars float64) string {
	whole, tenth, _ := strings.Cut(strconv.FormatFloat(dollars/1e6, 'f', 1, 64), ".")
	n, _ := strconv.ParseInt(whole, 10, 64)
	return "$" + commas(n) + "." + tenth + " million"
}

// politicsTenths writes millions given in tenths: 6836 is "$683.6 million".
func politicsTenths(t int) string {
	return "$" + num(t/10) + "." + strconv.Itoa(t%10) + " million"
}

// politicsPeople writes thousands of people as millions to a tenth:
// 154308 is "154.3 million".
func politicsPeople(thousands int) string {
	return strconv.FormatFloat(float64(thousands)/1000, 'f', 1, 64) + " million"
}

// politicsPct writes a printed percentage: "65.3%", "29.0%".
func politicsPct(p float64) string {
	return strconv.FormatFloat(p, 'f', 1, 64) + "%"
}

// politicsSources are Politics's sources.
var politicsSources = []Source{
	{ID: "politics-fec-summary", Title: "Statistical Summary of 24-Month Campaign Activity of the 2023-2024 Election Cycle",
		By:  "Federal Election Commission, press release of 23 April 2025",
		URL: "https://www.fec.gov/updates/statistical-summary-of-24-month-campaign-activity-of-the-2023-2024-election-cycle/", Read: "2026-12-02"},
	{ID: "politics-fec-congressional", Title: "House and Senate Financial Activity From January 1, 2023 through December 31, 2024 (Congressional Candidate Tables 1 to 3)",
		By:  "Federal Election Commission, data summary tables",
		URL: "https://www.fec.gov/resources/campaign-finance-statistics/2024/tables/congressional/ConCand1_2024_24m.xlsx", Read: "2026-12-02"},
	{ID: "politics-fec-senate-top", Title: "Top 50 Senate Campaigns by Receipts, January 1, 2023 - December 31, 2024 (Congressional Candidate Table 6a)",
		By:  "Federal Election Commission, data summary tables",
		URL: "https://www.fec.gov/resources/campaign-finance-statistics/2024/tables/congressional/ConCand6a_2024_24m.xlsx", Read: "2026-12-02"},
	{ID: "politics-fec-house-top", Title: "Top 50 House Campaigns by Receipts, January 1, 2023 - December 31, 2024 (Congressional Candidate Table 8a)",
		By:  "Federal Election Commission, data summary tables",
		URL: "https://www.fec.gov/resources/campaign-finance-statistics/2024/tables/congressional/ConCand8a_2024_24m.xlsx", Read: "2026-12-02"},
	{ID: "politics-fec-senate-campaigns", Title: "Six-Year Financial Summary for 2023 and 2024 Senate Campaigns Through December 31, 2024 (Congressional Candidate Table 5)",
		By:  "Federal Election Commission, data summary tables",
		URL: "https://www.fec.gov/resources/campaign-finance-statistics/2024/tables/congressional/ConCand5_2024_24m.xlsx", Read: "2026-12-02"},
	{ID: "politics-fec-house-campaigns", Title: "Financial Activity of 2023 and 2024 House Campaigns, January 1, 2023 - December 31, 2024 (Congressional Candidate Table 7)",
		By:  "Federal Election Commission, data summary tables",
		URL: "https://www.fec.gov/resources/campaign-finance-statistics/2024/tables/congressional/ConCand7_2024_24m.xlsx", Read: "2026-12-02"},
	{ID: "politics-fec-presidential", Title: "Presidential Campaign Receipts Through December 31, 2024",
		By:  "Federal Election Commission, data summary tables",
		URL: "https://www.fec.gov/resources/campaign-finance-statistics/2024/tables/presidential/PresCand1_2024_24m.xlsx", Read: "2026-12-02"},
	{ID: "politics-fec-party", Title: "Federal Financial Activity of Party Committees Through December 31 of the Election Year",
		By:  "Federal Election Commission, data summary tables",
		URL: "https://www.fec.gov/resources/campaign-finance-statistics/2024/tables/party/Prty1_2024_24m.xlsx", Read: "2026-12-02"},
	{ID: "politics-fec-pac", Title: "Summary of PAC Activity, January 1, 2023 through December 31, 2024",
		By:  "Federal Election Commission, data summary tables",
		URL: "https://www.fec.gov/resources/campaign-finance-statistics/2024/tables/pac/PAC1_2024_24m.xlsx", Read: "2026-12-02"},
	{ID: "politics-fec-pac-candidates", Title: "PAC Contributions to Candidates, January 1, 2023 through December 31, 2024 (PAC Table 2)",
		By:  "Federal Election Commission, data summary tables",
		URL: "https://www.fec.gov/resources/campaign-finance-statistics/2024/tables/pac/PAC2_2024_24m.xlsx", Read: "2026-12-02"},
	{ID: "politics-fec-ie", Title: "Independent Expenditure Totals by Committee and Filer Type, January 1, 2023 through December 31, 2024",
		By:  "Federal Election Commission, data summary tables",
		URL: "https://www.fec.gov/resources/campaign-finance-statistics/2024/tables/ie/IE1_2024_24m.xlsx", Read: "2026-12-02"},
	{ID: "politics-lda-filings", Title: "Lobbying Disclosure Act filings: the quarterly reports (LD-2) of 2023 and 2024, through the REST API's filings endpoint",
		By:  "Secretary of the Senate and Clerk of the House of Representatives, LDA.gov",
		URL: "https://lda.gov/api/v1/filings/", Read: "2026-12-02"},
	{ID: "politics-usc-1604", Title: "2 U.S.C. 1604, Reports by registered lobbyists, subsection (b), paragraphs (3) and (4)",
		By:  "United States Code, 2024 edition, on govinfo (U.S. Government Publishing Office)",
		URL: "https://www.govinfo.gov/content/pkg/USCODE-2024-title2/html/USCODE-2024-title2-chap26-sec1604.htm", Read: "2026-12-02"},
	{ID: "politics-lda-form", Title: "Form LD-2, Lobbying Report, as LDA.gov prints a filing: lines 9, 12, 13, 15 and 18",
		By:  "Secretary of the Senate and Clerk of the House of Representatives, LDA.gov",
		URL: "https://lda.gov/filings/public/filing/005c10fe-3497-4986-a158-6fb1316b4560/print/", Read: "2026-12-02"},
	{ID: "politics-lda-issues", Title: "Lobbying Disclosure Act filings: the general issue codes, through the REST API's constants endpoint",
		By:  "Secretary of the Senate and Clerk of the House of Representatives, LDA.gov",
		URL: "https://lda.gov/api/v1/constants/filing/lobbyingactivityissues/", Read: "2026-12-02"},
	{ID: "politics-lda-guidance", Title: "Lobbying Disclosure Act Guidance (Last Revised February 28, 2025)",
		By:  "Secretary of the Senate and Clerk of the House of Representatives",
		URL: "https://lobbyingdisclosure.house.gov/ldaguidance.pdf", Read: "2026-12-02"},
	{ID: "politics-lda-amendments", Title: "Activity Report Amendments",
		By:  "Office of the Clerk, U.S. House of Representatives, Lobbying Disclosure",
		URL: "https://lobbyingdisclosure.house.gov/help/WordDocuments/activityreportamendments.htm", Read: "2026-12-02"},
	{ID: "politics-usc-30101", Title: "52 U.S.C. 30101, Definitions, paragraph (17): independent expenditure",
		By:  "United States Code, 2024 edition, on govinfo (U.S. Government Publishing Office)",
		URL: "https://www.govinfo.gov/content/pkg/USCODE-2024-title52/html/USCODE-2024-title52-subtitleIII-chap301-subchapI-sec30101.htm", Read: "2026-12-02"},
	{ID: "politics-census-2024", Title: "Voting and Registration in the Election of November 2024",
		By:  "U.S. Census Bureau, Current Population Survey, November 2024",
		URL: "https://www.census.gov/data/tables/time-series/demo/voting-and-registration/p20-590.html", Read: "2026-12-02"},
	{ID: "politics-markets", Title: "Markets tree: the markets the largest companies hold, and the boards behind them",
		By:  brand.Name + " People, with boards and donations from LittleSis (CC BY-SA 4.0)",
		URL: "https://irie-people.github.io/markets/", Read: "2026-12-02"},
}
