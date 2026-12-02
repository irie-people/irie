package schools

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// Moral shifts through time (docs/proposals/american-pie.md), in five
// subjects, each from its official record: women's vote, before the 19th
// Amendment and in its ratification; marriage between Black and white
// people, by Loving v. Virginia's count of the states that banned it;
// Prohibition, by the states' ratifications of the 18th and 21st
// Amendments; marriage between people of the same sex, by Obergefell v.
// Hodges and the Respect for Marriage Act's votes; and the death penalty,
// by the Bureau of Justice Statistics' count of the states with it. Beside
// four of them, what Americans answered NORC's General Social Survey in the
// same words over the decades. The tests hold every count to its source's
// lists and totals, and every quotation from the Constitution to the
// charters' copy.

func init() {
	built["Moral shifts through time"] = morals
	pieSources = append(pieSources, moralsSources...)
}

func morals() *Node {
	n := &Node{ID: slug("Moral shifts through time"), Name: "Moral shifts through time", Unit: "subjects",
		Figure: "The vote, marriage, Prohibition, the death penalty",
		Title:  "Moral shifts through time: what the laws said, and what Americans answered",
		About:  "Five subjects on which American law changed, each from its official record: women's vote, before the 19th Amendment and in its ratification; marriage across racial lines, which 16 states still banned when the Supreme Court decided Loving v. Virginia in 1967; Prohibition, from the 18th Amendment to the 21st; marriage between people of the same sex, from Obergefell v. Hodges in 2015 to the Respect for Marriage Act of 2022; and the death penalty. Beside four of them, what Americans answered NORC's General Social Survey, asked in the same words over the decades.",
	}
	n.Parts = []*Node{moralsVote(n.ID), moralsRace(n.ID), moralsProhibition(n.ID), moralsSameSex(n.ID), moralsDeath(n.ID)}
	for _, p := range n.Parts {
		p.Value = 1
	}
	return n
}

// moralsAct is a state's act on an amendment, and its day.
type moralsAct struct{ State, Date string }

// moralsStates are the states in a year: 48 until Alaska and Hawaii joined
// in 1959, 50 after.
func moralsStates(year int) []string {
	var out []string
	for _, s := range States {
		if year < 1959 && (s.State == "Alaska" || s.State == "Hawaii") {
			continue
		}
		out = append(out, s.State)
	}
	return out
}

// moralsOthers are the states of a year on none of the lists.
func moralsOthers(year int, lists ...[]string) []string {
	on := map[string]bool{}
	for _, l := range lists {
		for _, s := range l {
			on[s] = true
		}
	}
	var out []string
	for _, s := range moralsStates(year) {
		if !on[s] {
			out = append(out, s)
		}
	}
	return out
}

// moralsDay writes "2006-01-02" as "2 January 2006".
func moralsDay(d string) string {
	t, err := time.Parse("2006-01-02", d)
	if err != nil {
		panic(err)
	}
	return t.Format("2 January 2006")
}

// moralsNames are the states of a list of acts.
func moralsNames(acts []moralsAct) []string {
	var out []string
	for _, a := range acts {
		out = append(out, a.State)
	}
	return out
}

// moralsDated lists acts, each with its day.
func moralsDated(acts []moralsAct) []string {
	var out []string
	for _, a := range acts {
		out = append(out, a.State+", "+moralsDay(a.Date))
	}
	return out
}

// moralsSplit splits acts at a day: those on or before it, and after,
// each in the order of their days.
func moralsSplit(acts []moralsAct, day string) (by, after []moralsAct) {
	acts = slices.Clone(acts)
	slices.SortStableFunc(acts, func(a, b moralsAct) int { return strings.Compare(a.Date, b.Date) })
	for _, a := range acts {
		if a.Date <= day {
			by = append(by, a)
		} else {
			after = append(after, a)
		}
	}
	return by, after
}

// moralsOn counts the acts on a day.
func moralsOn(acts []moralsAct, day string) (n int) {
	for _, a := range acts {
		if a.Date == day {
			n++
		}
	}
	return n
}

// moralsSlice is a slice of states, listed.
func moralsSlice(parent, name string, list []string, about string) *Node {
	return &Node{ID: parent + "/" + slug(name), Name: name, Value: float64(len(list)), Figure: states(len(list)), About: about, List: list}
}

// ---- Women and the vote -------------------------------------------------

// moralsFullSuffrage are the 15 states whose women could vote in every
// election before the 19th Amendment, and the year each gave it, from
// CRS's Table 1. Wyoming's year is its territory's law, as CRS says.
var moralsFullSuffrage = []struct {
	State string
	Year  int
}{
	{"Wyoming", 1869}, {"Colorado", 1893}, {"Utah", 1896}, {"Idaho", 1896},
	{"Washington", 1910}, {"California", 1911}, {"Arizona", 1912}, {"Kansas", 1912}, {"Oregon", 1912}, {"Montana", 1914}, {"Nevada", 1914},
	{"New York", 1917}, {"Michigan", 1918}, {"Oklahoma", 1918}, {"South Dakota", 1918},
}

// moralsSuffrageEras are the years in which the 15 came: the West's first
// four, seven more in five years, and four in the last two before Congress
// proposed the amendment.
var moralsSuffrageEras = []struct{ From, To int }{{1869, 1896}, {1910, 1914}, {1917, 1918}}

func moralsVote(parent string) *Node {
	n := &Node{ID: parent + "/women-and-the-vote", Name: "Women and the vote", Unit: "subjects",
		Figure: "Full suffrage in 15 states before 1920",
		Title:  "Women and the vote: the states before the 19th Amendment, its ratification, and what Americans answered since",
		About:  "The 19th Amendment, ratified on 18 August 1920: “The right of citizens of the United States to vote shall not be denied or abridged by the United States or by any State on account of sex.” Before it, 15 of the 48 states let women vote in every election. The 12 states that had not ratified it by 18 August 1920 did so later, the last in 1984. Beside them, two questions NORC's General Social Survey has asked about women in politics.",
		Texts:  []string{"constitution"},
	}
	n.Parts = []*Node{moralsSuffrage(n.ID), moralsNineteenthPie(n.ID), moralsPollPie(n.ID, moralsPolls["FEPOL"]), moralsPollPie(n.ID, moralsPolls["FEPRES"])}
	for _, p := range n.Parts {
		p.Value = 1
	}
	return n
}

func moralsSuffrage(parent string) *Node {
	n := &Node{ID: parent + "/before-the-19th", Name: "Before the 19th Amendment", Unit: "states",
		Figure: "15 of 48 states with full suffrage",
		Title:  "The 48 states before the 19th Amendment, by whether women could vote in every election",
		About:  "The Congressional Research Service: “Fifteen states passed full universal women's suffrage prior to the Nineteenth Amendment's passage”. Full suffrage, in its words, “ensures women's right to vote in all types of elections, including presidential elections”; partial suffrage “gives partial or limited voting rights to women on matters of schools, taxes, and bond issues.”",
		Source: "morals-crs-suffrage", Where: "page 3, Table 1 and its note 12",
		More: []string{"morals-nps-beyond-1920", "morals-nps-midwest"},
	}
	full := &Node{ID: n.ID + "/full-suffrage", Name: "Full suffrage", Unit: "states", Value: float64(len(moralsFullSuffrage)),
		Figure: states(len(moralsFullSuffrage)) + ", 1869–1918",
		Title:  "The 15 states where women could vote in every election before the 19th Amendment, by when",
		About:  "The 15 states of CRS's Table 1, each with the year of the law or constitution that gave women the vote. The National Park Service: “women in fifteen states already enjoyed full suffrage by state action before the federal amendment had passed.”",
		Note:   "CRS: “In 1869, Wyoming became a territory and passed a bill giving women full voting rights.”",
		Source: "morals-crs-suffrage", Where: "Table 1, pages 3–4", More: []string{"morals-nps-beyond-1920"}}
	var fullStates []string
	for _, e := range moralsSuffrageEras {
		var list []string
		for _, s := range moralsFullSuffrage {
			if s.Year >= e.From && s.Year <= e.To {
				list = append(list, fmt.Sprintf("%s, %d", s.State, s.Year))
				fullStates = append(fullStates, s.State)
			}
		}
		full.Parts = append(full.Parts, &Node{ID: full.ID + "/" + slug(fmt.Sprintf("%d-%d", e.From, e.To)), Name: fmt.Sprintf("%d–%d", e.From, e.To),
			Value: float64(len(list)), Figure: states(len(list)), List: list})
	}
	other := moralsOthers(1919, fullStates)
	rest := moralsSlice(n.ID, "Partial suffrage, or none", other,
		"CRS names six of these states that let women vote in some elections before the amendment: Illinois, North Dakota, Nebraska, Rhode Island, Arkansas and Texas. The National Park Service's essay on the Midwest names others where women could vote for President: “Illinois passed presidential suffrage in 1913; Michigan, Ohio (repealed by a popular initiative but reenacted in 1919), North Dakota, Nebraska, and Indiana (halted by a court challenge but reenacted in 1919) in 1917; and, Indiana, Iowa, Missouri, Ohio, Minnesota, and Wisconsin did so in 1919.”")
	rest.Source, rest.Where, rest.More = "morals-crs-suffrage", "page 3", []string{"morals-nps-midwest"}
	n.Parts = []*Node{full, rest}
	return n
}

