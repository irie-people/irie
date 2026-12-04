package schools

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Industrial military complex, American Pie's slice
// (docs/proposals/american-pie.md), in the sketch's own word order; the
// usual name, the military-industrial complex, is Eisenhower's, from his
// farewell address of 17 January 1961, which the slice's card quotes. Its
// pies: the Department of Defense's budget for fiscal year 2026 by
// appropriation title, as enacted, with the request for 2027; national
// defense in the federal government's outlays of fiscal year 2025; the
// registrations the Department obligated the most to in contracts that
// year; and the arms sold abroad that year. Companies are named as
// USAspending lists them; no person is.

func init() {
	built["Industrial military complex"] = militaryComplex
	pieSources = append(pieSources, militarySources...)
}

// The farewell address's words the slice quotes, word for word from the
// National Archives' transcript, checked against the White House's press
// release of 17 January 1961, which the Eisenhower Presidential Library
// keeps.
const (
	militaryConjunction = "This conjunction of an immense military establishment and a large arms industry is new in the American experience."
	militaryCouncils    = "In the councils of government, we must guard against the acquisition of unwarranted influence, whether sought or unsought, by the military-industrial complex. The potential for the disastrous rise of misplaced power exists and will persist."
	militaryPosture     = "our industrial-military posture"
)

// militaryStatutory is Executive Order 14347's section 2(e), word for
// word from the Federal Register.
const militaryStatutory = "Statutory references to the Department of Defense, Secretary of Defense, and subordinate officers and components shall remain controlling until changed subsequently by the law."

// militaryTitle is an appropriation title of the Department of Defense's
// budget, in millions of dollars, as Appendix A of the Comptroller's
// overview of the 2027 budget prints it: what was enacted for fiscal year
// 2026, discretionary and mandatory (Table A-1), its discretionary part
// (Table A-4), the enacted by military department (Table A-3), and the
// request for 2027, discretionary, mandatory and in all (Table A-1).
type militaryTitle struct {
	Name                   string
	Enacted, Discretionary int
	Departments            [4]int
	Disc27, Mand27, Asked  int
}

// militaryDepartments are Table A-3's: the Departments of the Army, the
// Navy and the Air Force, and the Defense-wide accounts.
var militaryDepartments = [4]string{"Army", "Navy", "Air Force", "Defense-wide"}

// militaryTitles are the titles Table A-1 counts in the Defense Bill, and
// militaryConstruction those it counts in the Military Construction Bill.
var (
	militaryTitles = []militaryTitle{
		{"Military personnel", 196850, 193270, [4]int{77339, 66815, 52696, 0}, 205121, 0, 205121},
		{"Operation and maintenance", 354835, 334844, [4]int{73179, 92625, 83722, 105309}, 382422, 48166, 430588},
		{"Procurement", 219178, 163626, [4]int{30123, 100430, 73556, 15069}, 257591, 155504, 413096},
		{"Research, development, test and evaluation", 209424, 143962, [4]int{18166, 34608, 76609, 80041}, 218792, 124897, 343689},
		{"Revolving and management funds", 4185, 2132, [4]int{126, 382, 143, 3535}, 7508, 18748, 26256},
	}
	militaryConstruction = []militaryTitle{
		{"Military construction", 22748, 17852, [4]int{4154, 8223, 5476, 4896}, 26428, 407, 26835},
		{"Family housing", 1885, 1885, [4]int{617, 562, 644, 62}, 2138, 2278, 4416},
	}
)

// Appendix A's printed totals, in millions of dollars.
const (
	// Fiscal year 2026 as enacted (Table A-1), and its discretionary part
	// (Table A-4), each by bill.
	militaryEnacted          = 1009106
	militaryDefenseBill      = 984473
	militaryConstructionBill = 24633
	militaryDiscretionary    = 857571
	militaryDiscDefense      = 837834
	militaryDiscConstruction = 19737
	// Fiscal year 2025's actuals (Table A-1).
	militaryActual2025 = 861852
	// The request for 2027 (Table A-1): in all, discretionary and
	// mandatory, and by bill.
	militaryAsked             = 1450000
	militaryAskedDisc         = 1100000
	militaryAskedMand         = 350000
	militaryAskedDefense      = 1418750
	militaryAskedConstruction = 31250
)

// militaryDepartmentTotals are fiscal year 2026's enacted by military
// department (Table A-2).
var militaryDepartmentTotals = [4]int{203704, 303644, 292844, 208913}

