package schools

import (
	"fmt"
	"slices"
	"strings"
)

// The Judicial branch's pies (docs/proposals/american-pie.md): the
// federal courts by their judgeships, filled and vacant; the judges in
// active service by the party of the president who appointed them; what
// the courts took in in a year; and how the Supreme Court divided in its
// last full term. Every figure was read at its source on 2026-12-02, and
// judicial_test.go holds each to its source's printed totals. Public
// officials are named in their public roles, the one exception AGENTS.md
// makes to "No personal data": the justices as the Court's list of its
// members prints them, and every other judge in active service and the
// presidents who appointed them as the Federal Judicial Center's directory
// does, the district courts' judges each on their district's card. In four
// districts the directory and the Administrative Office's lists differ by
// a judge; those cards say why, from both.

func init() {
	built["Judicial branch"] = judicial
	pieSources = append(pieSources, judicialSources...)
}

// judicialSources are the Judicial branch's sources.
var judicialSources = []Source{
	{ID: "judicial-judgeships", Title: "Authorized Judgeships – From 1789 to Present",
		By:  "Administrative Office of the U.S. Courts",
		URL: "https://www.uscourts.gov/sites/default/files/2025-01/allauth.pdf", Read: "2026-12-02"},
	{ID: "judicial-appeals-judgeships", Title: "U.S. Courts of Appeals: Additional Authorized Judgeships",
		By:  "Administrative Office of the U.S. Courts",
		URL: "https://www.uscourts.gov/sites/default/files/2025-01/appealsauth.pdf", Read: "2026-12-02"},
	{ID: "judicial-district-judgeships", Title: "U.S. District Courts: Additional Authorized Judgeships",
		By:  "Administrative Office of the U.S. Courts",
		URL: "https://www.uscourts.gov/sites/default/files/2025-01/districtauth-with-endnotes.pdf", Read: "2026-12-02"},
	{ID: "judicial-vacancies", Title: "Judicial Vacancies, update as of 12/02/2026",
		By:  "Administrative Office of the U.S. Courts",
		URL: "https://www.uscourts.gov/judges-judgeships/judicial-vacancies", Read: "2026-12-02"},
	{ID: "judicial-current-vacancies", Title: "Current Judicial Vacancies, 119th Congress, update as of 12/02/2026",
		By:  "Administrative Office of the U.S. Courts",
		URL: "https://www.uscourts.gov/data-news/judicial-vacancies/current-judicial-vacancies", Read: "2026-12-02"},
	{ID: "judicial-structure", Title: "Court Role and Structure",
		By:  "Administrative Office of the U.S. Courts",
		URL: "https://www.uscourts.gov/about-federal-courts/court-role-and-structure", Read: "2026-12-02"},
	{ID: "judicial-fjc", Title: "Biographical Directory of Article III Federal Judges, 1789–present: its export of federal judicial service",
		By:  "Federal Judicial Center, its nightly export of 2 December 2026",
		URL: "https://www.fjc.gov/history/judges/biographical-directory-article-iii-federal-judges-export", Read: "2026-12-02"},
	{ID: "judicial-justices", Title: "Current Members",
		By:  "Supreme Court of the United States: its justices, each with the president who nominated them and when they took their seat",
		URL: "https://www.supremecourt.gov/about/biographies.aspx", Read: "2026-12-02"},
	{ID: "judicial-fjc-careers", Title: "Biographical Directory of Article III Federal Judges, 1789–present: its export of professional careers",
		By:  "Federal Judicial Center, its nightly export of 2 December 2026",
		URL: "https://www.fjc.gov/sites/default/files/history/professional-career.csv", Read: "2026-12-02"},
	{ID: "judicial-confirmations", Title: "Confirmation Listing, update as of 12/02/2026",
		By:  "Administrative Office of the U.S. Courts",
		URL: "https://www.uscourts.gov/data-news/judicial-vacancies/confirmation-listing", Read: "2026-12-02"},
	{ID: "judicial-confirmations-2023", Title: "Judicial Confirmations for December 2023, update as of 12/01/2023",
		By:  "Administrative Office of the U.S. Courts, its archive of judicial vacancies",
		URL: "https://www.uscourts.gov/judges-judgeships/judicial-vacancies/archive-judicial-vacancies/2023/12/confirmations", Read: "2026-12-02"},
	{ID: "judicial-usc-133", Title: "28 U.S.C. § 133, Appointment and number of district judges",
		By:  "United States Code, 2024 edition, on govinfo; subsection (b) as Pub. L. 101-650, § 303 (104 Stat. 5105) enacted it and Pub. L. 110-402 amended it",
		URL: "https://www.govinfo.gov/content/pkg/USCODE-2024-title28/html/USCODE-2024-title28-partI-chap5-sec133.htm", Read: "2026-12-02"},
	{ID: "judicial-stat-101-650", Title: "Public Law 101-650, the Judicial Improvements Act of 1990",
		By:  "United States Statutes at Large, volume 104, from page 5089, on govinfo: its § 303, on page 5105, added § 133(b) to title 28",
		URL: "https://www.govinfo.gov/content/pkg/STATUTE-104/pdf/STATUTE-104-Pg5089.pdf", Read: "2026-12-02"},
	{ID: "judicial-business-2025", Title: "Judicial Business 2025",
		By:  "Administrative Office of the U.S. Courts",
		URL: "https://www.uscourts.gov/data-news/reports/statistical-reports/judicial-business-united-states-courts/judicial-business-2025", Read: "2026-12-02"},
	{ID: "judicial-indicators-2025", Title: "Judicial Caseload Indicators — Judicial Business 2025",
		By:  "Administrative Office of the U.S. Courts",
		URL: "https://www.uscourts.gov/data-news/reports/statistical-reports/judicial-business-united-states-courts/judicial-business-2025/judicial-caseload-indicators-judicial-business-2025", Read: "2026-12-02"},
	{ID: "judicial-table-b", Title: "Table B, U.S. Courts of Appeals: Cases Commenced, Terminated, and Pending, 12-month periods ending September 30, 2024 and 2025",
		By:  "Administrative Office of the U.S. Courts, Judicial Business 2025",
		URL: "https://www.uscourts.gov/sites/default/files/document/jb_b_0930.2025.pdf", Read: "2026-12-02"},
	{ID: "judicial-table-b1", Title: "Table B-1, U.S. Courts of Appeals: Cases Commenced, Terminated, and Pending, by Circuit and Nature of Proceeding, 12 months ending September 30, 2025",
		By:  "Administrative Office of the U.S. Courts, Judicial Business 2025",
		URL: "https://www.uscourts.gov/sites/default/files/document/jb_b1_0930.2025.pdf", Read: "2026-12-02"},
	{ID: "judicial-table-b8", Title: "Table B-8, U.S. Court of Appeals for the Federal Circuit: Appeals Filed, Terminated, and Pending, 12 months ending September 30, 2025",
		By:  "Administrative Office of the U.S. Courts, Judicial Business 2025, as the Federal Circuit furnished it",
		URL: "https://www.uscourts.gov/sites/default/files/document/jb_b8_0930.2025.pdf", Read: "2026-12-02"},
	{ID: "judicial-table-c2", Title: "Table C-2, U.S. District Courts: Civil Cases Commenced, by Basis of Jurisdiction and Nature of Suit, 12-month periods ending September 30, 2024 and 2025",
		By:  "Administrative Office of the U.S. Courts, Judicial Business 2025",
		URL: "https://www.uscourts.gov/sites/default/files/document/jb_c2_0930.2025.pdf", Read: "2026-12-02"},
	{ID: "judicial-table-d2", Title: "Table D-2, U.S. District Courts: Criminal Defendants Commenced (Excluding Transfers), by Offense, 12-month periods ending September 30, 2021 through 2025",
		By:  "Administrative Office of the U.S. Courts, Judicial Business 2025",
		URL: "https://www.uscourts.gov/sites/default/files/document/jb_d2_0930.2025.pdf", Read: "2026-12-02"},
	{ID: "judicial-table-f2", Title: "Table F-2, U.S. Bankruptcy Courts: Business and Nonbusiness Cases Commenced, by Chapter of the Bankruptcy Code, 12 months ending September 30, 2025",
		By:  "Administrative Office of the U.S. Courts, Judicial Business 2025",
		URL: "https://www.uscourts.gov/sites/default/files/document/jb_f2_0930.2025.pdf", Read: "2026-12-02"},
	{ID: "judicial-cfc-2025", Title: "U.S. Court of Federal Claims, Judicial Business 2025",
		By:  "Administrative Office of the U.S. Courts",
		URL: "https://www.uscourts.gov/data-news/reports/statistical-reports/judicial-business-united-states-courts/judicial-business-2025/us-court-federal-claims-judicial-business-2025", Read: "2026-12-02"},
	{ID: "judicial-cit-2025", Title: "Court of International Trade, Judicial Business 2025",
		By:  "Administrative Office of the U.S. Courts",
		URL: "https://www.uscourts.gov/data-news/reports/statistical-reports/judicial-business-united-states-courts/judicial-business-2025/court-international-trade-judicial-business-2025", Read: "2026-12-02"},
	{ID: "judicial-table-a1", Title: "Table A-1, Supreme Court of the United States: Cases on Docket, Disposed of, and Remaining on Docket at Conclusion of October Terms, 2020 Through 2024",
		By:  "Administrative Office of the U.S. Courts, Judicial Business 2025, as the Supreme Court furnished it",
		URL: "https://www.uscourts.gov/sites/default/files/document/supcourt_a1_0930.2025.pdf", Read: "2026-12-02"},
	{ID: "judicial-opinions-ot2025", Title: "Opinions of the Court - 2025",
		By:  "Supreme Court of the United States: \"those issued during October Term 2025 (October 5, 2025, through October 4, 2026)\", and the opinions themselves",
		URL: "https://www.supremecourt.gov/opinions/slipopinion/25", Read: "2026-12-02"},
}

// The Administrative Office's table of authorized judgeships, its row for
// 2025, unchanged on its vacancy table of 2 December 2026: the Article
// III courts' judgeships, whose judges hold office during good behaviour,
// and the Article I courts', whose judges serve terms.
const (
	judicialSupreme       = 9
	judicialRegional      = 167 // the twelve regional courts of appeals
	judicialFederal       = 12  // the Court of Appeals for the Federal Circuit
	judicialDistrict      = 673 // the district courts of the states, DC and Puerto Rico
	judicialTrade         = 9   // the Court of International Trade
	judicialTerritorial   = 4   // Article I: the Virgin Islands, Guam, the Northern Mariana Islands
	judicialClaims        = 16  // Article I: the Court of Federal Claims
	judicialArticleIII    = 870 // the table's totals
	judicialArticleI      = 20
	judicialVacant        = 24 // on the vacancy table of 2 December 2026, all in district courts
	judicialNominees      = 10 // nominees pending for those vacancies
	judicialSeniorJudges  = 618
	judicialDistrictTotal = 677 // the vacancy table's district courts, territorial included
)

// judicialCircuit is a court of appeals: its judgeships on the
// Administrative Office's table, and its judges in active service on the
// Federal Judicial Center's directory by the party of the president who
// appointed them. No court of appeals had a vacancy on 2 December 2026.
type judicialCircuit struct {
	Name                 string
	Judgeships, Dem, Rep int
}

// judicialCircuits are the thirteen courts of appeals, the twelve
// regional circuits in their order and the Federal Circuit.
var judicialCircuits = []judicialCircuit{
	{"D.C. Circuit", 11, 7, 4},
	{"First Circuit", 6, 5, 1},
	{"Second Circuit", 13, 7, 6},
	{"Third Circuit", 14, 6, 8},
	{"Fourth Circuit", 15, 9, 6},
	{"Fifth Circuit", 17, 5, 12},
	{"Sixth Circuit", 16, 6, 10},
	{"Seventh Circuit", 11, 5, 6},
	{"Eighth Circuit", 11, 1, 10},
	{"Ninth Circuit", 29, 16, 13},
	{"Tenth Circuit", 12, 7, 5},
	{"Eleventh Circuit", 12, 5, 7},
	{"Federal Circuit", 12, 8, 4},
}

// judicialDistrictCourt is a district court's judgeships on the
// Administrative Office's table, by the regional circuit it sits in, with
// its seats vacant on 2 December 2026 and the nominees pending for them.
// A row named for two or three districts is a judgeship they share.
type judicialDistrictCourt struct {
	Circuit, Name                string
	Judgeships, Vacant, Nominees int
	// Territorial marks the three Article I courts of the territories.
	Territorial bool
}

// judicialDistricts are the table's district courts with a judgeship,
// in its order, by circuit: "DC" or "First" to "Eleventh".
var judicialDistricts = []judicialDistrictCourt{
	{"DC", "District of Columbia", 15, 0, 0, false},
	{"First", "Maine", 3, 1, 0, false},
	{"First", "Massachusetts", 13, 2, 0, false},
	{"First", "New Hampshire", 3, 0, 0, false},
	{"First", "Rhode Island", 3, 0, 0, false},
	{"First", "Puerto Rico", 7, 0, 0, false},
	{"Second", "Connecticut", 8, 1, 0, false},
	{"Second", "New York, Northern", 5, 0, 0, false},
	{"Second", "New York, Eastern", 15, 0, 0, false},
	{"Second", "New York, Southern", 28, 3, 0, false},
	{"Second", "New York, Western", 4, 0, 0, false},
	{"Second", "Vermont", 2, 0, 0, false},
	{"Third", "Delaware", 4, 0, 0, false},
	{"Third", "New Jersey", 17, 0, 0, false},
	{"Third", "Pennsylvania, Eastern", 22, 0, 0, false},
	{"Third", "Pennsylvania, Middle", 6, 0, 0, false},
	{"Third", "Pennsylvania, Western", 10, 0, 0, false},
	{"Third", "Virgin Islands", 2, 0, 0, true},
	{"Fourth", "Maryland", 10, 0, 0, false},
	{"Fourth", "North Carolina, Eastern", 4, 0, 0, false},
	{"Fourth", "North Carolina, Middle", 4, 0, 0, false},
	{"Fourth", "North Carolina, Western", 5, 0, 0, false},
	{"Fourth", "South Carolina", 10, 1, 1, false},
	{"Fourth", "Virginia, Eastern", 11, 1, 0, false},
	{"Fourth", "Virginia, Western", 4, 0, 0, false},
	{"Fourth", "West Virginia, Northern", 3, 0, 0, false},
	{"Fourth", "West Virginia, Southern", 5, 0, 0, false},
	{"Fifth", "Louisiana, Eastern", 12, 1, 1, false},
	{"Fifth", "Louisiana, Middle", 3, 0, 0, false},
	{"Fifth", "Louisiana, Western", 7, 0, 0, false},
	{"Fifth", "Mississippi, Northern", 3, 0, 0, false},
	{"Fifth", "Mississippi, Southern", 6, 0, 0, false},
	{"Fifth", "Texas, Northern", 12, 1, 1, false},
	{"Fifth", "Texas, Eastern", 8, 0, 0, false},
	{"Fifth", "Texas, Southern", 19, 0, 0, false},
	{"Fifth", "Texas, Western", 13, 1, 1, false},
	{"Sixth", "Kentucky, Eastern", 5, 1, 1, false},
	{"Sixth", "Kentucky, Western", 4, 0, 0, false},
	{"Sixth", "Kentucky, Eastern and Western", 1, 0, 0, false},
	{"Sixth", "Michigan, Eastern", 15, 0, 0, false},
	{"Sixth", "Michigan, Western", 4, 0, 0, false},
	{"Sixth", "Ohio, Northern", 11, 0, 0, false},
	{"Sixth", "Ohio, Southern", 8, 0, 0, false},
	{"Sixth", "Tennessee, Eastern", 5, 1, 1, false},
	{"Sixth", "Tennessee, Middle", 4, 0, 0, false},
	{"Sixth", "Tennessee, Western", 5, 0, 0, false},
	{"Seventh", "Illinois, Northern", 22, 1, 0, false},
	{"Seventh", "Illinois, Central", 4, 0, 0, false},
	{"Seventh", "Illinois, Southern", 4, 0, 0, false},
	{"Seventh", "Indiana, Northern", 5, 0, 0, false},
	{"Seventh", "Indiana, Southern", 5, 0, 0, false},
	{"Seventh", "Wisconsin, Eastern", 5, 0, 0, false},
	{"Seventh", "Wisconsin, Western", 2, 0, 0, false},
	{"Eighth", "Arkansas, Eastern", 5, 0, 0, false},
	{"Eighth", "Arkansas, Western", 3, 0, 0, false},
	{"Eighth", "Iowa, Northern", 2, 0, 0, false},
	{"Eighth", "Iowa, Southern", 3, 0, 0, false},
	{"Eighth", "Minnesota", 7, 1, 0, false},
	{"Eighth", "Missouri, Eastern", 7, 0, 0, false},
	{"Eighth", "Missouri, Western", 5, 0, 0, false},
	{"Eighth", "Missouri, Eastern and Western", 2, 0, 0, false},
	{"Eighth", "Nebraska", 3, 0, 0, false},
	{"Eighth", "North Dakota", 2, 1, 1, false},
	{"Eighth", "South Dakota", 3, 0, 0, false},
	{"Ninth", "Alaska", 3, 0, 0, false},
	{"Ninth", "Arizona", 13, 0, 0, false},
	{"Ninth", "California, Northern", 14, 0, 0, false},
	{"Ninth", "California, Eastern", 6, 0, 0, false},
	{"Ninth", "California, Central", 28, 1, 0, false},
	{"Ninth", "California, Southern", 13, 1, 0, false},
	{"Ninth", "Hawaii", 4, 0, 0, false},
	{"Ninth", "Idaho", 2, 0, 0, false},
	{"Ninth", "Montana", 3, 0, 0, false},
	{"Ninth", "Nevada", 7, 0, 0, false},
	{"Ninth", "Oregon", 6, 0, 0, false},
	{"Ninth", "Washington, Eastern", 4, 0, 0, false},
	{"Ninth", "Washington, Western", 7, 0, 0, false},
	{"Ninth", "Guam", 1, 0, 0, true},
	{"Ninth", "Northern Mariana Islands", 1, 0, 0, true},
	{"Tenth", "Colorado", 7, 0, 0, false},
	{"Tenth", "Kansas", 6, 0, 0, false},
	{"Tenth", "New Mexico", 7, 1, 0, false},
	{"Tenth", "Oklahoma, Northern", 3, 1, 1, false},
	{"Tenth", "Oklahoma, Eastern", 1, 1, 1, false},
	{"Tenth", "Oklahoma, Western", 6, 0, 0, false},
	{"Tenth", "Oklahoma, Northern, Eastern and Western", 1, 0, 0, false},
	{"Tenth", "Utah", 5, 0, 0, false},
	{"Tenth", "Wyoming", 3, 0, 0, false},
	{"Eleventh", "Alabama, Northern", 8, 0, 0, false},
	{"Eleventh", "Alabama, Middle", 3, 0, 0, false},
	{"Eleventh", "Alabama, Southern", 3, 0, 0, false},
	{"Eleventh", "Florida, Northern", 4, 0, 0, false},
	{"Eleventh", "Florida, Middle", 15, 1, 1, false},
	{"Eleventh", "Florida, Southern", 18, 0, 0, false},
	{"Eleventh", "Georgia, Northern", 11, 1, 0, false},
	{"Eleventh", "Georgia, Middle", 4, 0, 0, false},
	{"Eleventh", "Georgia, Southern", 3, 0, 0, false},
}

