package schools

import (
	"fmt"
	"strings"
)

// Race's pies (docs/proposals/american-pie.md): the 2020 census's count
// of the people of the 50 states and the District of Columbia by race and
// by Hispanic origin, the Census Bureau's latest estimates by race, what
// each census from 1790 to 2020 asked about race, and the federal
// standard for the categories. Every figure and every quotation is the
// Census Bureau's or OMB's, read at the source on 2026-12-02, in the
// source's own categories and words; the tests hold the counts to the
// tables' printed totals.

func init() {
	built["Race"] = race
	pieSources = append(pieSources, raceSources...)
}

// RaceCount is a count of people under its table's own label.
type RaceCount struct {
	Label  string
	People int
}

// The 2020 census's counts for the United States, the 50 states and the
// District of Columbia, as the redistricting data's Tables P1 and P2
// print them.
const (
	RaceTotal2020       = 331449281
	RaceOneRace2020     = 297600338
	RaceTwoOrMore2020   = 33848943
	RaceTwoRaces2020    = 31890339
	RaceHispanic2020    = 62080044
	RaceNotHispanic2020 = 269369237
	// RaceNotHispanicOneRace2020 and RaceNotHispanicTwoOrMore2020 are
	// Table P2's people not of Hispanic or Latino origin, of one race and
	// of two or more.
	RaceNotHispanicOneRace2020   = 255820254
	RaceNotHispanicTwoOrMore2020 = 13548983
)

// Race2020 is Table P1's population of one race, by race.
var Race2020 = []RaceCount{
	{"White alone", 204277273},
	{"Black or African American alone", 41104200},
	{"American Indian and Alaska Native alone", 3727135},
	{"Asian alone", 19886049},
	{"Native Hawaiian and Other Pacific Islander alone", 689966},
	{"Some Other Race alone", 27915715},
}

// RaceByCount2020 is Table P1's population of two or more races, by how
// many races.
var RaceByCount2020 = []RaceCount{
	{"Two races", 31890339},
	{"Three races", 1737832},
	{"Four races", 196582},
	{"Five races", 21685},
	{"Six races", 2505},
}

// RacePairs2020 is Table P1's population of two races, by the two.
var RacePairs2020 = []RaceCount{
	{"White; Black or African American", 3070341},
	{"White; American Indian and Alaska Native", 3968096},
	{"White; Asian", 2691465},
	{"White; Native Hawaiian and Other Pacific Islander", 222433},
	{"White; Some Other Race", 19315952},
	{"Black or African American; American Indian and Alaska Native", 392853},
	{"Black or African American; Asian", 243711},
	{"Black or African American; Native Hawaiian and Other Pacific Islander", 45622},
	{"Black or African American; Some Other Race", 1036954},
	{"American Indian and Alaska Native; Asian", 51011},
	{"American Indian and Alaska Native; Native Hawaiian and Other Pacific Islander", 11811},
	{"American Indian and Alaska Native; Some Other Race", 381361},
	{"Asian; Native Hawaiian and Other Pacific Islander", 219347},
	{"Asian; Some Other Race", 187918},
	{"Native Hawaiian and Other Pacific Islander; Some Other Race", 51464},
}

// RaceNotHispanic2020 is Table P2's people not of Hispanic or Latino
// origin, of one race, by race.
var RaceNotHispanicByRace2020 = []RaceCount{
	{"White alone", 191697647},
	{"Black or African American alone", 39940338},
	{"American Indian and Alaska Native alone", 2251699},
	{"Asian alone", 19618719},
	{"Native Hawaiian and Other Pacific Islander alone", 622018},
	{"Some Other Race alone", 1689833},
}

// The Census Bureau's Vintage 2025 estimates for 1 July 2025, released in
// June 2026 (table NC-EST2025-SR11H): its total, and its people of
// Hispanic origin and not.
const (
	RaceTotal2025       = 341784857
	RaceHispanic2025    = 70145126
	RaceNotHispanic2025 = 271639731
)

