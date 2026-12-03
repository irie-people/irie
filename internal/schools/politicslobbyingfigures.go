package schools

// Lobbying's figures (politicslobbying.go), written by the script that
// summed the quarterly reports (LD-2) of 2023 and 2024 that LDA.gov's API
// listed on 2 December 2026, by the rules politicsLobbying's card states.
// Dollars are as filed, to the cent. The table of every filing it read,
// with what became of each, and the script are kept outside the
// repository; anyone can sum the reports again from LDA.gov by the same
// rules.

// politicsLobbyingQuarters are each quarter's sums.
var politicsLobbyingQuarters = []politicsLobbyingQuarter{
	{"2023-1", 783880923.20, 529636473.31, 148541027.00, 145726763.00, 2411, 14517, 3267},
	{"2023-2", 711250333.31, 545468504.61, 151323017.00, 148056476.00, 2428, 14733, 3331},
	{"2023-3", 682599554.00, 542347228.86, 153188782.81, 150612432.61, 2431, 14752, 3364},
	{"2023-4", 752691903.60, 548796863.00, 155118785.00, 152360946.00, 2442, 14759, 3386},
	{"2024-1", 827137859.28, 555765022.91, 153595010.00, 151180522.00, 2484, 15113, 3355},
	{"2024-2", 737326803.69, 565113964.91, 156456835.00, 154004450.00, 2476, 15185, 3384},
	{"2024-3", 722550660.98, 564091259.62, 157356375.00, 154919914.00, 2466, 15150, 3374},
	{"2024-4", 755620416.51, 570260465.49, 159650985.00, 156042320.74, 2468, 15172, 3425},
}

// The sums of the eight quarters, in dollars, and the counts.
const (
	politicsLobbyingExpenses           = 5973058454.57 // line 13: the organizations' expenses
	politicsLobbyingIncome             = 4421479782.71 // line 12: the firms' income
	politicsLobbyingMatched            = 1235230816.81 // of the firms' income, from clients matched by name to their own expenses
	politicsLobbyingOverlap            = 1212903824.35 // of it, no more for each client than its own expenses: the overlap's floor
	politicsLobbyingMethodA            = 4198449445.53 // of the expenses, by the LDA's definitions
	politicsLobbyingMethodB            = 123146973.48  // by the tax code's, section 6033(b)(8)
	politicsLobbyingMethodC            = 1651462035.56 // by the tax code's, section 162(e)
	politicsLobbyingOtherOrganizations = 5540308454.57 // the expenses of all but the five that reported the most
	politicsLobbyingOtherFirms         = 3906215282.71 // the income of all but the five that reported the most
	politicsLobbyingBehalf             = 76326418.00   // income from clients named "on behalf of" another
	politicsLobbyingBehalfReports      = 3268
	politicsLobbyingFilings            = 182931 // the filings the API listed
	politicsLobbyingReplaced           = 7327   // versions a later version replaced
	politicsLobbyingReports            = 175604 // reports, each by its latest version
	politicsLobbyingNoAmount           = 36617  // reports that gave no amount
	politicsLobbyingExpenseReports     = 19606
	politicsLobbyingIncomeReports      = 119381
	politicsLobbyingMatchedReports     = 26886
	politicsLobbyingOrganizations      = 2765   // registrants that reported expenses
	politicsLobbyingFirms              = 2050   // registrants that reported income
	politicsLobbyingLobbyists          = 15796  // lobbyists listed, by the LDA's ids
	politicsLobbyingCoveredLobbyists   = 4608   // of them, listed with a covered position
	politicsLobbyingIssueReports       = 152839 // reports that list an issue area
	politicsLobbyingListings           = 334933 // issue areas listed, one a report
	politicsLobbyingIssueCodes         = 79     // general issue codes on LDA.gov's list
)