func moralsNineteenthPie(parent string) *Node {
	const done = "1920-08-18"
	by, later := moralsSplit(moralsNineteenth, done)
	rejected := map[string]moralsAct{}
	for _, r := range moralsNineteenthRejected {
		rejected[r.State] = r
	}
	n := &Node{ID: parent + "/the-19th-amendment", Name: "The 19th Amendment", Unit: "states",
		Figure: fmt.Sprintf("%s by %s", states(len(by)), moralsDay(done)),
		Title:  "The 48 states and the 19th Amendment on 18 August 1920, when Tennessee's ratification completed it",
		About:  fmt.Sprintf("Congress passed the amendment on 4 June 1919. Tennessee's ratification on %s was the 36th, three fourths of the 48 states. By then %s had rejected it and %s had not acted; all of them ratified it later, the last on %s.", moralsDay(done), states(len(moralsNineteenthRejected)), states(len(later)-len(moralsNineteenthRejected)), moralsDay(later[len(later)-1].Date)),
		Note:   "The House Manual's list, the only one of the official prints read that dates all 48, gives Tennessee's ratification and the amendment's completion as 28 August 1920, two days after the proclamation of 26 August it reports; the Constitution Annotated and the National Archives give 18 August, which the pie uses. The House Manual dates Congress's proposal 5 June 1919, the others 4 June. South Carolina's rejection is 28 January 1920 in the House Manual and 29 January in the Constitution Annotated, which leaves out Delaware's rejection of 2 June 1920.",
		Source: "morals-house-manual", Where: "Amendment XIX, note 10, pages 113–114",
		More: []string{"morals-conan-2017", "morals-nara-19th"}}
	var rej, none []string
	for _, a := range later {
		if r, ok := rejected[a.State]; ok {
			rej = append(rej, fmt.Sprintf("%s rejected it on %s, and ratified it on %s", a.State, moralsDay(r.Date), moralsDay(a.Date)))
		} else {
			none = append(none, fmt.Sprintf("%s ratified it on %s", a.State, moralsDay(a.Date)))
		}
	}
	n.Parts = []*Node{
		moralsSlice(n.ID, "Ratified it", moralsDated(by), "The 36 states that had ratified the amendment by 18 August 1920, from Illinois, Michigan and Wisconsin on 10 June 1919 to Tennessee."),
		moralsSlice(n.ID, "Rejected it", rej, "The states whose legislatures had rejected it by 18 August 1920; each ratified it later."),
		moralsSlice(n.ID, "Had not acted", none, "The states that had neither ratified nor rejected it by 18 August 1920; each ratified it later."),
	}
	return n
}

// ---- Marriage between Black and white people ----------------------------

// moralsLovingBans are the 16 states whose laws banned marriage across
// racial lines when the Supreme Court decided Loving v. Virginia: Virginia
// and the 15 its note 5 names. moralsLovingRepeals are the 14 that had
// repealed their bans in the 15 years before, as the note names them.
var (
	moralsLovingBans = []string{"Virginia", "Alabama", "Arkansas", "Delaware", "Florida", "Georgia", "Kentucky", "Louisiana",
		"Mississippi", "Missouri", "North Carolina", "Oklahoma", "South Carolina", "Tennessee", "Texas", "West Virginia"}
	moralsLovingRepeals = []string{"Arizona", "California", "Colorado", "Idaho", "Indiana", "Maryland", "Montana", "Nebraska",
		"Nevada", "North Dakota", "Oregon", "South Dakota", "Utah", "Wyoming"}
)

func moralsRace(parent string) *Node {
	n := &Node{ID: parent + "/interracial-marriage", Name: "Interracial marriage", Unit: "subjects",
		Figure: "16 states banned it in 1967",
		Title:  "Marriage across racial lines: the states' laws in 1967, and what Americans answered since",
		About:  "In Loving v. Virginia, decided on 12 June 1967, the Supreme Court held: “Under our Constitution, the freedom to marry, or not marry, a person of another race resides with the individual and cannot be infringed by the State.” Its opinion counted the states whose laws still banned such marriages, and those that had repealed their bans. Beside them, two questions NORC's General Social Survey has asked.",
		Source: "morals-loving", Where: "388 U.S. 1, at 12", More: []string{"morals-loving-lii"},
	}
	n.Parts = []*Node{moralsLovingPie(n.ID), moralsPollPie(n.ID, moralsPolls["RACMAR"]), moralsPollPie(n.ID, moralsPolls["MARBLK"])}
	for _, p := range n.Parts {
		p.Value = 1
	}
	return n
}

func moralsLovingPie(parent string) *Node {
	n := &Node{ID: parent + "/the-states-in-1967", Name: "The states in 1967", Unit: "states",
		Figure: states(len(moralsLovingBans)) + " banned it",
		Title:  "The 50 states in 1967, by Loving v. Virginia's count of their laws against interracial marriage",
		About:  "The Court: “Virginia is now one of 16 States which prohibit and punish marriages on the basis of racial classifications.” Its note 5 names them, and those that had repealed such laws: “Over the past 15 years, 14 States have repealed laws outlawing interracial marriages”.",
		Note:   "The Court's note 5: “After the initiation of this litigation, Maryland repealed its prohibitions against interracial marriage, Md. Laws 1967, c. 6, leaving Virginia and 15 other States with statutes outlawing interracial marriage”. The note counts Maryland among the 14.",
		Source: "morals-loving", Where: "388 U.S. 1, at 6 and its note 5", More: []string{"morals-loving-lii"}}
	n.Parts = []*Node{
		moralsSlice(n.ID, "Banned it", moralsLovingBans, "Virginia and the 15 states the Court's note 5 names, each with the constitution or statute that banned such marriages."),
		moralsSlice(n.ID, "Repealed their bans", moralsLovingRepeals, "The 14 states the note names as having repealed their bans in the 15 years before 1967."),
		moralsSlice(n.ID, "On neither list", moralsOthers(1967, moralsLovingBans, moralsLovingRepeals), "The states on neither of the Court's lists."),
	}
	return n
}

// ---- Prohibition ---------------------------------------------------------

func moralsProhibition(parent string) *Node {
	n := &Node{ID: parent + "/prohibition", Name: "Prohibition", Unit: "subjects",
		Figure: "Ratified 1919, repealed 1933",
		Title:  "Prohibition: the states and the 18th Amendment, and the 21st that repealed it",
		About:  "The 18th Amendment, ratified on 16 January 1919: “After one year from the ratification of this article the manufacture, sale, or transportation of intoxicating liquors within, the importation thereof into, or the exportation thereof from the United States and all territory subject to the jurisdiction thereof for beverage purposes is hereby prohibited.” The 21st, ratified on 5 December 1933 by conventions in the states, repealed it: “The eighteenth article of amendment to the Constitution of the United States is hereby repealed.”",
		Texts:  []string{"constitution"},
	}
	n.Parts = []*Node{moralsEighteenthPie(n.ID), moralsTwentyFirstPie(n.ID)}
	for _, p := range n.Parts {
		p.Value = 1
	}
	return n
}

// moralsEighteenthRejected are the two states the House Manual says
// rejected the 18th Amendment.
var moralsEighteenthRejected = []string{"Connecticut", "Rhode Island"}

