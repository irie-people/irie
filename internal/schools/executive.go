package schools

import (
	"fmt"
	"strconv"
	"strings"
)

// The Executive branch's pies (docs/proposals/american-pie.md): the
// fifteen executive departments the law names, by their civilian
// employees; what the government spent in fiscal 2026, by who spent it
// and on what; and the executive orders presidents have signed since
// 1937, by year and by the president's party. Every figure was read at
// its source on 2026-12-02, and executive_test.go holds each to its
// source's printed totals. Public officials are named in their public
// roles, the one exception AGENTS.md makes to "No personal data": the
// President and the Vice President as the White House names them, each
// department's head as the department's own page does, and the presidents
// who signed the orders as the Federal Register's tables do.

func init() {
	built["Executive branch"] = executive
	pieSources = append(pieSources, executiveSources...)
}

// executiveSources are the Executive branch's sources.
var executiveSources = []Source{
	{ID: "executive-usc-5-101", Title: "5 U.S.C. § 101, Executive departments",
		By:  "United States Code, 2024 edition, on govinfo (Office of the Law Revision Counsel)",
		URL: "https://www.govinfo.gov/content/pkg/USCODE-2024-title5/html/USCODE-2024-title5-partI-chap1-sec101.htm", Read: "2026-12-02"},
	{ID: "executive-mts-2026", Title: "Final Monthly Treasury Statement of Receipts and Outlays of the United States Government for Fiscal Year 2026 Through September 30, 2026",
		By:  "Bureau of the Fiscal Service, U.S. Department of the Treasury",
		URL: "https://fiscaldata.treasury.gov/static-data/published-reports/mts/MonthlyTreasuryStatement_202609.pdf", Read: "2026-12-02"},
	{ID: "executive-opm-employment", Title: "Federal Employment Raw Data (September 2026)",
		By:  "U.S. Office of Personnel Management, Federal Workforce Data, version 1, published 4 November 2026: one record for each employee",
		URL: "https://data.opm.gov/get-data/data-downloads", Read: "2026-12-02"},
	{ID: "executive-opm-size", Title: "Workforce Size & Composition",
		By:  "U.S. Office of Personnel Management, Federal Workforce Data, data as of September 2026",
		URL: "https://data.opm.gov/explore-data/analytics/workforce-size-and-composition", Read: "2026-12-02"},
	{ID: "executive-opm-coverage", Title: "Data Sources: Employee coverage",
		By:  "U.S. Office of Personnel Management, Federal Workforce Data",
		URL: "https://data.opm.gov/resources/data-sources", Read: "2026-12-02"},
	{ID: "executive-eo-14347", Title: "Executive Order 14347 of September 5, 2025: Restoring the United States Department of War",
		By:  "Federal Register, 90 FR 43893",
		URL: "https://www.federalregister.gov/documents/2025/09/10/2025-17508/restoring-the-united-states-department-of-war", Read: "2026-12-02"},
	{ID: "executive-fr-orders", Title: "Executive Orders: Executive Order Disposition Tables",
		By:  "Office of the Federal Register, National Archives, as of 2 December 2026",
		URL: "https://www.federalregister.gov/presidential-documents/executive-orders", Read: "2026-12-02"},
	{ID: "executive-white-house", Title: "The Administration",
		By:  "The White House",
		URL: "https://www.whitehouse.gov/administration/", Read: "2026-12-02"},
	{ID: "executive-cabinet", Title: "The Cabinet",
		By:  "The White House",
		URL: "https://www.whitehouse.gov/administration/cabinet/", Read: "2026-12-02"},
	{ID: "executive-head-state", Title: "The Secretary of State",
		By:  "U.S. Department of State",
		URL: "https://www.state.gov/secretary/", Read: "2026-12-02"},
	{ID: "executive-head-treasury", Title: "Officials",
		By:  "U.S. Department of the Treasury",
		URL: "https://home.treasury.gov/about/general-information/officials", Read: "2026-12-02"},
	{ID: "executive-head-defense", Title: "Our Leaders",
		By:  "the Department of Defense, on its site as the U.S. Department of War",
		URL: "https://www.war.gov/About/Leadership/", Read: "2026-12-02"},
	{ID: "executive-head-justice", Title: "Meet the Attorney General",
		By:  "U.S. Department of Justice, Office of the Attorney General",
		URL: "https://www.justice.gov/ag/staff-profile/meet-attorney-general", Read: "2026-12-02"},
	{ID: "executive-head-interior", Title: "Interior Leadership",
		By:  "U.S. Department of the Interior",
		URL: "https://www.doi.gov/interior-leadership", Read: "2026-12-02"},
	{ID: "executive-head-agriculture", Title: "Leadership at USDA",
		By:  "U.S. Department of Agriculture",
		URL: "https://www.usda.gov/about-usda/general-information/leadership-usda", Read: "2026-12-02"},
	{ID: "executive-head-commerce", Title: "Leadership",
		By:  "U.S. Department of Commerce",
		URL: "https://www.commerce.gov/about/leadership", Read: "2026-12-02"},
	{ID: "executive-head-labor", Title: "Secretary of Labor Keith Sonderling",
		By:  "U.S. Department of Labor",
		URL: "https://www.dol.gov/agencies/osec/keith-sonderling", Read: "2026-12-02"},
	{ID: "executive-head-hhs", Title: "HHS Leadership",
		By:  "U.S. Department of Health and Human Services",
		URL: "https://www.hhs.gov/about/leadership/index.html", Read: "2026-12-02"},
	{ID: "executive-head-hud", Title: "Leadership",
		By:  "U.S. Department of Housing and Urban Development",
		URL: "https://www.hud.gov/aboutus/leadership", Read: "2026-12-02"},
	{ID: "executive-head-transportation", Title: "DOT Leadership",
		By:  "U.S. Department of Transportation",
		URL: "https://www.transportation.gov/mission/meet-key-officials", Read: "2026-12-02"},
	{ID: "executive-head-energy", Title: "Leadership & Organization",
		By:  "U.S. Department of Energy",
		URL: "https://www.energy.gov/leadership-organization", Read: "2026-12-02"},
	{ID: "executive-head-education", Title: "How ED Is Organized",
		By:  "U.S. Department of Education",
		URL: "https://www.ed.gov/about/how-ed-organized", Read: "2026-12-02"},
	{ID: "executive-head-va", Title: "Secretary of Veterans Affairs",
		By:  "U.S. Department of Veterans Affairs",
		URL: "https://department.va.gov/administrations-and-offices/secretary/", Read: "2026-12-02"},
	{ID: "executive-head-dhs", Title: "Leadership",
		By:  "U.S. Department of Homeland Security",
		URL: "https://www.dhs.gov/leadership", Read: "2026-12-02"},
	{ID: "executive-head-epa", Title: "EPA Administrator",
		By:  "U.S. Environmental Protection Agency",
		URL: "https://www.epa.gov/aboutepa/epa-administrator", Read: "2026-12-02"},
	{ID: "executive-head-sba", Title: "SBA leadership",
		By:  "U.S. Small Business Administration",
		URL: "https://www.sba.gov/about-sba/organization/sba-leadership", Read: "2026-12-02"},
}

