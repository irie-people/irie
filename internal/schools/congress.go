package schools

// Congress's figures, for American Pie's Legislative branch
// (docs/proposals/american-pie.md): the states' people and House seats by
// the 2020 census, who held the seats on the House's and the Senate's own
// lists, and what became of the 118th Congress's bills. The tests hold
// them to the census table's printed totals and to each other. Members
// stay unnamed, as everyone does in the repository (AGENTS.md); the
// lists the cards link to name them.

// Party is seats by who holds them: Republicans, Democrats, independents,
// and seats vacant.
type Party struct{ R, D, I, Vacant int }

// Total is the seats it counts.
func (p Party) Total() int { return p.R + p.D + p.I + p.Vacant }

// StateSeats is a state's people and its seats in Congress.
type StateSeats struct {
	State string
	// People is its apportionment population on 1 April 2020: its
	// residents, with its federal employees overseas and their families.
	People int
	// Seats are its House seats by the 2020 census, and Change the seats
	// it gained or lost against the 2010 census's.
	Seats, Change int
	// House is who held its House seats on the Clerk's list, and Senate
	// its two senators on the Senate's.
	House, Senate Party
}

// The census table's printed totals: the 50 states' apportionment
// population, and the size of the House it divided among them.
const (
	ApportionmentPopulation = 331108434
	HouseSeats              = 435
)

// SenateSeats are two for each state.
const SenateSeats = 100

// Who held the seats, counted on the Clerk's list of 30 November 2026 and
// the Senate's of the same day: the states' rows must add up to these.
var (
	HouseHeld  = Party{R: 218, D: 214, I: 1, Vacant: 2}
	SenateHeld = Party{R: 53, D: 45, I: 2}
)

// Delegates are the House's members outside the 435 seats the states
// share, on the Clerk's list: the District of Columbia's, Puerto Rico's
// Resident Commissioner, and four territories'.
const Delegates = 6

// SeatNotes say where the seats that are neither Republican nor
// Democratic are, by the lists: holder is "independents" or "vacant".
var SeatNotes = []struct {
	Chamber, State, Holder, Note string
}{
	{"House", "California", "independents", "California's 3rd district: the Clerk lists its member as an independent who caucuses with the Republicans."},
	{"House", "Florida", "vacant", "Florida's 20th district, vacant on the Clerk's list."},
	{"House", "Texas", "vacant", "Texas's 23rd district, vacant on the Clerk's list."},
	{"Senate", "Maine", "independents", "One of Maine's two senators, an independent on the Senate's list."},
	{"Senate", "Vermont", "independents", "One of Vermont's two senators, an independent on the Senate's list."},
}