// militaryGreenBook is the Green Book's discretionary budget authority for
// fiscal year 2026 by title (Table 2-1), in millions, and its total: a
// second copy of Table A-4's.
var militaryGreenBook = map[string]int{
	"Military personnel": 193270, "Operation and maintenance": 334844, "Procurement": 163626,
	"Research, development, test and evaluation": 143962, "Military construction": 17852,
	"Family housing": 1885, "Revolving and management funds": 2132,
}

const militaryGreenBookTotal = 857571

// militarySuperfunction is a line of OMB's Historical Table 3.1: outlays
// in fiscal year 2025 in millions of dollars, and the percentage of all
// outlays it prints.
type militarySuperfunction struct {
	Name    string
	Outlays int
	Pct     float64
	About   string
}

// militarySuperfunctions are Table 3.1's superfunctions for fiscal year
// 2025, national defense first; militaryOutlays its total, and
// militaryDefenseGDP national defense's percentage of the gross domestic
// product.
var militarySuperfunctions = []militarySuperfunction{
	{"National defense", 916140, 13.1, ""},
	{"Human resources", 4706716, 67.1, "Social Security, Medicare, health, income security, veterans' benefits and services, and education, training, employment and social services"},
	{"Net interest", 970065, 13.8, ""},
	{"Physical resources", 310162, 4.4, "transportation, natural resources and environment, community and regional development, energy, and commerce and housing credit"},
	{"Other functions", 258276, 3.7, "the administration of justice, agriculture, international affairs, general science, space and technology, and general government"},
	{"Undistributed offsetting receipts", -150254, -2.1, ""},
}

const (
	militaryOutlays    = 7011105
	militaryDefenseGDP = 3.0
)

// militarySubfunctions are national defense's outlays in fiscal year 2025
// by subfunction, in millions (Historical Table 3.2), and
// militaryDoDOutlays subfunction 051's by title.
var (
	militarySubfunctions = []struct {
		Code, Name string
		Outlays    int
	}{
		{"051", "Department of Defense–Military", 868426},
		{"053", "Atomic energy defense activities", 36551},
		{"054", "Defense-related activities", 11163},
	}
	militaryDoDOutlays = []struct {
		Name    string
		Outlays int
	}{
		{"Military personnel", 206527},
		{"Operation and maintenance", 342398},
		{"Procurement", 161963},
		{"Research, development, test and evaluation", 141424},
		{"Military construction", 13150},
		{"Family housing", 1785},
		{"Other", 1179},
	}
)

// militaryContracts is what the Department of Defense obligated in
// contracts in fiscal year 2025, in dollars, as USAspending counts it: the
// same to the cent by its search by fiscal year and by its agency's
// obligations by award category.
const militaryContracts = 526936221089.68

// militaryRegistration is a contractor's registration, as USAspending's
// search by recipient lists it: its name, where its profile places it
// (AmerisourceBergen's, whose profile did not load, where its awards do),
// its Unique Entity ID, and what the Department obligated to it in
// contracts in fiscal year 2025.
type militaryRegistration struct {
	Name, Place, UEI string
	Obligated        float64
}

// militaryRegistrations are the fifteen registrations the Department
// obligated the most to in fiscal year 2025, largest first; the pie gives
// the first five slices, and lists the next ten.
var militaryRegistrations = []militaryRegistration{
	{"Lockheed Martin Corporation", "Fort Worth, Texas", "G4KDGE4JFFK7", 34092477120.55},
	{"Electric Boat Corporation", "Groton, Connecticut", "E7BEKJ4V9528", 21366142819.40},
	{"Raytheon Company", "Tucson, Arizona", "VTEWM5QSE598", 12073585191.13},
	{"Lockheed Martin Corporation", "Grand Prairie, Texas", "XFJMYSYFJEK4", 11016914156.25},
	{"AmerisourceBergen Drug Corp", "Conshohocken, Pennsylvania", "KABZK8W6PQT3", 7441553973.52},
	{"RTX Corporation", "East Hartford, Connecticut", "QN1BCFY7JDJ5", 7279061880.52},
	{"Humana Government Business Inc", "Louisville, Kentucky", "ZE6ZM6NKSV43", 6513706438.99},
	{"The Boeing Company", "Saint Louis, Missouri", "JJM4FRDZJDX1", 6293681473.54},
	{"Lockheed Martin Corporation", "Orlando, Florida", "H7PNSVNN5827", 6290062065.23},
	{"Atlantic Diving Supply, Inc.", "Virginia Beach, Virginia", "GJMSFBCNMSK3", 5763553855.08},
	{"Sikorsky Aircraft Corporation", "Stratford, Connecticut", "UTJWTSLMFNG4", 4916533046.45},
	{"Raytheon Company", "Andover, Massachusetts", "XSV6AZJ6SDJ7", 4839159611.55},
	{"Huntington Ingalls Incorporated", "Pascagoula, Mississippi", "C3NLZNSMU254", 4628938515.34},
	{"The Boeing Company", "Tukwila, Washington", "WZWRLY4G3PL8", 4363519720.34},
	{"BAE Systems Land & Armaments L.P.", "York, Pennsylvania", "DMHSJF9K3XP9", 4320016958.43},
}