// The Monthly Treasury Statement's kinds of line in Table 3.
const (
	executiveDepartment = "department" // one of the fifteen executive departments
	executiveAgency     = "agency"     // the other agencies the table names
	executiveBranch     = "branch"     // Congress and the courts
	executiveReceipts   = "receipts"   // undistributed offsetting receipts
)

// executiveOutlay is a line of the final Monthly Treasury Statement's
// Table 3 for fiscal 2026: net outlays from 1 October 2025 to 30 September
// 2026, in millions of dollars as printed, by agency, and for the
// Treasury and the undistributed offsetting receipts, by the table's line
// under it.
type executiveOutlay struct {
	Agency, Line, Kind string
	Millions           int
}

// executiveOutlays are Table 3's outlay lines, in its order.
var executiveOutlays = []executiveOutlay{
	{"Legislative Branch", "", executiveBranch, 7049},
	{"Judicial Branch", "", executiveBranch, 9985},
	{"Department of Agriculture", "", executiveDepartment, 216670},
	{"Department of Commerce", "", executiveDepartment, 14837},
	{"Department of Defense--Military Programs", "", executiveDepartment, 916836},
	{"Department of Education", "", executiveDepartment, 75226},
	{"Department of Energy", "", executiveDepartment, 52001},
	{"Department of Health and Human Services", "", executiveDepartment, 2003813},
	{"Department of Homeland Security", "", executiveDepartment, 109528},
	{"Department of Housing and Urban Development", "", executiveDepartment, 68263},
	{"Department of the Interior", "", executiveDepartment, 15567},
	{"Department of Justice", "", executiveDepartment, 45336},
	{"Department of Labor", "", executiveDepartment, 55184},
	{"Department of State", "", executiveDepartment, 28828},
	{"Department of Transportation", "", executiveDepartment, 124271},
	{"Department of the Treasury", "Interest on Treasury Debt Securities (Gross)", executiveDepartment, 1359953},
	{"Department of the Treasury", "Other", executiveDepartment, 221010},
	{"Department of Veterans Affairs", "", executiveDepartment, 415575},
	{"Corps of Engineers", "", executiveAgency, 10784},
	{"Other Defense Civil Programs", "", executiveAgency, 65484},
	{"Environmental Protection Agency", "", executiveAgency, 17365},
	{"Executive Office of the President", "", executiveAgency, -1234},
	{"General Services Administration", "", executiveAgency, -975},
	{"International Assistance Programs", "", executiveAgency, 20388},
	{"National Aeronautics and Space Administration", "", executiveAgency, 23357},
	{"National Science Foundation", "", executiveAgency, 8877},
	{"Office of Personnel Management", "", executiveAgency, 135809},
	{"Small Business Administration", "", executiveAgency, 11827},
	{"Social Security Administration", "", executiveAgency, 1733853},
	{"Independent Agencies", "", executiveAgency, 3028},
	{"Undistributed Offsetting Receipts", "Interest", executiveReceipts, -217671},
	{"Undistributed Offsetting Receipts", "Other", executiveReceipts, -155028},
}

// Table 3's printed totals for fiscal 2026, in millions of dollars: total
// outlays, total receipts, and the deficit between them.
const (
	executiveOutlaysTotal = 7395800
	executiveReceiptsAll  = 5403327
	executiveDeficit      = 1992473
)

// executiveFunctions are Table 9's net outlays for fiscal 2026 by
// function, in millions of dollars as printed, in its order.
var executiveFunctions = []struct {
	Name     string
	Millions int
}{
	{"National Defense", 965160},
	{"International Affairs", 48015},
	{"General Science, Space, and Technology", 39877},
	{"Energy", 20971},
	{"Natural Resources and Environment", 57098},
	{"Agriculture", 52566},
	{"Commerce and Housing Credit", -15465},
	{"Transportation", 142864},
	{"Community and Regional Development", 62430},
	{"Education, Training, Employment, and Social Services", 107551},
	{"Health", 1025587},
	{"Medicare", 1072626},
	{"Income Security", 694224},
	{"Social Security", 1667097},
	{"Veterans Benefits and Services", 416204},
	{"Administration of Justice", 109915},
	{"General Government", 32343},
	{"Net Interest", 1051754},
	{"Undistributed Offsetting Receipts", -155019},
}

// executivePresidency is one president's executive orders by the year
// each was signed, from the Federal Register's disposition tables, with
// the table's printed total and the president's name as the tables print
// it.
type executivePresidency struct {
	Name     string
	Party    string // "Democratic" or "Republican"
	From, To int
	Total    int
	// Years are the orders signed in From, From+1, ... To.
	Years []int
}