// judicialWhy are the 24 vacancies by why each seat fell vacant, in the
// vacancy list's words.
var judicialWhy = []struct {
	Reason, Name, About string
	Seats               int
}{
	{"Senior", "Senior status", "Vacant since its judge took senior status.", 19},
	{"Retired", "Retired", "Vacant since its judge retired.", 2},
	{"Resigned", "Resigned", "Vacant since its judge resigned.", 1},
	{"Deceased", "Died", "Vacant since its judge died.", 1},
	{"Elevated", "Elevated", "Vacant since its judge was appointed to a court of appeals.", 1},
}

// judicialActive are the Article III judges in active service on the
// Federal Judicial Center's directory, by court and the party of the
// president who appointed them. A judge who serves two or three districts
// of one state is listed once for each and counted here once.
var judicialActive = []struct {
	Court    string
	Dem, Rep int
}{
	{"District courts", 372, 277},
	{"Courts of appeals", 87, 92},
	{"Supreme Court", 3, 6},
	{"Court of International Trade", 6, 3},
}

// judicialJustices are the nine justices as the Court's list of its
// current members prints them on 2 December 2026, in its order, each with
// their title, the year they took their seat, and the president who
// appointed them as the Federal Judicial Center's directory names them.
// The Chief Justice's year is the one he took that office. For the last,
// the list gives the year of her nomination, which is the year of her
// commission on the directory.
var judicialJustices = []struct {
	Name, Title string
	Seated      int
	President   string
}{
	{"John G. Roberts, Jr.", "Chief Justice of the United States", 2005, "George W. Bush"},
	{"Clarence Thomas", "Associate Justice", 1991, "George H.W. Bush"},
	{"Samuel A. Alito, Jr.", "Associate Justice", 2006, "George W. Bush"},
	{"Sonia Sotomayor", "Associate Justice", 2009, "Barack Obama"},
	{"Elena Kagan", "Associate Justice", 2010, "Barack Obama"},
	{"Neil M. Gorsuch", "Associate Justice", 2017, "Donald J. Trump"},
	{"Brett M. Kavanaugh", "Associate Justice", 2018, "Donald J. Trump"},
	{"Amy Coney Barrett", "Associate Justice", 2020, "Donald J. Trump"},
	{"Ketanji Brown Jackson", "Associate Justice", 2022, "Joseph R. Biden"},
}

// judicialPresidents are the presidents who appointed the judges in
// active service, as the directory names them, with the party it gives
// each, in the order they took office.
var judicialPresidents = []struct{ Name, Party string }{
	{"Ronald Reagan", "Republican"},
	{"George H.W. Bush", "Republican"},
	{"William J. Clinton", "Democratic"},
	{"George W. Bush", "Republican"},
	{"Barack Obama", "Democratic"},
	{"Donald J. Trump", "Republican"},
	{"Joseph R. Biden", "Democratic"},
}

// judicialJudge is a judge in active service on the directory: the court,
// the judge's name as it prints it, last name first, and the president who
// appointed them.
type judicialJudge struct{ Court, Name, President string }

// judicialNamed are the judges in active service of the courts of appeals,
// by circuit in the order of judicialCircuits, and of the Court of
// International Trade, each court's in the order of their commissions. One
// of the Fourth Circuit's, first appointed during a recess of the Senate
// and then appointed again by a president of the other party, is the
// first president's, as the directory's "Appointing President" gives.
var judicialNamed = []judicialJudge{
	{"D.C. Circuit", "Henderson, Karen LeCraft", "George H.W. Bush"},
	{"D.C. Circuit", "Srinivasan, Srikanth", "Barack Obama"},
	{"D.C. Circuit", "Millett, Patricia Ann", "Barack Obama"},
	{"D.C. Circuit", "Pillard, Cornelia Thayer Livingston", "Barack Obama"},
	{"D.C. Circuit", "Wilkins, Robert Leon", "Barack Obama"},
	{"D.C. Circuit", "Katsas, Gregory George", "Donald J. Trump"},
	{"D.C. Circuit", "Rao, Neomi Jehangir", "Donald J. Trump"},
	{"D.C. Circuit", "Walker, Justin Reed", "Donald J. Trump"},
	{"D.C. Circuit", "Childs, Julianna Michelle", "Joseph R. Biden"},
	{"D.C. Circuit", "Pan, Florence Y.", "Joseph R. Biden"},
	{"D.C. Circuit", "Garcia, Bradley Nelson", "Joseph R. Biden"},
	{"First Circuit", "Barron, David Jeremiah", "Barack Obama"},
	{"First Circuit", "Gelpí, Gustavo Antonio, Jr.", "Joseph R. Biden"},
	{"First Circuit", "Montecalvo, Lara Elizabeth", "Joseph R. Biden"},
	{"First Circuit", "Rikelman, Julie", "Joseph R. Biden"},
	{"First Circuit", "Aframe, Seth Robert", "Joseph R. Biden"},
	{"First Circuit", "Dunlap, Joshua Dale", "Donald J. Trump"},
	{"Second Circuit", "Lohier, Raymond Joseph, Jr.", "Barack Obama"},
	{"Second Circuit", "Sullivan, Richard Joseph", "Donald J. Trump"},
	{"Second Circuit", "Bianco, Joseph Frank", "Donald J. Trump"},
	{"Second Circuit", "Park, Michael Hun", "Donald J. Trump"},
	{"Second Circuit", "Menashi, Steven James", "Donald J. Trump"},
	{"Second Circuit", "Nardini, William Joseph", "Donald J. Trump"},
	{"Second Circuit", "Lee, Eunice Cheryl", "Joseph R. Biden"},
	{"Second Circuit", "Robinson, Beth", "Joseph R. Biden"},
	{"Second Circuit", "Pérez, Myrna", "Joseph R. Biden"},
	{"Second Circuit", "Nathan, Alison Julie", "Joseph R. Biden"},
	{"Second Circuit", "Merriam, Sarah Ann Leilani", "Joseph R. Biden"},
	{"Second Circuit", "Kahn, Maria Araujo", "Joseph R. Biden"},
	{"Second Circuit", "Schwartz, Matthew Alexander", "Donald J. Trump"},
	{"Third Circuit", "Chagares, Michael A.", "George W. Bush"},
	{"Third Circuit", "Hardiman, Thomas Michael", "George W. Bush"},
	{"Third Circuit", "Shwartz, Patty", "Barack Obama"},
	{"Third Circuit", "Krause, Cheryl Ann", "Barack Obama"},
	{"Third Circuit", "Restrepo, Luis Felipe", "Barack Obama"},
	{"Third Circuit", "Bibas, Stephanos", "Donald J. Trump"},
	{"Third Circuit", "Porter, David James", "Donald J. Trump"},
	{"Third Circuit", "Matey, Paul Brian", "Donald J. Trump"},
	{"Third Circuit", "Phipps, Peter Joseph", "Donald J. Trump"},
	{"Third Circuit", "Freeman, Arianna Julia", "Joseph R. Biden"},
	{"Third Circuit", "Montgomery-Reeves, Tamika Renee", "Joseph R. Biden"},
	{"Third Circuit", "Chung, Cindy Kyounga", "Joseph R. Biden"},
	{"Third Circuit", "Bove, Emil Joseph III", "Donald J. Trump"},
	{"Third Circuit", "Mascott, Jennifer Lee", "Donald J. Trump"},
	{"Fourth Circuit", "Wilkinson, James Harvie III", "Ronald Reagan"},
	{"Fourth Circuit", "Niemeyer, Paul Victor", "George H.W. Bush"},
	{"Fourth Circuit", "King, Robert Bruce", "William J. Clinton"},
	{"Fourth Circuit", "Gregory, Roger L.", "William J. Clinton"},
	{"Fourth Circuit", "Agee, G. Steven", "George W. Bush"},
	{"Fourth Circuit", "Wynn, James Andrew, Jr.", "Barack Obama"},
	{"Fourth Circuit", "Diaz, Albert", "Barack Obama"},
	{"Fourth Circuit", "Thacker, Stephanie Dawn", "Barack Obama"},
	{"Fourth Circuit", "Harris, Pamela Ann", "Barack Obama"},
	{"Fourth Circuit", "Richardson, Julius Ness", "Donald J. Trump"},
	{"Fourth Circuit", "Quattlebaum, A. Marvin, Jr.", "Donald J. Trump"},
	{"Fourth Circuit", "Rushing, Allison Jones", "Donald J. Trump"},
	{"Fourth Circuit", "Heytens, Toby Jay", "Joseph R. Biden"},
	{"Fourth Circuit", "Benjamin, DeAndrea Gist", "Joseph R. Biden"},
	{"Fourth Circuit", "Berner, Nicole Gina", "Joseph R. Biden"},
	{"Fifth Circuit", "Jones, Edith Hollan", "Ronald Reagan"},
	{"Fifth Circuit", "Smith, Jerry Edwin", "Ronald Reagan"},
	{"Fifth Circuit", "Stewart, Carl E.", "William J. Clinton"},
	{"Fifth Circuit", "Richman, Priscilla", "George W. Bush"},
	{"Fifth Circuit", "Elrod, Jennifer Walker", "George W. Bush"},
	{"Fifth Circuit", "Southwick, Leslie", "George W. Bush"},
	{"Fifth Circuit", "Haynes, Catharina", "George W. Bush"},
	{"Fifth Circuit", "Graves, James Earl, Jr.", "Barack Obama"},
	{"Fifth Circuit", "Higginson, Stephen Andrew", "Barack Obama"},
	{"Fifth Circuit", "Willett, Don R.", "Donald J. Trump"},
	{"Fifth Circuit", "Ho, James C.", "Donald J. Trump"},
	{"Fifth Circuit", "Duncan, Stuart Kyle", "Donald J. Trump"},
	{"Fifth Circuit", "Engelhardt, Kurt Damian", "Donald J. Trump"},
	{"Fifth Circuit", "Oldham, Andrew Stephen", "Donald J. Trump"},
	{"Fifth Circuit", "Wilson, Cory Todd", "Donald J. Trump"},
	{"Fifth Circuit", "Douglas, Dana Marie", "Joseph R. Biden"},
	{"Fifth Circuit", "Ramirez, Irma Carrillo", "Joseph R. Biden"},
	{"Sixth Circuit", "Moore, Karen Nelson", "William J. Clinton"},
	{"Sixth Circuit", "Clay, Eric L.", "William J. Clinton"},
	{"Sixth Circuit", "Griffin, Richard Allen", "George W. Bush"},
	{"Sixth Circuit", "Kethledge, Raymond M.", "George W. Bush"},
	{"Sixth Circuit", "Thapar, Amul Roger", "Donald J. Trump"},
	{"Sixth Circuit", "Bush, John Kenneth", "Donald J. Trump"},
	{"Sixth Circuit", "Larsen, Joan Louise", "Donald J. Trump"},
	{"Sixth Circuit", "Nalbandian, John Baylor", "Donald J. Trump"},
	{"Sixth Circuit", "Readler, Chad Andrew", "Donald J. Trump"},
	{"Sixth Circuit", "Murphy, Eric Earl", "Donald J. Trump"},
	{"Sixth Circuit", "Davis, Stephanie Dawkins", "Joseph R. Biden"},
	{"Sixth Circuit", "Mathis, Andre Bernard", "Joseph R. Biden"},
	{"Sixth Circuit", "Bloomekatz, Rachel Sarah", "Joseph R. Biden"},
	{"Sixth Circuit", "Ritz, Kevin Gafford", "Joseph R. Biden"},
	{"Sixth Circuit", "Hermandorfer, Whitney Downs", "Donald J. Trump"},
	{"Sixth Circuit", "Flowers, Benjamin Michael", "Donald J. Trump"},
	{"Seventh Circuit", "Easterbrook, Frank Hoover", "Ronald Reagan"},
	{"Seventh Circuit", "Brennan, Michael Brian", "Donald J. Trump"},
	{"Seventh Circuit", "Scudder, Michael Yale, Jr.", "Donald J. Trump"},
	{"Seventh Circuit", "St. Eve, Amy Joan", "Donald J. Trump"},
	{"Seventh Circuit", "Kirsch, Thomas Lee II", "Donald J. Trump"},
	{"Seventh Circuit", "Jackson-Akiwumi, Candace Rae", "Joseph R. Biden"},
	{"Seventh Circuit", "Lee, John Zihun", "Joseph R. Biden"},
	{"Seventh Circuit", "Pryor, Doris Lenea", "Joseph R. Biden"},
	{"Seventh Circuit", "Kolar, Joshua Paul", "Joseph R. Biden"},
	{"Seventh Circuit", "Maldonado, Nancy Lee", "Joseph R. Biden"},
	{"Seventh Circuit", "Taibleson, Rebecca Liane", "Donald J. Trump"},
	{"Eighth Circuit", "Loken, James B.", "George H.W. Bush"},
	{"Eighth Circuit", "Smith, Lavenski R.", "George W. Bush"},
	{"Eighth Circuit", "Colloton, Steven M.", "George W. Bush"},
	{"Eighth Circuit", "Gruender, Raymond W.", "George W. Bush"},
	{"Eighth Circuit", "Shepherd, Bobby E.", "George W. Bush"},
	{"Eighth Circuit", "Kelly, Jane Louise", "Barack Obama"},
	{"Eighth Circuit", "Grasz, Leonard Steven", "Donald J. Trump"},
	{"Eighth Circuit", "Stras, David Ryan", "Donald J. Trump"},
	{"Eighth Circuit", "Kobes, Jonathan Allen", "Donald J. Trump"},
	{"Eighth Circuit", "Smith, Justin Daniel", "Donald J. Trump"},
	{"Eighth Circuit", "Traynor, Daniel Mack", "Donald J. Trump"},
	{"Ninth Circuit", "Wardlaw, Kim McLane", "William J. Clinton"},
	{"Ninth Circuit", "Gould, Ronald Murray", "William J. Clinton"},
	{"Ninth Circuit", "Rawlinson, Johnnie B.", "William J. Clinton"},
	{"Ninth Circuit", "Callahan, Consuelo Maria", "George W. Bush"},
	{"Ninth Circuit", "Smith, Milan Dale, Jr.", "George W. Bush"},
	{"Ninth Circuit", "Murguia, Mary Helen", "Barack Obama"},
	{"Ninth Circuit", "Christen, Morgan", "Barack Obama"},
	{"Ninth Circuit", "Nguyen, Jacqueline Hong-Ngoc", "Barack Obama"},
	{"Ninth Circuit", "Owens, John Byron", "Barack Obama"},
	{"Ninth Circuit", "Friedland, Michelle Taryn", "Barack Obama"},
	{"Ninth Circuit", "Bennett, Mark Jeremy", "Donald J. Trump"},
	{"Ninth Circuit", "Nelson, Ryan Douglas", "Donald J. Trump"},
	{"Ninth Circuit", "Miller, Eric David", "Donald J. Trump"},
	{"Ninth Circuit", "Bade, Bridget Shelton", "Donald J. Trump"},
	{"Ninth Circuit", "Collins, Daniel Paul", "Donald J. Trump"},
	{"Ninth Circuit", "Lee, Kenneth Kiyul", "Donald J. Trump"},
	{"Ninth Circuit", "Bress, Daniel Aaron", "Donald J. Trump"},
	{"Ninth Circuit", "Forrest, Danielle Jo", "Donald J. Trump"},
	{"Ninth Circuit", "Bumatay, Patrick Joseph", "Donald J. Trump"},
	{"Ninth Circuit", "VanDyke, Lawrence James Christopher", "Donald J. Trump"},
	{"Ninth Circuit", "Koh, Lucy Haeran", "Joseph R. Biden"},
	{"Ninth Circuit", "Sung, Jennifer", "Joseph R. Biden"},
	{"Ninth Circuit", "Sanchez, Gabriel Patrick", "Joseph R. Biden"},
	{"Ninth Circuit", "Thomas, Holly Aiyisha", "Joseph R. Biden"},
	{"Ninth Circuit", "Mendoza, Salvador, Jr.", "Joseph R. Biden"},
	{"Ninth Circuit", "Desai, Roopali H.", "Joseph R. Biden"},
	{"Ninth Circuit", "Johnstone, Anthony Devos", "Joseph R. Biden"},
	{"Ninth Circuit", "de Alba, Ana Isabel", "Joseph R. Biden"},
	{"Ninth Circuit", "Tung, Eric Chunyee", "Donald J. Trump"},
	{"Tenth Circuit", "Hartz, Harris L.", "George W. Bush"},
	{"Tenth Circuit", "Holmes, Jerome A.", "George W. Bush"},
	{"Tenth Circuit", "Matheson, Scott Milne, Jr.", "Barack Obama"},
	{"Tenth Circuit", "Bacharach, Robert Edwin", "Barack Obama"},
	{"Tenth Circuit", "Phillips, Gregory Alan", "Barack Obama"},
	{"Tenth Circuit", "McHugh, Carolyn Baldwin", "Barack Obama"},
	{"Tenth Circuit", "Moritz, Nancy Louise", "Barack Obama"},
	{"Tenth Circuit", "Eid, Allison Hartwell", "Donald J. Trump"},
	{"Tenth Circuit", "Carson, Joel McElroy III", "Donald J. Trump"},
	{"Tenth Circuit", "Rossman, Veronica Sophia", "Joseph R. Biden"},
	{"Tenth Circuit", "Federico, Richard Edward Neel", "Joseph R. Biden"},
	{"Tenth Circuit", "Domenico, Daniel Desmond", "Donald J. Trump"},
	{"Eleventh Circuit", "Pryor, William Holcombe, Jr.", "George W. Bush"},
	{"Eleventh Circuit", "Jordan, Adalberto Jose", "Barack Obama"},
	{"Eleventh Circuit", "Rosenbaum, Robin Stacie", "Barack Obama"},
	{"Eleventh Circuit", "Pryor, Jill Anne", "Barack Obama"},
	{"Eleventh Circuit", "Newsom, Kevin Christopher", "Donald J. Trump"},
	{"Eleventh Circuit", "Branch, Elizabeth Lee", "Donald J. Trump"},
	{"Eleventh Circuit", "Grant, Britt Cagle", "Donald J. Trump"},
	{"Eleventh Circuit", "Luck, Robert Joshua", "Donald J. Trump"},
	{"Eleventh Circuit", "Lagoa, Barbara", "Donald J. Trump"},
	{"Eleventh Circuit", "Brasher, Andrew Lynn", "Donald J. Trump"},
	{"Eleventh Circuit", "Abudu, Nancy Gbana", "Joseph R. Biden"},
	{"Eleventh Circuit", "Kidd, Embry Jerode", "Joseph R. Biden"},
	{"Federal Circuit", "Newman, Pauline", "Ronald Reagan"},
	{"Federal Circuit", "Lourie, Alan David", "George H.W. Bush"},
	{"Federal Circuit", "Dyk, Timothy B.", "William J. Clinton"},
	{"Federal Circuit", "Prost, Sharon", "George W. Bush"},
	{"Federal Circuit", "Moore, Kimberly Ann", "George W. Bush"},
	{"Federal Circuit", "Reyna, Jimmie V.", "Barack Obama"},
	{"Federal Circuit", "Taranto, Richard Gary", "Barack Obama"},
	{"Federal Circuit", "Chen, Raymond T.", "Barack Obama"},
	{"Federal Circuit", "Hughes, Todd Michael", "Barack Obama"},
	{"Federal Circuit", "Stoll, Kara Farnandez", "Barack Obama"},
	{"Federal Circuit", "Cunningham, Tiffany Patrice", "Joseph R. Biden"},
	{"Federal Circuit", "Stark, Leonard Philip", "Joseph R. Biden"},
	{"Court of International Trade", "Barnett, Mark Allen", "Barack Obama"},
	{"Court of International Trade", "Kelly, Claire Rita", "Barack Obama"},
	{"Court of International Trade", "Groves, Jennifer Choe", "Barack Obama"},
	{"Court of International Trade", "Katzmann, Gary S.", "Barack Obama"},
	{"Court of International Trade", "Reif, Timothy Mark", "Donald J. Trump"},
	{"Court of International Trade", "Baker, M. Miller", "Donald J. Trump"},
	{"Court of International Trade", "Wang, Lisa Wen-Jia", "Joseph R. Biden"},
	{"Court of International Trade", "Laroski, Joseph A., Jr.", "Joseph R. Biden"},
	{"Court of International Trade", "Westercamp, Kara Marie", "Donald J. Trump"},
}