// militaryShown is how many of the registrations are slices of their own.
const militaryShown = 5

// militaryArm is a part of fiscal year 2025's arms sales in hundredths of
// a billion dollars, with the places the source prints it to.
type militaryArm struct {
	Name       string
	Hundredths int
	Places     int
	About      string
}

// The arms sales of fiscal year 2025, as the State Department's fact sheet
// and the Defense Security Cooperation Agency's Fast Facts print them.
var (
	militaryFMS = militaryArm{"Foreign Military Sales", 10438, 2,
		"Sales government to government: in the State Department's words, \"the total value of transferred defense articles and services and security cooperation activities conducted under the Foreign Military Sales system\". At the year's end 16,098 cases were under oversight, with an open case value of over $934 billion. Over the three years to 2025 they averaged $101.04 billion a year; in fiscal year 2024 they came to $117.85 billion."}
	militaryFMSParts = []militaryArm{
		{"Paid by the buyers", 7590, 2, "\"Sales funded by partner nations and international organizations under the Foreign Military Sales Program\", in the Defense Security Cooperation Agency's words."},
		{"Foreign Military Financing", 1792, 2, "Sales funded through the State Department's Foreign Military Financing program, under Title 22 of the U.S. Code."},
		{"Building Partner Capacity", 1056, 2, "Transfers \"funded through Department of Defense Building Partner Capacity programs and certain Department of State programs funded under the Foreign Assistance Act\", in the State Department's words."},
	}
	militaryDCS = militaryArm{"Direct Commercial Sales", 22680, 1,
		"Sales by companies under the State Department's licenses: in its words, \"the total authorized value for privately contracted Direct Commercial Sales (DCS) authorizations\", which \"includes the value of hardware, services, and technical data authorized for exports, temporary imports, reexports, retransfers, and brokering\". It adjudicated 26,621 licenses. In fiscal year 2024 they came to $200.8 billion."}
)

// militaryArmsTotal is the fact sheet's total sales, in hundredths of a
// billion.
const militaryArmsTotal = 33118

// militaryNotified are the fact sheet's examples of sales notified to
// Congress in fiscal year 2025, as it gives them.
var (
	militaryNotifiedFMS = []string{
		"Israel – Munitions, Guidance Kits, Fuzes, and Munitions Support ($6.75 billion)",
		"Philippines – F-16 Aircraft ($5.58 billion)",
		"Egypt – Abrams Tank Refurbishment, Support, & Equipment ($4.69 billion)",
		"Egypt – National Advanced Surface-to-Air Missile System ($4.67 billion)",
		"Japan – Advanced Medium-Range Air-to-Air Missiles ($3.64 billion)",
		"Kingdom of Saudi Arabia – Advanced Medium Range Air-to-Air Missiles ($3.5 billion)",
		"Peru – F-16 Aircraft ($3.42 billion)",
		"Norway – HH-60W Helicopters ($2.6 billion)",
		"The Netherlands – Tomahawk Land Attack Missiles ($2.19 billion)",
		"Israel – Munitions and Munitions Support ($2.04 billion)",
		"Australia – F/A-18F and EA-18G Sustainment Support ($2.0 billion)",
	}
	militaryNotifiedDCS = []string{
		"Japan – CH-47 JAX Chinook Helicopters ($1.6B)",
		"Canada – MQ-9B UAS ($1.4B)",
		"United Kingdom – F135 Engine Parts and Components for the U.S. Government ($850M)",
		"Israel – Joint Direct Attack Munitions and Small Diameter Bombs ($688M)",
	}
)