// executivePresidencies are every presidency since 1937, the tables'
// first year, by date. Each president's party is the one the Federal
// Judicial Center's directory gives for the judges they appointed.
var executivePresidencies = []executivePresidency{
	{"Franklin D. Roosevelt", "Democratic", 1937, 1945, 2023, []int{256, 249, 287, 309, 381, 290, 122, 100, 29}},
	{"Harry S. Truman", "Democratic", 1945, 1953, 906, []int{139, 148, 103, 109, 70, 105, 117, 105, 10}},
	{"Dwight D. Eisenhower", "Republican", 1953, 1961, 484, []int{80, 74, 65, 44, 55, 50, 60, 42, 14}},
	{"John F. Kennedy", "Democratic", 1961, 1963, 214, []int{70, 89, 55}},
	{"Lyndon B. Johnson", "Democratic", 1963, 1969, 325, []int{7, 56, 74, 57, 66, 56, 9}},
	{"Richard Nixon", "Republican", 1969, 1974, 346, []int{52, 72, 63, 55, 64, 40}},
	{"Gerald R. Ford", "Republican", 1974, 1977, 169, []int{29, 67, 56, 17}},
	{"Jimmy Carter", "Democratic", 1977, 1981, 320, []int{66, 78, 77, 73, 26}},
	{"Ronald Reagan", "Republican", 1981, 1989, 381, []int{50, 63, 57, 41, 45, 37, 43, 40, 5}},
	{"George H.W. Bush", "Republican", 1989, 1993, 166, []int{31, 43, 46, 40, 6}},
	{"William J. Clinton", "Democratic", 1993, 2001, 364, []int{57, 54, 40, 49, 38, 38, 35, 41, 12}},
	{"George W. Bush", "Republican", 2001, 2009, 291, []int{54, 31, 41, 45, 26, 27, 32, 30, 5}},
	{"Barack Obama", "Democratic", 2009, 2017, 277, []int{40, 35, 34, 39, 20, 31, 29, 42, 7}},
	{"Donald J. Trump", "Republican", 2017, 2021, 220, []int{55, 37, 45, 69, 14}},
	{"Joseph R. Biden, Jr.", "Democratic", 2021, 2025, 162, []int{77, 29, 24, 19, 13}},
	{"Donald J. Trump", "Republican", 2025, 2026, 293, []int{225, 68}},
}

// executiveOfficer is who held an office on 2 December 2026: the name as
// the office's own page prints it, the office by its title in the law,
// and that page's source.
type executiveOfficer struct {
	Office, Name, Title, Source string
}

// executivePresident and executiveVicePresident are as the White House's
// page of the administration names them.
var (
	executivePresident     = executiveOfficer{"President", "Donald J. Trump", "President of the United States", "executive-white-house"}
	executiveVicePresident = executiveOfficer{"Vice President", "JD Vance", "Vice President of the United States", "executive-white-house"}
)

// executiveHeads are the heads of the fifteen departments, in the order of
// executiveDepartments, each as the department's own page names them; none
// was acting. The White House's list of the Cabinet names the same
// fifteen, four in shorter forms: Brooke Rollins, Sean Duffy, Linda
// McMahon and Doug Collins. The Department of Defense's page calls its
// head the Secretary of War, the title Executive Order 14347 allows.
var executiveHeads = []executiveOfficer{
	{"State", "Marco Rubio", "Secretary of State", "executive-head-state"},
	{"the Treasury", "Scott Bessent", "Secretary of the Treasury", "executive-head-treasury"},
	{"Defense", "Pete Hegseth", "Secretary of Defense", "executive-head-defense"},
	{"Justice", "Todd Blanche", "Attorney General", "executive-head-justice"},
	{"the Interior", "Doug Burgum", "Secretary of the Interior", "executive-head-interior"},
	{"Agriculture", "Brooke L. Rollins", "Secretary of Agriculture", "executive-head-agriculture"},
	{"Commerce", "Howard Lutnick", "Secretary of Commerce", "executive-head-commerce"},
	{"Labor", "Keith Sonderling", "Secretary of Labor", "executive-head-labor"},
	{"Health and Human Services", "Robert F. Kennedy, Jr.", "Secretary of Health and Human Services", "executive-head-hhs"},
	{"Housing and Urban Development", "Scott Turner", "Secretary of Housing and Urban Development", "executive-head-hud"},
	{"Transportation", "Sean P. Duffy", "Secretary of Transportation", "executive-head-transportation"},
	{"Energy", "Chris Wright", "Secretary of Energy", "executive-head-energy"},
	{"Education", "Linda E. McMahon", "Secretary of Education", "executive-head-education"},
	{"Veterans Affairs", "Douglas A. Collins", "Secretary of Veterans Affairs", "executive-head-va"},
	{"Homeland Security", "Markwayne Mullin", "Secretary of Homeland Security", "executive-head-dhs"},
}

// executiveAdministrators are the heads of the two other agencies the pies
// count whom the White House lists in the Cabinet, each as the agency's
// own page names them.
var executiveAdministrators = []executiveOfficer{
	{"Environmental Protection Agency", "Lee Zeldin", "Administrator of the Environmental Protection Agency", "executive-head-epa"},
	{"Small Business Administration", "Kelly Loeffler", "Administrator of the Small Business Administration", "executive-head-sba"},
}

// line is an officer as a List names them: "Marco Rubio, Secretary of
// State".
func (o executiveOfficer) line() string {
	l := o.Name + ", " + o.Title
	if o.Office == "Defense" {
		l += " (\"Secretary of War\" on the department's page)"
	}
	return l
}

// executiveLastOrder is the last order on the tables on 2 December 2026,
// Executive Order 14439.
const executiveLastOrder = 14439

func executive() *Node {
	n := &Node{ID: "executive-branch", Name: "Executive branch", Unit: "subjects",
		Figure: "The President and " + strconv.Itoa(len(executiveDepartments)) + " executive departments",
		Title:  "The Executive branch: the President and the departments",
		About:  "\"The executive Power shall be vested in a President of the United States of America.\" (the Constitution, Article II, Section 1). The President \"may require the Opinion, in writing, of the principal Officer in each of the executive Departments, upon any Subject relating to the Duties of their respective Offices\" (Section 2), and \"shall take Care that the Laws be faithfully executed\" (Section 3). Its pies: the fifteen executive departments the law names, by their civilian employees; what the government spent in fiscal 2026, by who spent it; and the executive orders presidents have signed since 1937, by year. The President and the Vice President on 2 December 2026, as the White House names them:",
		Texts:  []string{"constitution"},
		Source: "executive-white-house",
		List:   []string{executivePresident.line(), executiveVicePresident.line()},
	}
	n.Parts = []*Node{executiveDepartmentsPie(n.ID), executiveSpending(n.ID), executiveOrders(n.ID)}
	for _, p := range n.Parts {
		p.Value = 1
	}
	return n
}