// Race2025 is the estimates' people of one race, by race, then of two or
// more races; RaceHispanic2025ByRace and RaceNotHispanic2025ByRace the
// same, of Hispanic origin and not. The estimates have no "Some Other
// Race": they modify those answers into the other races.
var (
	Race2025 = []RaceCount{
		{"White alone", 247263993},
		{"Black or African American alone", 46248715},
		{"American Indian and Alaska Native alone", 7046392},
		{"Asian alone", 23672644},
		{"Native Hawaiian and Other Pacific Islander alone", 954112},
		{"Two or more races", 16599001},
	}
	RaceHispanic2025ByRace = []RaceCount{
		{"White alone", 55497297},
		{"Black or African American alone", 4343178},
		{"American Indian and Alaska Native alone", 4691405},
		{"Asian alone", 956343},
		{"Native Hawaiian and Other Pacific Islander alone", 252825},
		{"Two or more races", 4404078},
	}
	RaceNotHispanic2025ByRace = []RaceCount{
		{"White alone", 191766696},
		{"Black or African American alone", 41905537},
		{"American Indian and Alaska Native alone", 2354987},
		{"Asian alone", 22716301},
		{"Native Hawaiian and Other Pacific Islander alone", 701287},
		{"Two or more races", 12194923},
	}
)

// RaceEra is a span of censuses that recorded race in one way: its name,
// what the Census Bureau says of it, and each census's own words, from
// the Bureau's index of questions for each year unless the line says
// otherwise.
type RaceEra struct {
	ID, Name, About, Source, Where string
	// Censuses are its censuses, each a line that begins with its year.
	Censuses []string
}