// judicialDistrictNamed are the district courts' judges in active service
// on the directory, by the row of the Administrative Office's table their
// seat is in, in its order, each row's in the order of their commissions.
// The directory lists a judge who serves two or three districts of one
// state once for each; they are named once here, under the judgeship those
// districts share.
var judicialDistrictNamed = []judicialJudge{
	{"District of Columbia", "Boasberg, James Emanuel", "Barack Obama"},
	{"District of Columbia", "Contreras, Rudolph", "Barack Obama"},
	{"District of Columbia", "Cooper, Christopher Reid", "Barack Obama"},
	{"District of Columbia", "Chutkan, Tanya Sue", "Barack Obama"},
	{"District of Columbia", "Moss, Randolph Daniel", "Barack Obama"},
	{"District of Columbia", "Mehta, Amit Priyavadan", "Barack Obama"},
	{"District of Columbia", "Kelly, Timothy James", "Donald J. Trump"},
	{"District of Columbia", "McFadden, Trevor Neil", "Donald J. Trump"},
	{"District of Columbia", "Friedrich, Dabney Langhorne", "Donald J. Trump"},
	{"District of Columbia", "Nichols, Carl John", "Donald J. Trump"},
	{"District of Columbia", "Cobb, Jia Michelle", "Joseph R. Biden"},
	{"District of Columbia", "Reyes, Ana Cecilia", "Joseph R. Biden"},
	{"District of Columbia", "AliKhan, Loren Linn", "Joseph R. Biden"},
	{"District of Columbia", "Ali, Amir Hatem Mahdy", "Joseph R. Biden"},
	{"District of Columbia", "Sooknanan, Sparkle Leah", "Joseph R. Biden"},
	{"Maine", "Walker, Lance Edward", "Donald J. Trump"},
	{"Maine", "Neumann, Stacey Diane", "Joseph R. Biden"},
	{"Massachusetts", "Stearns, Richard Gaylore", "William J. Clinton"},
	{"Massachusetts", "Casper, Denise Jefferson", "Barack Obama"},
	{"Massachusetts", "Talwani, Indira", "Barack Obama"},
	{"Massachusetts", "Mastroianni, Mark Gerald", "Barack Obama"},
	{"Massachusetts", "Sorokin, Leo Theodore", "Barack Obama"},
	{"Massachusetts", "Burroughs, Allison Dale", "Barack Obama"},
	{"Massachusetts", "Kelley, Angel", "Joseph R. Biden"},
	{"Massachusetts", "Guzman, Margaret Rose", "Joseph R. Biden"},
	{"Massachusetts", "Joun, Myong Jin", "Joseph R. Biden"},
	{"Massachusetts", "Kobick, Julia Eleanor", "Joseph R. Biden"},
	{"Massachusetts", "Murphy, Brian Edward", "Joseph R. Biden"},
	{"New Hampshire", "Laplante, Joseph Normand", "George W. Bush"},
	{"New Hampshire", "McCafferty, Landya B.", "Barack Obama"},
	{"New Hampshire", "Elliott, Samantha Dowd", "Joseph R. Biden"},
	{"Rhode Island", "McConnell, John James, Jr.", "Barack Obama"},
	{"Rhode Island", "McElroy, Mary Susan", "Donald J. Trump"},
	{"Rhode Island", "DuBose, Melissa Raye", "Joseph R. Biden"},
	{"Puerto Rico", "Delgado-Colón, Aida M.", "George W. Bush"},
	{"Puerto Rico", "Delgado Hernández, Pedro Alberto", "Barack Obama"},
	{"Puerto Rico", "Arias-Marxuach, Raúl Manuel", "Donald J. Trump"},
	{"Puerto Rico", "Carreño-Coll, Silvia Luisa", "Donald J. Trump"},
	{"Puerto Rico", "Antongiorgi-Jordán, María del R.", "Joseph R. Biden"},
	{"Puerto Rico", "Vélez-Rivé, Camille Lizette", "Joseph R. Biden"},
	{"Puerto Rico", "Méndez-Miró, Gina Raquel", "Joseph R. Biden"},
	{"Connecticut", "Shea, Michael P.", "Barack Obama"},
	{"Connecticut", "Bolden, Victor Allen", "Barack Obama"},
	{"Connecticut", "Dooley, Kari Anne", "Donald J. Trump"},
	{"Connecticut", "Nagala, Sarala Vidya", "Joseph R. Biden"},
	{"Connecticut", "Williams, Omar Antonio", "Joseph R. Biden"},
	{"Connecticut", "Oliver, Vernon Dion", "Joseph R. Biden"},
	{"Connecticut", "Russell, Sarah French", "Joseph R. Biden"},
	{"New York, Northern", "D'Agostino, Mae Avila", "Barack Obama"},
	{"New York, Northern", "Sannes, Brenda Kay", "Barack Obama"},
	{"New York, Northern", "Nardacci, Anne Marie", "Joseph R. Biden"},
	{"New York, Northern", "Brindisi, Anthony Joseph", "Joseph R. Biden"},
	{"New York, Northern", "Coombe, Elizabeth Cheryl", "Joseph R. Biden"},
	{"New York, Eastern", "Brodie, Margo Kitsy", "Barack Obama"},
	{"New York, Eastern", "Chen, Pamela Ki Mai", "Barack Obama"},
	{"New York, Eastern", "Donnelly, Ann Marie", "Barack Obama"},
	{"New York, Eastern", "DeArcy Hall, LaShann Moutique", "Barack Obama"},
	{"New York, Eastern", "Kovner, Rachel Peter", "Donald J. Trump"},
	{"New York, Eastern", "Komitee, Eric Ross", "Donald J. Trump"},
	{"New York, Eastern", "Brown, Gary Richard", "Donald J. Trump"},
	{"New York, Eastern", "Gujarati, Diane", "Donald J. Trump"},
	{"New York, Eastern", "Gonzalez, Hector", "Joseph R. Biden"},
	{"New York, Eastern", "Morrison, Nina Rauh", "Joseph R. Biden"},
	{"New York, Eastern", "Merchant, Orelia Eleta", "Joseph R. Biden"},
	{"New York, Eastern", "Choudhury, Nusrat Jahan", "Joseph R. Biden"},
	{"New York, Eastern", "Merle, Natasha Clarise", "Joseph R. Biden"},
	{"New York, Eastern", "Reyes, Ramon Ernesto, Jr.", "Joseph R. Biden"},
	{"New York, Eastern", "Bulsara, Sanket Jayshukh", "Joseph R. Biden"},
	{"New York, Southern", "Koeltl, John George", "William J. Clinton"},
	{"New York, Southern", "Swain, Laura Taylor", "William J. Clinton"},
	{"New York, Southern", "Karas, Kenneth M.", "George W. Bush"},
	{"New York, Southern", "Oetken, James Paul", "Barack Obama"},
	{"New York, Southern", "Engelmayer, Paul Adam", "Barack Obama"},
	{"New York, Southern", "Ramos, Edgardo", "Barack Obama"},
	{"New York, Southern", "Carter, Andrew Lamar, Jr.", "Barack Obama"},
	{"New York, Southern", "Furman, Jesse Matthew", "Barack Obama"},
	{"New York, Southern", "Abrams, Ronnie", "Barack Obama"},
	{"New York, Southern", "Failla, Katherine Polk", "Barack Obama"},
	{"New York, Southern", "Torres, Analisa Nadine", "Barack Obama"},
	{"New York, Southern", "Román, Nelson Stephen", "Barack Obama"},
	{"New York, Southern", "Broderick, Vernon Speede", "Barack Obama"},
	{"New York, Southern", "Woods, Gregory Howard III", "Barack Obama"},
	{"New York, Southern", "Vyskocil, Mary Kay", "Donald J. Trump"},
	{"New York, Southern", "Liman, Lewis Jeffrey", "Donald J. Trump"},
	{"New York, Southern", "Halpern, Philip Morgan", "Donald J. Trump"},
	{"New York, Southern", "Cronan, John Peter", "Donald J. Trump"},
	{"New York, Southern", "Rochon, Jennifer Louise", "Joseph R. Biden"},
	{"New York, Southern", "Rearden, Jennifer Hutchison", "Joseph R. Biden"},
	{"New York, Southern", "Subramanian, Arun Srinivas", "Joseph R. Biden"},
	{"New York, Southern", "Clarke, Jessica Gloria Lynn", "Joseph R. Biden"},
	{"New York, Southern", "Ho, Dale Edwin", "Joseph R. Biden"},
	{"New York, Southern", "Garnett, Margaret M.", "Joseph R. Biden"},
	{"New York, Southern", "Vargas, Jeannette Anne", "Joseph R. Biden"},
	{"New York, Western", "Wolford, Elizabeth Ann", "Barack Obama"},
	{"New York, Western", "Vilardo, Lawrence Joseph", "Barack Obama"},
	{"New York, Western", "Sinatra, John Leonard, Jr.", "Donald J. Trump"},
	{"New York, Western", "Vacca, Meredith Anne", "Joseph R. Biden"},
	{"Vermont", "Reiss, Christina Clair", "Barack Obama"},
	{"Vermont", "Lanthier, Mary Kay", "Joseph R. Biden"},
	{"Delaware", "Connolly, Colm Felix", "Donald J. Trump"},
	{"Delaware", "Noreika, Maryellen", "Donald J. Trump"},
	{"Delaware", "Williams, Gregory Brian", "Joseph R. Biden"},
	{"Delaware", "Hall, Jennifer Lynne", "Joseph R. Biden"},
	{"New Jersey", "Bumb, Renée Marie", "George W. Bush"},
	{"New Jersey", "Wigenton, Susan Davis", "George W. Bush"},
	{"New Jersey", "Cecchi, Claire Claudia", "Barack Obama"},
	{"New Jersey", "Salas, Esther", "Barack Obama"},
	{"New Jersey", "Shipp, Michael Andre", "Barack Obama"},
	{"New Jersey", "Arleo, Madeline Cox", "Barack Obama"},
	{"New Jersey", "Martinotti, Brian R.", "Barack Obama"},
	{"New Jersey", "Neals, Julien Xavier", "Joseph R. Biden"},
	{"New Jersey", "Quraishi, Zahid Nisar", "Joseph R. Biden"},
	{"New Jersey", "O'Hearn, Christine Patricia", "Joseph R. Biden"},
	{"New Jersey", "Williams, Karen McGlashan", "Joseph R. Biden"},
	{"New Jersey", "Castner, Georgette", "Joseph R. Biden"},
	{"New Jersey", "Padin, Evelyn", "Joseph R. Biden"},
	{"New Jersey", "Farbiarz, Michael Etan", "Joseph R. Biden"},
	{"New Jersey", "Kirsch, Robert Andrew", "Joseph R. Biden"},
	{"New Jersey", "Semper, Jamel Ken", "Joseph R. Biden"},
	{"New Jersey", "Kiel, Edward Sunyol", "Joseph R. Biden"},
	{"Pennsylvania, Eastern", "Diamond, Paul Steven", "George W. Bush"},
	{"Pennsylvania, Eastern", "Sánchez, Juan Ramon", "George W. Bush"},
	{"Pennsylvania, Eastern", "Quiñones Alejandro, Nitza Ileana", "Barack Obama"},
	{"Pennsylvania, Eastern", "Schmehl, Jeffrey L.", "Barack Obama"},
	{"Pennsylvania, Eastern", "McHugh, Gerald Austin, Jr.", "Barack Obama"},
	{"Pennsylvania, Eastern", "Beetlestone, Wendy", "Barack Obama"},
	{"Pennsylvania, Eastern", "Kearney, Mark A.", "Barack Obama"},
	{"Pennsylvania, Eastern", "Pappert, Gerald John", "Barack Obama"},
	{"Pennsylvania, Eastern", "Leeson, Joseph F., Jr.", "Barack Obama"},
	{"Pennsylvania, Eastern", "Kenney, Chad Francis, Sr.", "Donald J. Trump"},
	{"Pennsylvania, Eastern", "Wolson, Joshua David", "Donald J. Trump"},
	{"Pennsylvania, Eastern", "Younge, John Milton", "Donald J. Trump"},
	{"Pennsylvania, Eastern", "Marston, Karen Spencer", "Donald J. Trump"},
	{"Pennsylvania, Eastern", "Gallagher, John Michael", "Donald J. Trump"},
	{"Pennsylvania, Eastern", "Perez, Mia Roberts", "Joseph R. Biden"},
	{"Pennsylvania, Eastern", "Hodge, Kelley Brisbon", "Joseph R. Biden"},
	{"Pennsylvania, Eastern", "Murphy, John Frank", "Joseph R. Biden"},
	{"Pennsylvania, Eastern", "Scott, Kai Niambi", "Joseph R. Biden"},
	{"Pennsylvania, Eastern", "Costello, Mary Kathleen", "Joseph R. Biden"},
	{"Pennsylvania, Eastern", "Henry, Catherine", "Joseph R. Biden"},
	{"Pennsylvania, Eastern", "Weilheimer, Gail Allison", "Joseph R. Biden"},
	{"Pennsylvania, Eastern", "Pozos, Antonio Miguel", "Donald J. Trump"},
	{"Pennsylvania, Middle", "Brann, Matthew William", "Barack Obama"},
	{"Pennsylvania, Middle", "Wilson, Jennifer Philpott", "Donald J. Trump"},
	{"Pennsylvania, Middle", "Munley, Julia Kathleen", "Joseph R. Biden"},
	{"Pennsylvania, Middle", "Mehalchick, Karoline", "Joseph R. Biden"},
	{"Pennsylvania, Middle", "Saporito, Joseph Francis, Jr.", "Joseph R. Biden"},
	{"Pennsylvania, Middle", "Neary, Keli Marie", "Joseph R. Biden"},
	{"Pennsylvania, Western", "Bissoon, Cathy", "Barack Obama"},
	{"Pennsylvania, Western", "Hornak, Mark Raymond", "Barack Obama"},
	{"Pennsylvania, Western", "Baxter, Susan Paradise", "Donald J. Trump"},
	{"Pennsylvania, Western", "Horan, Marilyn Jean", "Donald J. Trump"},
	{"Pennsylvania, Western", "Ranjan, J. Nicholas", "Donald J. Trump"},
	{"Pennsylvania, Western", "Stickman, William Shaw IV", "Donald J. Trump"},
	{"Pennsylvania, Western", "Haines, Stephanie Lou", "Donald J. Trump"},
	{"Pennsylvania, Western", "Colville, Robert John", "Donald J. Trump"},
	{"Pennsylvania, Western", "Hardy, William Scott", "Donald J. Trump"},
	{"Pennsylvania, Western", "Wiegand, Christy Criswell", "Donald J. Trump"},
	{"Maryland", "Russell, George Levi III", "Barack Obama"},
	{"Maryland", "Chuang, Theodore David", "Barack Obama"},
	{"Maryland", "Xinis, Paula", "Barack Obama"},
	{"Maryland", "Gallagher, Stephanie Agli", "Donald J. Trump"},
	{"Maryland", "Boardman, Deborah Lynn", "Joseph R. Biden"},
	{"Maryland", "Griggsby, Lydia Kay", "Joseph R. Biden"},
	{"Maryland", "Rubin, Julie Rebecca", "Joseph R. Biden"},
	{"Maryland", "Hurson, Brendan Abell", "Joseph R. Biden"},
	{"Maryland", "Maddox, Matthew James", "Joseph R. Biden"},
	{"Maryland", "Abelson, Adam Ben", "Joseph R. Biden"},
	{"North Carolina, Eastern", "Boyle, Terrence William", "Ronald Reagan"},
	{"North Carolina, Eastern", "Flanagan, Louise W.", "George W. Bush"},
	{"North Carolina, Eastern", "Dever, James C. III", "George W. Bush"},
	{"North Carolina, Eastern", "Myers, Richard Ernest II", "Donald J. Trump"},
	{"North Carolina, Middle", "Osteen, William Lindsay, Jr.", "George W. Bush"},
	{"North Carolina, Middle", "Schroeder, Thomas D.", "George W. Bush"},
	{"North Carolina, Middle", "Bragdon, David Alan", "Donald J. Trump"},
	{"North Carolina, Middle", "Freeman, Lindsey Ann", "Donald J. Trump"},
	{"North Carolina, Western", "Reidinger, Martin Karl", "George W. Bush"},
	{"North Carolina, Western", "Cogburn, Max Oliver, Jr.", "Barack Obama"},
	{"North Carolina, Western", "Bell, Kenneth Davis, Sr.", "Donald J. Trump"},
	{"North Carolina, Western", "Rodriguez, Susan Courtwright", "Donald J. Trump"},
	{"North Carolina, Western", "Orso, Matthew Emile", "Donald J. Trump"},
	{"South Carolina", "Norton, David C.", "George H.W. Bush"},
	{"South Carolina", "Gergel, Richard Mark", "Barack Obama"},
	{"South Carolina", "Lewis, Mary Geiger", "Barack Obama"},
	{"South Carolina", "Hendricks, Bruce Howe", "Barack Obama"},
	{"South Carolina", "Coggins, Donald Cecil, Jr.", "Donald J. Trump"},
	{"South Carolina", "Lydon, Sherri Allen", "Donald J. Trump"},
	{"South Carolina", "Dawson, Joseph III", "Donald J. Trump"},
	{"South Carolina", "Austin, Jacquelyn Denise", "Joseph R. Biden"},
	{"South Carolina", "Clarke, Sheria Akins", "Donald J. Trump"},
	{"Virginia, Eastern", "Brinkema, Leonie M.", "William J. Clinton"},
	{"Virginia, Eastern", "Davis, Mark Steven", "George W. Bush"},
	{"Virginia, Eastern", "Lauck, M[ary] Hannah", "Barack Obama"},
	{"Virginia, Eastern", "Alston, Rossie David, Jr.", "Donald J. Trump"},
	{"Virginia, Eastern", "Novak, David John", "Donald J. Trump"},
	{"Virginia, Eastern", "Young, Roderick Charles", "Donald J. Trump"},
	{"Virginia, Eastern", "Giles, Patricia Tolliver", "Joseph R. Biden"},
	{"Virginia, Eastern", "Nachmanoff, Michael Stefan", "Joseph R. Biden"},
	{"Virginia, Eastern", "Hanes, Elizabeth Wilson", "Joseph R. Biden"},
	{"Virginia, Eastern", "Walker, Jamar Kentrell", "Joseph R. Biden"},
	{"Virginia, Western", "Dillon, Elizabeth Kay", "Barack Obama"},
	{"Virginia, Western", "Cullen, Thomas Tullidge", "Donald J. Trump"},
	{"Virginia, Western", "Ballou, Robert Stewart", "Joseph R. Biden"},
	{"Virginia, Western", "Yoon, Jasmine Hyejung", "Joseph R. Biden"},
	{"West Virginia, Northern", "Bailey, John Preston", "George W. Bush"},
	{"West Virginia, Northern", "Groh, Gina Marie", "Barack Obama"},
	{"West Virginia, Northern", "Kleeh, Thomas Shawn", "Donald J. Trump"},
	{"West Virginia, Southern", "Goodwin, Joseph Robert", "William J. Clinton"},
	{"West Virginia, Southern", "Chambers, Robert Charles", "William J. Clinton"},
	{"West Virginia, Southern", "Johnston, Thomas E.", "George W. Bush"},
	{"West Virginia, Southern", "Berger, Irene Cornelia", "Barack Obama"},
	{"West Virginia, Southern", "Volk, Frank William", "Donald J. Trump"},
	{"Louisiana, Eastern", "Zainey, Jay C.", "George W. Bush"},
	{"Louisiana, Eastern", "Brown, Nannette Jolivette", "Barack Obama"},
	{"Louisiana, Eastern", "Milazzo, Jane Margaret Triche", "Barack Obama"},
	{"Louisiana, Eastern", "Morgan, Susie", "Barack Obama"},
	{"Louisiana, Eastern", "Ashe, Barry Weldon", "Donald J. Trump"},
	{"Louisiana, Eastern", "Vitter, Wendy Baldwin", "Donald J. Trump"},
	{"Louisiana, Eastern", "Guidry, Greg Gerard", "Donald J. Trump"},
	{"Louisiana, Eastern", "Papillion, Darrel James", "Joseph R. Biden"},
	{"Louisiana, Eastern", "Long, Brandon Scott", "Joseph R. Biden"},
	{"Louisiana, Eastern", "Crain, William Jerrol", "Donald J. Trump"},
	{"Louisiana, Eastern", "St. John, Anna Elizabeth Wagner", "Donald J. Trump"},
	{"Louisiana, Middle", "Jackson, Brian Anthony", "Barack Obama"},
	{"Louisiana, Middle", "Dick, Shelly Deckert", "Barack Obama"},
	{"Louisiana, Middle", "deGravelles, John Wheadon", "Barack Obama"},
	{"Louisiana, Western", "Hicks, S. Maurice, Jr.", "George W. Bush"},
	{"Louisiana, Western", "Doughty, Terry Alvin", "Donald J. Trump"},
	{"Louisiana, Western", "Summerhays, Robert Rees", "Donald J. Trump"},
	{"Louisiana, Western", "Cain, James David, Jr.", "Donald J. Trump"},
	{"Louisiana, Western", "Joseph, David Cleveland", "Donald J. Trump"},
	{"Louisiana, Western", "Edwards, Jerry, Jr.", "Joseph R. Biden"},
	{"Louisiana, Western", "Van Hook, Alexander Coker", "Donald J. Trump"},
	{"Mississippi, Northern", "Brown, Debra Marie", "Barack Obama"},
	{"Mississippi, Northern", "Chamberlin, Robert Porter", "Donald J. Trump"},
	{"Mississippi, Northern", "Maxwell, James Donald II", "Donald J. Trump"},
	{"Mississippi, Southern", "Wingate, Henry Travillion", "Ronald Reagan"},
	{"Mississippi, Southern", "Jordan, Daniel Porter III", "George W. Bush"},
	{"Mississippi, Southern", "Ozerden, Halil Suleyman", "George W. Bush"},
	{"Mississippi, Southern", "Reeves, Carlton Wayne", "Barack Obama"},
	{"Mississippi, Southern", "Johnson, Kristi Haskins", "Donald J. Trump"},
	{"Mississippi, Southern", "McNeel, Taylor Brantley", "Donald J. Trump"},
	{"Texas, Northern", "Lindsay, Sam A.", "William J. Clinton"},
	{"Texas, Northern", "Kinkeade, James E.", "George W. Bush"},
	{"Texas, Northern", "O'Connor, Reed Charles", "George W. Bush"},
	{"Texas, Northern", "Scholer, Karen Gren", "Donald J. Trump"},
	{"Texas, Northern", "Kacsmaryk, Matthew Joseph", "Donald J. Trump"},
	{"Texas, Northern", "Pittman, Mark Timothy", "Donald J. Trump"},
	{"Texas, Northern", "Starr, Brantley David", "Donald J. Trump"},
	{"Texas, Northern", "Hendrix, James Wesley", "Donald J. Trump"},
	{"Texas, Northern", "Brown, Ada Elene", "Donald J. Trump"},
	{"Texas, Northern", "Mitchell, Kasdin Miller", "Donald J. Trump"},
	{"Texas, Northern", "Coker, Courtney Leigh", "Donald J. Trump"},
	{"Texas, Eastern", "Crone, Marcia A.", "George W. Bush"},
	{"Texas, Eastern", "Gilstrap, James Rodney", "Barack Obama"},
	{"Texas, Eastern", "Mazzant, Amos Louis III", "Barack Obama"},
	{"Texas, Eastern", "Schroeder, Robert William III", "Barack Obama"},
	{"Texas, Eastern", "Kernodle, Jeremy Daniel", "Donald J. Trump"},
	{"Texas, Eastern", "Barker, J. Campbell", "Donald J. Trump"},
	{"Texas, Eastern", "Truncale, Michael Joseph", "Donald J. Trump"},
	{"Texas, Eastern", "Jordan, Sean D.", "Donald J. Trump"},
	{"Texas, Southern", "Ellison, Keith P.", "William J. Clinton"},
	{"Texas, Southern", "Crane, Randy", "George W. Bush"},
	{"Texas, Southern", "Saldaña, Diana", "Barack Obama"},
	{"Texas, Southern", "Ramos, Nelva Gonzales", "Barack Obama"},
	{"Texas, Southern", "Garcia Marmolejo, Marina", "Barack Obama"},
	{"Texas, Southern", "Bennett, Alfred Homer", "Barack Obama"},
	{"Texas, Southern", "Hanks, George Carol, Jr.", "Barack Obama"},
	{"Texas, Southern", "Olvera, Jose Rolando, Jr.", "Barack Obama"},
	{"Texas, Southern", "Rodriguez, Fernando, Jr.", "Donald J. Trump"},
	{"Texas, Southern", "Morales, David Steven", "Donald J. Trump"},
	{"Texas, Southern", "Brown, Jeffrey Vincent", "Donald J. Trump"},
	{"Texas, Southern", "Eskridge, Charles R. III", "Donald J. Trump"},
	{"Texas, Southern", "Tipton, Drew Barnett", "Donald J. Trump"},
	{"Texas, Southern", "Kazen, John Andrew", "Joseph R. Biden"},
	{"Texas, Southern", "Ganjei, Nicholas Jon", "Donald J. Trump"},
	{"Texas, Southern", "Marck, John George Edward", "Donald J. Trump"},
	{"Texas, Southern", "Jones, Arthur Roberts", "Donald J. Trump"},
	{"Texas, Southern", "Colmenero, Angela Veronica", "Donald J. Trump"},
	{"Texas, Southern", "Bennett, Richard Wesley", "Donald J. Trump"},
	{"Texas, Western", "Biery, Samuel Frederick, Jr.", "William J. Clinton"},
	{"Texas, Western", "Garcia, Orlando Luis", "William J. Clinton"},
	{"Texas, Western", "Moses, Alia", "George W. Bush"},
	{"Texas, Western", "Cardone, Kathleen", "George W. Bush"},
	{"Texas, Western", "Rodriguez, Xavier", "George W. Bush"},
	{"Texas, Western", "Pitman, Robert Lee", "Barack Obama"},
	{"Texas, Western", "Counts, Walter David III", "Donald J. Trump"},
	{"Texas, Western", "Pulliam, Jason Kenneth", "Donald J. Trump"},
	{"Texas, Western", "Schydlower, Leon", "Joseph R. Biden"},
	{"Texas, Western", "Gonzalez, Ernest", "Joseph R. Biden"},
	{"Texas, Western", "Wolfe, Christopher Robert", "Donald J. Trump"},
	{"Texas, Western", "Davis, Andrew Bray", "Donald J. Trump"},
	{"Kentucky, Eastern", "Caldwell, Karen K.", "George W. Bush"},
	{"Kentucky, Eastern", "Bunning, David L.", "George W. Bush"},
	{"Kentucky, Eastern", "Wier, Robert Earl", "Donald J. Trump"},
	{"Kentucky, Eastern", "Meredith, Stephen Chad", "Donald J. Trump"},
	{"Kentucky, Western", "Stivers, Gregory N.", "Barack Obama"},
	{"Kentucky, Western", "Hale, David Jason", "Barack Obama"},
	{"Kentucky, Western", "Jennings, Rebecca Grady", "Donald J. Trump"},
	{"Kentucky, Western", "Beaton, Benjamin Joel", "Donald J. Trump"},
	{"Kentucky, Eastern and Western", "Boom, Claria Horn", "Donald J. Trump"},
	{"Michigan, Eastern", "Ludington, Thomas Lamson", "George W. Bush"},
	{"Michigan, Eastern", "Murphy, Stephen Joseph III", "George W. Bush"},
	{"Michigan, Eastern", "Goldsmith, Mark Allan", "Barack Obama"},
	{"Michigan, Eastern", "Berg, Terrence George", "Barack Obama"},
	{"Michigan, Eastern", "Leitman, Matthew Frederick", "Barack Obama"},
	{"Michigan, Eastern", "Levy, Judith Ellen", "Barack Obama"},
	{"Michigan, Eastern", "Michelson, Laurie Jill", "Barack Obama"},
	{"Michigan, Eastern", "Parker, Linda Vivienne", "Barack Obama"},
	{"Michigan, Eastern", "Kumar, Shalina Deborah", "Joseph R. Biden"},
	{"Michigan, Eastern", "Behm, Frances Kay", "Joseph R. Biden"},
	{"Michigan, Eastern", "Grey, Jonathan James Canada", "Joseph R. Biden"},
	{"Michigan, Eastern", "DeClercq, Susan Kim", "Joseph R. Biden"},
	{"Michigan, Eastern", "McMillion, Brandy Renée", "Joseph R. Biden"},
	{"Michigan, Eastern", "White, Robert Jerome", "Joseph R. Biden"},
	{"Michigan, Eastern", "Martin, Michael Craig", "Donald J. Trump"},
	{"Michigan, Western", "Maloney, Paul Lewis", "George W. Bush"},
	{"Michigan, Western", "Jonker, Robert James", "George W. Bush"},
	{"Michigan, Western", "Jarbou, Hala Yalda", "Donald J. Trump"},
	{"Michigan, Western", "Beckering, Jane Marie", "Joseph R. Biden"},
	{"Ohio, Northern", "Adams, John R.", "George W. Bush"},
	{"Ohio, Northern", "Lioi, Sara Elizabeth", "George W. Bush"},
	{"Ohio, Northern", "Pearson, Benita Yalonda", "Barack Obama"},
	{"Ohio, Northern", "Helmick, Jeffrey James", "Barack Obama"},
	{"Ohio, Northern", "Barker, Pamela Ann", "Donald J. Trump"},
	{"Ohio, Northern", "Knepp, James Ray II", "Donald J. Trump"},
	{"Ohio, Northern", "Calabrese, J. Philip", "Donald J. Trump"},
	{"Ohio, Northern", "Brennan, Bridget Meehan", "Joseph R. Biden"},
	{"Ohio, Northern", "Fleming, Charles Esque", "Joseph R. Biden"},
	{"Ohio, Northern", "Ruiz, David Augustin", "Joseph R. Biden"},
	{"Ohio, Northern", "Hendershot, Michael Jason", "Donald J. Trump"},
	{"Ohio, Southern", "Sargus, Edmund A., Jr.", "William J. Clinton"},
	{"Ohio, Southern", "Marbley, Algenon L.", "William J. Clinton"},
	{"Ohio, Southern", "Morrison, Sarah Daggett", "Donald J. Trump"},
	{"Ohio, Southern", "Cole, Douglas Russell", "Donald J. Trump"},
	{"Ohio, Southern", "McFarland, Matthew Walden", "Donald J. Trump"},
	{"Ohio, Southern", "Newman, Michael Jay", "Donald J. Trump"},
	{"Ohio, Southern", "Hopkins, Jeffery Paul", "Joseph R. Biden"},
	{"Ohio, Southern", "Byrne, Matthew Richard", "Donald J. Trump"},
	{"Tennessee, Eastern", "McDonough, Travis Randall", "Barack Obama"},
	{"Tennessee, Eastern", "Corker, Clifton Leland", "Donald J. Trump"},
	{"Tennessee, Eastern", "Atchley, Charles Edward, Jr.", "Donald J. Trump"},
	{"Tennessee, Eastern", "Crytzer, Katherine Amber", "Donald J. Trump"},
	{"Tennessee, Middle", "Trauger, Aleta Arthur", "William J. Clinton"},
	{"Tennessee, Middle", "Crenshaw, Waverly David, Jr.", "Barack Obama"},
	{"Tennessee, Middle", "Campbell, William Lynn, Jr.", "Donald J. Trump"},
	{"Tennessee, Middle", "Richardson, Eli Jeremy", "Donald J. Trump"},
	{"Tennessee, Western", "Anderson, Stanley Thomas", "George W. Bush"},
	{"Tennessee, Western", "Lipman, Sheryl Halle", "Barack Obama"},
	{"Tennessee, Western", "Parker, Thomas Lee Robinson", "Donald J. Trump"},
	{"Tennessee, Western", "Norris, Mark Saalfield, Sr.", "Donald J. Trump"},
	{"Tennessee, Western", "Lea, Brian Charles", "Donald J. Trump"},
	{"Illinois, Northern", "Kendall, Virginia Mary", "George W. Bush"},
	{"Illinois, Northern", "Dow, Robert Michael, Jr.", "George W. Bush"},
	{"Illinois, Northern", "Coleman, Sharon Johnson", "Barack Obama"},
	{"Illinois, Northern", "Chang, Edmond E-Min", "Barack Obama"},
	{"Illinois, Northern", "Ellis, Sara Lee", "Barack Obama"},
	{"Illinois, Northern", "Wood, Andrea Robin", "Barack Obama"},
	{"Illinois, Northern", "Shah, Manish Suresh", "Barack Obama"},
	{"Illinois, Northern", "Alonso, Jorge Luis", "Barack Obama"},
	{"Illinois, Northern", "Blakey, John Robert", "Barack Obama"},
	{"Illinois, Northern", "Pacold, Martha Maria", "Donald J. Trump"},
	{"Illinois, Northern", "Rowland, Mary Margaret", "Donald J. Trump"},
	{"Illinois, Northern", "Seeger, Steven Charles", "Donald J. Trump"},
	{"Illinois, Northern", "Kness, John Fitzgerald", "Donald J. Trump"},
	{"Illinois, Northern", "Johnston, Iain David", "Donald J. Trump"},
	{"Illinois, Northern", "Valderrama, Franklin Ulyses", "Donald J. Trump"},
	{"Illinois, Northern", "Jenkins, Lindsay Clayton", "Joseph R. Biden"},
	{"Illinois, Northern", "Hunt, LaShonda Annette", "Joseph R. Biden"},
	{"Illinois, Northern", "Daniel, Jeremy Christen", "Joseph R. Biden"},
	{"Illinois, Northern", "Cummings, Jeffrey Irvine", "Joseph R. Biden"},
	{"Illinois, Northern", "Harjani, Sunil Ramesh", "Joseph R. Biden"},
	{"Illinois, Northern", "Alexakis, Georgia Nick", "Joseph R. Biden"},
	{"Illinois, Northern", "Perry, April Michelle", "Joseph R. Biden"},
	{"Illinois, Central", "Darrow, Sara Lynn", "Barack Obama"},
	{"Illinois, Central", "Bruce, Colin Stirling", "Barack Obama"},
	{"Illinois, Central", "Lawless, Colleen Rae", "Joseph R. Biden"},
	{"Illinois, Central", "Hawley, Jonathan Eugene", "Joseph R. Biden"},
	{"Illinois, Southern", "Rosenstengel, Nancy Jo", "Barack Obama"},
	{"Illinois, Southern", "Yandle, Staci Michelle", "Barack Obama"},
	{"Illinois, Southern", "McGlynn, Stephen Patrick", "Donald J. Trump"},
	{"Illinois, Southern", "Dugan, David Wayne", "Donald J. Trump"},
	{"Indiana, Northern", "Simon, Philip P.", "George W. Bush"},
	{"Indiana, Northern", "Brady, Holly Ann", "Donald J. Trump"},
	{"Indiana, Northern", "Leichty, Damon Ray", "Donald J. Trump"},
	{"Indiana, Northern", "Brisco, Cristal C.", "Joseph R. Biden"},
	{"Indiana, Northern", "Lund, Gretchen Suzanne", "Joseph R. Biden"},
	{"Indiana, Southern", "Pratt, Tanya Walton", "Barack Obama"},
	{"Indiana, Southern", "Sweeney, James Russell II", "Donald J. Trump"},
	{"Indiana, Southern", "Hanlon, James Patrick", "Donald J. Trump"},
	{"Indiana, Southern", "Brookman, Matthew Paul", "Joseph R. Biden"},
	{"Indiana, Southern", "Olson, Justin Ross", "Donald J. Trump"},
	{"Wisconsin, Eastern", "Stadtmueller, Joseph Peter", "Ronald Reagan"},
	{"Wisconsin, Eastern", "Adelman, Lynn S.", "William J. Clinton"},
	{"Wisconsin, Eastern", "Pepper, Pamela", "Barack Obama"},
	{"Wisconsin, Eastern", "Ludwig, Brett Harry", "Donald J. Trump"},
	{"Wisconsin, Eastern", "Conway, Byron Browning", "Joseph R. Biden"},
	{"Wisconsin, Western", "Conley, William Martin", "Barack Obama"},
	{"Wisconsin, Western", "Peterson, James Donald", "Barack Obama"},
	{"Arkansas, Eastern", "Miller, Brian Stacy", "George W. Bush"},
	{"Arkansas, Eastern", "Marshall, Denzil Price, Jr.", "Barack Obama"},
	{"Arkansas, Eastern", "Baker, Kristine Gerhard", "Barack Obama"},
	{"Arkansas, Eastern", "Moody, James Maxwell, Jr.", "Barack Obama"},
	{"Arkansas, Eastern", "Rudofsky, Lee Philip", "Donald J. Trump"},
	{"Arkansas, Western", "Brooks, Timothy Lloyd", "Barack Obama"},
	{"Arkansas, Western", "Fowlkes, David Clay Wilkerson", "Donald J. Trump"},
	{"Arkansas, Western", "Shepherd, John Thomas", "Donald J. Trump"},
	{"Iowa, Northern", "Strand, Leonard Terry", "Barack Obama"},
	{"Iowa, Northern", "Williams, Charles Joseph", "Donald J. Trump"},
	{"Iowa, Southern", "Rose, Stephanie Marie", "Barack Obama"},
	{"Iowa, Southern", "Ebinger, Rebecca Goodgame", "Barack Obama"},
	{"Iowa, Southern", "Locher, Stephen Henley", "Joseph R. Biden"},
	{"Minnesota", "Tostrud, Eric Christian", "Donald J. Trump"},
	{"Minnesota", "Brasel, Nancy Ellen", "Donald J. Trump"},
	{"Minnesota", "Menendez, Katherine Marie", "Joseph R. Biden"},
	{"Minnesota", "Blackwell, Jerry Wayne", "Joseph R. Biden"},
	{"Minnesota", "Bryan, Jeffrey Marc", "Joseph R. Biden"},
	{"Minnesota", "Provinzino, Laura Margarete", "Joseph R. Biden"},
	{"Missouri, Eastern", "Autrey, Henry Edward", "George W. Bush"},
	{"Missouri, Eastern", "Clark, Stephen Robert, Sr.", "Donald J. Trump"},
	{"Missouri, Eastern", "Pitlyk, Sarah Elizabeth", "Donald J. Trump"},
	{"Missouri, Eastern", "Schelp, Matthew Thomas", "Donald J. Trump"},
	{"Missouri, Eastern", "Stevens, Cristian Matthew", "Donald J. Trump"},
	{"Missouri, Eastern", "Bluestone, Zachary Maxwell", "Donald J. Trump"},
	{"Missouri, Eastern", "Lanahan, Maria Ann", "Donald J. Trump"},
	{"Missouri, Western", "Kays, David Gregory", "George W. Bush"},
	{"Missouri, Western", "Phillips, Mary Elizabeth", "Barack Obama"},
	{"Missouri, Western", "Bough, Stephen Rogers", "Barack Obama"},
	{"Missouri, Western", "Ketchmark, Roseann Ambrosia", "Barack Obama"},
	{"Missouri, Western", "Benton, Megan Blair", "Donald J. Trump"},
	{"Missouri, Eastern and Western", "Wimes, Brian Curtis", "Barack Obama"},
	{"Missouri, Eastern and Western", "Divine, Joshua Michael", "Donald J. Trump"},
	{"Nebraska", "Rossiter, Robert F., Jr.", "Barack Obama"},
	{"Nebraska", "Buescher, Brian Craig", "Donald J. Trump"},
	{"Nebraska", "Bazis, Susan Mason", "Joseph R. Biden"},
	{"North Dakota", "Welte, Peter David", "Donald J. Trump"},
	{"South Dakota", "Lange, Roberto Antonio", "Barack Obama"},
	{"South Dakota", "Schulte, Eric Claude", "Joseph R. Biden"},
	{"South Dakota", "Theeler, Camela Catherine", "Joseph R. Biden"},
	{"Alaska", "Gleason, Sharon Louise", "Barack Obama"},
	{"Alaska", "Peterson, Aaron Christian", "Donald J. Trump"},
	{"Arizona", "Zipps, Jennifer Guerin", "Barack Obama"},
	{"Arizona", "Humetewa, Diane Joyce", "Barack Obama"},
	{"Arizona", "Logan, Steven Paul", "Barack Obama"},
	{"Arizona", "Tuchi, John Joseph", "Barack Obama"},
	{"Arizona", "Márquez, Rosemary", "Barack Obama"},
	{"Arizona", "Lanza, Dominic William", "Donald J. Trump"},
	{"Arizona", "Brnovich, Susan Marie", "Donald J. Trump"},
	{"Arizona", "Liburdi, Michael Thomas", "Donald J. Trump"},
	{"Arizona", "Rash, Scott Hugh", "Donald J. Trump"},
	{"Arizona", "Hinderaker, John Charles", "Donald J. Trump"},
	{"Arizona", "Lanham, Krissa Marie", "Joseph R. Biden"},
	{"Arizona", "Martinez, Angela Marie", "Joseph R. Biden"},
	{"Arizona", "Desai, Sharad Harshad", "Joseph R. Biden"},
	{"California, Northern", "Seeborg, Richard G.", "Barack Obama"},
	{"California, Northern", "Rogers, Yvonne Gonzalez", "Barack Obama"},
	{"California, Northern", "Tigar, Jon Steven", "Barack Obama"},
	{"California, Northern", "Donato, James", "Barack Obama"},
	{"California, Northern", "Freeman, Beth Labson", "Barack Obama"},
	{"California, Northern", "Chhabria, Vince Girdhari", "Barack Obama"},
	{"California, Northern", "Gilliam, Haywood Stirling, Jr.", "Barack Obama"},
	{"California, Northern", "Corley, Jacqueline Scott", "Joseph R. Biden"},
	{"California, Northern", "Thompson, Trina Lynn", "Joseph R. Biden"},
	{"California, Northern", "Martinez-Olguin, Araceli", "Joseph R. Biden"},
	{"California, Northern", "Pitts, Patrick Casey", "Joseph R. Biden"},
	{"California, Northern", "Lin, Rita Faye", "Joseph R. Biden"},
	{"California, Northern", "Lee, Eumi Kim", "Joseph R. Biden"},
	{"California, Northern", "Wise, Noël", "Joseph R. Biden"},
	{"California, Eastern", "Nunley, Troy Lynne", "Barack Obama"},
	{"California, Eastern", "Drozd, Dale Alan", "Barack Obama"},
	{"California, Eastern", "Thurston, Jennifer Leigh", "Joseph R. Biden"},
	{"California, Eastern", "Calabretta, Daniel Joe Powell", "Joseph R. Biden"},
	{"California, Eastern", "Sherriff, Kirk Edward", "Joseph R. Biden"},
	{"California, Eastern", "Coggins, Dena Michaela", "Joseph R. Biden"},
	{"California, Central", "Wilson, Stephen Victor", "Ronald Reagan"},
	{"California, Central", "Carter, David O.", "William J. Clinton"},
	{"California, Central", "Anderson, Percy", "George W. Bush"},
	{"California, Central", "Walter, John F.", "George W. Bush"},
	{"California, Central", "Klausner, Robert Gary", "George W. Bush"},
	{"California, Central", "Wright, Otis D. II", "George W. Bush"},
	{"California, Central", "Gee, Dolly Maizie", "Barack Obama"},
	{"California, Central", "Fitzgerald, Michael Walter", "Barack Obama"},
	{"California, Central", "Bernal, Jesus Gilberto", "Barack Obama"},
	{"California, Central", "Olguin, Fernando Manzano", "Barack Obama"},
	{"California, Central", "Birotte, Andre, Jr.", "Barack Obama"},
	{"California, Central", "Blumenfeld, Stanley, Jr.", "Donald J. Trump"},
	{"California, Central", "Holcomb, John William", "Donald J. Trump"},
	{"California, Central", "Scarsi, Mark Christopher", "Donald J. Trump"},
	{"California, Central", "Aenlle-Rocha, Fernando Lazaro", "Donald J. Trump"},
	{"California, Central", "Frimpong, Maame Ewusi-Mensah", "Joseph R. Biden"},
	{"California, Central", "Slaughter, Fred Wallace", "Joseph R. Biden"},
	{"California, Central", "Sykes, Sunshine Suzanne", "Joseph R. Biden"},
	{"California, Central", "Garnett, Sherilyn Peace", "Joseph R. Biden"},
	{"California, Central", "Hsu, Wesley Liu", "Joseph R. Biden"},
	{"California, Central", "Vera, Hernán Diego", "Joseph R. Biden"},
	{"California, Central", "Kato, Kenly Kiya", "Joseph R. Biden"},
	{"California, Central", "Almadani, Monica Ramirez", "Joseph R. Biden"},
	{"California, Central", "Court, Michelle Williams", "Joseph R. Biden"},
	{"California, Central", "Hwang, Anne", "Joseph R. Biden"},
	{"California, Central", "Valenzuela Dixon, Cynthia", "Joseph R. Biden"},
	{"California, Central", "Murillo, Serena Raquel", "Joseph R. Biden"},
	{"California, Southern", "Sabraw, Dana Makoto", "George W. Bush"},
	{"California, Southern", "Sammartino, Janis Lynn", "George W. Bush"},
	{"California, Southern", "Bencivengo, Cathy Ann", "Barack Obama"},
	{"California, Southern", "Bashant, Cynthia Ann", "Barack Obama"},
	{"California, Southern", "Robinson, Todd Wallace", "Donald J. Trump"},
	{"California, Southern", "Lopez, Linda", "Joseph R. Biden"},
	{"California, Southern", "Ohta, Jinsook", "Joseph R. Biden"},
	{"California, Southern", "Montenegro, Ruth Bermudez", "Joseph R. Biden"},
	{"California, Southern", "Huie, Robert Steven", "Joseph R. Biden"},
	{"California, Southern", "Schopler, Andrew George", "Joseph R. Biden"},
	{"California, Southern", "Simmons, James Edward, Jr.", "Joseph R. Biden"},
	{"California, Southern", "Cheeks, Benjamin Jerome", "Joseph R. Biden"},
	{"Hawaii", "Watson, Derrick Kahala", "Barack Obama"},
	{"Hawaii", "Otake, Jill Aiko", "Donald J. Trump"},
	{"Hawaii", "Smith, Micah William Janso", "Joseph R. Biden"},
	{"Hawaii", "Park, Shanlyn Alohakeao Souza", "Joseph R. Biden"},
	{"Idaho", "Nye, David Charles", "Donald J. Trump"},
	{"Idaho", "Brailsford, Amanda Kathleen", "Joseph R. Biden"},
	{"Montana", "Morris, Brian Matthew", "Barack Obama"},
	{"Montana", "Mercer, William Walter", "Donald J. Trump"},
	{"Montana", "Lane, Kathleen Smithgall", "Donald J. Trump"},
	{"Nevada", "Navarro, Gloria Maria", "Barack Obama"},
	{"Nevada", "Du, Miranda Mai", "Barack Obama"},
	{"Nevada", "Gordon, Andrew Patrick", "Barack Obama"},
	{"Nevada", "Dorsey, Jennifer Anna", "Barack Obama"},
	{"Nevada", "Boulware, Richard Franklin II", "Barack Obama"},
	{"Nevada", "Silva, Cristina Dionne", "Joseph R. Biden"},
	{"Nevada", "Traum, Anne Rachel", "Joseph R. Biden"},
	{"Oregon", "Simon, Michael H.", "Barack Obama"},
	{"Oregon", "McShane, Michael Jerome", "Barack Obama"},
	{"Oregon", "Immergut, Karin Johanna", "Donald J. Trump"},
	{"Oregon", "Nelson, Adrienne Camille", "Joseph R. Biden"},
	{"Oregon", "Baggio, Amy Margaret", "Joseph R. Biden"},
	{"Oregon", "Kasubhai, Mustafa Taher", "Joseph R. Biden"},
	{"Washington, Eastern", "Rice, Thomas Owen", "Barack Obama"},
	{"Washington, Eastern", "Bastian, Stanley Allen", "Barack Obama"},
	{"Washington, Eastern", "Dimke, Mary Katherine", "Joseph R. Biden"},
	{"Washington, Eastern", "Pennell, Rebecca Louise", "Joseph R. Biden"},
	{"Washington, Western", "Estudillo, David", "Joseph R. Biden"},
	{"Washington, Western", "Lin, Tana", "Joseph R. Biden"},
	{"Washington, Western", "King, Lauren Jennifer", "Joseph R. Biden"},
	{"Washington, Western", "Chun, John Hyungseung", "Joseph R. Biden"},
	{"Washington, Western", "Whitehead, Jamal Norman", "Joseph R. Biden"},
	{"Washington, Western", "Cartwright, Tiffany Mae", "Joseph R. Biden"},
	{"Washington, Western", "Evanson, Kymberly Kathryn", "Joseph R. Biden"},
	{"Colorado", "Brimmer, Philip A.", "George W. Bush"},
	{"Colorado", "Rodriguez, Regina Marie", "Joseph R. Biden"},
	{"Colorado", "Sweeney, Charlotte Noelle", "Joseph R. Biden"},
	{"Colorado", "Wang, Nina Nin-Yuen", "Joseph R. Biden"},
	{"Colorado", "Gallagher, Gordon Paul", "Joseph R. Biden"},
	{"Colorado", "Crews, S. Kato", "Joseph R. Biden"},
	{"Kansas", "Broomes, John Wesley", "Donald J. Trump"},
	{"Kansas", "Teeter, Holly Lou", "Donald J. Trump"},
	{"Kansas", "Crouse, Toby Jon", "Donald J. Trump"},
	{"Kansas", "Kuhlman, Jeffrey Marion", "Donald J. Trump"},
	{"Kansas", "Mattivi, Anthony Wayne", "Donald J. Trump"},
	{"Kansas", "Powell, Anthony John", "Donald J. Trump"},
	{"New Mexico", "Gonzales, Kenneth John", "Barack Obama"},
	{"New Mexico", "Riggs, Kea Whetzal", "Donald J. Trump"},
	{"New Mexico", "Strickland, Margaret Irene", "Joseph R. Biden"},
	{"New Mexico", "Urias, David Herrera", "Joseph R. Biden"},
	{"New Mexico", "Garcia, Matthew Lane", "Joseph R. Biden"},
	{"New Mexico", "Davenport, Sarah Morgan", "Joseph R. Biden"},
	{"Oklahoma, Northern", "Hill, Sara Elizabeth", "Joseph R. Biden"},
	{"Oklahoma, Northern", "Russell, John David", "Joseph R. Biden"},
	{"Oklahoma, Western", "DeGiusti, Timothy D.", "George W. Bush"},
	{"Oklahoma, Western", "Palk, Scott Lawrence", "Donald J. Trump"},
	{"Oklahoma, Western", "Goodwin, Charles Barnes", "Donald J. Trump"},
	{"Oklahoma, Western", "Wyrick, Patrick Robert", "Donald J. Trump"},
	{"Oklahoma, Western", "Dishman, Jodi Warmbrod", "Donald J. Trump"},
	{"Oklahoma, Western", "Jones, Bernard M.", "Donald J. Trump"},
	{"Oklahoma, Northern, Eastern and Western", "Heil, John Frederick III", "Donald J. Trump"},
	{"Utah", "Shelby, Robert James", "Barack Obama"},
	{"Utah", "Parrish, Jill N.", "Barack Obama"},
	{"Utah", "Nielson, Howard Curtis, Jr.", "Donald J. Trump"},
	{"Utah", "Barlow, David Bruce", "Donald J. Trump"},
	{"Utah", "Allen, Ann Marie McIff", "Joseph R. Biden"},
	{"Wyoming", "Johnson, Alan Bond", "Ronald Reagan"},
	{"Wyoming", "Skavdahl, Scott Wesley", "Barack Obama"},
	{"Wyoming", "Rankin, Kelly Harrison", "Joseph R. Biden"},
	{"Alabama, Northern", "Haikala, Madeline Hughes", "Barack Obama"},
	{"Alabama, Northern", "Axon, Annemarie Carney", "Donald J. Trump"},
	{"Alabama, Northern", "Burke, Liles Clifton", "Donald J. Trump"},
	{"Alabama, Northern", "Maze, Corey Landon", "Donald J. Trump"},
	{"Alabama, Northern", "Manasco, Anna Marie", "Donald J. Trump"},
	{"Alabama, Northern", "Mooty, Harold Dean III", "Donald J. Trump"},
	{"Alabama, Northern", "LaCour, Edmund Gerard, Jr.", "Donald J. Trump"},
	{"Alabama, Northern", "Cook, Gregory Carl", "Donald J. Trump"},
	{"Alabama, Middle", "Marks, Emily Coody", "Donald J. Trump"},
	{"Alabama, Middle", "Huffaker, R. Austin, Jr.", "Donald J. Trump"},
	{"Alabama, Middle", "Lewis, Billy Wayne, Jr.", "Donald J. Trump"},
	{"Alabama, Southern", "DuBose, Kristi", "George W. Bush"},
	{"Alabama, Southern", "Beaverstock, Jeffrey Uhlman", "Donald J. Trump"},
	{"Alabama, Southern", "Moorer, Terry Fitzgerald", "Donald J. Trump"},
	{"Florida, Northern", "Rodgers, Margaret Catharine", "George W. Bush"},
	{"Florida, Northern", "Walker, Mark Eaton", "Barack Obama"},
	{"Florida, Northern", "Winsor, Allen Cothrel", "Donald J. Trump"},
	{"Florida, Northern", "Wetherell, T. Kent II", "Donald J. Trump"},
	{"Florida, Middle", "Howard, Marcia Morales", "George W. Bush"},
	{"Florida, Middle", "Scriven, Mary Stenson", "George W. Bush"},
	{"Florida, Middle", "Chappell, Sheri Polster", "Barack Obama"},
	{"Florida, Middle", "Byron, Paul Gregory", "Barack Obama"},
	{"Florida, Middle", "Mendoza, Carlos Eduardo", "Barack Obama"},
	{"Florida, Middle", "Jung, William Frederic", "Donald J. Trump"},
	{"Florida, Middle", "Barber, Thomas Patrick", "Donald J. Trump"},
	{"Florida, Middle", "Berger, Wendy Williams", "Donald J. Trump"},
	{"Florida, Middle", "Badalamenti, John Leonard", "Donald J. Trump"},
	{"Florida, Middle", "Mizelle, Kathryn Kimball", "Donald J. Trump"},
	{"Florida, Middle", "Sneed, Julie Simone", "Joseph R. Biden"},
	{"Florida, Middle", "Dudek, Kyle Christopher", "Donald J. Trump"},
	{"Florida, Middle", "Moe, Anne-Leigh Gaylord", "Donald J. Trump"},
	{"Florida, Middle", "Pratt, Jordan Emery", "Donald J. Trump"},
	{"Florida, Southern", "Moore, Kevin Michael", "George H.W. Bush"},
	{"Florida, Southern", "Middlebrooks, Donald M.", "William J. Clinton"},
	{"Florida, Southern", "Dimitrouleas, William P.", "William J. Clinton"},
	{"Florida, Southern", "Martinez, Jose E.", "George W. Bush"},
	{"Florida, Southern", "Altonaga, Cecilia M.", "George W. Bush"},
	{"Florida, Southern", "Williams, Kathleen Mary", "Barack Obama"},
	{"Florida, Southern", "Gayles, Darrin Phillip", "Barack Obama"},
	{"Florida, Southern", "Bloom, Beth Francine", "Barack Obama"},
	{"Florida, Southern", "Rosenberg, Robin Lee", "Barack Obama"},
	{"Florida, Southern", "Altman, Roy Kalman", "Donald J. Trump"},
	{"Florida, Southern", "Ruiz, Rodolfo Armando II", "Donald J. Trump"},
	{"Florida, Southern", "Smith, Rodney", "Donald J. Trump"},
	{"Florida, Southern", "Singhal, Anuraag Hari", "Donald J. Trump"},
	{"Florida, Southern", "Cannon, Aileen Mercedes", "Donald J. Trump"},
	{"Florida, Southern", "Becerra, Jacqueline", "Joseph R. Biden"},
	{"Florida, Southern", "Leibowitz, David Seymour", "Joseph R. Biden"},
	{"Florida, Southern", "Damian, Melissa", "Joseph R. Biden"},
	{"Florida, Southern", "Artau, Edward L.", "Donald J. Trump"},
	{"Florida, Southern", "Kuntz, Jeffrey Thomas", "Donald J. Trump"},
	{"Georgia, Northern", "May, Leigh Martin", "Barack Obama"},
	{"Georgia, Northern", "Cohen, Mark Howard", "Barack Obama"},
	{"Georgia, Northern", "Ross, Eleanor Louise", "Barack Obama"},
	{"Georgia, Northern", "Brown, Michael Lawrence", "Donald J. Trump"},
	{"Georgia, Northern", "Ray, William McCrary II", "Donald J. Trump"},
	{"Georgia, Northern", "Boulee, Jean-Paul", "Donald J. Trump"},
	{"Georgia, Northern", "Grimberg, Steven Daniel", "Donald J. Trump"},
	{"Georgia, Northern", "Calvert, Victoria Marie", "Joseph R. Biden"},
	{"Georgia, Northern", "Geraghty, Sarah Elisabeth", "Joseph R. Biden"},
	{"Georgia, Northern", "Johnson, Tiffany Rene", "Joseph R. Biden"},
	{"Georgia, Middle", "Land, Clay D.", "George W. Bush"},
	{"Georgia, Middle", "Treadwell, Marc Thomas", "Barack Obama"},
	{"Georgia, Middle", "Gardner, Leslie Abrams", "Barack Obama"},
	{"Georgia, Middle", "Self, Tilman Eugene III", "Donald J. Trump"},
	{"Georgia, Southern", "Wood, Lisa Godbey", "George W. Bush"},
	{"Georgia, Southern", "Hall, James Randal", "George W. Bush"},
	{"Georgia, Southern", "Baker, R. Stan", "Donald J. Trump"},
}