// executiveSpending is fiscal 2026's outlays by who spent them: the
// fifteen departments, the other agencies, and Congress and the courts,
// each a pie of its agencies; by function another way to count it.
func executiveSpending(parent string) *Node {
	id := parent + "/spending"
	n := &Node{ID: id, Name: "The spending", Unit: "dollars",
		Figure: "$" + executiveBillions(executiveOutlaysTotal) + " billion in fiscal 2026",
		Whole:  "$" + executiveBillions(executiveOutlaysTotal) + " billion in net outlays",
		Title:  "What the federal government spent in fiscal 2026, by who spent it",
		About:  fmt.Sprintf("The federal government's net outlays in its fiscal year 2026, 1 October 2025 to 30 September 2026, by the department or agency that spent them, as the Treasury's final Monthly Treasury Statement for the year gives them: $%s billion. Its receipts were $%s billion, and its deficit $%s billion.", executiveBillions(executiveOutlaysTotal), executiveBillions(executiveReceiptsAll), executiveBillions(executiveDeficit)),
		Source: "executive-mts-2026", Where: "Table 3, page 8"}
	kinds := []struct{ kind, id, name, title, about string }{
		{executiveDepartment, "departments", "The 15 departments", "The fifteen departments' outlays in fiscal 2026",
			"The fifteen executive departments' net outlays, the Treasury's with the interest it paid on the public debt."},
		{executiveAgency, "other-agencies", "Other agencies", "The other agencies' outlays in fiscal 2026",
			"The agencies outside the fifteen departments, as Table 3 names them, the Social Security Administration the largest."},
		{executiveBranch, "congress-and-courts", "Congress and the courts", "Congress's and the courts' outlays in fiscal 2026",
			"The other two branches' net outlays, as the same table gives them."},
	}
	var less []string
	lessSum := 0
	for _, k := range kinds {
		kn := &Node{ID: id + "/" + k.id, Name: k.name, Unit: "dollars", Title: k.title, About: k.about,
			Source: "executive-mts-2026", Where: "Table 3, page 8"}
		byAgency := map[string]*Node{}
		sum := 0
		for _, o := range executiveOutlays {
			if o.Kind != k.kind {
				continue
			}
			if o.Millions < 0 {
				less = append(less, fmt.Sprintf("the %s's $%s billion", o.Agency, executiveBillions(-o.Millions)))
				lessSum += -o.Millions
				continue
			}
			sum += o.Millions
			a, ok := byAgency[o.Agency]
			if !ok {
				a = &Node{ID: kn.ID + "/" + slug(executiveShort(o.Agency)), Name: executiveShort(o.Agency),
					Source: "executive-mts-2026", Where: "Table 3, page 8"}
				byAgency[o.Agency] = a
				kn.Parts = append(kn.Parts, a)
			}
			a.Value += float64(o.Millions) * 1e6
			if o.Line != "" {
				a.Parts = append(a.Parts, &Node{ID: a.ID + "/" + slug(o.Line), Name: o.Line, Value: float64(o.Millions) * 1e6,
					Figure: "$" + executiveBillions(o.Millions) + " billion", Source: "executive-mts-2026", Where: "Table 3, page 8"})
			}
		}
		for _, a := range kn.Parts {
			a.Figure = "$" + executiveBillions(int(a.Value/1e6)) + " billion"
			a.About = "Net outlays in fiscal 2026, on Table 3's line " + executiveTableName(a.Name) + "."
			if a.Name == "Defense, military programs" {
				a.About += " Table 3 gives the Corps of Engineers and \"Other Defense Civil Programs\" lines of their own, counted here with the other agencies."
			}
			if len(a.Parts) > 1 {
				a.Unit, a.Title = "dollars", "The "+a.Name+"'s outlays in fiscal 2026, by Table 3's lines"
				sortParts(a.Parts)
				a.About = "The Treasury's net outlays in fiscal 2026: the gross interest on the Treasury's debt securities, and the rest of what it spent, by Table 3's two lines."
			}
		}
		sortParts(kn.Parts)
		kn.Value, kn.Figure = float64(sum)*1e6, "$"+executiveBillions(sum)+" billion"
		n.Parts = append(n.Parts, kn)
	}
	receipts := 0
	for _, o := range executiveOutlays {
		if o.Kind == executiveReceipts {
			receipts += -o.Millions
		}
	}
	slices := 0
	for _, p := range n.Parts {
		slices += int(p.Value / 1e6)
	}
	n.Note = fmt.Sprintf("The slices add to $%s billion, the sum of Table 3's lines above zero. Its total, $%s billion, is what remains after $%s billion of undistributed offsetting receipts, which the government counts against its outlays as a whole rather than one agency's (among them the interest its trust funds received, $%s billion, and the employer's share of federal employees' retirement), and %s, which took in more than they spent.",
		executiveBillions(slices), executiveBillions(executiveOutlaysTotal), executiveBillions(receipts), executiveBillions(217671), strings.Join(less, " and "))
	if d := executiveOutlaysTotal - (slices - receipts - lessSum); d != 0 {
		n.Note += fmt.Sprintf(" The table's lines, in millions, add to $%d million less than its printed total, by its rounding.", d)
	}
	sortParts(n.Parts)
	n.Also = []*Node{executiveByFunction(id)}
	return n
}

// executiveByFunction is the same outlays by what they were for, Table
// 9's functions.
func executiveByFunction(parent string) *Node {
	id := parent + "/by-function"
	n := &Node{ID: id, Name: "By function", Unit: "dollars",
		Title:  "What the federal government spent in fiscal 2026, by what it was for",
		About:  "The same net outlays by the budget's functions, the purposes they served, from Table 9 of the same statement.",
		Source: "executive-mts-2026", Where: "Table 9, page 37"}
	sum, below := 0, []string{}
	for _, f := range executiveFunctions {
		if f.Millions < 0 {
			below = append(below, fmt.Sprintf("%s, −$%s billion", f.Name, executiveBillions(-f.Millions)))
			continue
		}
		sum += f.Millions
		n.Parts = append(n.Parts, &Node{ID: id + "/" + slug(f.Name), Name: f.Name, Value: float64(f.Millions) * 1e6,
			Figure: "$" + executiveBillions(f.Millions) + " billion", Source: "executive-mts-2026", Where: "Table 9, page 37"})
	}
	sortParts(n.Parts)
	n.Value, n.Figure = float64(sum)*1e6, "$"+executiveBillions(sum)+" billion"
	n.Whole = "$" + executiveBillions(executiveOutlaysTotal) + " billion in net outlays"
	n.Note = fmt.Sprintf("The slices add to $%s billion; two functions came to less than zero, %s, and bring the total to $%s billion.", executiveBillions(sum), strings.Join(below, ", and "), executiveBillions(executiveOutlaysTotal))
	return n
}