// States are the 50 states: people, seats and their change from the
// census table, House seats by party from the Clerk's list, senators by
// party from the Senate's.
var States = []StateSeats{
	{"Alabama", 5030053, 7, 0, Party{R: 5, D: 2}, Party{R: 2}},
	{"Alaska", 736081, 1, 0, Party{R: 1}, Party{R: 2}},
	{"Arizona", 7158923, 9, 0, Party{R: 6, D: 3}, Party{D: 2}},
	{"Arkansas", 3013756, 4, 0, Party{R: 4}, Party{R: 2}},
	{"California", 39576757, 52, -1, Party{R: 8, D: 43, I: 1}, Party{D: 2}},
	{"Colorado", 5782171, 8, 1, Party{R: 4, D: 4}, Party{D: 2}},
	{"Connecticut", 3608298, 5, 0, Party{D: 5}, Party{D: 2}},
	{"Delaware", 990837, 1, 0, Party{D: 1}, Party{D: 2}},
	{"Florida", 21570527, 28, 1, Party{R: 20, D: 7, Vacant: 1}, Party{R: 2}},
	{"Georgia", 10725274, 14, 0, Party{R: 9, D: 5}, Party{D: 2}},
	{"Hawaii", 1460137, 2, 0, Party{D: 2}, Party{D: 2}},
	{"Idaho", 1841377, 2, 0, Party{R: 2}, Party{R: 2}},
	{"Illinois", 12822739, 17, -1, Party{R: 3, D: 14}, Party{D: 2}},
	{"Indiana", 6790280, 9, 0, Party{R: 7, D: 2}, Party{R: 2}},
	{"Iowa", 3192406, 4, 0, Party{R: 4}, Party{R: 2}},
	{"Kansas", 2940865, 4, 0, Party{R: 3, D: 1}, Party{R: 2}},
	{"Kentucky", 4509342, 6, 0, Party{R: 5, D: 1}, Party{R: 2}},
	{"Louisiana", 4661468, 6, 0, Party{R: 4, D: 2}, Party{R: 2}},
	{"Maine", 1363582, 2, 0, Party{D: 2}, Party{R: 1, I: 1}},
	{"Maryland", 6185278, 8, 0, Party{R: 1, D: 7}, Party{D: 2}},
	{"Massachusetts", 7033469, 9, 0, Party{D: 9}, Party{D: 2}},
	{"Michigan", 10084442, 13, -1, Party{R: 7, D: 6}, Party{D: 2}},
	{"Minnesota", 5709752, 8, 0, Party{R: 4, D: 4}, Party{D: 2}},
	{"Mississippi", 2963914, 4, 0, Party{R: 3, D: 1}, Party{R: 2}},
	{"Missouri", 6160281, 8, 0, Party{R: 6, D: 2}, Party{R: 2}},
	{"Montana", 1085407, 2, 1, Party{R: 2}, Party{R: 2}},
	{"Nebraska", 1963333, 3, 0, Party{R: 3}, Party{R: 2}},
	{"Nevada", 3108462, 4, 0, Party{R: 1, D: 3}, Party{D: 2}},
	{"New Hampshire", 1379089, 2, 0, Party{D: 2}, Party{D: 2}},
	{"New Jersey", 9294493, 12, 0, Party{R: 3, D: 9}, Party{D: 2}},
	{"New Mexico", 2120220, 3, 0, Party{D: 3}, Party{D: 2}},
	{"New York", 20215751, 26, -1, Party{R: 7, D: 19}, Party{D: 2}},
	{"North Carolina", 10453948, 14, 1, Party{R: 10, D: 4}, Party{R: 2}},
	{"North Dakota", 779702, 1, 0, Party{R: 1}, Party{R: 2}},
	{"Ohio", 11808848, 15, -1, Party{R: 10, D: 5}, Party{R: 2}},
	{"Oklahoma", 3963516, 5, 0, Party{R: 5}, Party{R: 2}},
	{"Oregon", 4241500, 6, 1, Party{R: 1, D: 5}, Party{D: 2}},
	{"Pennsylvania", 13011844, 17, -1, Party{R: 10, D: 7}, Party{R: 1, D: 1}},
	{"Rhode Island", 1098163, 2, 0, Party{D: 2}, Party{D: 2}},
	{"South Carolina", 5124712, 7, 0, Party{R: 6, D: 1}, Party{R: 2}},
	{"South Dakota", 887770, 1, 0, Party{R: 1}, Party{R: 2}},
	{"Tennessee", 6916897, 9, 0, Party{R: 8, D: 1}, Party{R: 2}},
	{"Texas", 29183290, 38, 2, Party{R: 24, D: 13, Vacant: 1}, Party{R: 2}},
	{"Utah", 3275252, 4, 0, Party{R: 4}, Party{R: 2}},
	{"Vermont", 643503, 1, 0, Party{D: 1}, Party{D: 1, I: 1}},
	{"Virginia", 8654542, 11, 0, Party{R: 5, D: 6}, Party{D: 2}},
	{"Washington", 7715946, 10, 0, Party{R: 2, D: 8}, Party{D: 2}},
	{"West Virginia", 1795045, 2, -1, Party{R: 2}, Party{R: 2}},
	{"Wisconsin", 5897473, 8, 0, Party{R: 6, D: 2}, Party{R: 1, D: 1}},
	{"Wyoming", 577719, 1, 0, Party{R: 1}, Party{R: 2}},
}

// Measures118 are the 118th Congress's bills and joint resolutions, the
// measures that can become law, by the chamber each was introduced in:
// how many were introduced, and how many became public laws, as
// Congress.gov counts them.
var Measures118 = []struct {
	Chamber, Kind    string
	Introduced, Laws int
}{
	{"House", "bills", 10564, 178},
	{"House", "joint resolutions", 230, 5},
	{"Senate", "bills", 5649, 91},
	{"Senate", "joint resolutions", 122, 0},
}

// Laws118 is the 118th Congress's count of public laws, 118-1 to 118-274.
const Laws118 = 274

// congressSources are the Legislative branch's sources.
var congressSources = []Source{
	{ID: "census-apportionment-2020", Title: "Table 1. Apportionment Population and Number of Representatives by State: 2020 Census",
		By:  "U.S. Census Bureau",
		URL: "https://www2.census.gov/programs-surveys/decennial/2020/data/apportionment/apportionment-2020-table01.xlsx", Read: "2026-12-02"},
	{ID: "clerk-members", Title: "Member data, One Hundred Nineteenth Congress, second session",
		By:  "Office of the Clerk, U.S. House of Representatives, its list of 30 November 2026",
		URL: "https://clerk.house.gov/xml/lists/MemberData.xml", Read: "2026-12-02"},
	{ID: "senate-members", Title: "Senators of the 119th Congress",
		By:  "United States Senate, its list of 30 November 2026",
		URL: "https://www.senate.gov/general/contact_information/senators_cfm.xml", Read: "2026-12-02"},
	{ID: "congress-gov-118", Title: "Public laws and legislation of the 118th Congress, 2023 and 2024",
		By:  "Congress.gov, Library of Congress, read through its API",
		URL: "https://www.congress.gov/public-laws/118th-congress", Read: "2026-12-02"},
}