// judicialDiffer are the four districts where the directory's judges in
// active service and the judgeships the vacancy list leaves filled differ
// by one, with how many more the directory lists, why as the sources give
// it, and those sources. The four net to none.
var judicialDiffer = []struct {
	District string
	Extra    int
	Why      string
	Sources  []string
}{
	{"Illinois, Northern", 1,
		"The directory lists 22 judges in active service here, one more than the 21 judgeships the vacancy list leaves filled. One of them, Dow, Robert Michael, Jr., has been Counselor to the Chief Justice since 2022, as the directory's account of his career gives it. 28 U.S.C. § 133(b)(1): \"In any case in which a judge of the United States (other than a senior judge) assumes the duties of a full-time office of Federal judicial administration, the President shall appoint, by and with the advice and consent of the Senate, an additional judge for the court on which such judge serves.\" Section 133(b)(2) defines that office as \"a position as Director of the Federal Judicial Center, Director of the Administrative Office of the United States Courts, or Counselor to the Chief Justice\". The directory gives the seat of Cummings, Jeffrey Irvine, confirmed on 12 September 2023, as a new seat authorized by 104 Stat. 5089, the Judicial Improvements Act of 1990, whose § 303 added § 133(b); the Administrative Office's list of confirmations gives it as a \"New Position\", vacant from 5 December 2022. The Administrative Office's table counts the 22 judgeships that § 133(a) gives the district.",
		[]string{"judicial-fjc-careers", "judicial-usc-133", "judicial-stat-101-650", "judicial-confirmations-2023"}},
	{"Florida, Southern", 1,
		"The directory lists 19 judges in active service here for the 18 judgeships, none vacant on the vacancy list. One of them, Rosenberg, Robin Lee, has been Director of the Federal Judicial Center since 2025, as the directory's account of her career gives it: one of the offices of \"Federal judicial administration\" for which 28 U.S.C. § 133(b) says \"the President shall appoint, by and with the advice and consent of the Senate, an additional judge for the court on which such judge serves\". The directory gives the seat of Kuntz, Jeffrey Thomas, confirmed on 15 July 2026, as a new seat authorized by 104 Stat. 5089, the Judicial Improvements Act of 1990, whose § 303 added § 133(b); the Administrative Office's list of confirmations gives it as a \"New Position\", vacant from 25 August 2025. The Administrative Office's table counts the 18 judgeships that § 133(a) gives the district.",
		[]string{"judicial-fjc-careers", "judicial-usc-133", "judicial-stat-101-650", "judicial-confirmations"}},
	{"Alaska", -1,
		"The directory lists 2 judges in active service here for the 3 judgeships, none vacant on the vacancy list. The third, Reardon, Kyle Frederick, was confirmed on 30 November 2026, as the directory and the Administrative Office's list of confirmations both give, to the seat that fell vacant when Kindred, Joshua Michael resigned on 8 July 2024. The directory gives him no commission yet; this page counts a judge from their commission.",
		[]string{"judicial-confirmations"}},
	{"Colorado", -1,
		"The directory lists 6 judges in active service here for the 7 judgeships, none vacant on the vacancy list. It gives the seventh, Domenico, Daniel Desmond, as having left this court on 20 November 2026 by \"Appointment to Another Judicial Position\": his commission that day to the Court of Appeals for the Tenth Circuit, to which he was confirmed on 16 November 2026, as the Administrative Office's list of confirmations also gives. He is named among that court's judges. The Administrative Office's vacancy list does not yet show his seat in Colorado vacant.",
		[]string{"judicial-confirmations"}},
}