// The organizations that reported the most of their own expenses, and
// the firms the most income, by registrant id, named as on their latest
// report, with their sums and how many reports gave them.
var (
	politicsLobbyingTopOrganizations = []politicsRegistrant{
		{"CHAMBER OF COMMERCE OF THE U.S.A.", 38756, 142180000.00, 8},
		{"NATIONAL ASSOCIATION OF REALTORS", 27070, 138210000.00, 8},
		{"PHARMACEUTICAL RESEARCH AND MANUFACTURERS OF AMERICA", 31350, 58090000.00, 8},
		{"AMERICAN HOSPITAL ASSOCIATION", 2571, 49340000.00, 8},
		{"AMERICAN MEDICAL ASSOCIATION", 2877, 44930000.00, 8},
		{"META PLATFORMS, INC. AND VARIOUS SUBSIDIARIES", 400458207, 43730000.00, 8},
		{"THE BUSINESS ROUNDTABLE, INC.", 7543, 43140000.00, 8},
		{"AMERICAN CHEMISTRY COUNCIL", 8943, 37890000.00, 8},
		{"AARP", 1694, 36460000.00, 8},
		{"AMAZON.COM SERVICES LLC", 54494, 35720000.00, 8},
		{"AMERICAN FUEL & PETROCHEMICAL MANUFACTURERS", 28344, 34560000.00, 8},
		{"CTIA-THE WIRELESS ASSOCIATION", 8577, 34510000.00, 8},
		{"PHARMACEUTICAL CARE MANAGEMENT ASSOCIATION", 31348, 32987799.00, 8},
		{"NCTA - THE INTERNET & TELEVISION ASSOCIATION", 27354, 28800000.00, 8},
		{"COMCAST CORPORATION", 10057, 27340000.00, 8},
	}
	politicsLobbyingTopFirms = []politicsRegistrant{
		{"BROWNSTEIN HYATT FARBER SCHRECK, LLP", 7257, 130270000.00, 2074},
		{"AKIN GUMP STRAUSS HAUER & FELD", 682, 111330000.00, 1736},
		{"HOLLAND & KNIGHT LLP", 18466, 97520000.00, 2053},
		{"CORNERSTONE GOVERNMENT AFFAIRS, INC.", 75557, 89324500.00, 2107},
		{"BGR GOVERNMENT AFFAIRS", 5357, 86820000.00, 1450},
		{"INVARIANT LLC", 314237, 81570000.00, 1233},
		{"THORN RUN PARTNERS", 400534596, 58010000.00, 1592},
		{"FORBES-TATE", 400976792, 51270000.00, 995},
		{"CAPITOL COUNSEL LLC", 313715, 51190000.00, 1171},
		{"MEHLMAN CONSULTING, INC.", 284950, 50200000.00, 968},
		{"CROSSROADS STRATEGIES, LLC", 400531586, 50020000.00, 1042},
		{"CASSIDY & ASSOCIATES, INC.", 8453, 49020000.00, 1104},
		{"TIBER CREEK GROUP", 20744, 48500000.00, 895},
		{"SQUIRE PATTON BOGGS", 30906, 42470000.00, 767},
		{"AVOQ, LLC", 313271, 40120000.00, 733},
	}
)