func moralsEighteenthPie(parent string) *Node {
	const done = "1919-01-16"
	by, later := moralsSplit(moralsEighteenth, done)
	n := &Node{ID: parent + "/the-18th-amendment", Name: "The 18th Amendment", Unit: "states",
		Figure: fmt.Sprintf("%s ratified it, %d rejected it", states(len(moralsEighteenth)), len(moralsEighteenthRejected)),
		Title:  "The 48 states and the 18th Amendment, by when their legislatures ratified it",
		About:  fmt.Sprintf("Congress passed the amendment on 18 December 1917, and the 36th state's ratification completed it on %s. By the dates of the Constitution Annotated, %s had ratified it by that day, %d of them on the day itself, and %s did later, New Jersey last, on 9 March 1922. The House Manual: “Connecticut and Rhode Island rejected the amendment.”", moralsDay(done), states(len(by)), moralsOn(by, done), states(len(later))),
		Note:   "Connecticut is counted as rejecting it, as the House Manual's sentence says, and the Constitution Annotated leaves it out of its list; the House Manual's own list gives a Connecticut ratification of 6 May 1919. That list also leaves out Illinois and Indiana, which the Constitution Annotated dates 14 January 1919, and it dates North Dakota, Louisiana and Florida a few days apart from it.",
		Source: "morals-conan-2017", Where: "Amendment XVIII, note 10, page 35",
		More: []string{"morals-house-manual"}}
	n.Parts = []*Node{
		moralsSlice(n.ID, "By 16 January 1919", moralsDated(by), "The states whose legislatures ratified it on or before the day it was completed."),
		moralsSlice(n.ID, "Later", moralsDated(later), "The states that ratified it after it was completed."),
		moralsSlice(n.ID, "Rejected it", moralsEighteenthRejected, "The two states the House Manual says rejected it."),
	}
	return n
}

// The 21st Amendment's two refusals: South Carolina's convention, and North
// Carolina's voters, who would not hold one.
var moralsTwentyFirstRefused = []string{
	"South Carolina: its convention rejected it on 4 December 1933",
	"North Carolina: its voters refused to hold a convention, at an election on 7 November 1933",
}

func moralsTwentyFirstPie(parent string) *Node {
	const done = "1933-12-05"
	by, later := moralsSplit(moralsTwentyFirst, done)
	refused := []string{"South Carolina", "North Carolina"}
	n := &Node{ID: parent + "/the-21st-amendment", Name: "The 21st Amendment", Unit: "states",
		Figure: fmt.Sprintf("%s by %s", states(len(by)), moralsDay(done)),
		Title:  "The 48 states and the 21st Amendment, which repealed Prohibition, by when their conventions ratified it",
		About:  fmt.Sprintf("Congress passed the amendment on 20 February 1933 and sent it to conventions in the states, not their legislatures. The conventions of Ohio, Pennsylvania and Utah ratified it on %s, bringing it to 36, three fourths of the 48 states; %s ratified it later. South Carolina's convention rejected it, and North Carolina's voters refused to hold one; the Constitution Annotated records no act by the other %d.", moralsDay(done), states(len(later)), len(moralsOthers(1933, moralsNames(moralsTwentyFirst), refused))),
		Source: "morals-conan-2017", Where: "Amendment XXI, note 13, page 38",
		More: []string{"morals-house-manual"}}
	n.Parts = []*Node{
		moralsSlice(n.ID, "By 5 December 1933", moralsDated(by), "The states whose conventions ratified it on or before the day it was completed."),
		moralsSlice(n.ID, "Later", moralsDated(later), "Maine's convention ratified it the next day, Montana's the next year."),
		moralsSlice(n.ID, "Voted it down", moralsTwentyFirstRefused, "The Constitution Annotated records both."),
		moralsSlice(n.ID, "No act recorded", moralsOthers(1933, moralsNames(moralsTwentyFirst), refused), "The states the Constitution Annotated neither lists nor mentions."),
	}
	return n
}

// ---- Marriage between people of the same sex ----------------------------

// moralsObergefellLaws are the 11 states whose laws had let couples of the
// same sex marry, by the Court's Appendix B, which lists the District
// of Columbia's law with theirs; moralsObergefellCourts are the 5 whose own
// highest courts had, with the decision and its year.
var (
	moralsObergefellLaws   = []string{"Delaware", "Hawaii", "Illinois", "Maine", "Maryland", "Minnesota", "New Hampshire", "New York", "Rhode Island", "Vermont", "Washington"}
	moralsObergefellCourts = []string{
		"Massachusetts: Goodridge v. Department of Public Health, 2003",
		"Connecticut: Kerrigan v. Commissioner of Public Health, 2008",
		"Iowa: Varnum v. Brien, 2009",
		"New Mexico: Griego v. Oliver, 2013",
		"New Jersey: Garden State Equality v. Dow, 2013",
	}
)

// moralsVoteCount is a party's members voting one way.
type moralsVoteCount struct {
	Name string
	N    int
}

// The final votes on the Respect for Marriage Act: the Senate's passage of
// 29 November 2022 (vote 362), tallied by the party the Senate's record
// gives each senator, and the House's concurrence of 8 December 2022 (roll
// call 513), as the Clerk prints it by party.
var (
	moralsSenateVote = []moralsVoteCount{{"Democrats for", 47}, {"Independents for", 2}, {"Republicans for", 12}, {"Republicans against", 36}, {"Not voting, 1 Democrat and 2 Republicans", 3}}
	moralsHouseVote  = []moralsVoteCount{{"Democrats for", 219}, {"Republicans for", 39}, {"Republicans against", 169}, {"Republicans present or not voting", 5}}
)

// The printed totals of both votes.
const (
	moralsSenateYeas, moralsSenateNays, moralsSenateNotVoting           = 61, 36, 3
	moralsHouseYeas, moralsHouseNays, moralsHousePresent, moralsHouseNV = 258, 169, 1, 4
)

func moralsSameSex(parent string) *Node {
	n := &Node{ID: parent + "/same-sex-marriage", Name: "Same-sex marriage", Unit: "subjects",
		Figure: "In every state since 26 June 2015",
		Title:  "Marriage between people of the same sex: the states before Obergefell v. Hodges, the Respect for Marriage Act, and what Americans answered",
		About:  "In Obergefell v. Hodges, decided on 26 June 2015, the Supreme Court held: “The Court, in this decision, holds same-sex couples may exercise the fundamental right to marry in all States.” Before it, by the Court's Appendix B, 11 states and the District of Columbia had allowed such marriages by law, and 5 states by the decisions of their highest courts. In 2022 Congress passed the Respect for Marriage Act: “No person acting under color of State law may deny” full faith and credit to another state's marriage “on the basis of the sex, race, ethnicity, or national origin of those individuals”. Beside them, two questions NORC's General Social Survey has asked.",
		Source: "morals-obergefell", Where: "576 U.S. 644, at 681", More: []string{"morals-obergefell-loc", "morals-rfma"},
	}
	n.Parts = []*Node{moralsObergefellPie(n.ID), moralsRespectPie(n.ID), moralsPollPie(n.ID, moralsPolls["HOMOSEX"]), moralsPollPie(n.ID, moralsPolls["MARSAME"])}
	for _, p := range n.Parts {
		p.Value = 1
	}
	return n
}

func moralsObergefellPie(parent string) *Node {
	n := &Node{ID: parent + "/before-obergefell", Name: "Before Obergefell", Unit: "states",
		Figure: states(len(moralsObergefellLaws)+len(moralsObergefellCourts)) + " and the District of Columbia",
		Title:  "The 16 states that let couples of the same sex marry by their own laws or courts before Obergefell v. Hodges, as its Appendix B lists them",
		About:  "The Court: “The Court now holds that same-sex couples may exercise the fundamental right to marry.” Its Appendix B, “State Legislation and Judicial Decisions Legalizing Same-Sex Marriage”, lists the laws of 11 states and the District of Columbia and the decisions of 5 states' highest courts; its Appendix A, “State and Federal Judicial Decisions Addressing Same-Sex Marriage”, lists the other courts' decisions.",
		Source: "morals-obergefell", Where: "576 U.S. 644, at 675, Appendix B, at 685–686, and the principal dissent, at 693", More: []string{"morals-obergefell-loc"}}
	laws := moralsSlice(n.ID, "By law", moralsObergefellLaws, "The states whose laws Appendix B lists under “Legislation”, with the District of Columbia's act of 2010. The principal dissent counts them so: “voters and legislators in eleven States and the District of Columbia have changed their definitions of marriage to include same-sex couples.”")
	courts := moralsSlice(n.ID, "By their highest courts", moralsObergefellCourts, "The decisions Appendix B lists, each by the state's highest court, with its year.")
	n.Parts = []*Node{laws, courts}
	return n
}