// The year to 30 September 2025, Judicial Business 2025: what each court
// took in, each by kind as its table gives it.
const (
	judicialBankruptcy  = 557376 // petitions (Table F-2 and the indicators)
	judicialBusiness    = 24039  // of them, business petitions
	judicialCivil       = 303563 // civil cases (Table C-2 and the indicators)
	judicialCriminal    = 79029  // criminal defendants, excluding transfers (Table D-2)
	judicialTransfers   = 79129  // the indicators' count, including transfers
	judicialAppeals     = 41824  // the twelve regional courts of appeals (Tables B and B-1)
	judicialFedCircuit  = 1270   // the Federal Circuit (Table B-8)
	judicialClaimsFiled = 2244   // the Court of Federal Claims
	judicialVaccine     = 1301   // of them, vaccine compensation petitions
	judicialTradeFiled  = 292    // the Court of International Trade
)

// judicialKind is a count by kind, in a table's words.
type judicialKind struct {
	Name  string
	Count int
}

// judicialChapters are Table F-2's petitions by chapter of the Bankruptcy
// Code.
var judicialChapters = []judicialKind{
	{"Chapter 7", 344825},
	{"Chapter 13", 203118},
	{"Chapter 11", 8937},
	{"Other chapters", 496},
}

// judicialJurisdiction are Table C-2's civil cases by basis of
// jurisdiction.
var judicialJurisdiction = []judicialKind{
	{"Federal question", 157421},
	{"Diversity of citizenship", 96548},
	{"United States as defendant", 46426},
	{"United States as plaintiff", 3166},
	{"Local jurisdiction", 2},
}