// RaceEras are the 24 censuses from 1790 to 2020, by how race was
// recorded.
var RaceEras = []RaceEra{
	{ID: "1790-1840", Name: "1790–1840: households counted",
		About:  "The first six censuses listed each household by the name of its head and counted its members in columns: free white males and females, \"all other free persons\", and slaves, and from 1820 \"Free Colored Persons\". \"The racial categorization in the first decennial census of 1790 was a reflection of Article 1, Sect. 2, of the newly ratified U.S. Constitution. Data on race were recorded via enumerator observation and for many more censuses.\" In 1820, \"a new racial category for 'Free Colored Persons' was introduced\" (the Census Bureau, Measuring Race and Ethnicity Across the Decades).",
		Source: "race-questionnaires", Where: "the index of questions for 1790 to 1840",
		Censuses: []string{
			"1790: \"Number of free white males age 16 years and upwards, including head of family\", \"Number of free white males under 16 years old\", \"Number of free white females, including head of family\", \"Number of all other free persons\", \"Number of slaves\".",
			"1800: free white males and free white females, each in five ages; \"Number of all other free persons, except Indians, not taxed\"; \"Number of slaves\".",
			"1810: free white males and free white females, each in five ages; \"Number of all other free persons, except Indians, not taxed\"; \"Number of slaves\".",
			"1820: free white males and free white females by age; \"Slaves\" and \"Free Coloured Persons\", males and females, each in four ages; \"Number of all other persons, except Indians not taxed\".",
			"1830: \"Free White Persons\", \"Slaves\" and \"Free Colored Persons\", males and females, by age.",
			"1840: \"Free White Persons, including Heads of Families\", \"Free Colored Persons\" and \"Slaves\", males and females, by age.",
		}},
	{ID: "1850-1950", Name: "1850–1950: the census taker's entry",
		About:  "From 1850 the census listed every free person by name, and the census taker entered each one's color or race: \"The determination of race was based on the enumerator's impressions\" (the Census Bureau, of 1920). In 1850 and 1860 a second schedule, \"Slave Inhabitants\", listed slaves under the names of their owners; in 1870 \"The 'slave schedule' was canceled due to the passage of the 13th Amendment to the U.S. Constitution.\" Each line gives its census's column and the entries it allowed.",
		Source: "race-questionnaires", Where: "the index of questions for 1850 to 1940, and the 1950 population schedule",
		Censuses: []string{
			"1850: free inhabitants, \"Color. (White, black, or mulatto)\"; slave inhabitants, \"Name of slave owners.\", \"Number of slaves.\", \"Age.\", \"Sex.\", \"Color.\", \"Fugitive from the state.\", \"Number manumitted.\"",
			"1860: free inhabitants, \"Color (white, black, or mulatto)\"; slave inhabitants, \"Name of slave owners\", \"Number of slaves\", \"Age\", \"Sex\", \"Color\", \"Fugitives from the state\", \"Number manumitted\", \"Number of slave houses\".",
			"1870: \"Color - White (W), Black (B), Mulatto (M), Chinese (C), Indian (I).\"",
			"1880: \"Color—White, W.; Black, B.; Mulatto, Mu.; Chinese, C.; Indian, I.\"",
			"1890: Race. \"Enumerators were instructed to write 'White,' 'Black,' 'Mulatto,' 'Quadroon,' 'Octoroon,' 'Chinese,' 'Japanese,' or 'Indian.'\"",
			"1900: Color or Race. \"Enumerators were to mark 'W' for White, 'B' for Black, 'Ch' for Chinese, 'Jp' for Japanese, or 'In' for American Indian.\"",
			"1910: Color or Race. \"Enumerators were to enter 'W' for White, 'B' for Black, 'Mu' for mulatto, 'Ch' for Chinese, 'Jp' for Japanese, 'In' for American Indian, or 'Ot' for other races.\"",
			"1920: Color or race, with the entries of 1910.",
			"1930: Color or Race. \"Enumerators were to enter 'W' for white, 'Neg' for black, 'Mex' for Mexican, 'In' for American Indian, 'Ch' for Chinese, 'Jp' for Japanese, 'Fil' for Filipino, 'Hin' for Hindu, and 'Kor' for Korean. All other races were to be written out in full.\"",
			"1940: Color or race. \"With regard to race, the only change from 1930 was that Mexicans were to be listed as White unless they were definitely Indian or some race other than White.\" (Measuring America, 2002)",
			"1950: Race, the schedule's column: \"White (W)\", \"Negro (Neg)\", \"American Indian (Ind)\", \"Japanese (Jap)\", \"Chinese (Chi)\", \"Filipino (Fil)\", \"Other race—spell out\".",
		}},
	{ID: "1960-1990", Name: "1960–1990: self-response, one race",
		About:  "\"In the 1960 Census, self-response replaced enumerator reporting for most Americans\" (the Census Bureau, Measuring Race and Ethnicity Across the Decades), with one race for each person. \"For the first time, a separate question on Hispanic origin or descent was asked, but only of a 5 percent sample of the population\" in 1970; from 1980 it was asked of everyone, on the short form.",
		Source: "race-questionnaires", Where: "the index of questions for 1960 to 1990, and the 1980 and 1990 questionnaires",
		Censuses: []string{
			"1960: Race or color. In the words of Measuring Race and Ethnicity Across the Decades, \"1960 marked the first US decennial census that incorporated Alaska Native and Pacific Islander race categories\", and \"A specific category titled 'Other' was not used in the race question for the 1960 Census; rather, the list of racial categories for respondents to choose from ended with 'etc.?'\"",
			"1970: Color or race. In the words of Measuring Race and Ethnicity Across the Decades, \"The 'Negro' category now included the term 'Black'\", \"the 'American Indian' category was changed to 'Indian (Amer.)'\", and a 5 percent sample was asked \"Is this person's origin or descent\", answered \"Mexican,\" \"Puerto Rican,\" \"Cuban,\" \"Central or South American,\" \"Other Spanish,\" or \"No, none of these.\"",
			"1980: \"Is this person —\" (question 4, \"Fill one circle.\") White, Black or Negro, Japanese, Chinese, Filipino, Korean, Vietnamese, Indian (Amer.), Asian Indian, Hawaiian, Guamanian, Samoan, Eskimo, Aleut, Other — Specify; and question 7, \"Is this person of Spanish/Hispanic origin or descent?\"",
			"1990: \"Race. Fill ONE circle for the race that the person considers himself/herself to be.\" White, Black or Negro, Indian (Amer.), Eskimo, Aleut; Asian or Pacific Islander (API): Chinese, Filipino, Hawaiian, Korean, Vietnamese, Japanese, Asian Indian, Samoan, Guamanian, Other API; Other race.",
		}},
	{ID: "2000-2020", Name: "2000–2020: one or more races",
		About:  "\"In previous censuses, responses to the race question were limited to a single category; in 2000, for the first time, respondents could check as many boxes as necessary to identify their race.\" The 2020 form asks Hispanic origin first: \"NOTE: Please answer BOTH Question 8 about Hispanic origin and Question 9 about race. For this census, Hispanic origins are not races.\"",
		Source: "race-questionnaires", Where: "the pages for 2000 to 2020, and their questionnaires",
		Censuses: []string{
			"2000: \"What is this person's race? Mark ✗ one or more races to indicate what this person considers himself/herself to be.\" White; Black, African Am., or Negro; American Indian or Alaska Native; Asian Indian; Chinese; Filipino; Japanese; Korean; Vietnamese; Other Asian; Native Hawaiian; Guamanian or Chamorro; Samoan; Other Pacific Islander; Some other race.",
			"2010: \"What is Person 1's race? Mark ✗ one or more boxes.\" The fifteen boxes of 2000.",
			"2020: \"What is Person 1's race? Mark one or more boxes AND print origins.\" White, \"Print, for example, German, Irish, English, Italian, Lebanese, Egyptian, etc.\"; Black or African American, \"Print, for example, African American, Jamaican, Haitian, Nigerian, Ethiopian, Somali, etc.\"; American Indian or Alaska Native; Chinese; Filipino; Asian Indian; Vietnamese; Korean; Japanese; Other Asian; Native Hawaiian; Samoan; Chamorro; Other Pacific Islander; Some other race.",
		}},
}