// executiveOrders is the executive orders signed since 1937 by decade,
// each decade by year and each year of two presidents by party; by party
// another way to count them.
func executiveOrders(parent string) *Node {
	id := parent + "/orders"
	total := 0
	for _, p := range executivePresidencies {
		total += p.Total
	}
	n := &Node{ID: id, Name: "The orders", Unit: "orders",
		Figure: num(total) + " executive orders since 1937",
		Title:  "The executive orders signed since 1937, by when they were signed",
		About:  fmt.Sprintf("\"The President of the United States manages the operations of the Executive branch of Government through Executive orders. After the President signs an Executive order, the White House sends it to the Office of the Federal Register (OFR). The OFR numbers each order consecutively as part of a series and publishes it in the daily Federal Register shortly after receipt.\" The Office's disposition tables list every order signed since 1937, %s to 2 December 2026, the last of them Executive Order %d, by the president and the year it was signed.", num(total), executiveLastOrder),
		Source: "executive-fr-orders", Where: "its Executive Order Disposition Tables",
		More: []string{"judicial-fjc"}}
	// The orders by year and party, and by president.
	type signed struct {
		name, party string
		orders      int
	}
	type yearCount struct {
		dem, rep int
		signed   []signed
	}
	years := map[int]*yearCount{}
	first, last := 9999, 0
	for _, p := range executivePresidencies {
		for i, k := range p.Years {
			y := p.From + i
			if years[y] == nil {
				years[y] = &yearCount{}
			}
			years[y].signed = append(years[y].signed, signed{p.Name, p.Party, k})
			if p.Party == "Democratic" {
				years[y].dem += k
			} else {
				years[y].rep += k
			}
			first, last = min(first, y), max(last, y)
		}
	}
	yearNode := func(parent string, y int) *Node {
		c := years[y]
		yn := &Node{ID: parent + "/" + strconv.Itoa(y), Name: strconv.Itoa(y), Value: float64(c.dem + c.rep),
			Figure: executiveOrdersText(c.dem + c.rep), Source: "executive-fr-orders"}
		by := func(x signed) string {
			return fmt.Sprintf("%s by %s, a %s president", executiveOrdersText(x.orders), x.name, x.party)
		}
		switch {
		case c.dem > 0 && c.rep > 0:
			yn.Unit, yn.Title = "orders", "The executive orders signed in "+strconv.Itoa(y)+", by the president's party"
			yn.About = fmt.Sprintf("A year of two presidents: %s, and %s.", by(c.signed[0]), by(c.signed[1]))
			for _, x := range c.signed {
				yn.Parts = append(yn.Parts, &Node{ID: yn.ID + "/" + strings.ToLower(x.party), Name: x.party, Value: float64(x.orders),
					Figure: executiveOrdersText(x.orders), Source: "executive-fr-orders", About: strings.TrimSuffix("Signed by "+x.name, ".") + "."})
			}
			sortParts(yn.Parts)
		case len(c.signed) == 2:
			yn.About = fmt.Sprintf("Signed by two %s presidents: %s by %s and %s by %s.", c.signed[0].party,
				executiveOrdersText(c.signed[0].orders), c.signed[0].name, executiveOrdersText(c.signed[1].orders), c.signed[1].name)
		default:
			yn.About = "Signed by " + c.signed[0].name + ", a " + c.signed[0].party + " president."
		}
		if y == last {
			yn.About += " The year to 2 December."
		}
		return yn
	}
	decade := func(parent string, d int) *Node {
		from, to := max(d, first), min(d+9, last)
		name, in := strconv.Itoa(d)+"s", "the "+strconv.Itoa(d)+"s"
		if from != d || to != d+9 {
			name = strconv.Itoa(from) + "–" + strconv.Itoa(to)
			in = name
		}
		dn := &Node{ID: parent + "/" + strconv.Itoa(d) + "s", Name: name, Unit: "orders",
			Title:  "The executive orders signed in " + in + ", by year",
			Source: "executive-fr-orders"}
		sum := 0
		for y := from; y <= to; y++ {
			dn.Parts = append(dn.Parts, yearNode(dn.ID, y))
			sum += years[y].dem + years[y].rep
		}
		sortParts(dn.Parts)
		dn.Value, dn.Figure = float64(sum), executiveOrdersText(sum)
		dn.About = fmt.Sprintf("%s signed from %d to %d, by the year each was signed.", executiveOrdersText(sum), from, to)
		return dn
	}
	// Two decades a slice, in order, so the pie shows every era; each opens
	// into its decades, and each decade into its years.
	for d := first / 20 * 20; d <= last; d += 20 {
		from, to := max(d, first), min(d+19, last)
		if to/10 == from/10 {
			n.Parts = append(n.Parts, decade(id, from/10*10))
			continue
		}
		name := strconv.Itoa(from/10*10) + "s and " + strconv.Itoa(to/10*10) + "s"
		if from%10 != 0 || to%10 != 9 {
			name = strconv.Itoa(from) + "–" + strconv.Itoa(to)
		}
		sn := &Node{ID: id + "/" + strconv.Itoa(from) + "-" + strconv.Itoa(to), Name: name, Unit: "orders",
			Title:  "The executive orders signed from " + strconv.Itoa(from) + " to " + strconv.Itoa(to) + ", by decade",
			Source: "executive-fr-orders"}
		for dd := from / 10 * 10; dd <= to; dd += 10 {
			sn.Parts = append(sn.Parts, decade(sn.ID, dd))
			sn.Value += sn.Parts[len(sn.Parts)-1].Value
		}
		sn.Figure = executiveOrdersText(int(sn.Value))
		sn.About = fmt.Sprintf("%s signed from %d to %d, by decade.", executiveOrdersText(int(sn.Value)), from, to)
		n.Parts = append(n.Parts, sn)
	}
	n.Also = []*Node{executiveByParty(id)}
	return n
}