func militaryComplex() *Node {
	n := &Node{ID: "industrial-military-complex", Name: "Industrial military complex", Unit: "subjects",
		Figure: "Defense: " + militaryMillions(militaryEnacted) + " for 2026",
		Title:  "The industrial military complex: the defense budget, its contractors and arms sales",
		About:  "In his farewell address of 17 January 1961, President Dwight D. Eisenhower said: \"" + militaryConjunction + "\" And: \"" + militaryCouncils + "\" The usual name, the military-industrial complex, is his; the sketch's word order is one the address uses too, in \"" + militaryPosture + "\". Its pies, from the government's own counts: the Department of Defense's budget for fiscal year 2026, by appropriation title; national defense in what the federal government paid out in fiscal year 2025; the contractors the Department obligated the most to that year; and the arms the United States sold abroad that year.",
		Source: "military-nara-farewell", More: []string{"military-eisenhower-library-farewell"},
	}
	n.Parts = []*Node{militaryBudget(n.ID), militaryOutlaysNode(n.ID), militaryContractorsNode(n.ID), militaryArmsNode(n.ID)}
	for _, p := range n.Parts {
		p.Value = 1
	}
	return n
}

// militaryBudget is fiscal year 2026's budget as enacted, by title: the
// Defense Bill's five, and the Military Construction Bill's two as one
// slice; each title opens by military department. The request for 2027
// is another way to count it.
func militaryBudget(parent string) *Node {
	n := &Node{ID: parent + "/budget", Name: "The budget", Unit: "dollars",
		Figure: militaryMillions(militaryEnacted) + " enacted for 2026",
		Whole:  "$" + num(militaryEnacted) + " million enacted for fiscal year 2026",
		Title:  "The Department of Defense's budget for fiscal year 2026, by appropriation title",
		About: fmt.Sprintf("What was enacted for the Department of Defense for fiscal year 2026, from 1 October 2025 to 30 September 2026, by appropriation title, as the Comptroller's overview of the 2027 budget counts it: %s, of which %s discretionary and %s mandatory, from Public Law 119-21 of 4 July 2025, the reconciliation act, as the Department's spend plan divides it. Its actual budget for fiscal year 2025 was %s. The Department's budget documents call it the Department of War, a secondary title Executive Order 14347 of 5 September 2025 allows; in the order's words, \"%s\"",
			militaryMillions(militaryEnacted), militaryMillions(militaryDiscretionary), militaryMillions(militaryEnacted-militaryDiscretionary), militaryMillions(militaryActual2025), militaryStatutory),
		Note:   fmt.Sprintf("Table A-1's titles, in millions, add to $%s million, a million short of its total: in its words, \"Numbers may not add due to rounding.\"", num(militarySum(append(append([]militaryTitle{}, militaryTitles...), militaryConstruction...), func(t militaryTitle) int { return t.Enacted }))),
		Source: "military-overview-fy2027", Where: "Appendix A, Tables A-1 and A-4", More: []string{"military-green-book-fy2027", "military-pl-119-21", "military-eo-14347"},
	}
	for _, t := range militaryTitles {
		n.Parts = append(n.Parts, militaryTitleNode(n.ID, t))
	}
	mc := &Node{ID: n.ID + "/military-construction-and-family-housing", Name: "Military construction and family housing",
		Value: militaryConstructionBill * 1e6, Unit: "dollars",
		Figure: militaryMillions(militaryConstructionBill),
		Title:  "The Military Construction Bill's titles, fiscal year 2026",
		About:  fmt.Sprintf("The two titles Table A-1 counts in the Military Construction Bill; the other five are the Defense Bill's, %s in all.", militaryMillions(militaryDefenseBill)),
		Source: "military-overview-fy2027", Where: "Table A-1"}
	for _, t := range militaryConstruction {
		mc.Parts = append(mc.Parts, militaryTitleNode(mc.ID, t))
	}
	sortParts(mc.Parts)
	n.Parts = append(n.Parts, mc)
	sortParts(n.Parts)
	n.Also = []*Node{militaryRequest(n.ID)}
	return n
}

// militaryTitleNode is a title's enacted budget for fiscal year 2026, by
// military department.
func militaryTitleNode(parent string, t militaryTitle) *Node {
	about := "All of it discretionary."
	if t.Discretionary < t.Enacted {
		about = fmt.Sprintf("%s of it discretionary and %s mandatory.", militaryMillions(t.Discretionary), militaryMillions(t.Enacted-t.Discretionary))
	}
	n := &Node{ID: parent + "/" + slug(t.Name), Name: t.Name, Value: float64(t.Enacted) * 1e6, Unit: "dollars",
		Figure: militaryMillions(t.Enacted),
		Title:  t.Name + ", fiscal year 2026, by military department",
		About:  about,
		Source: "military-overview-fy2027", Where: "Tables A-1, A-3 and A-4"}
	for i, d := range t.Departments {
		if d == 0 {
			continue
		}
		n.Parts = append(n.Parts, &Node{ID: n.ID + "/" + slug(militaryDepartments[i]), Name: militaryDepartments[i],
			Value: float64(d) * 1e6, Figure: militaryMillions(d), Source: "military-overview-fy2027", Where: "Table A-3"})
	}
	sortParts(n.Parts)
	return n
}