// judicialOffenses are Table D-2's criminal defendants by offense.
var judicialOffenses = []judicialKind{
	{"Immigration", 32393},
	{"Drugs", 15651},
	{"Firearms and explosives", 9714},
	{"Property", 6957},
	{"Regulatory", 3893},
	{"Sex offenses", 3513},
	{"Violent", 2612},
	{"Traffic", 2011},
	{"General", 1668},
	{"Justice system", 617},
}

// judicialProceedings are Table B-1's appeals in the regional courts by
// nature of proceeding.
var judicialProceedings = []judicialKind{
	{"Other private civil", 11766},
	{"Criminal", 9392},
	{"Private prisoner petitions", 6055},
	{"Administrative agency appeals", 5611},
	{"Original proceedings and miscellaneous applications", 3544},
	{"Other U.S. civil", 2616},
	{"U.S. prisoner petitions", 2375},
	{"Bankruptcy", 465},
}

// judicialAppealsBy are Table B's appeals filed in each regional court,
// in the order of judicialCircuits.
var judicialAppealsBy = []int{1095, 1082, 3270, 2544, 3492, 5568, 3442, 2419, 2608, 9544, 1762, 4998}

// The Supreme Court's docket in its October Term 2024, Table A-1: its
// cases by how they came.
const (
	judicialDocket   = 4598
	judicialPaupers  = 2980 // in forma pauperis
	judicialPaid     = 1615
	judicialOriginal = 3
	judicialArgued   = 73
)

func judicial() *Node {
	n := &Node{ID: "judicial-branch", Name: "Judicial branch", Unit: "subjects",
		Figure: "The federal courts: " + judicialJudgeships(judicialArticleIII) + " under Article III",
		Title:  "The Judicial branch: the federal courts",
		About:  "\"The judicial Power of the United States, shall be vested in one supreme Court, and in such inferior Courts as the Congress may from time to time ordain and establish. The Judges, both of the supreme and inferior Courts, shall hold their Offices during good Behaviour, and shall, at stated Times, receive for their Services, a Compensation, which shall not be diminished during their Continuance in Office.\" (the Constitution, Article III, Section 1). Its pies: the courts Congress has ordained, by their judgeships, with those vacant on 2 December 2026; the judges in active service, by the party of the president who appointed them; what the courts took in, in the year to 30 September 2025; and how the Supreme Court divided in its last full term.",
		Texts:  []string{"constitution"},
	}
	n.Parts = []*Node{judicialCourts(n.ID), judicialJudges(n.ID), judicialCaseload(n.ID), judicialTermPie(n.ID)}
	for _, p := range n.Parts {
		p.Value = 1
	}
	return n
}

// judicialCourts is the courts' 890 judgeships by court, the Article III
// courts opening into their circuits and parties.
func judicialCourts(parent string) *Node {
	id := parent + "/courts"
	n := &Node{ID: id, Name: "The courts", Unit: "judgeships",
		Figure: fmt.Sprintf("%s: %s under Article III, %d under Article I", judicialJudgeships(judicialArticleIII+judicialArticleI), num(judicialArticleIII), judicialArticleI),
		Title:  "The federal courts' " + judicialJudgeships(judicialArticleIII+judicialArticleI) + ", by court",
		About:  fmt.Sprintf("The judgeships Congress has created, by court, on the Administrative Office of the U.S. Courts' table: %s under Article III, whose judges hold office \"during good Behaviour\", and %d in the Court of Federal Claims and the district courts of the Virgin Islands, Guam and the Northern Mariana Islands, \"Article I judges with term appointments\". Below the Supreme Court sit \"13 appellate courts\", the courts of appeals, and \"94 district or trial courts\": the 91 of the states, the District of Columbia and Puerto Rico, and the 3 of the territories. On 2 December 2026, %d judgeships were vacant, all in district courts.", num(judicialArticleIII), judicialArticleI, judicialVacant),
		Source: "judicial-judgeships", Where: "its row for 2025",
		More: []string{"judicial-vacancies", "judicial-structure"},
	}
	n.Parts = []*Node{
		judicialDistrictPie(id),
		judicialAppealsPie(id),
		{ID: id + "/court-of-federal-claims", Name: "Court of Federal Claims", Value: judicialClaims,
			Figure: judicialJudgeships(judicialClaims) + ", Article I",
			About:  "The Court of Federal Claims \"has nationwide jurisdiction over a variety of monetary claims against the federal government\", among them tax refunds, property taken for public use, federal pay, contracts and the National Vaccine Injury Compensation Program. Its judges are Article I judges with term appointments.",
			Source: "judicial-judgeships", Where: "its row for 2025", More: []string{"judicial-cfc-2025", "judicial-vacancies"}},
		judicialPartyPie(id+"/supreme-court", "Supreme Court", "justices", "Supreme Court", judicialSupreme,
			"\"The U.S. Supreme Court is the highest court in the United States.\" It has had nine justices since 1869, as the table of judgeships gives it."),
		judicialPartyPie(id+"/court-of-international-trade", "Court of International Trade", "judges", "Court of International Trade", judicialTrade,
			"An Article III court since 1956, as the table of judgeships gives it. Most of its cases \"involve antidumping and countervailing duties, the classification and valuation of imported merchandise, actions to recover unpaid customs duties and civil penalties, and various actions arising generally under the tariff laws.\""),
	}
	terr := &Node{ID: id + "/territorial-courts", Name: "Territorial courts", Unit: "judgeships",
		Figure: judicialJudgeships(judicialTerritorial) + ", Article I",
		Title:  "The district courts of the territories, by judgeships",
		About:  "The district courts of the Virgin Islands, Guam and the Northern Mariana Islands, whose judges are Article I judges with term appointments. With the 91 others they make the nation's 94 district courts.",
		Source: "judicial-district-judgeships", More: []string{"judicial-vacancies"}}
	for _, d := range judicialDistricts {
		if d.Territorial {
			terr.Parts = append(terr.Parts, &Node{ID: terr.ID + "/" + slug(d.Name), Name: d.Name, Value: float64(d.Judgeships),
				Figure: judicialJudgeships(d.Judgeships), About: "The District Court of " + judicialThe(d.Name) + ": " + judicialJudgeships(d.Judgeships) + ".",
				Source: "judicial-district-judgeships"})
			terr.Value += float64(d.Judgeships)
		}
	}
	sortParts(terr.Parts)
	n.Parts = append(n.Parts, terr)
	sortParts(n.Parts)
	n.Also = []*Node{judicialFilled(id)}
	return n
}

// judicialDistrictPie is the 673 judgeships of the district courts of the
// states, DC and Puerto Rico, by circuit, each circuit a pie of its
// districts.
func judicialDistrictPie(parent string) *Node {
	id := parent + "/district-courts"
	n := &Node{ID: id, Name: "District courts", Value: judicialDistrict, Unit: "judgeships",
		Title:  "The district courts' " + num(judicialDistrict) + " judgeships, by circuit",
		About:  fmt.Sprintf("The trial courts of the states, the District of Columbia and Puerto Rico, 91 districts, by the regional circuit whose court of appeals hears their appeals. Four of the judgeships are shared: one by Kentucky's two districts, two by Missouri's, one by Oklahoma's three. On 2 December 2026, %d were vacant, with %d nominees pending; the Administrative Office's list names each judge who left and each nominee. Each district's card names its judges in active service as the Federal Judicial Center's directory does, each with the president who appointed them: %s in all, the %s judgeships less the %d vacant.", judicialVacant, judicialNominees, num(judicialDistrict-judicialVacant), num(judicialDistrict), judicialVacant),
		Source: "judicial-district-judgeships", Where: "its column of judgeships authorized in 2024",
		More: []string{"judicial-current-vacancies", "judicial-fjc"}}
	var more, fewer []string
	for _, x := range judicialDiffer {
		where := "the" + strings.TrimPrefix(judicialLongName(x.District), "The")
		if x.Extra > 0 {
			more = append(more, where)
		} else {
			fewer = append(fewer, where)
		}
	}
	n.Note = fmt.Sprintf("In four districts the directory lists a judge more or fewer than the judgeships the vacancy list leaves filled: one more in %s, and one fewer in %s. Their cards say why.", judicialAnd(more), judicialAnd(fewer))
	var order []string
	by := map[string][]judicialDistrictCourt{}
	for _, d := range judicialDistricts {
		if d.Territorial {
			continue
		}
		if _, ok := by[d.Circuit]; !ok {
			order = append(order, d.Circuit)
		}
		by[d.Circuit] = append(by[d.Circuit], d)
	}
	for _, c := range order {
		ds := by[c]
		name := c + " Circuit"
		if c == "DC" {
			// The District of Columbia's is a circuit of one district.
			d := ds[0]
			n.Parts = append(n.Parts, judicialDistrictNode(id, d, "D.C. Circuit"))
			continue
		}
		cn := &Node{ID: id + "/" + slug(name), Name: name, Unit: "judgeships",
			Title:  "The district courts of the " + name + ", by judgeships",
			Source: "judicial-district-judgeships", More: []string{"judicial-current-vacancies"}}
		var seats, vacant int
		var names []string
		for _, d := range ds {
			cn.Parts = append(cn.Parts, judicialDistrictNode(cn.ID, d, d.Name))
			seats += d.Judgeships
			vacant += d.Vacant
			if !strings.Contains(d.Name, " and ") {
				names = append(names, d.Name)
			}
		}
		sortParts(cn.Parts)
		cn.Value = float64(seats)
		cn.Figure = judicialSeatsVacant(seats, vacant)
		cn.About = fmt.Sprintf("The district courts whose appeals go to the Court of Appeals for the %s: %s. %s on 2 December 2026. Each district's card names its judges.", name, strings.Join(names, "; "), judicialSeatsVacant(seats, vacant))
		n.Parts = append(n.Parts, cn)
	}
	sortParts(n.Parts)
	n.Figure = judicialSeatsVacant(judicialDistrict, judicialVacant)
	return n
}