func moralsRespectPie(parent string) *Node {
	house := moralsVotePie(parent+"/respect-for-marriage-act", "The House", moralsHouseVote,
		"The House's final vote on the Respect for Marriage Act, 8 December 2022, by party",
		fmt.Sprintf("On 8 December 2022 the House agreed to the Senate's amendment, %d to %d, with %d present and %d not voting; the President approved the Act on 13 December 2022.", moralsHouseYeas, moralsHouseNays, moralsHousePresent, moralsHouseNV),
		"morals-house-513", "roll call 513, by party")
	house.Name = "Respect for Marriage Act"
	house.Figure = fmt.Sprintf("Passed %d to %d in the House, %d to %d in the Senate", moralsHouseYeas, moralsHouseNays, moralsSenateYeas, moralsSenateNays)
	house.About = join(house.About, "The Act repeals section 1738C of title 28 of the United States Code, which the Defense of Marriage Act had added, and puts in its place: “No person acting under color of State law may deny” full faith and credit to a marriage of another state, or a right arising from it, “on the basis of the sex, race, ethnicity, or national origin of those individuals”. It also replaces the Defense of Marriage Act's definition of marriage for federal law: an individual “shall be considered married if that individual's marriage is between 2 individuals and is valid in the State where the marriage was entered into”.")
	house.More = []string{"morals-rfma"}
	senate := moralsVotePie(house.ID+"/senate", "The Senate", moralsSenateVote,
		"The Senate's vote passing the Respect for Marriage Act, 29 November 2022, by party",
		fmt.Sprintf("On 29 November 2022 the Senate passed the bill, amended, %d to %d, with %d not voting; three fifths were required. The Senate's record gives each senator's party, and the slices count them.", moralsSenateYeas, moralsSenateNays, moralsSenateNotVoting),
		"morals-senate-362", "vote 362, each senator's party and vote")
	senate.Figure = fmt.Sprintf("Passed %d to %d, %d not voting", moralsSenateYeas, moralsSenateNays, moralsSenateNotVoting)
	house.Also = []*Node{senate}
	return house
}

// moralsVotePie is a chamber's members by party and vote.
func moralsVotePie(id, name string, counts []moralsVoteCount, title, about, source, where string) *Node {
	n := &Node{ID: id, Name: name, Unit: "members", Title: title, About: about, Source: source, Where: where}
	all := 0
	for _, c := range counts {
		n.Parts = append(n.Parts, &Node{ID: id + "/" + slug(c.Name), Name: c.Name, Value: float64(c.N), Figure: num(c.N) + " members"})
		all += c.N
	}
	n.Value, n.Figure = float64(all), num(all)+" members"
	return n
}

// ---- The death penalty ---------------------------------------------------

// moralsNoDeathPenalty are the 21 states with no death penalty statute on
// 31 December 2023, as BJS's Table 1 names them with the District of
// Columbia; the other 29, and the federal government, had one.
var moralsNoDeathPenalty = []string{"Alaska", "Colorado", "Connecticut", "Hawaii", "Illinois", "Iowa", "Maine", "Maryland", "Massachusetts", "Michigan",
	"Minnesota", "New Hampshire", "New Jersey", "New Mexico", "North Dakota", "Rhode Island", "Vermont", "Virginia", "Washington", "West Virginia", "Wisconsin"}

func moralsDeath(parent string) *Node {
	n := &Node{ID: parent + "/the-death-penalty", Name: "The death penalty", Unit: "subjects",
		Figure: "29 states had it at the end of 2023",
		Title:  "The death penalty: the states with it at the end of 2023, and what Americans answered since 1974",
		About:  "The Supreme Court decided Furman v. Georgia on 29 June 1972 and Gregg v. Georgia on 2 July 1976. The Bureau of Justice Statistics: “In 1972, the U.S. Supreme Court invalidated capital punishment statutes in several states (Furman v. Georgia, 408 U.S. 238 (1972)), effecting a moratorium on executions. Executions resumed in 1977, when the court found that revisions to statutes in several states had effectively addressed the issues previously held unconstitutional (Gregg v. Georgia, 428 U.S. 153 (1976) and its companion cases).” Beside the states, the question NORC's General Social Survey has asked since 1974.",
		Source: "morals-bjs-cp2023", Where: "page 13", More: []string{"morals-furman", "morals-gregg"},
	}
	n.Parts = []*Node{moralsDeathPie(n.ID), moralsPollPie(n.ID, moralsPolls["CAPPUN"])}
	for _, p := range n.Parts {
		p.Value = 1
	}
	return n
}

func moralsDeathPie(parent string) *Node {
	with := moralsOthers(2023, moralsNoDeathPenalty)
	n := &Node{ID: parent + "/the-states-in-2023", Name: "The states in 2023", Unit: "states",
		Figure: states(len(with)) + " with it",
		Title:  "The 50 states on 31 December 2023, by whether they had a death penalty statute",
		About:  "The Bureau of Justice Statistics: “At yearend 2023, 29 states and the federal government had death penalty statutes. In April 2023, Washington state repealed the death penalty provisions of the sentencing statute for aggravated first-degree murder. A total of 21 states and the District of Columbia had no death penalty statute in force on December 31, 2023.” In 2023, “Five states (Texas, Florida, Missouri, Oklahoma, and Alabama) executed a total of 24 prisoners”, and at its end 26 states and the Federal Bureau of Prisons held 2,192 prisoners under sentence of death.",
		Note:   "BJS counts Delaware and New York among the 29: in each, the state's highest court had held a portion of its death penalty sentencing statute unconstitutional, and “As of yearend 2023, no legislative action had been taken to amend the statute and capital cases were no longer pursued”. New Hampshire repealed the death penalty effective 30 May 2019; one prisoner remained under a sentence of death imposed before. BJS leaves out prisoners sentenced to death under the Uniform Code of Military Justice, whose article on murder allows death for premeditated murder and for murder in the course of certain felonies.",
		Source: "morals-bjs-cp2023", Where: "pages 1–2, Table 1 and its notes", More: []string{"morals-usc-918"}}
	n.Parts = []*Node{
		moralsSlice(n.ID, "With a death penalty statute", with, "The states not on BJS's list of those without one."),
		moralsSlice(n.ID, "Without one", moralsNoDeathPenalty, "The 21 states BJS names, with the District of Columbia, as having none in force at the end of 2023."),
	}
	return n
}

// ---- What Americans answered --------------------------------------------

// moralsPollAnswers is a General Social Survey question's answers in every
// year NORC asked it: how many answered, and the share giving each answer,
// weighted as NORC recommends; for the first and last years, also how many
// gave each, unweighted, as NORC's codebooks count them.
type moralsPollAnswers struct {
	Answers []string
	Years   []moralsPollYear
}

type moralsPollYear struct {
	Year   int
	N      int
	Shares []float64
	Counts []int
}

// moralsPoll is a question's card: its slice's name, its pie's title (%d
// is the year), what the card says, the answer its figure follows (Key, in
// the words Said), the answers each year's line gives, and the codebooks
// and notes of NORC's the card draws on.
type moralsPoll struct {
	Variable, Name, Title string
	Key                   int
	Said                  string
	Lines                 []int
	About, Note           string
	Sources               []string
}

// moralsWeighted is what every poll's card says of its shares.
const moralsWeighted = "The shares are of those who gave one of the answers, weighted with NORC's recommended weight, WTSSPS, and computed from its cumulative data file; those who didn't know or gave no answer are left out. NORC's codebooks print the counts unweighted."

// moralsCaution is what NORC asks be said of any use of its surveys from
// 2021 on.
const moralsCaution = "NORC: “Changes in opinions, attitudes, and behaviors observed in 2021, 2022, and 2024 relative to historical trends may be due to actual change in concept over time and/or may have resulted from methodological changes made to the survey methodology during the COVID-19 global pandemic.”"