// executiveByParty is the same orders by the party of the president who
// signed them, each party by decade.
func executiveByParty(parent string) *Node {
	id := parent + "/by-party"
	n := &Node{ID: id, Name: "By party", Unit: "orders",
		Title:  "The executive orders signed since 1937, by the president's party",
		About:  "The same orders by the party of the president who signed each. Democratic presidents held the office from 1937 to 1953, 1961 to 1969, 1977 to 1981, 1993 to 2001, 2009 to 2017 and 2021 to 2025; Republican presidents from 1953 to 1961, 1969 to 1977, 1981 to 1993, 2001 to 2009, 2017 to 2021 and since 2025. The tables begin in 1937, in Franklin D. Roosevelt's second term.",
		Source: "executive-fr-orders", More: []string{"judicial-fjc"}}
	total := 0
	for _, party := range []string{"Democratic", "Republican"} {
		pn := &Node{ID: id + "/" + strings.ToLower(party), Name: party + " presidents", Unit: "orders",
			Title: "The executive orders signed by " + party + " presidents, by decade", Source: "executive-fr-orders"}
		byDecade := map[int]int{}
		var order []int
		sum := 0
		for i, p := range executivePresidencies {
			if p.Party != party {
				continue
			}
			years := fmt.Sprintf("%d–%d", p.From, p.To)
			if i == len(executivePresidencies)-1 {
				years = fmt.Sprintf("since %d", p.From)
			}
			pn.List = append(pn.List, p.Name+", "+years+": "+executiveOrdersText(p.Total))
			for i, k := range p.Years {
				d := (p.From + i) / 10 * 10
				if _, ok := byDecade[d]; !ok {
					order = append(order, d)
				}
				byDecade[d] += k
				sum += k
			}
		}
		for _, d := range order {
			pn.Parts = append(pn.Parts, &Node{ID: pn.ID + "/" + strconv.Itoa(d) + "s", Name: strconv.Itoa(d) + "s", Value: float64(byDecade[d]),
				Figure: executiveOrdersText(byDecade[d]), Source: "executive-fr-orders"})
		}
		sortParts(pn.Parts)
		pn.Value, pn.Figure = float64(sum), executiveOrdersText(sum)
		pn.About = fmt.Sprintf("%s signed by %s presidents since 1937, by decade. The presidents, as the Federal Register's tables name them, with the orders each signed:", executiveOrdersText(sum), party)
		n.Parts = append(n.Parts, pn)
		total += sum
	}
	sortParts(n.Parts)
	n.Value, n.Figure = float64(total), executiveOrdersText(total)
	return n
}

// executiveOrdersText says how many orders: "1 order", "225 orders".
func executiveOrdersText(n int) string {
	if n == 1 {
		return "1 order"
	}
	return num(n) + " orders"
}

// executiveBillions writes millions of dollars as billions to a tenth:
// 7395800 is "7,395.8".
func executiveBillions(millions int) string {
	whole, tenth := millions/1000, (millions%1000+50)/100
	if tenth == 10 {
		whole, tenth = whole+1, 0
	}
	return commas(int64(whole)) + "." + strconv.Itoa(tenth)
}

// executiveShort is a department's or agency's name without "Department
// of": "Health and Human Services", "Defense (military programs)".
func executiveShort(name string) string {
	switch name {
	case "Department of Defense--Military Programs":
		return "Defense, military programs"
	case "Department of the Treasury":
		return "Treasury"
	case "Department of the Interior":
		return "Interior"
	}
	return strings.TrimPrefix(name, "Department of ")
}

// executiveTableName is a short name's line in Table 3.
func executiveTableName(short string) string {
	for _, o := range executiveOutlays {
		if executiveShort(o.Agency) == short {
			return "\"" + o.Agency + "\""
		}
	}
	return short
}

// executiveUnit is a part of a department as OPM's file names it, and
// its civilian employees on 30 September 2026.
type executiveUnit struct {
	Name      string
	Employees int
}

// executiveStaff is a department, or one of Defense's four parts, with
// its civilian employees on 30 September 2026 in OPM's file: its five
// largest units, and how many other units the file lists and their
// employees.
type executiveStaff struct {
	Name                   string
	Employees              int
	Units                  []executiveUnit
	Others, OtherEmployees int
}