// RaceCategory is one of the federal standard's minimum categories, with
// its definition in the standard's words, and whether it is new in 2024.
type RaceCategory struct {
	Name, Definition string
	New              bool
}

// RaceStandard2024 are the seven minimum categories of OMB's Statistical
// Policy Directive No. 15 as revised on 28 March 2024, in its order.
var RaceStandard2024 = []RaceCategory{
	{"American Indian or Alaska Native", "Individuals with origins in any of the original peoples of North, Central, and South America, including, for example, Navajo Nation, Blackfeet Tribe of the Blackfeet Indian Reservation of Montana, Native Village of Barrow Inupiat Traditional Government, Nome Eskimo Community, Aztec, and Maya.", false},
	{"Asian", "Individuals with origins in any of the original peoples of Central or East Asia, Southeast Asia, or South Asia, including, for example, Chinese, Asian Indian, Filipino, Vietnamese, Korean, and Japanese.", false},
	{"Black or African American", "Individuals with origins in any of the Black racial groups of Africa, including, for example, African American, Jamaican, Haitian, Nigerian, Ethiopian, and Somali.", false},
	{"Hispanic or Latino", "Includes individuals of Mexican, Puerto Rican, Salvadoran, Cuban, Dominican, Guatemalan, and other Central or South American or Spanish culture or origin.", false},
	{"Middle Eastern or North African", "Individuals with origins in any of the original peoples of the Middle East or North Africa, including, for example, Lebanese, Iranian, Egyptian, Syrian, Iraqi, and Israeli.", true},
	{"Native Hawaiian or Pacific Islander", "Individuals with origins in any of the original peoples of Hawaii, Guam, Samoa, or other Pacific Islands, including, for example, Native Hawaiian, Samoan, Chamorro, Tongan, Fijian, and Marshallese.", false},
	{"White", "Individuals with origins in any of the original peoples of Europe, including, for example, English, German, Irish, Italian, Polish, and Scottish.", false},
}