// politicsLobbyingIssues are the general issue areas the reports list,
// by the LDA's codes and names, with how many reports list each.
var politicsLobbyingIssues = []politicsLobbyingIssue{
	{"BUD", "Budget/Appropriations", 40706},
	{"HCR", "Health Issues", 26106},
	{"TAX", "Taxation/Internal Revenue Code", 22735},
	{"DEF", "Defense", 18743},
	{"TRA", "Transportation", 14225},
	{"ENG", "Energy/Nuclear", 13219},
	{"MMM", "Medicare/Medicaid", 12447},
	{"TRD", "Trade (domestic/foreign)", 11331},
	{"AGR", "Agriculture", 9938},
	{"ENV", "Environment/Superfund", 9747},
	{"EDU", "Education", 9077},
	{"FIN", "Financial Institutions/Investments/Securities", 8451},
	{"LBR", "Labor Issues/Antitrust/Workplace", 7874},
	{"NAT", "Natural Resources", 6871},
	{"SCI", "Science/Technology", 6482},
	{"TEC", "Telecommunications", 5872},
	{"GOV", "Government Issues", 5637},
	{"HOM", "Homeland Security", 5034},
	{"BAN", "Banking", 4857},
	{"AVI", "Aviation/Airlines/Airports", 4423},
	{"CSP", "Consumer Issues/Safety/Products", 4144},
	{"IMM", "Immigration", 3932},
	{"MAN", "Manufacturing", 3847},
	{"HOU", "Housing", 3734},
	{"LAW", "Law Enforcement/Crime/Criminal Justice", 3446},
	{"CAW", "Clean Air and Water (quality)", 3437},
	{"FOR", "Foreign Relations", 3373},
	{"VET", "Veterans", 3353},
	{"ECN", "Economics/Economic Development", 3304},
	{"CPT", "Copyright/Patent/Trademark", 3226},
	{"CPI", "Computer Industry", 3187},
	{"MAR", "Marine/Maritime/Boating/Fisheries", 2943},
	{"INS", "Insurance", 2614},
	{"IND", "Indian/Native American Affairs", 2576},
	{"SMB", "Small Business", 2346},
	{"MED", "Medical/Disease Research/Clinical Labs", 2326},
	{"PHA", "Pharmacy", 2223},
	{"FOO", "Food Industry (safety, labeling, etc.)", 2211},
	{"COM", "Communications/Broadcasting/Radio/TV", 2144},
	{"DIS", "Disaster Planning/Emergencies", 2134},
	{"URB", "Urban Development/Municipalities", 2071},
	{"RET", "Retirement", 1937},
	{"AER", "Aerospace", 1690},
	{"AUT", "Automotive Industry", 1645},
	{"FUE", "Fuel/Gas/Oil", 1615},
	{"CIV", "Civil Rights/Civil Liberties", 1532},
	{"UTI", "Utilities", 1360},
	{"RES", "Real Estate/Land Use/Conservation", 1320},
	{"ANI", "Animals", 1263},
	{"CHM", "Chemicals/Chemical Industry", 1240},
	{"RRR", "Railroads", 1174},
	{"INT", "Intelligence", 911},
	{"ROD", "Roads/Highway", 886},
	{"TOB", "Tobacco", 877},
	{"TOU", "Travel/Tourism", 827},
	{"TAR", "Tariff (miscellaneous tariff bills)", 778},
	{"SPO", "Sports/Athletics", 753},
	{"FAM", "Family issues/Abortion/Adoption", 714},
	{"TRU", "Trucking/Shipping", 707},
	{"POS", "Postal", 695},
	{"GAM", "Gaming/Gambling/Casino", 663},
	{"ART", "Arts/Entertainment", 640},
	{"ACC", "Accounting", 538},
	{"ALC", "Alcohol and Drug Abuse", 483},
	{"FIR", "Firearms/Guns/Ammunition", 438},
	{"WEL", "Welfare", 437},
	{"WAS", "Waste (hazardous/solid/interstate/nuclear)", 415},
	{"CON", "Constitution", 412},
	{"TOR", "Torts", 411},
	{"BEV", "Beverage Industry", 404},
	{"MIA", "Media (information/publishing)", 356},
	{"CDT", "Commodities (big ticket)", 294},
	{"ADV", "Advertising", 264},
	{"BNK", "Bankruptcy", 263},
	{"APP", "Apparel/Clothing Industry/Textiles", 209},
	{"UNM", "Unemployment", 185},
	{"REL", "Religion", 107},
	{"DOC", "District of Columbia", 92},
	{"MON", "Minting/Money/Gold Standard", 52},
}