var moralsPolls = map[string]moralsPoll{
	"RACMAR": {Variable: "RACMAR", Name: "Laws against it, 1972–2002",
		Title: "Should there be laws against marriages between Black and white people? The General Social Survey's answers in %d",
		Key:   0, Said: "said yes", Lines: []int{0},
		About:   "NORC's General Social Survey asked from 1972 to 2002: “Do you think there should be laws against marriages between (Negroes/Blacks/African-Americans) and whites?”, its words for Black people changing over the years as the codebook's slashes show. In 1972, 37.4% of those who answered said yes; in 2002, the last year it was asked, 11.2%. The pie is 2002's answers, and 1972's are another way to count it.",
		Note:    "From 1972 to 1977 NORC asked only respondents who were not Black; from 1980, everyone.",
		Sources: []string{"morals-gss-codebook-7218", "morals-gss-appendix-n"}},
	"MARBLK": {Variable: "MARBLK", Name: "A relative marrying a Black person, 1990–2024",
		Title: "Having a close relative marry a Black person: the General Social Survey's answers in %d",
		Key:   4, Said: "strongly opposed", Lines: []int{3, 4},
		About:   "NORC's General Social Survey has asked since 1990 how people would feel about having a close relative marry a Black person, from very in favor to very opposed: “How about having a close relative or family member marry a black person?” in the words its 1972–2018 codebook prints, and “What about having a close relative marry a Black person?” in its codebook for 2024. In 1990, 25.2% of those who answered were opposed and 32.3% strongly opposed; in 2024, 4.3% and 2.3%, and 59.4% neither favored nor opposed it.",
		Note:    "NORC's note on its 2022 survey lists the question among those “Likely mode sensitive”: its answers differ between those given in person and on the web, as many have been since 2021.",
		Sources: []string{"morals-gss-codebook-2024", "morals-gss-codebook-7218", "morals-gss-modes"}},
	"FEPOL": {Variable: "FEPOL", Name: "Men, women and politics, 1974–2024",
		Title: "“Most men are better suited emotionally for politics than are most women”: the General Social Survey's answers in %d",
		Key:   0, Said: "agreed", Lines: []int{0},
		About:   "NORC's General Social Survey has asked since 1974: “Tell me if you agree or disagree with this statement: Most men are better suited emotionally for politics than are most women.” In 1974, 46.5% of those who answered agreed; in 2024, 17.8%.",
		Note:    "In 1974 half the sample was asked it, on one of two forms. In 2024 the answers given on the web are filed apart, from two versions of the question; the pie is those given in person or by phone.",
		Sources: []string{"morals-gss-codebook-2024", "morals-gss-codebook-7218"}},
	"FEPRES": {Variable: "FEPRES", Name: "A woman for President, 1972–2010",
		Title: "Would you vote for a qualified woman your party nominated for President? The General Social Survey's answers in %d",
		Key:   0, Said: "said yes", Lines: []int{0},
		About:   "NORC's General Social Survey asked from 1972 to 2010: “If your party nominated a woman for President, would you vote for her if she were qualified for the job?” In 1972, 73.2% of those who answered said yes; in 2010, the last year it was asked, 96.4%.",
		Sources: []string{"morals-gss-codebook-7218"}},
	"HOMOSEX": {Variable: "HOMOSEX", Name: "Same-sex relations, 1973–2024",
		Title: "Sexual relations between two adults of the same sex: the General Social Survey's answers in %d",
		Key:   3, Said: "not wrong at all", Lines: []int{0, 3},
		About:   "NORC's General Social Survey has asked since 1973: “What about sexual relations between two adults of the same sex--do you think it is always wrong, almost always wrong, wrong only sometimes, or not wrong at all?” In 1973, 71.9% of those who answered said always wrong and 11.8% not wrong at all; in 2024, 33.6% and 55.7%.",
		Note:    "In 1973 and 1974 NORC also kept an answer it did not read out, other, which 2.0% gave in 1973.",
		Sources: []string{"morals-gss-codebook-2024", "morals-gss-codebook-7218", "morals-gss-appendix-n"}},
	"MARSAME": {Variable: "MARSAME", Name: "Same-sex marriage, 1988–2024",
		Title: "“Homosexual couples should have the right to marry one another”: the General Social Survey's answers in %d",
		Key:   0, Said: "strongly agreed", Lines: []int{0, 1},
		About:   "NORC's General Social Survey asked in 1988, 2004, 2021, 2022 and 2024 whether people agree or disagree: “Homosexual couples should have the right to marry one another.” In 1988, 3.0% of those who answered strongly agreed and 8.8% agreed; in 2024, 40.2% and 23.2%.",
		Note:    "From 2006 to 2018 NORC asked whether such couples “have the right to marry one another”, without “should”, and files those answers apart. In 2024 half the sample was asked these words, and the other half about same-sex couples.",
		Sources: []string{"morals-gss-codebook-2024", "morals-gss-codebook-7218"}},
	"CAPPUN": {Variable: "CAPPUN", Name: "The death penalty, 1974–2024",
		Title: "“Do you favor or oppose the death penalty for persons convicted of murder?” The General Social Survey's answers in %d",
		Key:   0, Said: "in favor", Lines: []int{0},
		About:   "NORC's General Social Survey has asked in every survey since 1974: “Do you favor or oppose the death penalty for persons convicted of murder?” In 1974, 65.9% of those who answered favored it; in 1994, the most, 80.2%; in 2024, 62.1%.",
		Note:    "In 1972 and 1973 NORC asked “Are you in favor of the death penalty for persons convicted of murder?”, and files those answers apart.",
		Sources: []string{"morals-gss-codebook-2024", "morals-gss-codebook-7218"}},
}

// moralsPollPie is a question's pie: its last year's answers, its first
// year's as another way to count it, and every year's in its list.
func moralsPollPie(parent string, p moralsPoll) *Node {
	d := moralsPollData[p.Variable]
	first, last := d.Years[0], d.Years[len(d.Years)-1]
	n := moralsPollYearPie(parent+"/"+slug(p.Variable), p, d, last)
	n.Name = p.Name
	n.Value = 1
	n.Figure = fmt.Sprintf("%s %s in %d, %s in %d", moralsTenth(last.Shares[p.Key]), p.Said, last.Year, moralsTenth(first.Shares[p.Key]), first.Year)
	n.About = p.About
	note := []string{moralsWeighted, p.Note}
	if last.Year >= 2021 {
		note = append(note, moralsCaution)
	}
	n.Note = join(note...)
	for _, y := range d.Years {
		var says []string
		for _, i := range p.Lines {
			says = append(says, moralsTenth(y.Shares[i])+" "+strings.ToLower(d.Answers[i]))
		}
		n.List = append(n.List, fmt.Sprintf("%d: %s, of %s who answered", y.Year, strings.Join(says, " and "), num(y.N)))
	}
	n.Also = []*Node{moralsPollYearPie(n.ID+"/"+fmt.Sprint(first.Year), p, d, first)}
	return n
}

// moralsPollYearPie is one year's answers to a question, each a slice by
// its weighted share.
func moralsPollYearPie(id string, p moralsPoll, d moralsPollAnswers, y moralsPollYear) *Node {
	n := &Node{ID: id, Name: fmt.Sprint(y.Year), Value: 100, Unit: "percent",
		Title:  fmt.Sprintf(p.Title, y.Year),
		Figure: fmt.Sprintf("%s %s, of %s who answered", moralsTenth(y.Shares[p.Key]), p.Said, num(y.N)),
		Source: "morals-gss-data", Where: fmt.Sprintf("variable %s, %d", p.Variable, y.Year),
		More: p.Sources}
	for i, a := range d.Answers {
		if y.Shares[i] == 0 {
			continue
		}
		s := &Node{ID: id + "/" + slug(a), Name: a, Value: y.Shares[i], Figure: moralsTenth(y.Shares[i])}
		if y.Counts != nil {
			s.About = fmt.Sprintf("%s of the %s who answered in %d, before weighting.", num(y.Counts[i]), num(y.N), y.Year)
		}
		n.Parts = append(n.Parts, s)
	}
	return n
}

// moralsTenth writes a share to a tenth of a percent.
func moralsTenth(v float64) string { return fmt.Sprintf("%.1f%%", v) }