// raceSources are Race's sources.
var raceSources = []Source{
	{ID: "race-census-p1", Title: "2020 Census Redistricting Data (Public Law 94-171), Table P1: Race, United States",
		By:  "U.S. Census Bureau, read through data.census.gov",
		URL: "https://data.census.gov/table/DECENNIALPL2020.P1?g=010XX00US", Read: "2026-12-02"},
	{ID: "race-census-p2", Title: "2020 Census Redistricting Data (Public Law 94-171), Table P2: Hispanic or Latino, and Not Hispanic or Latino by Race, United States",
		By:  "U.S. Census Bureau, read through data.census.gov",
		URL: "https://data.census.gov/table/DECENNIALPL2020.P2?g=010XX00US", Read: "2026-12-02"},
	{ID: "race-estimates-2025", Title: "Annual Estimates of the Resident Population by Sex, Race, and Hispanic Origin for the United States: April 1, 2020 to July 1, 2025 (NC-EST2025-SR11H)",
		By:  "U.S. Census Bureau, Population Division, released June 2026",
		URL: "https://www2.census.gov/programs-surveys/popest/tables/2020-2025/national/asrh/nc-est2025-sr11h.xlsx", Read: "2026-12-02"},
	{ID: "race-questionnaires", Title: "Decennial Census of Population and Housing Questionnaires & Instructions, 1790 to 2020: each census's page, with its index of questions and its questionnaires",
		By:  "U.S. Census Bureau",
		URL: "https://www.census.gov/programs-surveys/decennial-census/technical-documentation/questionnaires.html", Read: "2026-12-02"},
	{ID: "race-mread", Title: "Measuring Race and Ethnicity Across the Decades: 1790–2010",
		By:  "U.S. Census Bureau, Population Division (2015)",
		URL: "https://www.census.gov/data-tools/demo/race/MREAD_1790_2010.html", Read: "2026-12-02"},
	{ID: "race-measuring-america", Title: "Measuring America: The Decennial Censuses From 1790 to 2000",
		By:  "U.S. Census Bureau, September 2002",
		URL: "https://www2.census.gov/library/publications/2002/dec/pol_02-ma.pdf", Read: "2026-12-02"},
	{ID: "race-spd15-2024", Title: "Revisions to OMB's Statistical Policy Directive No. 15: Standards for Maintaining, Collecting, and Presenting Federal Data on Race and Ethnicity, 89 FR 22182",
		By:  "Office of Management and Budget, Federal Register, 29 March 2024",
		URL: "https://www.govinfo.gov/content/pkg/FR-2024-03-29/pdf/2024-06469.pdf", Read: "2026-12-02"},
	{ID: "race-proposed-rule-2026", Title: "Decennial Census of the Population of Americans; Proposed Residence Criteria and Proposed Regulations for Demographic Questions, 91 FR 57524 (its comment period extended to 2 November 2026, 91 FR 63207)",
		By:  "U.S. Census Bureau, Federal Register, 10 September 2026",
		URL: "https://www.govinfo.gov/content/pkg/FR-2026-09-10/pdf/2026-18481.pdf", Read: "2026-12-02"},
}

// The proposed rule of 10 September 2026, in its own words: proposed 15
// CFR 70.2(a) and 70.4.
const (
	RaceProposedRule = "No question about race, ethnicity, or sexual orientation shall appear on the short form decennial census questionnaire or any questionnaire used for the enumeration of the population."
	RaceProposedACS  = "Nothing in this part shall be construed to restrict the Census Bureau's ability to ask demographic questions on the American Community Survey or any other surveys that are not used for the enumeration of the population, or to receive demographic data from other sources."
)

func race() *Node {
	n := &Node{ID: "race", Name: "Race", Unit: "subjects",
		Figure: "2020 census: " + num(RaceTotal2020) + " people, by race",
		Title:  "Race: how the census counts it",
		About:  "How the United States counts its people by race: the 2020 census's count of the " + num(RaceTotal2020) + " people of the 50 states and the District of Columbia, by race and by Hispanic origin; the Census Bureau's estimates for 1 July 2025; what each of the 24 censuses from 1790 to 2020 asked; and the federal standard for the categories, revised in 2024. Each count is in its source's own categories and words. Of its categories the standard says: \"The categories in these standards are understood to be sociopolitical constructs and are not an attempt to define race and ethnicity biologically or genetically.\"",
		Source: "race-spd15-2024", Where: "the standards' opening paragraph, 89 FR 22191",
	}
	n.Parts = []*Node{race2020(n.ID), race2025(n.ID), raceQuestion(n.ID), raceStandard(n.ID)}
	for _, p := range n.Parts {
		p.Value = 1
	}
	return n
}

// raceParts makes a pie's slices from counts, the largest first.
func raceParts(parent, source, where string, counts []RaceCount) []*Node {
	var out []*Node
	for _, c := range counts {
		out = append(out, &Node{ID: parent + "/" + slug(c.Label), Name: c.Label, Value: float64(c.People),
			Figure: num(c.People) + " people", Source: source, Where: where})
	}
	sortParts(out)
	return out
}

// raceSum is the people counts count.
func raceSum(counts []RaceCount) int {
	n := 0
	for _, c := range counts {
		n += c.People
	}
	return n
}