// militaryRequest is the request for fiscal year 2027 by title.
func militaryRequest(parent string) *Node {
	n := &Node{ID: parent + "/request-2027", Name: "The request for 2027", Value: militaryAsked * 1e6, Unit: "dollars",
		Figure: militaryMillions(militaryAsked) + " requested for fiscal year 2027",
		Title:  "The Department's request for fiscal year 2027, by appropriation title",
		About: fmt.Sprintf("What the Department asked for fiscal year 2027, from 1 October 2026: %s, %s more than was enacted for 2026, of which %s discretionary and %s mandatory.",
			militaryMillions(militaryAsked), militaryMillions(militaryAsked-militaryEnacted), militaryMillions(militaryAskedDisc), militaryMillions(militaryAskedMand)),
		Source: "military-overview-fy2027", Where: "Table A-1"}
	for _, t := range militaryTitles {
		n.Parts = append(n.Parts, &Node{ID: n.ID + "/" + slug(t.Name), Name: t.Name, Value: float64(t.Asked) * 1e6,
			Figure: militaryMillions(t.Asked), About: militaryCapital(militaryAskedAbout(t)), Source: "military-overview-fy2027", Where: "Table A-1"})
	}
	mc := &Node{ID: n.ID + "/military-construction-and-family-housing", Name: "Military construction and family housing",
		Value: militaryAskedConstruction * 1e6, Figure: militaryMillions(militaryAskedConstruction),
		About:  "The Military Construction Bill's two titles:",
		Source: "military-overview-fy2027", Where: "Table A-1"}
	for _, t := range militaryConstruction {
		mc.List = append(mc.List, t.Name+": "+militaryMillions(t.Asked)+", "+militaryAskedAbout(t))
	}
	n.Parts = append(n.Parts, mc)
	sortParts(n.Parts)
	return n
}

func militaryAskedAbout(t militaryTitle) string {
	if t.Mand27 == 0 {
		return "all of it discretionary."
	}
	return militaryMillions(t.Disc27) + " discretionary and " + militaryMillions(t.Mand27) + " mandatory."
}

// militaryOutlaysNode is fiscal year 2025's federal outlays: national
// defense, which opens by subfunction, and all the rest.
func militaryOutlaysNode(parent string) *Node {
	def := militarySuperfunctions[0]
	n := &Node{ID: parent + "/outlays", Name: "Defense in federal outlays", Unit: "percent",
		Figure: militaryPct(def.Pct) + " of federal outlays in 2025",
		Whole:  militaryMillions(militaryOutlays) + " in federal outlays, fiscal year 2025",
		Title:  "What the federal government paid out in fiscal year 2025: national defense and all else",
		About: fmt.Sprintf("The federal government's outlays in fiscal year 2025, from 1 October 2024 to 30 September 2025, as the Office of Management and Budget's historical tables count them: %s. National defense, budget function 050, was %s of them, %s, and %s of the gross domestic product. The pie gives the percentages the table prints.",
			militaryMillions(militaryOutlays), militaryMillions(def.Outlays), militaryPct(def.Pct), militaryPct(militaryDefenseGDP)),
		Note:   "Outlays are what was paid out in the year, from that year's budget authority and earlier years', so they differ from the year's budget.",
		Source: "military-omb-hist-3-1", Where: "Table 3.1, fiscal year 2025", More: []string{"military-omb-hist-3-2"},
	}
	defense := &Node{ID: n.ID + "/national-defense", Name: "National defense", Value: def.Pct, Unit: "dollars",
		Figure: militaryMillions(def.Outlays) + ", " + militaryPct(def.Pct),
		Title:  "National defense's outlays in fiscal year 2025, by subfunction",
		About:  "Budget function 050, by its three subfunctions.",
		Source: "military-omb-hist-3-2", Where: "Table 3.2, fiscal year 2025", More: []string{"military-omb-hist-3-1"}}
	for _, s := range militarySubfunctions {
		sn := &Node{ID: defense.ID + "/" + slug(s.Code+" "+s.Name), Name: s.Name, Value: float64(s.Outlays) * 1e6,
			Figure: militaryMillions(s.Outlays), About: "Subfunction " + s.Code + ".",
			Source: "military-omb-hist-3-2", Where: "Table 3.2, fiscal year 2025"}
		if s.Code == "051" {
			sn.Unit = "dollars"
			sn.Title = "The Department of Defense's military outlays in fiscal year 2025, by title"
			sn.About = "Subfunction 051, by appropriation title: what was paid out in fiscal year 2025, where the budget's pie gives what was enacted for 2026."
			for _, o := range militaryDoDOutlays {
				sn.Parts = append(sn.Parts, &Node{ID: sn.ID + "/" + slug(o.Name), Name: o.Name, Value: float64(o.Outlays) * 1e6,
					Figure: militaryMillions(o.Outlays), Source: "military-omb-hist-3-2", Where: "Table 3.2, fiscal year 2025"})
			}
			sortParts(sn.Parts)
		}
		defense.Parts = append(defense.Parts, sn)
	}
	sortParts(defense.Parts)
	rest := militaryOutlays - def.Outlays
	others := &Node{ID: n.ID + "/all-other-outlays", Name: "All other outlays", Value: 100 - def.Pct,
		Figure: militaryMillions(rest) + ", " + militaryPct(100-def.Pct),
		About:  militaryOthersAbout(),
		Note:   "Table 3.1's total subtracts undistributed offsetting receipts; this slice, the total less national defense, nets them too.",
		Source: "military-omb-hist-3-1", Where: "Table 3.1, fiscal year 2025"}
	for _, s := range militarySuperfunctions[1:] {
		amount := militaryMillions(s.Outlays)
		if s.Outlays < 0 {
			amount = "less " + militaryMillions(-s.Outlays)
		}
		others.List = append(others.List, s.Name+": "+amount+", "+militaryPct(s.Pct))
	}
	n.Parts = []*Node{defense, others}
	return n
}