// judicialDistrictNode is one district's judgeships, with its vacancies,
// and its judges in active service by name.
func judicialDistrictNode(parent string, d judicialDistrictCourt, name string) *Node {
	about := judicialLongName(d.Name) + ": " + judicialSeatsVacant(d.Judgeships, d.Vacant) + " on 2 December 2026"
	switch {
	case d.Vacant == 1 && d.Nominees == 1:
		about += ", with a nominee pending"
	case d.Vacant > 0 && d.Nominees == d.Vacant:
		about += ", with a nominee pending for each"
	case d.Vacant > 0 && d.Nominees == 0:
		about += ", with no nominee pending"
	case d.Vacant > 0:
		about += fmt.Sprintf(", with %d nominees pending", d.Nominees)
	}
	n := &Node{ID: parent + "/" + slug(d.Name), Name: name, Value: float64(d.Judgeships),
		Figure: judicialSeatsVacant(d.Judgeships, d.Vacant), About: about + ".",
		Source: "judicial-district-judgeships", More: []string{"judicial-current-vacancies", "judicial-fjc"}}
	var judges []judicialJudge
	for _, j := range judicialDistrictNamed {
		if j.Court == d.Name {
			judges = append(judges, j)
		}
	}
	// "20 appointed by Democratic presidents (11 by Barack Obama, ...) and
	// 1 by a Republican president (George W. Bush)".
	var by []string
	for i, party := range judicialPartiesOf(judges) {
		var each, presidents []string
		for _, w := range judicialWho(judges, party) {
			each = append(each, fmt.Sprintf("%d by %s", len(w.names), w.president))
			presidents = append(presidents, w.president)
			for _, name := range w.names {
				n.List = append(n.List, name+" ("+w.president+")")
			}
		}
		k := 0
		for _, j := range judges {
			if judicialParty(j.President) == party {
				k++
			}
		}
		appointed := "appointed by "
		if i > 0 {
			appointed = "by "
		}
		if k == 1 {
			by = append(by, fmt.Sprintf("1 %sa %s president (%s)", appointed, party, presidents[0]))
		} else {
			by = append(by, fmt.Sprintf("%d %s%s presidents (%s)", k, appointed, party, strings.Join(each, ", ")))
		}
	}
	switch len(judges) {
	case 0:
	case 1:
		n.About += fmt.Sprintf(" Its judge in active service, as the Federal Judicial Center's directory names them, was appointed by a %s president, %s.", judicialParty(judges[0].President), judges[0].President)
	default:
		n.About += fmt.Sprintf(" Its %d judges in active service, as the Federal Judicial Center's directory names them, each with the president who appointed them: %s.", len(judges), judicialAnd(by))
	}
	// A judgeship two or three districts of a state share: the directory
	// lists its judges in each of them.
	if state, part, ok := strings.Cut(d.Name, ", "); ok {
		for _, sh := range judicialDistricts {
			shState, shPart, _ := strings.Cut(sh.Name, ", ")
			if shState != state || sh.Name == d.Name || !strings.Contains(shPart, " and ") || !strings.Contains(shPart, part) {
				continue
			}
			var them []string
			for _, j := range judicialDistrictNamed {
				if j.Court == sh.Name {
					them = append(them, j.Name)
				}
			}
			if sh.Judgeships == 1 {
				n.About += fmt.Sprintf(" The directory also lists here the judge of the judgeship %s's districts share, %s, named on that judgeship's card.", state, strings.Join(them, "; "))
			} else {
				n.About += fmt.Sprintf(" The directory also lists here the judges of the %s %s's districts share, %s, named on those judgeships' card.", judicialJudgeships(sh.Judgeships), state, strings.Join(them, "; and "))
			}
		}
		if strings.Contains(part, " and ") {
			them := "its judge"
			if len(judges) > 1 {
				them = "its " + judicialCount(len(judges), "judges")
			}
			n.About += " The directory lists " + them + " in each of those districts."
		}
	}
	for _, x := range judicialDiffer {
		if x.District == d.Name {
			n.Note = x.Why
			n.More = append(n.More, x.Sources...)
		}
	}
	return n
}

// judicialPartiesOf are the parties of the presidents who appointed some
// of the judges, the more judges first.
func judicialPartiesOf(judges []judicialJudge) []string {
	k := map[string]int{}
	for _, j := range judges {
		k[judicialParty(j.President)]++
	}
	var parties []string
	for _, party := range []string{"Democratic", "Republican"} {
		if k[party] > 0 {
			parties = append(parties, party)
		}
	}
	slices.SortStableFunc(parties, func(a, b string) int { return k[b] - k[a] })
	return parties
}

// judicialAppealsPie is the courts of appeals' 179 judgeships by circuit,
// each circuit a pie of who appointed its judges.
func judicialAppealsPie(parent string) *Node {
	id := parent + "/courts-of-appeals"
	n := &Node{ID: id, Name: "Courts of appeals", Value: judicialRegional + judicialFederal, Unit: "judgeships",
		Figure: judicialJudgeships(judicialRegional+judicialFederal) + ", none vacant",
		Title:  "The 13 courts of appeals' " + num(judicialRegional+judicialFederal) + " judgeships, by circuit",
		About:  fmt.Sprintf("\"There are 13 appellate courts that sit below the U.S. Supreme Court\": the twelve regional circuits, with %d judgeships, and the Federal Circuit, with %d. None was vacant on 2 December 2026; each circuit opens into who appointed its judges.", judicialRegional, judicialFederal),
		Source: "judicial-appeals-judgeships", Where: "its column of judgeships authorized",
		More: []string{"judicial-structure", "judicial-vacancies", "judicial-fjc"}}
	for _, c := range judicialCircuits {
		cn := &Node{ID: id + "/" + slug(c.Name), Name: c.Name, Value: float64(c.Judgeships), Unit: "judges",
			Figure: fmt.Sprintf("%s: %d appointed by Democratic presidents, %d by Republican", judicialJudgeships(c.Judgeships), c.Dem, c.Rep),
			Title:  "The " + c.Name + "'s judges, by the party of the president who appointed them",
			About:  fmt.Sprintf("The Court of Appeals for the %s: %s, all filled on 2 December 2026, by the party of the president who appointed each judge in active service, as the Federal Judicial Center's directory gives it. Each party's slice names its judges, by the president who appointed them.", c.Name, judicialJudgeships(c.Judgeships)),
			Source: "judicial-fjc", More: []string{"judicial-appeals-judgeships"}}
		cn.Parts = judicialParties(cn.ID, c.Name, c.Dem, c.Rep, "judges")
		n.Parts = append(n.Parts, cn)
	}
	sortParts(n.Parts)
	return n
}

// judicialPartyPie is a court whose judgeships are all filled, as a pie
// of who appointed its judges.
func judicialPartyPie(id, name, unit, court string, seats int, about string) *Node {
	var dem, rep int
	for _, a := range judicialActive {
		if a.Court == court {
			dem, rep = a.Dem, a.Rep
		}
	}
	n := &Node{ID: id, Name: name, Value: float64(seats), Unit: unit,
		Figure: fmt.Sprintf("%d %s: %d appointed by Republican presidents, %d by Democratic", seats, unit, rep, dem),
		Title:  "The " + name + ", by the party of the president who appointed each " + judicialOne(unit),
		About:  about + " All its seats were filled on 2 December 2026.",
		Source: "judicial-fjc", More: []string{"judicial-judgeships", "judicial-structure"}}
	if court == "Court of International Trade" {
		n.More = []string{"judicial-judgeships", "judicial-cit-2025"}
	}
	n.Parts = judicialParties(id, court, dem, rep, unit)
	if court == "Supreme Court" {
		n.About += " Its justices, as the Court's list of its members names them, each with the year they took their seat and the president who appointed them:"
		for _, j := range judicialJustices {
			n.List = append(n.List, fmt.Sprintf("%s, %s, since %d (%s)", j.Name, j.Title, j.Seated, j.President))
		}
		n.More = append(n.More, "judicial-justices")
		for _, p := range n.Parts {
			p.More = []string{"judicial-justices"}
		}
	}
	return n
}

// judicialParties are a court's judges by the party of the president who
// appointed them, the more first: each party's by name, with how many
// each of its presidents appointed.
func judicialParties(parent, court string, dem, rep int, unit string) []*Node {
	var judges []judicialJudge
	for _, j := range judicialServing() {
		if j.Court == court {
			judges = append(judges, j)
		}
	}
	var ps []*Node
	for _, party := range []struct {
		name string
		k    int
	}{{"Democratic", dem}, {"Republican", rep}} {
		pn := &Node{ID: parent + "/" + strings.ToLower(party.name), Name: party.name + " presidents", Value: float64(party.k),
			Figure: judicialCount(party.k, unit), Source: "judicial-fjc"}
		var by []string
		for _, w := range judicialWho(judges, party.name) {
			by = append(by, fmt.Sprintf("%d by %s", len(w.names), w.president))
			for _, name := range w.names {
				pn.List = append(pn.List, name+" ("+w.president+")")
			}
		}
		namer := "the Federal Judicial Center's directory"
		if court == "Supreme Court" {
			namer = "the Court's list of its members"
		}
		pn.About = fmt.Sprintf("Appointed by %s presidents: %s. Each %s, as %s names them, with the president who appointed them:", party.name, judicialAnd(by), judicialOne(unit), namer)
		ps = append(ps, pn)
	}
	sortParts(ps)
	return ps
}

// judicialServing are the Article III judges in active service: the
// justices, and the judges of the other courts as judicialNamed and
// judicialDistrictNamed name them.
func judicialServing() []judicialJudge {
	var all []judicialJudge
	for _, j := range judicialJustices {
		all = append(all, judicialJudge{"Supreme Court", j.Name, j.President})
	}
	all = append(all, judicialNamed...)
	return append(all, judicialDistrictNamed...)
}

// kind is a judge's court as judicialActive counts it: a district court's
// judge is named under a row of judicialDistricts.
func (j judicialJudge) kind() string {
	switch j.Court {
	case "Supreme Court", "Court of International Trade":
		return j.Court
	}
	for _, d := range judicialDistricts {
		if d.Name == j.Court {
			return "District courts"
		}
	}
	return "Courts of appeals"
}

// judicialParty is the party the directory gives a president.
func judicialParty(president string) string {
	for _, p := range judicialPresidents {
		if p.Name == president {
			return p.Party
		}
	}
	return ""
}

// judicialAppointer is a president and the judges they appointed, in the
// order of their commissions.
type judicialAppointer struct {
	president string
	names     []string
}

// judicialWho are the judges a party's presidents appointed, by
// president, the most first.
func judicialWho(judges []judicialJudge, party string) []judicialAppointer {
	var who []judicialAppointer
	for _, p := range judicialPresidents {
		if p.Party != party {
			continue
		}
		w := judicialAppointer{president: p.Name}
		for _, j := range judges {
			if j.President == p.Name {
				w.names = append(w.names, j.Name)
			}
		}
		if len(w.names) > 0 {
			who = append(who, w)
		}
	}
	slices.SortStableFunc(who, func(a, b judicialAppointer) int { return len(b.names) - len(a.names) })
	return who
}

// judicialPresidentsList is a List of how many judges each of a party's
// presidents appointed, the most first: "Joseph R. Biden: 230 judges".
func judicialPresidentsList(judges []judicialJudge, party, unit string) []string {
	var list []string
	for _, w := range judicialWho(judges, party) {
		list = append(list, w.president+": "+judicialCount(len(w.names), unit))
	}
	return list
}

// judicialAnd joins words as a list in a sentence: "a, b and c".
func judicialAnd(words []string) string {
	if len(words) < 2 {
		return strings.Join(words, "")
	}
	return strings.Join(words[:len(words)-1], ", ") + " and " + words[len(words)-1]
}

// judicialFilled is the 870 Article III judgeships, filled and vacant,
// the vacant by why.
func judicialFilled(parent string) *Node {
	id := parent + "/filled-and-vacant"
	vacant := &Node{ID: id + "/vacant", Name: "Vacant", Value: judicialVacant, Unit: "judgeships",
		Figure: judicialJudgeships(judicialVacant),
		Title:  "The " + num(judicialVacant) + " vacant judgeships, by why each fell vacant",
		About:  fmt.Sprintf("All %d are in district courts, and %d had a nominee pending. The Administrative Office's list names the judge who left each seat, the day it fell vacant and the nominee.", judicialVacant, judicialNominees),
		Source: "judicial-current-vacancies"}
	for _, w := range judicialWhy {
		vacant.Parts = append(vacant.Parts, &Node{ID: vacant.ID + "/" + slug(w.Name), Name: w.Name, Value: float64(w.Seats),
			Figure: judicialJudgeships(w.Seats), About: w.About, Source: "judicial-current-vacancies", Where: "the reason \"" + w.Reason + "\""})
	}
	return &Node{ID: id, Name: "Filled and vacant", Value: judicialArticleIII, Unit: "judgeships",
		Figure: fmt.Sprintf("%s: %s filled, %d vacant", judicialJudgeships(judicialArticleIII), num(judicialArticleIII-judicialVacant), judicialVacant),
		Title:  "The " + num(judicialArticleIII) + " Article III judgeships on 2 December 2026, filled and vacant",
		About:  "The Article III judgeships of the Supreme Court, the courts of appeals, the district courts and the Court of International Trade, as the Administrative Office's vacancy table gives them on 2 December 2026.",
		Source: "judicial-vacancies",
		Parts: []*Node{
			{ID: id + "/filled", Name: "Filled", Value: judicialArticleIII - judicialVacant, Figure: judicialJudgeships(judicialArticleIII - judicialVacant),
				About:  fmt.Sprintf("Held by judges in active service: %s, as the Federal Judicial Center's directory also counts them.", num(judicialArticleIII-judicialVacant)),
				Source: "judicial-vacancies", More: []string{"judicial-fjc"}},
			vacant,
		}}
}

// judicialJudges is the judges in active service by the party of the
// president who appointed them, each party by court.
func judicialJudges(parent string) *Node {
	id := parent + "/judges"
	var dem, rep int
	for _, a := range judicialActive {
		dem += a.Dem
		rep += a.Rep
	}
	n := &Node{ID: id, Name: "The judges", Unit: "judges",
		Figure: num(dem+rep) + " in active service",
		Title:  "The " + num(dem+rep) + " Article III judges in active service, by the party of the president who appointed them",
		About:  fmt.Sprintf("The judges of the Supreme Court, the courts of appeals, the district courts and the Court of International Trade who had not taken senior status or left the bench, on the Federal Judicial Center's directory of 2 December 2026: %s, who fill %s of the %s judgeships, as the Administrative Office's count of %d vacancies also gives. The directory lists %d more judges in senior status. It names every judge and the president who appointed each.", num(dem+rep), num(dem+rep), num(judicialArticleIII), judicialVacant, judicialSeniorJudges),
		Note:   "The directory lists a judge who serves two or three districts of one state once for each district; such a judge is counted once here, and named once, on the card of the judgeship those districts share. One judge of the Fourth Circuit, Gregory, Roger L., first appointed by William J. Clinton during a recess of the Senate and then appointed again by George W. Bush, is counted with the first, as the directory's \"Appointing President\" and \"Party of Appointing President\" give.",
		Source: "judicial-fjc", More: []string{"judicial-vacancies"}}
	all := judicialServing()
	for _, party := range []struct{ id, name, adj string }{{"democratic", "Democratic presidents", "Democratic"}, {"republican", "Republican presidents", "Republican"}} {
		pn := &Node{ID: id + "/" + party.id, Name: party.name, Unit: "judges",
			Title:  "The judges appointed by " + party.adj + " presidents, by court",
			Source: "judicial-fjc", List: judicialPresidentsList(all, party.adj, "judges")}
		total := 0
		for _, a := range judicialActive {
			k := a.Dem
			if party.id == "republican" {
				k = a.Rep
			}
			total += k
			unit := "judges"
			if a.Court == "Supreme Court" {
				unit = "justices"
			}
			var court []judicialJudge
			for _, j := range all {
				if j.kind() == a.Court {
					court = append(court, j)
				}
			}
			pn.Parts = append(pn.Parts, &Node{ID: pn.ID + "/" + slug(a.Court), Name: a.Court, Value: float64(k),
				Figure: judicialCount(k, unit), Source: "judicial-fjc",
				About: fmt.Sprintf("%s in active service on %s appointed by %s presidents, by president.", judicialCount(k, unit), judicialThe(a.Court), party.adj),
				List:  judicialPresidentsList(court, party.adj, unit)})
		}
		sortParts(pn.Parts)
		pn.Value, pn.Figure = float64(total), judicialCount(total, "judges")
		pn.About = fmt.Sprintf("%s in active service appointed by %s presidents, by court, and by president as the directory names them.", judicialCount(total, "judges"), party.adj)
		n.Parts = append(n.Parts, pn)
	}
	sortParts(n.Parts)
	return n
}