// race2020 is Table P1's people by race, its two or more races by how
// many and its two races by the pair, with Table P2's Hispanic origin as
// another way to count them.
func race2020(parent string) *Node {
	id := parent + "/census-2020"
	n := &Node{ID: id, Name: "The 2020 census", Unit: "people",
		Figure: num(RaceTotal2020) + " people",
		Title:  "The 2020 census's " + num(RaceTotal2020) + " people, by race",
		About: fmt.Sprintf("The census of 1 April 2020 counted %s people in the 50 states and the District of Columbia. Its race question: \"What is Person 1's race? Mark one or more boxes AND print origins.\" Table P1 counts each person once, by the one race marked or as two or more races: %s people of one race, %s, and %s of two or more, %s. Its six races are OMB's five and \"Some Other Race\", which, in the Census Bureau's words, \"was not included in either the 1977 OMB Directive 15 or the 1997 OMB revised race and ethnic standards\"; but \"the 2005 Omnibus Appropriations Bill stated\" that \"none of the funds provided in this or any other Act for any fiscal year may be used for the collection of Census data on race identification that does not include 'some other race' as a category.\"",
			num(RaceTotal2020), num(RaceOneRace2020), pct(RaceOneRace2020, RaceTotal2020), num(RaceTwoOrMore2020), pct(RaceTwoOrMore2020, RaceTotal2020)),
		Source: "race-census-p1", Where: "Table P1, the United States", More: []string{"race-questionnaires", "race-mread"},
	}
	n.Parts = raceParts(id, "race-census-p1", "Table P1", Race2020)
	more := &Node{ID: id + "/two-or-more-races", Name: "Two or more races", Value: RaceTwoOrMore2020, Unit: "people",
		Figure: num(RaceTwoOrMore2020) + " people",
		Title:  "The " + num(RaceTwoOrMore2020) + " people of two or more races, by how many",
		About:  fmt.Sprintf("Table P1's population of two or more races, by how many races each person marked: %s marked two.", num(RaceTwoRaces2020)),
		Source: "race-census-p1", Where: "Table P1, population of two or more races"}
	more.Parts = raceParts(more.ID, "race-census-p1", "Table P1, population of two or more races", RaceByCount2020)
	for _, p := range more.Parts {
		if p.Name == "Two races" {
			p.Unit = "people"
			p.Title = "The " + num(RaceTwoRaces2020) + " people of two races, by the two"
			p.About = "Table P1's population of two races, by the two races marked, each pair under the table's own label."
			p.Parts = raceParts(p.ID, "race-census-p1", "Table P1, population of two races", RacePairs2020)
		}
	}
	n.Parts = append(n.Parts, more)
	sortParts(n.Parts)
	n.Also = []*Node{race2020Hispanic(id)}
	return n
}

// race2020Hispanic is Table P2: the people of Hispanic or Latino origin,
// of any race, and those not, by race.
func race2020Hispanic(parent string) *Node {
	id := parent + "/by-hispanic-origin"
	n := &Node{ID: id, Name: "By Hispanic origin", Value: RaceTotal2020, Unit: "people",
		Figure: num(RaceHispanic2020) + " Hispanic or Latino, " + num(RaceNotHispanic2020) + " not",
		Whole:  num(RaceTotal2020) + " people",
		Title:  "The 2020 census's " + num(RaceTotal2020) + " people, by Hispanic or Latino origin",
		About: fmt.Sprintf("The census asks Hispanic origin in a question of its own, before race: \"NOTE: Please answer BOTH Question 8 about Hispanic origin and Question 9 about race. For this census, Hispanic origins are not races.\" Table P2 counts %s people of Hispanic or Latino origin, %s, who may be of any race, and %s who are not, by race.",
			num(RaceHispanic2020), pct(RaceHispanic2020, RaceTotal2020), num(RaceNotHispanic2020)),
		Source: "race-census-p2", Where: "Table P2, the United States", More: []string{"race-questionnaires"}}
	not := &Node{ID: id + "/not-hispanic-or-latino", Name: "Not Hispanic or Latino", Value: RaceNotHispanic2020, Unit: "people",
		Figure: num(RaceNotHispanic2020) + " people",
		Title:  "The " + num(RaceNotHispanic2020) + " people not of Hispanic or Latino origin, by race",
		About:  fmt.Sprintf("Table P2's people not of Hispanic or Latino origin: %s of one race, by race, and %s of two or more races.", num(RaceNotHispanicOneRace2020), num(RaceNotHispanicTwoOrMore2020)),
		Source: "race-census-p2", Where: "Table P2, Not Hispanic or Latino"}
	not.Parts = raceParts(not.ID, "race-census-p2", "Table P2, Not Hispanic or Latino", append(append([]RaceCount{}, RaceNotHispanicByRace2020...), RaceCount{"Two or more races", RaceNotHispanicTwoOrMore2020}))
	n.Parts = []*Node{not, {ID: id + "/hispanic-or-latino", Name: "Hispanic or Latino", Value: RaceHispanic2020,
		Figure: num(RaceHispanic2020) + " people",
		About:  "People of Hispanic or Latino origin, of any race. Table P2 does not divide them by race.",
		Source: "race-census-p2", Where: "Table P2, Hispanic or Latino"}}
	return n
}