var moralsPollData = map[string]moralsPollAnswers{
	"RACMAR": {
		Answers: []string{"Yes", "No"},
		Years: []moralsPollYear{
			{1972, 1309, []float64{37.4, 62.6}, []int{514, 795}},
			{1973, 1289, []float64{36.6, 63.4}, nil},
			{1974, 1280, []float64{32.9, 67.1}, nil},
			{1975, 1292, []float64{36.0, 64.0}, nil},
			{1976, 1330, []float64{31.0, 69.0}, nil},
			{1977, 1327, []float64{25.7, 74.3}, nil},
			{1980, 1427, []float64{28.1, 71.9}, nil},
			{1982, 1802, []float64{27.7, 72.3}, nil},
			{1984, 1383, []float64{23.5, 76.5}, nil},
			{1985, 1486, []float64{23.7, 76.3}, nil},
			{1987, 1760, []float64{22.6, 77.4}, nil},
			{1988, 945, []float64{22.0, 78.0}, nil},
			{1989, 1004, []float64{19.6, 80.4}, nil},
			{1990, 890, []float64{17.6, 82.4}, nil},
			{1991, 954, []float64{18.3, 81.7}, nil},
			{1993, 1037, []float64{15.5, 84.5}, nil},
			{1994, 1946, []float64{13.6, 86.4}, nil},
			{1996, 1881, []float64{11.5, 88.5}, nil},
			{1998, 1829, []float64{11.6, 88.4}, nil},
			{2000, 1697, []float64{10.1, 89.9}, nil},
			{2002, 916, []float64{11.2, 88.8}, []int{88, 828}},
		},
	},
	"MARBLK": {
		Answers: []string{"Strongly favor", "Favor", "Neither favor nor oppose", "Oppose", "Strongly oppose"},
		Years: []moralsPollYear{
			{1990, 1347, []float64{7.1, 4.7, 30.8, 25.2, 32.3}, []int{96, 61, 407, 342, 441}},
			{1996, 950, []float64{12.6, 10.9, 38.7, 16.8, 21.0}, nil},
			{1998, 1845, []float64{12.5, 10.7, 40.3, 17.1, 19.4}, nil},
			{2000, 2275, []float64{16.4, 12.7, 39.6, 13.1, 18.1}, nil},
			{2002, 902, []float64{19.2, 12.1, 40.7, 12.8, 15.2}, nil},
			{2004, 901, []float64{14.1, 11.9, 46.1, 15.5, 12.4}, nil},
			{2006, 1979, []float64{15.4, 12.6, 46.8, 12.9, 12.3}, nil},
			{2008, 1319, []float64{16.2, 14.9, 46.7, 11.4, 10.8}, nil},
			{2010, 1421, []float64{19.4, 13.2, 49.0, 10.0, 8.4}, nil},
			{2012, 1291, []float64{16.5, 13.0, 52.3, 9.1, 9.1}, nil},
			{2014, 1658, []float64{19.5, 14.4, 51.3, 7.8, 7.0}, nil},
			{2016, 1880, []float64{19.3, 13.3, 53.9, 8.2, 5.3}, nil},
			{2018, 1550, []float64{23.0, 14.2, 51.6, 6.7, 4.5}, nil},
			{2021, 2698, []float64{20.4, 6.7, 65.5, 4.8, 2.6}, nil},
			{2022, 2361, []float64{27.2, 11.9, 55.1, 3.7, 2.1}, nil},
			{2024, 2157, []float64{25.2, 8.8, 59.4, 4.3, 2.3}, []int{581, 200, 1225, 99, 52}},
		},
	},
	"FEPOL": {
		Answers: []string{"Agree", "Disagree"},
		Years: []moralsPollYear{
			{1974, 698, []float64{46.5, 53.5}, []int{328, 370}},
			{1975, 1429, []float64{48.7, 51.3}, nil},
			{1977, 1454, []float64{49.4, 50.6}, nil},
			{1978, 1468, []float64{44.3, 55.7}, nil},
			{1982, 864, []float64{35.7, 64.3}, nil},
			{1983, 1526, []float64{36.8, 63.2}, nil},
			{1985, 1466, []float64{38.2, 61.8}, nil},
			{1986, 1415, []float64{37.2, 62.8}, nil},
			{1988, 950, []float64{32.9, 67.1}, nil},
			{1989, 939, []float64{30.9, 69.1}, nil},
			{1990, 869, []float64{26.6, 73.4}, nil},
			{1991, 974, []float64{27.0, 73.0}, nil},
			{1993, 1020, []float64{21.3, 78.7}, nil},
			{1994, 1860, []float64{22.2, 77.8}, nil},
			{1996, 1866, []float64{22.4, 77.6}, nil},
			{1998, 1747, []float64{24.0, 76.0}, nil},
			{2000, 1730, []float64{25.4, 74.6}, nil},
			{2002, 847, []float64{24.6, 75.4}, nil},
			{2004, 834, []float64{26.9, 73.1}, nil},
			{2006, 1870, []float64{24.5, 75.5}, nil},
			{2008, 1248, []float64{26.6, 73.4}, nil},
			{2010, 1351, []float64{22.0, 78.0}, nil},
			{2012, 1235, []float64{19.8, 80.2}, nil},
			{2014, 1589, []float64{20.3, 79.7}, nil},
			{2016, 1807, []float64{19.2, 80.8}, nil},
			{2018, 1499, []float64{14.0, 86.0}, nil},
			{2022, 1144, []float64{14.9, 85.1}, nil},
			{2024, 892, []float64{17.8, 82.2}, []int{164, 728}},
		},
	},
	"FEPRES": {
		Answers: []string{"Yes", "No", "Wouldn't vote"},
		Years: []moralsPollYear{
			{1972, 1533, []float64{73.2, 26.8, 0.0}, []int{1129, 404, 0}},
			{1974, 1433, []float64{80.2, 19.8, 0.0}, nil},
			{1975, 1443, []float64{80.4, 19.4, 0.2}, nil},
			{1977, 1484, []float64{80.4, 19.6, 0.0}, nil},
			{1978, 1492, []float64{81.7, 18.3, 0.0}, nil},
			{1982, 1796, []float64{86.7, 13.3, 0.0}, nil},
			{1983, 1546, []float64{86.3, 13.7, 0.0}, nil},
			{1985, 1481, []float64{83.2, 16.8, 0.0}, nil},
			{1986, 1427, []float64{86.8, 13.2, 0.0}, nil},
			{1988, 958, []float64{88.9, 11.1, 0.0}, nil},
			{1989, 953, []float64{85.8, 14.2, 0.0}, nil},
			{1990, 895, []float64{90.5, 9.5, 0.0}, nil},
			{1991, 977, []float64{91.0, 9.0, 0.0}, nil},
			{1993, 1032, []float64{90.4, 9.6, 0.0}, nil},
			{1994, 1920, []float64{92.2, 7.8, 0.0}, nil},
			{1996, 1903, []float64{92.8, 7.2, 0.0}, nil},
			{1998, 1803, []float64{93.2, 6.8, 0.0}, nil},
			{2008, 1305, []float64{93.5, 6.5, 0.0}, nil},
			{2010, 1411, []float64{96.4, 3.6, 0.0}, []int{1355, 56, 0}},
		},
	},
	"HOMOSEX": {
		Answers: []string{"Always wrong", "Almost always wrong", "Wrong only sometimes", "Not wrong at all", "Other"},
		Years: []moralsPollYear{
			{1973, 1448, []float64{71.9, 6.5, 7.7, 11.8, 2.0}, []int{1053, 95, 110, 159, 31}},
			{1974, 1412, []float64{69.3, 5.5, 8.9, 12.9, 3.3}, nil},
			{1976, 1426, []float64{69.8, 6.3, 7.9, 16.0, 0.0}, nil},
			{1977, 1453, []float64{72.0, 6.1, 7.6, 14.3, 0.0}, nil},
			{1980, 1397, []float64{73.5, 5.9, 6.1, 14.5, 0.0}, nil},
			{1982, 1771, []float64{73.0, 5.4, 6.8, 14.8, 0.0}, nil},
			{1984, 1412, []float64{75.4, 4.9, 6.4, 13.3, 0.0}, nil},
			{1985, 1484, []float64{73.2, 4.5, 7.3, 15.0, 0.0}, nil},
			{1987, 1750, []float64{77.2, 4.1, 6.6, 12.2, 0.0}, nil},
			{1988, 937, []float64{76.8, 4.2, 5.9, 13.1, 0.0}, nil},
			{1989, 980, []float64{74.5, 3.8, 6.1, 15.6, 0.0}, nil},
			{1990, 872, []float64{76.3, 4.9, 5.7, 13.1, 0.0}, nil},
			{1991, 926, []float64{78.4, 3.5, 4.0, 14.2, 0.0}, nil},
			{1993, 1012, []float64{66.6, 4.1, 7.3, 22.0, 0.0}, nil},
			{1994, 1884, []float64{67.5, 3.8, 5.8, 22.9, 0.0}, nil},
			{1996, 1784, []float64{61.9, 5.3, 6.1, 26.8, 0.0}, nil},
			{1998, 1753, []float64{59.8, 5.5, 7.4, 27.3, 0.0}, nil},
			{2000, 1697, []float64{59.7, 4.6, 8.0, 27.7, 0.0}, nil},
			{2002, 884, []float64{57.1, 5.3, 7.1, 30.5, 0.0}, nil},
			{2004, 868, []float64{59.6, 4.7, 6.7, 29.1, 0.0}, nil},
			{2006, 1908, []float64{55.7, 4.9, 6.6, 32.8, 0.0}, nil},
			{2008, 1269, []float64{52.9, 3.1, 6.3, 37.7, 0.0}, nil},
			{2010, 1223, []float64{45.1, 3.9, 8.4, 42.6, 0.0}, nil},
			{2012, 1239, []float64{45.6, 3.0, 7.9, 43.4, 0.0}, nil},
			{2014, 1651, []float64{39.8, 3.3, 7.3, 49.6, 0.0}, nil},
			{2016, 1806, []float64{38.4, 3.2, 5.4, 53.0, 0.0}, nil},
			{2018, 1495, []float64{33.5, 3.8, 6.1, 56.6, 0.0}, nil},
			{2021, 2611, []float64{27.4, 4.5, 6.9, 61.2, 0.0}, nil},
			{2022, 2249, []float64{28.6, 3.0, 5.7, 62.6, 0.0}, nil},
			{2024, 2125, []float64{33.6, 3.8, 6.8, 55.7, 0.0}, []int{741, 84, 137, 1163, 0}},
		},
	},
	"MARSAME": {
		Answers: []string{"Strongly agree", "Agree", "Neither agree nor disagree", "Disagree", "Strongly disagree"},
		Years: []moralsPollYear{
			{1988, 1307, []float64{3.0, 8.8, 14.8, 26.0, 47.4}, []int{44, 118, 196, 336, 613}},
			{2004, 1184, []float64{11.7, 19.2, 13.8, 20.7, 34.7}, nil},
			{2021, 2658, []float64{46.2, 18.2, 17.3, 7.0, 11.4}, nil},
			{2022, 2307, []float64{45.3, 22.2, 13.1, 7.4, 11.9}, nil},
			{2024, 1127, []float64{40.2, 23.2, 16.6, 7.6, 12.4}, []int{460, 262, 175, 83, 147}},
		},
	},
	"CAPPUN": {
		Answers: []string{"Favor", "Oppose"},
		Years: []moralsPollYear{
			{1974, 1404, []float64{65.9, 34.1}, []int{933, 471}},
			{1975, 1383, []float64{64.5, 35.5}, nil},
			{1976, 1426, []float64{69.1, 30.9}, nil},
			{1977, 1423, []float64{72.3, 27.7}, nil},
			{1978, 1443, []float64{71.0, 29.0}, nil},
			{1980, 1372, []float64{70.4, 29.6}, nil},
			{1982, 1737, []float64{78.3, 21.7}, nil},
			{1983, 1523, []float64{78.1, 21.9}, nil},
			{1984, 1376, []float64{76.3, 23.7}, nil},
			{1985, 1451, []float64{78.7, 21.3}, nil},
			{1986, 1390, []float64{76.5, 23.5}, nil},
			{1987, 1685, []float64{73.5, 26.5}, nil},
			{1988, 1373, []float64{76.9, 23.1}, nil},
			{1989, 1447, []float64{77.9, 22.1}, nil},
			{1990, 1282, []float64{79.4, 20.6}, nil},
			{1991, 1414, []float64{76.6, 23.4}, nil},
			{1993, 1488, []float64{78.2, 21.8}, nil},
			{1994, 2795, []float64{80.2, 19.8}, nil},
			{1996, 2680, []float64{78.0, 22.0}, nil},
			{1998, 2599, []float64{74.1, 25.9}, nil},
			{2000, 2565, []float64{70.7, 29.3}, nil},
			{2002, 1308, []float64{70.2, 29.8}, nil},
			{2004, 1257, []float64{67.8, 32.2}, nil},
			{2006, 2815, []float64{69.2, 30.8}, nil},
			{2008, 1902, []float64{67.2, 32.8}, nil},
			{2010, 1921, []float64{68.0, 32.0}, nil},
			{2012, 1824, []float64{66.6, 33.4}, nil},
			{2014, 2379, []float64{65.7, 34.3}, nil},
			{2016, 2695, []float64{61.4, 38.6}, nil},
			{2018, 2193, []float64{64.2, 35.8}, nil},
			{2021, 3957, []float64{56.7, 43.3}, nil},
			{2022, 3340, []float64{61.5, 38.5}, nil},
			{2024, 2067, []float64{62.1, 37.9}, []int{1243, 824}},
		},
	},
}