// judicialCaseload is what the courts took in, in the year to 30
// September 2025, each court by kind.
func judicialCaseload(parent string) *Node {
	id := parent + "/caseload"
	total := judicialBankruptcy + judicialCivil + judicialCriminal + judicialAppeals + judicialFedCircuit + judicialClaimsFiled + judicialTradeFiled
	n := &Node{ID: id, Name: "The caseload", Unit: "filings",
		Figure: num(total) + " filings in the year to 30 September 2025",
		Title:  "What the federal courts took in, in the year to 30 September 2025",
		About:  "New cases in the courts below the Supreme Court in the federal judiciary's fiscal year 2025, as the Administrative Office's Judicial Business 2025 counts them: bankruptcy petitions, the district courts' civil cases and criminal defendants, appeals, and the claims and trade courts' cases. Each court counts its own kind of filing. The Supreme Court's docket is with its term.",
		Source: "judicial-indicators-2025", Where: "its column for 2025"}
	bk := judicialKindPie(id+"/bankruptcy", "Bankruptcy petitions", "petitions", judicialChapters, "judicial-table-f2",
		"The bankruptcy petitions filed in the year, by chapter of the Bankruptcy Code, as Table F-2 counts them",
		fmt.Sprintf("Filed in the 90 bankruptcy courts, which \"are units of the district courts\": %s petitions, %s of them a business's and %s \"nonbusiness (i.e., largely consumer)\".", num(judicialBankruptcy), num(judicialBusiness), num(judicialBankruptcy-judicialBusiness)))
	bk.More = []string{"judicial-business-2025", "judicial-structure"}
	civ := judicialKindPie(id+"/civil", "Civil cases", "cases", judicialJurisdiction, "judicial-table-c2",
		"The district courts' civil cases filed in the year, by basis of jurisdiction",
		"Civil cases begun in the district courts, by the table's basis of jurisdiction. Most rest on the kinds of case Article III, Section 2 names: \"all Cases, in Law and Equity, arising under this Constitution, the Laws of the United States, and Treaties\" (federal question), \"Controversies to which the United States shall be a Party\", and those \"between Citizens of different States\" (diversity of citizenship).")
	cr := judicialKindPie(id+"/criminal", "Criminal defendants", "defendants", judicialOffenses, "judicial-table-d2",
		"The district courts' criminal defendants in the year, by offense",
		"Defendants charged in the district courts, by the offense the table files them under. The table counts every felony and Class A misdemeanor, and petty offenses only where a district judge rather than a magistrate judge took them.")
	cr.Note = fmt.Sprintf("Table D-2 counts %s defendants, leaving out those transferred from other districts; the indicators' %s include them.", num(judicialCriminal), num(judicialTransfers))
	ap := judicialKindPie(id+"/appeals", "Appeals", "appeals", append(append([]judicialKind{}, judicialProceedings...), judicialKind{"Federal Circuit", judicialFedCircuit}), "judicial-table-b1",
		"The appeals filed in the courts of appeals in the year, by kind",
		fmt.Sprintf("Appeals filed in the twelve regional courts of appeals, %s, by the nature of the proceeding as Table B-1 gives it, and in the Federal Circuit, %s, whose own table counts them by where they came from.", num(judicialAppeals), num(judicialFedCircuit)))
	ap.More = []string{"judicial-table-b8"}
	for _, p := range ap.Parts {
		if p.Name == "Federal Circuit" {
			p.Source, p.About = "judicial-table-b8", "The Court of Appeals for the Federal Circuit's appeals, 1,146 of them from the Patent and Trademark Office (349), the district courts (309), the Merit Systems Protection Board (206), the Court of Federal Claims (154) and the Court of Appeals for Veterans Claims (128)."
		}
	}
	byCircuit := &Node{ID: ap.ID + "/by-circuit", Name: "By circuit", Value: judicialAppeals + judicialFedCircuit, Unit: "appeals",
		Figure: num(judicialAppeals+judicialFedCircuit) + " appeals",
		Title:  "The appeals filed in the year, by court of appeals",
		About:  "The same appeals by the court they were filed in.",
		Source: "judicial-table-b", More: []string{"judicial-table-b8"}}
	for i, c := range judicialCircuits {
		k := judicialFedCircuit
		src := "judicial-table-b8"
		if i < len(judicialAppealsBy) {
			k, src = judicialAppealsBy[i], "judicial-table-b"
		}
		byCircuit.Parts = append(byCircuit.Parts, &Node{ID: byCircuit.ID + "/" + slug(c.Name), Name: c.Name, Value: float64(k),
			Figure: num(k) + " appeals", Source: src})
	}
	sortParts(byCircuit.Parts)
	ap.Also = []*Node{byCircuit}
	claims := &Node{ID: id + "/court-of-federal-claims", Name: "Court of Federal Claims", Value: judicialClaimsFiled, Unit: "cases",
		Figure: num(judicialClaimsFiled) + " cases",
		Title:  "The Court of Federal Claims' cases filed in the year",
		About:  "Money claims against the United States, among them the National Vaccine Injury Compensation Program's petitions.",
		Source: "judicial-cfc-2025",
		Parts: []*Node{
			{ID: id + "/court-of-federal-claims/vaccine", Name: "Vaccine compensation", Value: judicialVaccine, Figure: num(judicialVaccine) + " petitions", Source: "judicial-cfc-2025"},
			{ID: id + "/court-of-federal-claims/other", Name: "Other claims", Value: judicialClaimsFiled - judicialVaccine, Figure: num(judicialClaimsFiled-judicialVaccine) + " cases", Source: "judicial-cfc-2025",
				About: "Tax refunds, property taken for public use, contracts and bid protests, federal pay, and the court's other claims."},
		}}
	trade := &Node{ID: id + "/court-of-international-trade", Name: "Court of International Trade", Value: judicialTradeFiled,
		Figure: num(judicialTradeFiled) + " cases",
		About:  "Of them, 161 contested decisions under the antidumping and countervailing duty laws, 99 challenged protests that Customs and Border Protection had denied, and 21 mainly addressed the tariff laws and their enforcement.",
		Source: "judicial-cit-2025"}
	n.Parts = []*Node{bk, civ, cr, ap, claims, trade}
	sortParts(n.Parts)
	return n
}

// judicialKindPie is a court's filings by kind, as one table gives them.
func judicialKindPie(id, name, unit string, kinds []judicialKind, source, title, about string) *Node {
	n := &Node{ID: id, Name: name, Unit: unit, Title: title, About: about, Source: source}
	total := 0
	for _, k := range kinds {
		total += k.Count
		n.Parts = append(n.Parts, &Node{ID: id + "/" + slug(k.Name), Name: k.Name, Value: float64(k.Count),
			Figure: judicialCount(k.Count, unit), Source: source})
	}
	sortParts(n.Parts)
	n.Value, n.Figure = float64(total), judicialCount(total, unit)
	return n
}

// judicialJudgeships says how many judgeships: "1 judgeship", "870
// judgeships".
func judicialJudgeships(n int) string { return judicialCount(n, "judgeships") }

// judicialCount says n of a plural unit, singular for one: "1 judge".
func judicialCount(n int, unit string) string {
	if n == 1 {
		return "1 " + judicialOne(unit)
	}
	return num(n) + " " + unit
}

// judicialOne is a plural unit's singular.
func judicialOne(unit string) string {
	switch unit {
	case "justices":
		return "justice"
	case "judges":
		return "judge"
	}
	return strings.TrimSuffix(unit, "s")
}

// judicialSeatsVacant says a court's judgeships and its vacancies: "28
// judgeships, 3 vacant".
func judicialSeatsVacant(seats, vacant int) string {
	if vacant == 0 {
		return judicialJudgeships(seats)
	}
	return fmt.Sprintf("%s, %d vacant", judicialJudgeships(seats), vacant)
}

// judicialLongName is a district court's table name as it is called: "New
// York, Southern" is the Southern District of New York; "Kentucky, Eastern
// and Western" is a judgeship the two share.
func judicialLongName(name string) string {
	state, part, ok := strings.Cut(name, ", ")
	switch {
	case name == "District of Columbia":
		return "The District Court for the District of Columbia"
	case !ok:
		return "The District of " + judicialThe(name)
	case strings.Contains(part, " and "):
		return "Shared by the " + part + " Districts of " + state
	}
	return "The " + part + " District of " + state
}

// judicialThe puts "the" before the names that take it: "the Virgin
// Islands", "the Supreme Court", "the district courts".
func judicialThe(name string) string {
	switch name {
	case "Virgin Islands", "Northern Mariana Islands", "Supreme Court", "Court of International Trade":
		return "the " + name
	case "District courts", "Courts of appeals":
		return "the " + strings.ToLower(name)
	}
	return name
}

// judicialOpinion is one of the term's opinions: its citation in the
// United States Reports, the day it came down, how many justices joined
// the judgment and how many dissented, as its own line-up gives them, and
// whether the case was argued. A justice who joined the judgment in part
// and dissented in part is counted with the majority.
type judicialOpinion struct {
	Cite, Date        string
	Majority, Dissent int
	Argued            bool
}

// judicialTerm are the 73 opinions on the Court's list for October Term
// 2025, R-1 to R-73, by date. The list's one other entry is a decree in
// an original case, which gives no vote.
var judicialTerm = []judicialOpinion{
	{"607 U.S. 1", "2025-11-24", 9, 0, false},
	{"607 U.S. 7", "2025-11-24", 9, 0, false},
	{"607 U.S. 11", "2025-12-08", 9, 0, false},
	{"607 U.S. 13", "2026-01-09", 5, 4, true},
	{"607 U.S. 71", "2026-01-14", 7, 2, true},
	{"607 U.S. 107", "2026-01-14", 9, 0, true},
	{"607 U.S. 128", "2026-01-14", 9, 0, true},
	{"607 U.S. 155", "2026-01-20", 9, 0, true},
	{"607 U.S. 163", "2026-01-20", 9, 0, true},
	{"607 U.S. 187", "2026-01-20", 9, 0, true},
	{"607 U.S. 213", "2026-01-26", 8, 1, false},
	{"607 U.S. 229", "2026-02-20", 6, 3, true},
	{"607 U.S. 391", "2026-02-24", 5, 4, true},
	{"607 U.S. 421", "2026-02-24", 9, 0, true},
	{"607 U.S. 438", "2026-02-25", 9, 0, true},
	{"607 U.S. 465", "2026-02-25", 9, 0, true},
	{"607 U.S. 492", "2026-03-02", 6, 3, false},
	{"607 U.S. 509", "2026-03-04", 9, 0, true},
	{"607 U.S. 537", "2026-03-04", 9, 0, true},
	{"607 U.S. 552", "2026-03-20", 9, 0, true},
	{"607 U.S. 568", "2026-03-23", 6, 3, false},
	{"607 U.S. 583", "2026-03-25", 9, 0, true},
	{"607 U.S. 609", "2026-03-25", 8, 1, true},
	{"607 U.S. 627", "2026-03-31", 8, 1, true},
	{"608 U.S. 1", "2026-04-17", 8, 0, true},
	{"608 U.S. 22", "2026-04-20", 7, 2, false},
	{"608 U.S. 31", "2026-04-22", 6, 3, true},
	{"608 U.S. 67", "2026-04-22", 9, 0, true},
	{"608 U.S. 85", "2026-04-29", 6, 3, true},
	{"608 U.S. 174", "2026-04-29", 9, 0, true},
	{"608 U.S. 200", "2026-05-14", 9, 0, true},
	{"608 U.S. 219", "2026-05-14", 9, 0, true},
	{"608 U.S. 235", "2026-05-21", 8, 1, true},
	{"608 U.S. 264", "2026-05-21", 9, 0, true},
	{"608 U.S. 278", "2026-05-21", 5, 4, true},
	{"608 U.S. 339", "2026-05-26", 9, 0, false},
	{"608 U.S. 380", "2026-05-28", 9, 0, true},
	{"608 U.S. 391", "2026-05-28", 5, 4, true},
	{"608 U.S. 411", "2026-05-28", 8, 1, true},
	{"608 U.S. 454", "2026-05-28", 6, 3, true},
	{"608 U.S. 493", "2026-06-01", 7, 2, false},
	{"608 U.S. 511", "2026-06-02", 6, 3, false},
	{"608 U.S. 531", "2026-06-04", 8, 1, true},
	{"608 U.S. 555", "2026-06-04", 9, 0, true},
	{"608 U.S. 580", "2026-06-04", 9, 0, true},
	{"608 U.S. 597", "2026-06-11", 9, 0, true},
	{"608 U.S. 608", "2026-06-11", 6, 3, true},
	{"608 U.S. 647", "2026-06-11", 9, 0, true},
	{"608 U.S. 668", "2026-06-18", 5, 4, true},
	{"608 U.S. 713", "2026-06-18", 8, 1, true},
	{"608 U.S. 772", "2026-06-18", 9, 0, true},
	{"608 U.S. 809", "2026-06-22", 6, 3, false},
	{"609 U.S. 1", "2026-06-23", 6, 3, true},
	{"609 U.S. 30", "2026-06-23", 9, 0, true},
	{"609 U.S. 59", "2026-06-23", 6, 3, true},
	{"609 U.S. 108", "2026-06-23", 6, 3, true},
	{"609 U.S. 141", "2026-06-23", 8, 1, true},
	{"609 U.S. 185", "2026-06-25", 6, 3, true},
	{"609 U.S. 258", "2026-06-25", 6, 3, true},
	{"609 U.S. 324", "2026-06-25", 6, 3, true},
	{"609 U.S. 371", "2026-06-25", 7, 2, true},
	{"609 U.S. 422", "2026-06-29", 6, 3, true},
	{"609 U.S. 528", "2026-06-29", 5, 4, true},
	{"609 U.S. 605", "2026-06-29", 6, 3, true},
	{"609 U.S. 672", "2026-06-29", 5, 4, true},
	{"609 U.S. 719", "2026-06-30", 6, 3, true},
	{"609 U.S. 908", "2026-06-30", 6, 3, true},
	{"609 U.S. 958", "2026-06-30", 9, 0, true},
	{"609 U.S. 1032", "2026-08-24", 6, 3, false},
	{"609 U.S. 1068", "2026-08-31", 5, 4, false},
	{"609 U.S. 1082", "2026-09-04", 8, 1, false},
	{"609 U.S. 1087", "2026-09-25", 6, 3, false},
	{"609 U.S. 1106", "2026-09-25", 9, 0, false},
}

// judicialTermPie is the term's opinions by how the justices divided,
// each division by whether the case was argued; argued or not, another
// way to count them.
func judicialTermPie(parent string) *Node {
	id := parent + "/supreme-court-term"
	type count struct{ argued, not int }
	splits := map[string]*count{}
	var order []string
	argued := 0
	for _, o := range judicialTerm {
		k := fmt.Sprintf("%d–%d", o.Majority, o.Dissent)
		if splits[k] == nil {
			splits[k] = &count{}
			order = append(order, k)
		}
		if o.Argued {
			splits[k].argued++
			argued++
		} else {
			splits[k].not++
		}
	}
	unanimous := 0
	for _, o := range judicialTerm {
		if o.Dissent == 0 {
			unanimous++
		}
	}
	n := &Node{ID: id, Name: "The Supreme Court's term", Unit: "opinions",
		Figure: fmt.Sprintf("%d opinions, October Term 2025", len(judicialTerm)),
		Title:  "The Supreme Court's October Term 2025: its " + num(len(judicialTerm)) + " opinions, by how the justices divided",
		About: fmt.Sprintf("The opinions of the Court in its October Term 2025, from 5 October 2025 to 4 October 2026, by how many justices joined the judgment and how many dissented, as each opinion's line-up gives them: %d with no dissent. The Court heard argument in %d of the cases and decided %d without argument, by unsigned opinions (per curiam), some of them on applications to the Court. It also entered a decree in an original case between two states, which gives no vote. In the term before, October Term 2024, %s cases were on its docket, %s of them filed in forma pauperis, and it heard argument in %d. One of this term's decisions, Mirabelli v. Bonta, 607 U.S. 492 (2026), on California's student gender policies, held that the parents who seek religious exemptions from them were likely to succeed on their free exercise claim, relying on Mahmoud v. Taylor, 606 U.S. 522 (2025), which is in Education's pie of church and state with the Court's other decisions on religion in the public schools.",
			unanimous, argued, len(judicialTerm)-argued, num(judicialDocket), num(judicialPaupers), judicialArgued),
		Note:   "A justice who joined the judgment in part and dissented in part is counted with the majority. Counted with the dissent instead, four opinions would move: one from 9–0 to 6–3, one from 8–1 to 6–3, one from 6–3 to 5–4, and one from 6–3 to 4–5.",
		Source: "judicial-opinions-ot2025", Where: "its list of opinions, Term Year 2025, and each opinion",
		More: []string{"judicial-table-a1", "case-mahmoud-v-taylor"}}
	byArg := map[bool]*Node{}
	for _, a := range []bool{true, false} {
		name, title := "Argued", "The argued cases' opinions, by how the justices divided"
		if !a {
			name, title = "Not argued", "The opinions in cases decided without argument, by how the justices divided"
		}
		byArg[a] = &Node{ID: id + "/argued-or-not/" + slug(name), Name: name, Unit: "opinions", Title: title,
			Source: "judicial-opinions-ot2025"}
	}
	for _, k := range order {
		c := splits[k]
		sn := &Node{ID: id + "/" + strings.ReplaceAll(k, "–", "-"), Name: k, Value: float64(c.argued + c.not),
			Figure: judicialCount(c.argued+c.not, "opinions"), Source: "judicial-opinions-ot2025"}
		maj, dis, _ := strings.Cut(k, "–")
		what := "Opinions"
		if c.argued+c.not == 1 {
			what = "The opinion"
		}
		sn.About = fmt.Sprintf("%s in which %s justices joined the judgment and %s dissented.", what, maj, dis)
		if dis == "0" {
			sn.About = fmt.Sprintf("%s in which all %s justices who took part joined the judgment.", what, maj)
		}
		if c.argued > 0 && c.not > 0 {
			sn.Unit, sn.Title = "opinions", "The "+k+" opinions, argued or not"
			sn.Parts = []*Node{
				{ID: sn.ID + "/argued", Name: "Argued", Value: float64(c.argued), Figure: judicialCount(c.argued, "opinions"), Source: "judicial-opinions-ot2025"},
				{ID: sn.ID + "/not-argued", Name: "Not argued", Value: float64(c.not), Figure: judicialCount(c.not, "opinions"), Source: "judicial-opinions-ot2025",
					About: "Decided without argument, by an unsigned opinion (per curiam)."},
			}
			sortParts(sn.Parts)
		} else if c.argued == 1 {
			sn.About += " The case was argued."
		} else if c.argued > 0 {
			sn.About += " Every one was argued."
		}
		n.Parts = append(n.Parts, sn)
		for _, a := range []bool{true, false} {
			k2 := c.not
			if a {
				k2 = c.argued
			}
			if k2 > 0 {
				an := byArg[a]
				an.Parts = append(an.Parts, &Node{ID: an.ID + "/" + strings.ReplaceAll(k, "–", "-"), Name: k, Value: float64(k2),
					Figure: judicialCount(k2, "opinions"), Source: "judicial-opinions-ot2025"})
				an.Value += float64(k2)
			}
		}
	}
	also := &Node{ID: id + "/argued-or-not", Name: "Argued or not", Value: float64(len(judicialTerm)), Unit: "opinions",
		Figure: judicialCount(len(judicialTerm), "opinions"),
		Title:  "The term's opinions, argued or decided without argument",
		About:  "The same opinions by whether the Court heard argument in the case, each by how the justices divided.",
		Source: "judicial-opinions-ot2025"}
	for _, a := range []bool{true, false} {
		an := byArg[a]
		an.Figure = judicialCount(int(an.Value), "opinions")
		sortParts(an.Parts)
		also.Parts = append(also.Parts, an)
	}
	sortParts(n.Parts)
	n.Also = []*Node{also}
	return n
}