// militaryOthersAbout says what the superfunctions other than national
// defense hold.
func militaryOthersAbout() string {
	var parts []string
	for _, s := range militarySuperfunctions[1:] {
		if s.About != "" {
			parts = append(parts, strings.ToLower(s.Name[:1])+s.Name[1:]+" are "+s.About)
		}
	}
	return "Everything else the government paid out, by Table 3.1's superfunctions, with the percentage of all outlays it prints for each. " +
		militaryCapital(strings.Join(parts, "; ")) + "."
}

// militaryContractorsNode is fiscal year 2025's contract obligations: the
// five registrations obligated the most, and all the rest.
func militaryContractorsNode(parent string) *Node {
	n := &Node{ID: parent + "/contractors", Name: "The contractors", Unit: "dollars",
		Figure: billions(militaryContracts) + " in contracts in 2025",
		Whole:  billions(militaryContracts) + " obligated in contracts, fiscal year 2025",
		Title:  "The Department of Defense's contract obligations in fiscal year 2025, by registration",
		About:  fmt.Sprintf("What the Department of Defense obligated in contracts in fiscal year 2025, from 1 October 2024 to 30 September 2025, as USAspending.gov counts it: %s, to the five registrations it obligated the most to, and to all others.", militaryDollars(militaryContracts)),
		Note:   "USAspending counts each registration in the System for Award Management (SAM.gov) apart, and a company may hold many: nine of the hundred largest bear Lockheed Martin Corporation's name. Its links from a registration to a parent company differ from one registration to the next, even within one company, so the pie does not add a company's registrations together.",
		Source: "military-usaspending-recipients", Where: "the Department of Defense's contracts (award types A to D), 1 October 2024 to 30 September 2025",
		More: []string{"military-usaspending-agency"},
	}
	var top float64
	for _, r := range militaryRegistrations[:militaryShown] {
		name := r.Name
		if militaryNamesake(r) {
			name += ", " + militaryCity(r.Place)
		}
		about := fmt.Sprintf("Registered in %s, as Unique Entity ID %s: %s obligated.", r.Place, r.UEI, militaryDollars(r.Obligated))
		n.Parts = append(n.Parts, &Node{ID: n.ID + "/" + slug(r.Name+" "+r.UEI), Name: name, Value: r.Obligated,
			Figure: billions(r.Obligated),
			About:  about,
			Source: "military-usaspending-recipients", Where: n.Where})
		top += r.Obligated
	}
	others := &Node{ID: n.ID + "/all-other-registrations", Name: "All other registrations", Value: militaryContracts - top,
		Figure: billions(militaryContracts - top),
		About:  "The rest of the Department's contract obligations: the total less the five largest. The next ten registrations:",
		Source: "military-usaspending-recipients", Where: n.Where, More: []string{"military-usaspending-agency"}}
	for _, r := range militaryRegistrations[militaryShown:] {
		others.List = append(others.List, r.Name+", "+r.Place+": "+billions(r.Obligated))
	}
	n.Parts = append(n.Parts, others)
	return n
}