// ---- The ratifications, as the official prints list them -----------------

// moralsNineteenth are the states' ratifications of the 19th Amendment, from
// the House Manual's note 10 in its order, Tennessee's on 18 August 1920 as
// the Constitution Annotated and the National Archives give it; then the
// 12 later ones. moralsNineteenthRejected are the rejections before 18
// August 1920. moralsEighteenth and moralsTwentyFirst are the ratifications
// of the 18th and 21st, from the Constitution Annotated's notes 10 and 13.
var moralsNineteenth = []moralsAct{
	{"Illinois", "1919-06-10"},
	{"Michigan", "1919-06-10"},
	{"Wisconsin", "1919-06-10"},
	{"Kansas", "1919-06-16"},
	{"New York", "1919-06-16"},
	{"Ohio", "1919-06-16"},
	{"Pennsylvania", "1919-06-24"},
	{"Massachusetts", "1919-06-25"},
	{"Texas", "1919-06-28"},
	{"Iowa", "1919-07-02"},
	{"Missouri", "1919-07-03"},
	{"Arkansas", "1919-07-28"},
	{"Montana", "1919-08-02"},
	{"Nebraska", "1919-08-02"},
	{"Minnesota", "1919-09-08"},
	{"New Hampshire", "1919-09-10"},
	{"Utah", "1919-10-02"},
	{"California", "1919-11-01"},
	{"Maine", "1919-11-05"},
	{"North Dakota", "1919-12-01"},
	{"South Dakota", "1919-12-04"},
	{"Colorado", "1919-12-15"},
	{"Kentucky", "1920-01-06"},
	{"Rhode Island", "1920-01-06"},
	{"Oregon", "1920-01-13"},
	{"Indiana", "1920-01-16"},
	{"Wyoming", "1920-01-27"},
	{"Nevada", "1920-02-07"},
	{"New Jersey", "1920-02-09"},
	{"Idaho", "1920-02-11"},
	{"Arizona", "1920-02-12"},
	{"New Mexico", "1920-02-21"},
	{"Oklahoma", "1920-02-28"},
	{"West Virginia", "1920-03-10"},
	{"Washington", "1920-03-22"},
	{"Tennessee", "1920-08-18"},
	{"Connecticut", "1920-09-14"},
	{"Vermont", "1921-02-08"},
	{"Delaware", "1923-03-06"},
	{"Maryland", "1941-03-29"},
	{"Virginia", "1952-02-21"},
	{"Alabama", "1953-09-08"},
	{"Florida", "1969-05-13"},
	{"South Carolina", "1969-07-01"},
	{"Georgia", "1970-02-20"},
	{"Louisiana", "1970-06-11"},
	{"North Carolina", "1971-05-06"},
	{"Mississippi", "1984-03-22"},
}

var moralsNineteenthRejected = []moralsAct{
	{"Georgia", "1919-07-24"},
	{"Alabama", "1919-09-22"},
	{"South Carolina", "1920-01-28"},
	{"Virginia", "1920-02-12"},
	{"Maryland", "1920-02-24"},
	{"Mississippi", "1920-03-29"},
	{"Delaware", "1920-06-02"},
	{"Louisiana", "1920-07-01"},
}

var moralsEighteenth = []moralsAct{
	{"Mississippi", "1918-01-08"},
	{"Virginia", "1918-01-11"},
	{"Kentucky", "1918-01-14"},
	{"North Dakota", "1918-01-28"},
	{"South Carolina", "1918-01-29"},
	{"Maryland", "1918-02-13"},
	{"Montana", "1918-02-19"},
	{"Texas", "1918-03-04"},
	{"Delaware", "1918-03-18"},
	{"South Dakota", "1918-03-20"},
	{"Massachusetts", "1918-04-02"},
	{"Arizona", "1918-05-24"},
	{"Georgia", "1918-06-26"},
	{"Louisiana", "1918-08-09"},
	{"Florida", "1918-11-27"},
	{"Michigan", "1919-01-02"},
	{"Ohio", "1919-01-07"},
	{"Oklahoma", "1919-01-07"},
	{"Idaho", "1919-01-08"},
	{"Maine", "1919-01-08"},
	{"West Virginia", "1919-01-09"},
	{"California", "1919-01-13"},
	{"Tennessee", "1919-01-13"},
	{"Washington", "1919-01-13"},
	{"Arkansas", "1919-01-14"},
	{"Kansas", "1919-01-14"},
	{"Illinois", "1919-01-14"},
	{"Indiana", "1919-01-14"},
	{"Alabama", "1919-01-15"},
	{"Colorado", "1919-01-15"},
	{"Iowa", "1919-01-15"},
	{"New Hampshire", "1919-01-15"},
	{"Oregon", "1919-01-15"},
	{"Nebraska", "1919-01-16"},
	{"North Carolina", "1919-01-16"},
	{"Utah", "1919-01-16"},
	{"Missouri", "1919-01-16"},
	{"Wyoming", "1919-01-16"},
	{"Minnesota", "1919-01-17"},
	{"Wisconsin", "1919-01-17"},
	{"New Mexico", "1919-01-20"},
	{"Nevada", "1919-01-21"},
	{"Pennsylvania", "1919-02-25"},
	{"New Jersey", "1922-03-09"},
	{"New York", "1919-01-29"},
	{"Vermont", "1919-01-29"},
}