// executiveDepartments are the fifteen executive departments, in the
// order 5 U.S.C. § 101 lists them, each named by its words after "The
// Department of". OPM's file gives State as a single unit, and Defense
// by the four parts in executiveDefense.
var executiveDepartments = []executiveStaff{
	{"State", 11243, nil, 0, 0},
	{"the Treasury", 83063, []executiveUnit{{"Internal Revenue Service", 71533}, {"Departmental Offices", 2974}, {"Comptroller of the Currency", 2528}, {"Bureau of the Fiscal Service", 1923}, {"Bureau of Engraving and Printing", 1463}}, 5, 2642},
	{"Defense", 668724, nil, 0, 0},
	{"Justice", 107944, []executiveUnit{{"Federal Bureau of Investigation", 35427}, {"Bureau of Prisons", 34099}, {"U.S. Attorneys", 10641}, {"Drug Enforcement Administration", 8542}, {"U.S. Marshals Service", 5375}}, 6, 13860},
	{"the Interior", 59498, []executiveUnit{{"National Park Service", 18976}, {"Office of the Secretary", 11397}, {"Fish and Wildlife Service", 6268}, {"Geological Survey", 5924}, {"Bureau of Land Management", 5773}}, 9, 11160},
	{"Agriculture", 76909, []executiveUnit{{"Forest Service", 32392}, {"Natural Resources Conservation Service", 8760}, {"Food Safety and Inspection Service", 7261}, {"Animal and Plant Health Inspection Service", 7088}, {"Agricultural Research Service", 4830}}, 23, 16578},
	{"Commerce", 41300, []executiveUnit{{"Patent and Trademark Office", 13516}, {"Census Bureau", 10907}, {"National Oceanic and Atmospheric Administration", 9872}, {"National Institute of Standards and Technology", 3177}, {"International Trade Administration", 1109}}, 7, 2719},
	{"Labor", 11168, []executiveUnit{{"Bureau of Labor Statistics", 1860}, {"Occupational Safety and Health Administration", 1557}, {"Mine Safety and Health Administration", 1359}, {"Wage and Hour Division", 1180}, {"Office of Workers' Compensation Programs", 1048}}, 16, 4164},
	{"Health and Human Services", 72959, []executiveUnit{{"Food and Drug Administration", 16416}, {"National Institutes of Health", 16393}, {"Indian Health Service", 12249}, {"Centers for Disease Control and Prevention", 9067}, {"Centers for Medicare & Medicaid Services", 5702}}, 12, 13132},
	{"Housing and Urban Development", 5845, []executiveUnit{{"Office of General Counsel", 1880}, {"Office of the Chief Human Capital Officer", 1293}, {"Office of Inspector General", 556}, {"Fair Housing and Equal Opportunity", 465}, {"Community Planning and Development", 432}}, 8, 1219},
	{"Transportation", 52754, []executiveUnit{{"Federal Aviation Administration", 44549}, {"Federal Highway Administration", 1971}, {"Office of the Secretary", 1520}, {"Federal Motor Carrier Safety Administration", 1015}, {"Federal Railroad Administration", 937}}, 6, 2762},
	{"Energy", 13441, []executiveUnit{{"The department's other offices", 12082}, {"Federal Energy Regulatory Commission", 1359}}, 0, 0},
	{"Education", 2303, []executiveUnit{{"Federal Student Aid", 800}, {"Office of Finance and Operations", 319}, {"Office for Civil Rights", 297}, {"Office of Inspector General", 153}, {"Office of Elementary and Secondary Education", 146}}, 13, 588},
	{"Veterans Affairs", 448850, []executiveUnit{{"Veterans Health Administration", 397705}, {"Veterans Benefits Administration", 29209}, {"Information and Technology", 6654}, {"Acquisition, Logistics and Construction", 3253}, {"Assistant Secretary for Management", 3176}}, 27, 8853},
	{"Homeland Security", 225910, []executiveUnit{{"Customs and Border Protection", 71381}, {"Transportation Security Administration", 59183}, {"Immigration and Customs Enforcement", 28502}, {"Citizenship and Immigration Services", 20322}, {"Federal Emergency Management Agency", 20126}}, 8, 26396},
}

// executiveDefense is the Department of Defense by the four parts OPM's
// file gives it: the three military departments, and the department's
// own agencies and offices.
var executiveDefense = []executiveStaff{
	{"Navy", 201155, []executiveUnit{{"Fleet Forces Command", 33673}, {"Naval Sea Systems Command", 33491}, {"Naval Air Systems Command", 26847}, {"Pacific Fleet", 25466}, {"Navy Installations Command", 18195}}, 15, 63483},
	{"Army", 180217, []executiveUnit{{"Corps of Engineers", 33121}, {"Transformation and Training Command", 24332}, {"Army National Guard units", 23674}, {"Installation Management Command", 18704}, {"Tank-Automotive and Armament Command", 8570}}, 52, 71816},
	{"Air Force", 150492, []executiveUnit{{"Air Force Materiel Command", 64498}, {"Air Education and Training Command", 12729}, {"Air National Guard units", 12035}, {"Air Combat Command", 10580}, {"Air Force Reserve Command", 8650}}, 54, 42000},
	{"Defense-wide", 136860, []executiveUnit{{"Military treatment facilities", 38047}, {"Defense Logistics Agency", 23008}, {"Department of War Education Activity", 11166}, {"Defense Commissary Agency", 9899}, {"Defense Finance and Accounting Service", 9303}}, 27, 45437},
}

// OPM's count of federal civilian employees on 30 September 2026, as its
// Workforce Size & Composition page prints it, and on 30 September 2025;
// the agencies and other bodies its file lists beyond the fifteen
// departments, with their employees, the five largest named.
const (
	executiveEmployees     = 2017021
	executiveEmployees2025 = 2190219
	executiveOtherBodies   = 108
	executiveOtherStaff    = 135110
)

// executiveAgencies are the five largest of the other agencies.
var executiveAgencies = []executiveUnit{
	{"Social Security Administration", 49720},
	{"National Aeronautics and Space Administration", 17152},
	{"Environmental Protection Agency", 12351},
	{"General Services Administration", 8222},
	{"Small Business Administration", 4980},
}