// militaryNamesake says whether another of the shown registrations bears
// the same name, so its slice needs its city.
func militaryNamesake(r militaryRegistration) bool {
	for _, o := range militaryRegistrations[:militaryShown] {
		if o.Name == r.Name && o.UEI != r.UEI {
			return true
		}
	}
	return false
}

// militaryCity is a place's city: "Fort Worth" of "Fort Worth, Texas".
func militaryCity(place string) string {
	for i := range place {
		if place[i] == ',' {
			return place[:i]
		}
	}
	return place
}

// militaryArmsNode is fiscal year 2025's arms sales: Foreign Military
// Sales, by who paid, and Direct Commercial Sales.
func militaryArmsNode(parent string) *Node {
	n := &Node{ID: parent + "/arms-sales", Name: "Arms sales", Unit: "dollars",
		Figure: militaryHundredths(militaryArmsTotal, 2) + " in 2025",
		Title:  "Arms sales abroad in fiscal year 2025: by the government, and by companies under license",
		About:  "In the State Department's words, \"In FY 2025 the number for total sales, both government to government Foreign Military Sales, and exports licensed via Direct Commercial Sales was $331.18 billion\". The Defense Security Cooperation Agency, which administers Foreign Military Sales, gives the same figures for them.",
		Note:   "The two count different things: Foreign Military Sales, the value transferred in the year; Direct Commercial Sales, the value the State Department's licenses authorized in it.",
		Source: "military-state-arms-fy2025", Where: "Total Sales, Foreign Military Sales and Direct Commercial Sales", More: []string{"military-dsca-fast-facts-fy25"},
	}
	fms := militaryArmNode(n.ID, militaryFMS, "military-state-arms-fy2025", "Foreign Military Sales")
	fms.Unit = "dollars"
	fms.Title = "Foreign Military Sales in fiscal year 2025, by who paid for them"
	fms.More = []string{"military-dsca-fast-facts-fy25"}
	// The fact sheet gives the same three figures, and the words the cards
	// quote from it.
	for _, p := range militaryFMSParts {
		part := militaryArmNode(fms.ID, p, "military-dsca-fast-facts-fy25", "FMS arms transfers")
		part.More = []string{"military-state-arms-fy2025"}
		fms.Parts = append(fms.Parts, part)
	}
	fms.About += " The State Department's examples of government-to-government sales notified to Congress in fiscal year 2025:"
	fms.List = militaryNotifiedFMS
	dcs := militaryArmNode(n.ID, militaryDCS, "military-state-arms-fy2025", "Direct Commercial Sales")
	dcs.About += " Its examples of major notifications to Congress in fiscal year 2025:"
	dcs.List = militaryNotifiedDCS
	n.Parts = []*Node{dcs, fms}
	return n
}

func militaryArmNode(parent string, a militaryArm, source, where string) *Node {
	return &Node{ID: parent + "/" + slug(a.Name), Name: a.Name, Value: float64(a.Hundredths) * 1e7,
		Figure: militaryHundredths(a.Hundredths, a.Places), About: a.About, Source: source, Where: where}
}

// militaryMillions writes millions of dollars as billions, as billions()
// does, from a billion: 1009106 is "$1,009 billion", 644 "$644 million".
func militaryMillions(m int) string {
	if m < 1000 {
		return "$" + num(m) + " million"
	}
	return billions(float64(m) * 1e6)
}