// race2025 is the Census Bureau's Vintage 2025 estimates for 1 July 2025,
// by race, with Hispanic origin as another way to count them.
func race2025(parent string) *Node {
	id := parent + "/estimates-2025"
	n := &Node{ID: id, Name: "The estimates for 2025", Unit: "people",
		Figure: num(RaceTotal2025) + " people on 1 July 2025",
		Title:  "The Census Bureau's estimate of the " + num(RaceTotal2025) + " people on 1 July 2025, by race",
		About:  "The Census Bureau's population estimates carry the 2020 census forward each year: they \"add births to, subtract deaths from, and add net migration to the April 1, 2020 estimates base.\" Its Vintage 2025 estimates, released in June 2026, are the latest by race. \"Race data in the Vintage 2025 estimates are based on the 1997 Office of Management and Budget Standards for Maintaining, Collecting, and Presenting Federal Data on Race and Ethnicity.\" They count people of one race, in its five, and of two or more races, with no \"Some Other Race\": \"Responses of \"Some Other Race\" from the decennial census are modified to be consistent with the race categories that appear in our input data. This contributes to differences between the population for specific race categories shown and those published from the 2020 Census.\"",
		Source: "race-estimates-2025", Where: "the column for July 1, 2025, and the table's notes"}
	n.Parts = raceParts(id, "race-estimates-2025", "the rows One Race and Two or More Races, July 1, 2025", Race2025)
	his := &Node{ID: id + "/by-hispanic-origin", Name: "By Hispanic origin", Value: RaceTotal2025, Unit: "people",
		Figure: num(RaceHispanic2025) + " Hispanic, " + num(RaceNotHispanic2025) + " not",
		Whole:  num(RaceTotal2025) + " people",
		Title:  "The estimate for 1 July 2025, by Hispanic origin",
		About:  fmt.Sprintf("The same estimates by Hispanic origin: %s people of Hispanic origin, %s, and %s not, each by race.", num(RaceHispanic2025), pct(RaceHispanic2025, RaceTotal2025), num(RaceNotHispanic2025)),
		Source: "race-estimates-2025", Where: "the rows HISPANIC and NOT HISPANIC, July 1, 2025"}
	for _, g := range []struct {
		slug, name string
		total      int
		by         []RaceCount
	}{
		{"not-hispanic", "Not Hispanic", RaceNotHispanic2025, RaceNotHispanic2025ByRace},
		{"hispanic", "Hispanic", RaceHispanic2025, RaceHispanic2025ByRace},
	} {
		gn := &Node{ID: his.ID + "/" + g.slug, Name: g.name, Value: float64(g.total), Unit: "people",
			Figure: num(g.total) + " people",
			Title:  "The estimate's " + num(g.total) + " people, " + strings.ToLower(g.name) + ", by race",
			Source: "race-estimates-2025", Where: "the row " + strings.ToUpper(g.name) + ", July 1, 2025"}
		gn.Parts = raceParts(gn.ID, "race-estimates-2025", gn.Where, g.by)
		his.Parts = append(his.Parts, gn)
	}
	n.Also = []*Node{his}
	return n
}