var moralsTwentyFirst = []moralsAct{
	{"Michigan", "1933-04-10"},
	{"Wisconsin", "1933-04-25"},
	{"Rhode Island", "1933-05-08"},
	{"Wyoming", "1933-05-25"},
	{"New Jersey", "1933-06-01"},
	{"Delaware", "1933-06-24"},
	{"Indiana", "1933-06-26"},
	{"Massachusetts", "1933-06-26"},
	{"New York", "1933-06-27"},
	{"Illinois", "1933-07-10"},
	{"Iowa", "1933-07-10"},
	{"Connecticut", "1933-07-11"},
	{"New Hampshire", "1933-07-11"},
	{"California", "1933-07-24"},
	{"West Virginia", "1933-07-25"},
	{"Arkansas", "1933-08-01"},
	{"Oregon", "1933-08-07"},
	{"Alabama", "1933-08-08"},
	{"Tennessee", "1933-08-11"},
	{"Missouri", "1933-08-29"},
	{"Arizona", "1933-09-05"},
	{"Nevada", "1933-09-05"},
	{"Vermont", "1933-09-23"},
	{"Colorado", "1933-09-26"},
	{"Washington", "1933-10-03"},
	{"Minnesota", "1933-10-10"},
	{"Idaho", "1933-10-17"},
	{"Maryland", "1933-10-18"},
	{"Virginia", "1933-10-25"},
	{"New Mexico", "1933-11-02"},
	{"Florida", "1933-11-14"},
	{"Texas", "1933-11-24"},
	{"Kentucky", "1933-11-27"},
	{"Ohio", "1933-12-05"},
	{"Pennsylvania", "1933-12-05"},
	{"Utah", "1933-12-05"},
	{"Maine", "1933-12-06"},
	{"Montana", "1934-08-06"},
}

// moralsSources are the slice's sources, all read on 2 December 2026.
var moralsSources = []Source{
	{ID: "morals-crs-suffrage", Title: "Women's Suffrage: Fact Sheet (R45805, updated 22 February 2021)",
		By:  "Congressional Research Service",
		URL: "https://www.congress.gov/crs_external_products/R/PDF/R45805/R45805.7.pdf", Read: "2026-12-02"},
	{ID: "morals-nps-beyond-1920", Title: "Beyond 1920: The Legacies of Woman Suffrage",
		By:  "National Park Service",
		URL: "https://www.nps.gov/articles/beyond-1920-the-legacies-of-woman-suffrage.htm", Read: "2026-12-02"},
	{ID: "morals-nps-midwest", Title: "Woman Suffrage in the Midwest",
		By:  "National Park Service",
		URL: "https://www.nps.gov/articles/woman-suffrage-in-the-midwest.htm", Read: "2026-12-02"},
	{ID: "morals-house-manual", Title: "Constitution, Jefferson's Manual, and the Rules of the House of Representatives, 119th Congress (H. Doc. 118-187): the Constitution",
		By:  "U.S. Government Publishing Office",
		URL: "https://www.govinfo.gov/content/pkg/HMAN-119/pdf/HMAN-119-constitution.pdf", Read: "2026-12-02"},
	{ID: "morals-conan-2017", Title: "The Constitution of the United States of America: Analysis and Interpretation, Centennial Edition, Interim (S. Doc. 112-9, 2017): the amendments",
		By:  "Congressional Research Service, printed by the U.S. Government Publishing Office",
		URL: "https://www.govinfo.gov/content/pkg/GPO-CONAN-2017/pdf/GPO-CONAN-2017-7.pdf", Read: "2026-12-02"},
	{ID: "morals-nara-19th", Title: "19th Amendment to the U.S. Constitution: Women's Right to Vote (1920)",
		By:  "National Archives, its Milestone Documents",
		URL: "https://www.archives.gov/milestone-documents/19th-amendment", Read: "2026-12-02"},
	{ID: "morals-loving", Title: "U.S. Reports: Loving v. Virginia, 388 U.S. 1 (1967)",
		By:  "Library of Congress, the United States Reports",
		URL: "https://tile.loc.gov/storage-services/service/ll/usrep/usrep388/usrep388001/usrep388001.pdf", Read: "2026-12-02"},
	{ID: "morals-loving-lii", Title: "Loving v. Virginia, 388 U.S. 1 (1967)",
		By:  "Legal Information Institute, Cornell Law School, a second copy",
		URL: "https://www.law.cornell.edu/supremecourt/text/388/1", Read: "2026-12-02"},
	{ID: "morals-obergefell", Title: "United States Reports, Volume 576: Obergefell v. Hodges, 576 U.S. 644 (2015)",
		By:  "Supreme Court of the United States, its bound volume",
		URL: "https://www.supremecourt.gov/opinions/boundvolumes/576BV.pdf", Read: "2026-12-02"},
	{ID: "morals-obergefell-loc", Title: "U.S. Reports: Obergefell v. Hodges, 576 U.S. 644 (2015)",
		By:  "Library of Congress, the United States Reports, a second copy",
		URL: "https://tile.loc.gov/storage-services/service/ll/usrep/usrep576/usrep576644/usrep576644.pdf", Read: "2026-12-02"},
	{ID: "morals-rfma", Title: "Public Law 117-228, the Respect for Marriage Act, 136 Stat. 2305",
		By:  "U.S. Government Publishing Office",
		URL: "https://www.govinfo.gov/content/pkg/PLAW-117publ228/pdf/PLAW-117publ228.pdf", Read: "2026-12-02"},
	{ID: "morals-senate-362", Title: "Roll Call Vote 117th Congress - 2nd Session, Vote Number 362: H.R. 8404, as amended",
		By:  "United States Senate",
		URL: "https://www.senate.gov/legislative/LIS/roll_call_votes/vote1172/vote_117_2_00362.htm", Read: "2026-12-02"},
	{ID: "morals-house-513", Title: "Roll Call 513, 117th Congress, 2nd Session: H.R. 8404, Respect for Marriage Act",
		By:  "Office of the Clerk, U.S. House of Representatives",
		URL: "https://clerk.house.gov/Votes/2022513", Read: "2026-12-02"},
	{ID: "morals-bjs-cp2023", Title: "Capital Punishment, 2023 – Statistical Tables (NCJ 310309)",
		By:  "Bureau of Justice Statistics, U.S. Department of Justice, July 2025",
		URL: "https://bjs.ojp.gov/document/cp23st.pdf", Read: "2026-12-02"},
	{ID: "morals-usc-918", Title: "10 U.S.C. § 918, Art. 118. Murder (United States Code, 2023 edition)",
		By:  "U.S. Government Publishing Office",
		URL: "https://www.govinfo.gov/content/pkg/USCODE-2023-title10/html/USCODE-2023-title10-subtitleA-partII-chap47-subchapX-sec918.htm", Read: "2026-12-02"},
	{ID: "morals-furman", Title: "U.S. Reports: Furman v. Georgia, 408 U.S. 238 (1972)",
		By:  "Library of Congress, the United States Reports",
		URL: "https://tile.loc.gov/storage-services/service/ll/usrep/usrep408/usrep408238/usrep408238.pdf", Read: "2026-12-02"},
	{ID: "morals-gregg", Title: "U.S. Reports: Gregg v. Georgia, 428 U.S. 153 (1976)",
		By:  "Library of Congress, the United States Reports",
		URL: "https://tile.loc.gov/storage-services/service/ll/usrep/usrep428/usrep428153/usrep428153.pdf", Read: "2026-12-02"},
	{ID: "morals-gss-data", Title: "GSS 1972-2024 Cross-Sectional Cumulative Data (Release 3a, July 2026)",
		By:  "NORC at the University of Chicago, the General Social Survey, with principal funding from the National Science Foundation: its data file, from which the shares are computed",
		URL: "https://gss.norc.org/get-the-data/stata.html", Read: "2026-12-02"},
	{ID: "morals-gss-codebook-2024", Title: "2024 GSS Cross-section Codebook (Release 3a)",
		By:  "NORC at the University of Chicago",
		URL: "https://gss.norc.org/content/dam/gss/get-documentation/pdf/codebook/GSS%202024%20Codebook%20R3a.pdf", Read: "2026-12-02"},
	{ID: "morals-gss-codebook-7218", Title: "1972-2018 GSS Cross-Section Codebook, Main Body",
		By:  "NORC at the University of Chicago",
		URL: "https://gss.norc.org/content/dam/gss/get-documentation/pdf/codebook/GSS_Codebook_mainbody.pdf", Read: "2026-12-02"},
	{ID: "morals-gss-appendix-n", Title: "1972-2018 GSS Cross-Section Codebook, Appendix N: Changes in Question Wording, Response Categories, and Format",
		By:  "NORC at the University of Chicago",
		URL: "https://gss.norc.org/content/dam/gss/get-documentation/pdf/codebook/GSS_Codebook_AppendixN.pdf", Read: "2026-12-02"},
	{ID: "morals-gss-modes", Title: "Mode Sensitivity in the 2022 GSS",
		By:  "NORC at the University of Chicago",
		URL: "https://gss.norc.org/content/dam/gss/get-documentation/pdf/other/2022%20GSS%20Mode%20Sensitivity%20Note%20v1.pdf", Read: "2026-12-02"},
}