// militaryCapital starts a sentence with a capital.
func militaryCapital(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// militaryHundredths writes hundredths of a billion to the places its
// source prints: 10438 is "$104.38 billion".
func militaryHundredths(h, places int) string {
	return "$" + strconv.FormatFloat(float64(h)/100, 'f', places, 64) + " billion"
}

// militaryDollars writes dollars to the cent: "$526,936,221,089.68".
func militaryDollars(d float64) string {
	c := int64(math.Round(d * 100))
	return "$" + commas(c/100) + "." + fmt.Sprintf("%02d", c%100)
}

// militaryPct writes a printed percentage: "13.1%", "3.0%", "−2.1%".
func militaryPct(p float64) string {
	return strings.Replace(strconv.FormatFloat(p, 'f', 1, 64), "-", "−", 1) + "%"
}

// militarySum adds up a field of the titles.
func militarySum(ts []militaryTitle, f func(militaryTitle) int) int {
	s := 0
	for _, t := range ts {
		s += f(t)
	}
	return s
}

// militarySources are the Industrial military complex's sources.
var militarySources = []Source{
	{ID: "military-nara-farewell", Title: "President Dwight D. Eisenhower's Farewell Address (1961): transcript",
		By: "National Archives, Milestone Documents", URL: "https://www.archives.gov/milestone-documents/president-dwight-d-eisenhowers-farewell-address", Read: "2026-12-02"},
	{ID: "military-eisenhower-library-farewell", Title: "Farewell Address: the White House press release of 17 January 1961",
		By:  "Eisenhower Presidential Library, National Archives",
		URL: "https://www.eisenhowerlibrary.gov/sites/default/files/research/online-documents/farewell-address/1961-01-17-press-release.pdf", Read: "2026-12-02"},
	{ID: "military-overview-fy2027", Title: "Overview – FY 2027 Department of War Budget, Appendix A: Resource Exhibits, Tables A-1 to A-4",
		By:  "Office of the Under Secretary of War (Comptroller)/Chief Financial Officer, April 2026",
		URL: "https://comptroller.war.gov/Portals/45/Documents/defbudget/FY2027/FY2027_Budget_Request_Overview_Book.pdf", Read: "2026-12-02"},
	{ID: "military-green-book-fy2027", Title: "National Defense Budget Estimates for FY 2027 (the Green Book), Table 2-1",
		By:  "Office of the Under Secretary of War (Comptroller), September 2026",
		URL: "https://comptroller.war.gov/Portals/45/Documents/defbudget/FY2027/fy27_Green_Book.pdf", Read: "2026-12-02"},
	{ID: "military-pl-119-21", Title: "H.R. 1, 119th Congress: An act to provide for reconciliation pursuant to title II of H. Con. Res. 14 (Public Law 119-21, 4 July 2025)",
		By: "Congress.gov, Library of Congress", URL: "https://www.congress.gov/bill/119th-congress/house-bill/1", Read: "2026-12-02"},
	{ID: "military-eo-14347", Title: "Executive Order 14347 of September 5, 2025: Restoring the United States Department of War",
		By:  "Federal Register, 90 FR 43893 (10 September 2025)",
		URL: "https://www.federalregister.gov/documents/2025/09/10/2025-17508/restoring-the-united-states-department-of-war", Read: "2026-12-02"},
	{ID: "military-omb-hist-3-1", Title: "Historical Tables, Table 3.1: Outlays by Superfunction and Function: 1940–2031",
		By:  "Office of Management and Budget, Budget of the U.S. Government, Fiscal Year 2027",
		URL: "https://www.whitehouse.gov/wp-content/uploads/2026/04/hist03z1_fy2027.xlsx", Read: "2026-12-02"},
	{ID: "military-omb-hist-3-2", Title: "Historical Tables, Table 3.2: Outlays by Function and Subfunction: 1962–2031",
		By:  "Office of Management and Budget, Budget of the U.S. Government, Fiscal Year 2027",
		URL: "https://www.whitehouse.gov/wp-content/uploads/2026/04/hist03z2_fy2027.xlsx", Read: "2026-12-02"},
	{ID: "military-usaspending-recipients", Title: "Spending by recipient: the Department of Defense's contracts, fiscal year 2025",
		By:  "USAspending.gov, U.S. Department of the Treasury: API v2, a POST search, with places from the recipients' profiles",
		URL: "https://api.usaspending.gov/api/v2/search/spending_by_category/recipient/", Read: "2026-12-02"},
	{ID: "military-usaspending-agency", Title: "Department of Defense (agency 097): obligations by award category, fiscal year 2025",
		By:  "USAspending.gov, U.S. Department of the Treasury: API v2",
		URL: "https://api.usaspending.gov/api/v2/agency/097/obligations_by_award_category/?fiscal_year=2025", Read: "2026-12-02"},
	{ID: "military-state-arms-fy2025", Title: "Fiscal Year 2025 U.S. Arms Transfers and Defense Trade",
		By:  "U.S. Department of State, Bureau of Political-Military Affairs, fact sheet of 16 March 2026",
		URL: "https://www.state.gov/releases/bureau-of-political-military-affairs/2026/03/fiscal-year-2025-u-s-arms-transfers-and-defense-trade", Read: "2026-12-02"},
	{ID: "military-dsca-fast-facts-fy25", Title: "DSCA Fast Facts – FY 25",
		By:  "Defense Security Cooperation Agency, 9 March 2026",
		URL: "https://media.defense.gov/2026/Mar/10/2003897217/-1/-1/1/DSCA_FAST_FACTS_MAR_9_2026.PDF", Read: "2026-12-02"},
}