// raceQuestion is the 24 censuses by how race was recorded, each span
// listing its censuses' own words.
func raceQuestion(parent string) *Node {
	id := parent + "/the-question"
	n := &Node{ID: id, Name: "The question, 1790–2020", Unit: "censuses",
		Title:  "What the census asked about race, 1790–2020",
		About:  "Every census has recorded race in some form: of the 2010 form's race question the Census Bureau writes, \"Asked since 1790.\" Who recorded it changed: until 1950 the census taker did; from 1960 most households answered for themselves, one race each; from 2000 a person could mark more than one. Each slice lists its censuses in their own words, from the Census Bureau's index of questions for each year.",
		Note:   "Proposed for the next census: on 10 September 2026 the Census Bureau proposed a rule that \"" + RaceProposedRule + "\" It adds: \"" + RaceProposedACS + "\" Comments closed on 2 November 2026; no final rule had been published by 2 December 2026.",
		Source: "race-questionnaires", More: []string{"race-mread", "race-measuring-america", "race-proposed-rule-2026"}}
	count := 0
	for _, e := range RaceEras {
		count += len(e.Censuses)
		n.Parts = append(n.Parts, &Node{ID: id + "/" + e.ID, Name: e.Name, Value: float64(len(e.Censuses)),
			Figure: fmt.Sprintf("%d censuses", len(e.Censuses)), About: e.About, List: e.Censuses,
			Source: e.Source, Where: e.Where, More: []string{"race-mread"}})
	}
	n.Figure = fmt.Sprintf("%d censuses", count)
	return n
}

// raceStandard is the federal standard's seven minimum categories: the
// six it kept from 1997 and the one it added.
func raceStandard(parent string) *Node {
	id := parent + "/the-standard"
	n := &Node{ID: id, Name: "The federal standard", Unit: "categories",
		Figure: fmt.Sprintf("%d minimum categories, 2024", len(RaceStandard2024)),
		Title:  "The federal standard's minimum categories for race and ethnicity, 2024",
		About:  "The Office of Management and Budget sets the categories federal agencies use, in its Statistical Policy Directive No. 15. Its revision, effective 28 March 2024 and published the next day, \"replaces and supersedes OMB's 1997 Revisions to the Standards for the Classification of Federal Data on Race and Ethnicity\". SPD 15 is revised to \"collect data using a single combined race and ethnicity question, allowing multiple responses; add Middle Eastern or North African (MENA) as a minimum reporting category, separate and distinct from the White category\", and agencies are to bring their collections and publications into compliance \"by March 28, 2029\". Before it, in the Census Bureau's words, \"The 1977 OMB race and ethnic standards maintain that ethnicity ('Hispanic' or 'not Hispanic') is a separate and distinct concept from race\", and under the 1997 standards \"There were two separate questions on race and ethnicity when collecting data via self-identification.\"",
		Source: "race-spd15-2024", Where: "the Notice's summary and the standards, 89 FR 22182 and 22191–22196", More: []string{"race-mread"}}
	kept := &Node{ID: id + "/in-the-1997-standard", Name: "In the 1997 standard too", Unit: "categories",
		Title:  "The six minimum categories the 1997 standard had too",
		About:  "Six of the seven were minimum categories in 1997 as well, under the same or like names. Of the 1997 standards the Census Bureau writes: \"The final race categories were 'white,' 'black or African American,' 'American Indian or Alaska Native,' 'Asian,' and 'Native Hawaiian or Other Pacific Islander.'\" and \"The final ethnicity categories were 'Hispanic or Latino,' and 'Not Hispanic or Latino.'\" Each slice gives its 2024 definition.",
		Source: "race-spd15-2024", Where: "Section 1, Categories and Definitions, 89 FR 22191–22192", More: []string{"race-mread"}}
	for _, c := range RaceStandard2024 {
		cn := &Node{ID: kept.ID + "/" + slug(c.Name), Name: c.Name, Value: 1, Figure: "1 minimum category",
			About: c.Name + ": \"" + c.Definition + "\"", Source: "race-spd15-2024", Where: "Section 1, Categories and Definitions, 89 FR 22191–22192"}
		if c.New {
			cn.ID, cn.Name = id+"/new-in-2024", "New in 2024: "+c.Name
			cn.About = "\"OMB's revisions to SPD 15 add only one new minimum category, Middle Eastern or North African\": \"" + c.Definition + "\""
			n.Parts = append(n.Parts, cn)
			continue
		}
		kept.Parts = append(kept.Parts, cn)
	}
	kept.Value, kept.Figure = float64(len(kept.Parts)), fmt.Sprintf("%d minimum categories", len(kept.Parts))
	n.Parts = append([]*Node{kept}, n.Parts...)
	return n
}