// executiveDepartmentsPie is the fifteen departments by their civilian
// employees, each a pie of its largest units; all of OPM's count, the
// other agencies' too, another way to count them.
func executiveDepartmentsPie(parent string) *Node {
	id := parent + "/departments"
	total := 0
	for _, d := range executiveDepartments {
		total += d.Employees
	}
	n := &Node{ID: id, Name: "The departments", Unit: "employees",
		Figure: fmt.Sprintf("%d departments: %s civilian employees", len(executiveDepartments), num(total)),
		Title:  "The " + strconv.Itoa(len(executiveDepartments)) + " executive departments' " + num(total) + " civilian employees on 30 September 2026",
		About: fmt.Sprintf("The fifteen executive departments 5 U.S.C. § 101 lists, the last of them added in 2006, the Department of Homeland Security, by their civilian employees on 30 September 2026, as the Office of Personnel Management's Federal Workforce Data counts them: %s of the %s it counts in all. A year before, on 30 September 2025, it counted %s in all. OPM's data cover \"all federal civilian employees of the Executive branch\" except those it lists, among them the Postal Service, the Central Intelligence Agency, the National Security Agency, the White House Office and the State Department's Foreign Service personnel. Members of the armed forces are not civilian employees and are not counted.",
			num(total), num(executiveEmployees), num(executiveEmployees2025)),
		Note:   "OPM notes that its September 2026 data lack about 10,000 records of Defense units, which it will add once they are submitted. Each department opens into its five largest units as OPM's file names them, and the rest.",
		Source: "executive-opm-employment", More: []string{"executive-opm-size", "executive-opm-coverage", "executive-usc-5-101", "executive-cabinet"}}
	n.About += " Its list names the departments' heads on 2 December 2026, each as the department's own page names them, none of them acting; the White House's list of the Cabinet names the same fifteen."
	for _, h := range executiveHeads {
		n.List = append(n.List, h.line())
		n.More = append(n.More, h.Source)
	}
	for _, d := range executiveDepartments {
		short := strings.TrimPrefix(d.Name, "the ")
		short = strings.ToUpper(short[:1]) + short[1:]
		did := id + "/" + slug(short)
		var dn *Node
		switch d.Name {
		case "Defense":
			dn = &Node{Unit: "employees", Title: "The civilian employees of the Department of Defense, by its four parts",
				About: "The Department of Defense's civilian employees by the four parts OPM's file gives it: the Departments of the Navy, with the Marine Corps, the Army and the Air Force, with the Space Force, and the department's own agencies and offices. OPM's pages call it the Department of War, a name Executive Order 14347 of 5 September 2025 allows in \"non-statutory documents within the executive branch\"; it adds, \"Statutory references to the Department of Defense, Secretary of Defense, and subordinate officers and components shall remain controlling until changed subsequently by the law.\"",
				More:  []string{"executive-eo-14347"}}
			for _, p := range executiveDefense {
				title := "The civilian employees of the Department of the " + p.Name + ", by its largest units"
				if p.Name == "Defense-wide" {
					title = "The civilian employees of the department's own agencies and offices, by their largest units"
				}
				pn := executiveStaffPie(did+"/"+slug(p.Name), p, p.Name, title)
				pn.About = fmt.Sprintf("%s civilian employees on 30 September 2026, by its five largest units in OPM's file and the rest.", num(p.Employees))
				dn.Parts = append(dn.Parts, pn)
			}
			sortParts(dn.Parts)
		case "State":
			dn = &Node{About: "OPM's file gives the Department of State as one unit, and leaves out its Foreign Service personnel."}
		default:
			dn = executiveStaffPie(did, d, short, "The civilian employees of the Department of "+d.Name+", by its largest units")
		}
		dn.ID, dn.Name, dn.Value = did, short, float64(d.Employees)
		dn.Figure = num(d.Employees) + " employees"
		dn.Source = "executive-opm-employment"
		if dn.About == "" {
			dn.About = fmt.Sprintf("The %s civilian employees of the Department of %s on 30 September 2026, by its five largest units in OPM's file and the rest.", num(d.Employees), d.Name)
		}
		if d.Name == "Energy" {
			dn.About = "The Department of Energy's 13,441 civilian employees on 30 September 2026. OPM's file gives no units within the department but the Federal Energy Regulatory Commission."
		}
		for _, h := range executiveHeads {
			if h.Office == d.Name {
				dn.About += " Its head on 2 December 2026, as the department's own page names them: " + h.line() + "."
				dn.More = append(dn.More, h.Source)
			}
		}
		n.Parts = append(n.Parts, dn)
	}
	sortParts(n.Parts)
	n.Also = []*Node{executiveAllStaff(id, total)}
	return n
}

// executiveStaffPie is a department's or a part's civilian employees by
// its five largest units and the rest.
func executiveStaffPie(id string, d executiveStaff, name, title string) *Node {
	n := &Node{ID: id, Name: name, Value: float64(d.Employees), Unit: "employees", Title: title,
		Figure: num(d.Employees) + " employees", Source: "executive-opm-employment"}
	for _, u := range d.Units {
		n.Parts = append(n.Parts, &Node{ID: id + "/" + slug(u.Name), Name: u.Name, Value: float64(u.Employees),
			Figure: num(u.Employees) + " employees", Source: "executive-opm-employment"})
	}
	if d.Others > 0 {
		n.Parts = append(n.Parts, &Node{ID: id + "/other-units", Name: fmt.Sprintf("%d other units", d.Others), Value: float64(d.OtherEmployees),
			Figure: num(d.OtherEmployees) + " employees", Source: "executive-opm-employment",
			About: fmt.Sprintf("The %d other units OPM's file lists, together.", d.Others)})
	}
	sortParts(n.Parts)
	return n
}

// executiveAllStaff is all of OPM's count: the fifteen departments, and
// the other agencies and bodies it lists.
func executiveAllStaff(parent string, departments int) *Node {
	id := parent + "/all"
	others := &Node{ID: id + "/other-agencies", Name: "Other agencies", Value: executiveOtherStaff, Unit: "employees",
		Figure: num(executiveOtherStaff) + " employees",
		Title:  "The other agencies' civilian employees on 30 September 2026",
		About:  fmt.Sprintf("The %d agencies and other bodies OPM's file lists beyond the fifteen departments, the largest named. Among them are a few OPM counts though they sit in the other branches, such as the Government Publishing Office and the U.S. Tax Court.", executiveOtherBodies),
		Source: "executive-opm-employment", More: []string{"executive-opm-coverage"}}
	rest := executiveOtherStaff
	for _, a := range executiveAgencies {
		an := &Node{ID: others.ID + "/" + slug(a.Name), Name: a.Name, Value: float64(a.Employees),
			Figure: num(a.Employees) + " employees", Source: "executive-opm-employment"}
		for _, h := range executiveAdministrators {
			if h.Office == a.Name {
				an.About = "Its head on 2 December 2026, as the agency's own page names them: " + h.line() + ", whom the White House lists in the Cabinet."
				an.More = []string{h.Source, "executive-cabinet"}
			}
		}
		others.Parts = append(others.Parts, an)
		rest -= a.Employees
	}
	others.Parts = append(others.Parts, &Node{ID: others.ID + "/the-rest", Name: fmt.Sprintf("%d others", executiveOtherBodies-len(executiveAgencies)), Value: float64(rest),
		Figure: num(rest) + " employees", Source: "executive-opm-employment"})
	sortParts(others.Parts)
	return &Node{ID: id, Name: "All civilian employees", Value: executiveEmployees, Unit: "employees",
		Figure: num(executiveEmployees) + " employees",
		Title:  "All the federal civilian employees OPM counted on 30 September 2026",
		About:  "\"" + num(executiveEmployees) + " Federal civilian employees are currently serving\", OPM's Workforce Size & Composition page reads: the fifteen departments' and the other agencies'.",
		Source: "executive-opm-size",
		Parts: []*Node{
			{ID: id + "/departments", Name: "The 15 departments", Value: float64(departments), Figure: num(departments) + " employees", Source: "executive-opm-employment"},
			others,
		}}
}
