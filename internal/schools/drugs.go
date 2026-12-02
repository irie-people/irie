package schools

import (
	"fmt"

	"github.com/irie-people/irie/internal/brand"
)

// Drugs, legal and federal (docs/proposals/american-pie.md): the federal
// schedules of controlled substances, with the findings the law requires
// for each and the entries the regulations list; cannabis, between the
// states' laws and the federal schedules; the deaths from drug overdoses;
// who paid for the prescription drugs bought at retail; and what
// Americans spent on medicines, alcohol and tobacco. "Federal" is our
// reading of the sketch's last word. The figures are drugsfigures.go's.

func init() {
	built["Drugs, legal and federal"] = drugs
	pieSources = append(pieSources, drugsSources...)
}

func drugs() *Node {
	n := &Node{ID: "drugs-legal-and-federal", Name: "Drugs, legal and federal", Unit: "subjects",
		Figure: fmt.Sprintf("5 federal schedules, %s entries", num(drugsEntries())),
		Title:  "Drugs, legal and federal: the schedules, cannabis, overdoses, prescriptions and spending",
		About: "The Controlled Substances Act of 1970 puts the drugs the federal government controls in five schedules, by their potential for abuse and their accepted medical use. In its words, a \"controlled substance\" is \"a drug or other substance, or immediate precursor, included in schedule I, II, III, IV, or V of part B of this subchapter. The term does not include distilled spirits, wine, malt beverages, or tobacco, as those terms are defined or used in subtitle E of the Internal Revenue Code of 1986.\" (21 U.S.C. 802(6)). " +
			"Its pies: the five schedules' entries in the federal regulations; cannabis, which most states' laws allow in some form while the federal schedules still hold most of it; the deaths from drug overdoses in 2024; who paid for the prescription drugs bought at retail in 2024; and what Americans spent in 2025 on medicines, alcohol and tobacco, the drugs sold legally.",
		Source: "drugs-usc-802", Where: "paragraph (6)",
	}
	n.Parts = []*Node{drugsSchedulesPie(n.ID), drugsCannabisPie(n.ID), drugsOverdosePie(n.ID), drugsPayersPie(n.ID), drugsSpendingPie(n.ID)}
	for _, p := range n.Parts {
		p.Value = 1
	}
	return n
}

// drugsEntries counts the five schedules' entries.
func drugsEntries() int {
	total := 0
	for _, s := range drugsScheduleList {
		total += s.entries()
	}
	return total
}

// drugsSchedulesPie is the five schedules by their entries, each a pie of
// the paragraphs of 21 CFR 1308 that list them.
func drugsSchedulesPie(parent string) *Node {
	n := &Node{ID: parent + "/schedules", Name: "The federal schedules", Unit: "entries",
		Figure: num(drugsEntries()) + " entries in 5 schedules",
		Title:  "The five federal schedules of controlled substances, by their entries in the regulations",
		About: "Congress set the findings a drug needs for each schedule (21 U.S.C. 812(b)), and the Drug Enforcement Administration's regulations list what each schedule holds (21 CFR 1308.11 to 1308.15). " +
			"Schedule I is for drugs with \"a high potential for abuse\" and \"no currently accepted medical use in treatment in the United States\"; Schedules II to V hold drugs with an accepted medical use, from the highest potential for abuse to the lowest. " +
			"Entries are counted as the regulations stood on " + niceDate(drugsCFRDate) + ": each numbered line that names a drug or a substance, or a class of them, counting the lines beneath one where it opens into a list, and leaving out numbers marked reserved.",
		Note:   "The count is ours, from the regulations' own lines: the regulations print no total. A line can hold a whole class, such as Schedule I's fentanyl-related substances or its cannabimimetic agents, and Schedule III's anabolic steroids count as the 86 the paragraph names.",
		Source: "drugs-ecfr-1308", Where: "21 CFR 1308.11 to 1308.15", More: []string{"drugs-usc-812"},
	}
	for _, s := range drugsScheduleList {
		sn := &Node{ID: n.ID + "/" + slug(s.Name), Name: s.Name, Value: float64(s.entries()), Unit: "entries",
			Figure: drugsCount(s.entries()),
			Title:  s.Name + "'s " + drugsCount(s.entries()) + ", by the paragraph that lists them",
			About:  "\"" + s.Findings + "\" (21 U.S.C. 812(b), the findings required for " + s.Name + "). " + s.Among,
			Source: "drugs-ecfr-1308", Where: s.Section, More: []string{"drugs-usc-812"}}
		for _, p := range s.Paras {
			sn.Parts = append(sn.Parts, &Node{ID: sn.ID + "/" + slug(p.Name), Name: p.Name, Value: float64(p.Entries),
				Figure: drugsCount(p.Entries),
				About:  p.About,
				Source: "drugs-ecfr-1308", Where: s.Section + "(" + p.Letter + ")"})
		}
		sortParts(sn.Parts)
		n.Parts = append(n.Parts, sn)
	}
	return n
}

// drugsCount writes a number of entries.
func drugsCount(n int) string {
	if n == 1 {
		return "1 entry"
	}
	return num(n) + " entries"
}

// drugsCannabisPie is the 50 states by what their laws allow of cannabis,
// beside what the federal schedules hold of it.
func drugsCannabisPie(parent string) *Node {
	n := &Node{ID: parent + "/cannabis", Name: "Cannabis, state and federal", Unit: "states",
		Figure: fmt.Sprintf("%d states allow adult use; %d allow medical use", drugsCannabisCount("adult"), drugsCannabisCount("adult")+drugsCannabisCount("medical")),
		Title:  "The 50 states by what their laws allow of cannabis, as of " + niceDate(drugsCannabisAsOf),
		About: "Federal law and most states' laws part ways on cannabis. The federal schedules list \"Marihuana\" in Schedule I, beside \"Marihuana Extract\" and \"Tetrahydrocannabinols\" (21 CFR 1308.11(d)(23), (58) and (31)); since 2018 the Act's definition of marijuana has left out hemp, cannabis with no more than 0.3% THC, a line a 2025 law redrew to count all THC, not only delta-9 THC. " +
			"Since " + niceDate("2026-04-28") + ", Schedule III has held \"Marijuana, as defined in 21 U.S.C. 802(16), in a U.S. Food and Drug Administration approved product or subject to a state medical marijuana license\" (21 CFR 1308.13(g)(2)), by a final rule that took effect the day it was published. " +
			"The hearing on moving all marijuana to Schedule III, proposed on " + niceDate("2024-05-21") + ", ran from " + niceDate("2026-06-29") + " to " + niceDate("2026-07-15") + "; on " + niceDate("2026-10-22") + " the presiding judge admitted a Government Accountability Office report to the record and allowed briefs on it to " + niceDate("2026-11-05") + ". The Federal Register had published no final rule on it by " + niceDate("2026-12-02") + ". " +
			"The Congressional Research Service counted, as of " + niceDate("2026-03-01") + ", 24 states allowing adult use, 40 with comprehensive medical laws, 8 allowing only \"limited-access medical cannabis\", low-THC cannabis or CBD oil, and Idaho and Kansas neither. Since then Georgia's Act 712, in effect from " + niceDate("2026-07-01") + ", renamed its \"low THC oil\" \"medical cannabis\", and the Marijuana Policy Project's list counts Georgia's the 41st comprehensive medical law; the pie moves Georgia, and its states' names are those of that list, which match the Service's counts.",
		Note:   "The April 2026 rule moved only marijuana in a product the Food and Drug Administration approved or under a state medical license: other marijuana stayed in Schedule I, and \"Activities related to recreational marijuana are illegal under the CSA\", in the Congressional Research Service's words. The rule itself says \"forty U.S. states have legalized the sale and use of marijuana for medical purposes\", the count before Georgia's law took effect. The District of Columbia and some territories allow medical or adult use too; the pie counts the 50 states.",
		Source: drugsCannabisSource, Where: drugsCannabisWhere,
		More: []string{"drugs-ga-sb220", "drugs-mpp-medical", "drugs-fr-rule-2026-08176", "drugs-fr-hearing-2026-08177", "drugs-dea-order-2026-10-22", "drugs-ecfr-1308"},
	}
	for _, g := range drugsCannabisGroups {
		gn := &Node{ID: n.ID + "/" + slug(g.Name), Name: g.Name, Value: float64(len(g.States)),
			Figure: states(len(g.States)),
			About:  g.About,
			Source: drugsCannabisSource, Where: drugsCannabisWhere}
		if len(g.States) > 0 {
			gn.List = g.States
		}
		n.Parts = append(n.Parts, gn)
	}
	sortParts(n.Parts)
	return n
}

// drugsCannabisCount is the states in the group of that kind.
func drugsCannabisCount(kind string) int {
	for _, g := range drugsCannabisGroups {
		if g.Kind == kind {
			return len(g.States)
		}
	}
	return 0
}

// drugsOverdosePie is 2024's drug overdose deaths by whether an opioid
// was involved, the opioid deaths by whether a synthetic opioid was.
func drugsOverdosePie(parent string) *Node {
	o := drugsOverdoses2024
	noOpioid, otherOpioid := o.Deaths-o.AnyOpioid, o.AnyOpioid-o.Synthetic
	n := &Node{ID: parent + "/overdose-deaths", Name: "Overdose deaths, 2024", Unit: "deaths",
		Figure: num(o.Deaths) + " deaths in 2024",
		Title:  "Drug overdose deaths in 2024, by whether an opioid was involved",
		About: fmt.Sprintf("In 2024, %s drug overdose deaths occurred, an age-adjusted rate of %.1f deaths per 100,000, down from %s in 2023 and from %s in 2022, the most of the years 2014 to 2024 that the report charts. "+
			"Of 2024's, %.1f%% were unintentional, %.1f%% suicides, %.1f%% of undetermined intent and less than 1%% homicides. "+
			"An opioid was involved in %s of the deaths, a synthetic opioid other than methadone, such as fentanyl, in %s.",
			num(o.Deaths), o.Rate, num(o.Deaths2023), num(o.Deaths2022), o.Unintentional, o.Suicide, o.Undetermined, pct(o.AnyOpioid, o.Deaths), pct(o.Synthetic, o.Deaths)),
		Note: fmt.Sprintf("These are final figures. NCHS's provisional counts, which come sooner, of the deaths that occurred in the 50 states and the District of Columbia, counted %s in 2024 against the final %s; they count %s in 2025 and %s in the 12 months to June 2026, which NCHS marks as underreported while its data are incomplete. ",
			num(drugsProvisional.Year2024), num(o.Deaths), num(drugsProvisional.Year2025), num(drugsProvisional.ToJune2026)) +
			"The records of 96% of 2024's overdose deaths named the drugs involved. One death can involve several drugs, and is counted under each, so the deaths involving each drug, below, add to more than all the deaths.",
		Source: "drugs-nchs-db549", Where: "Figure 1 and Figure 4's data tables", More: []string{"drugs-nchs-provisional"},
	}
	var involved []string
	for _, d := range drugsInvolved2024 {
		involved = append(involved, fmt.Sprintf("Involving %s (%s): %s deaths", d.Name, d.Code, num(d.Deaths)))
	}
	opioid := &Node{ID: n.ID + "/opioid", Name: "An opioid involved", Value: float64(o.AnyOpioid), Unit: "deaths",
		Figure: num(o.AnyOpioid) + " deaths",
		Title:  "Overdose deaths involving an opioid in 2024, by whether a synthetic opioid was involved",
		About:  "Deaths whose records name any opioid (ICD-10 codes T40.0 to T40.4 and T40.6): opium, heroin, natural and semisynthetic opioids such as morphine, oxycodone and hydrocodone, methadone, and synthetic opioids such as fentanyl, fentanyl analogs and tramadol.",
		Source: "drugs-nchs-db549", Where: "Figure 4's data table",
		Parts: []*Node{
			{ID: n.ID + "/opioid/synthetic", Name: "A synthetic opioid", Value: float64(o.Synthetic),
				Figure: num(o.Synthetic) + " deaths",
				About:  "Deaths involving synthetic opioids other than methadone (T40.4), such as fentanyl, fentanyl analogs and tramadol, whatever other drugs were involved.",
				Source: "drugs-nchs-db549", Where: "Figure 4's data table"},
			{ID: n.ID + "/opioid/other", Name: "Other opioids only", Value: float64(otherOpioid),
				Figure: num(otherOpioid) + " deaths",
				About:  "Deaths involving an opioid but no synthetic opioid other than methadone: heroin, methadone, or natural and semisynthetic opioids. Our subtraction: the deaths involving any opioid less those involving a synthetic one.",
				Source: "drugs-nchs-db549", Where: "Figure 4's data table"},
		}}
	none := &Node{ID: n.ID + "/no-opioid", Name: "No opioid recorded", Value: float64(noOpioid),
		Figure: num(noOpioid) + " deaths",
		About:  "Deaths whose records name no opioid: those from stimulants such as methamphetamine and cocaine, or other drugs, alone, and those whose records named no specific drug. Our subtraction: all the deaths less those involving an opioid.",
		Source: "drugs-nchs-db549", Where: "Figure 1 and Figure 4's data tables"}
	n.Parts = []*Node{opioid, none}
	n.List = involved
	n.Also = []*Node{drugsOverdoseBySex(n.ID), drugsOverdoseByAge(n.ID)}
	return n
}

func drugsOverdoseBySex(parent string) *Node {
	o := drugsOverdoses2024
	n := &Node{ID: parent + "/by-sex", Name: "By sex", Unit: "deaths", Value: float64(o.Deaths),
		Figure: num(o.Deaths) + " deaths, by sex",
		Title:  "Drug overdose deaths in 2024, by sex",
		About:  fmt.Sprintf("Men died of drug overdoses at %.1f per 100,000, age-adjusted, women at %.1f.", o.MaleRate, o.FemaleRate),
		Source: "drugs-nchs-db549", Where: "Figure 1's data table",
		Parts: []*Node{
			{ID: parent + "/by-sex/male", Name: "Male", Value: float64(o.Male), Figure: num(o.Male) + " deaths", Source: "drugs-nchs-db549", Where: "Figure 1's data table"},
			{ID: parent + "/by-sex/female", Name: "Female", Value: float64(o.Female), Figure: num(o.Female) + " deaths", Source: "drugs-nchs-db549", Where: "Figure 1's data table"},
		}}
	return n
}

func drugsOverdoseByAge(parent string) *Node {
	o := drugsOverdoses2024
	n := &Node{ID: parent + "/by-age", Name: "By age", Unit: "deaths", Value: float64(o.Deaths),
		Figure: num(o.Deaths) + " deaths, by age",
		Title:  "Drug overdose deaths in 2024, by age",
		About:  "Deaths by the age groups the report gives, with their rate per 100,000 people of that age; the rest, under 15 or of no stated age, are our subtraction from the total.",
		Source: "drugs-nchs-db549", Where: "Figure 2's data table"}
	rest := o.Deaths
	for _, a := range drugsOverdoseAges2024 {
		rest -= a.Deaths
		n.Parts = append(n.Parts, &Node{ID: n.ID + "/" + slug(a.Ages), Name: "Ages " + a.Ages, Value: float64(a.Deaths),
			Figure: fmt.Sprintf("%s deaths, %.1f per 100,000", num(a.Deaths), a.Rate),
			Source: "drugs-nchs-db549", Where: "Figure 2's data table"})
	}
	n.Parts = append(n.Parts, &Node{ID: n.ID + "/other-ages", Name: "Under 15, or no age stated", Value: float64(rest),
		Figure: num(rest) + " deaths",
		About:  "Our subtraction: all the deaths less the six age groups'.",
		Source: "drugs-nchs-db549", Where: "Figure 1 and Figure 2's data tables"})
	sortParts(n.Parts)
	return n
}

// drugsPayersPie is 2024's retail prescription drug spending by who paid.
func drugsPayersPie(parent string) *Node {
	n := &Node{ID: parent + "/prescriptions", Name: "Prescriptions, who paid", Unit: "dollars",
		Figure: drugsBillions(drugsRxTotal2024) + " in 2024",
		Title:  "Retail prescription drug spending in 2024, " + drugsBillions(drugsRxTotal2024) + ", by who paid",
		About: "The national health accounts' retail prescription drugs: \"the 'retail' sales of human-use dosage-form drugs, biological drugs, and diagnostic products that are available only by a prescription\". " +
			"Spending rose 7.9% in 2024, after 10.8% in 2023, and was 9% of all health spending. Health insurance paid " + drugsBillions(drugsRxInsurance2024) + " of it, " + fmt.Sprintf("%.1f%%", 100*drugsRxInsurance2024/drugsRxTotal2024) + ". " +
			"The companies that make, distribute and dispense the drugs, and the pharmacy benefit managers between them and the insurers, are on " + brand.Name + " People's Markets map, in its Health care markets.",
		Source: "drugs-cms-nhe", Where: "Table 16, 2024", More: []string{"drugs-cms-nhe-definitions", "drugs-markets"},
	}
	for _, p := range drugsRxPayers2024 {
		n.Parts = append(n.Parts, &Node{ID: n.ID + "/" + slug(p.Name), Name: p.Name, Value: p.Billions * 1e9,
			Figure: drugsBillions(p.Billions) + ", " + fmt.Sprintf("%.1f%%", 100*p.Billions/drugsRxTotal2024),
			About:  p.About,
			Source: "drugs-cms-nhe", Where: "Table 16, 2024"})
	}
	sortParts(n.Parts)
	return n
}

// drugsBillions writes billions as the health accounts print them, to a
// tenth.
func drugsBillions(b float64) string { return fmt.Sprintf("$%.1f billion", b) }

// drugsSpendingPie is what Americans spent in 2025 on the drugs the law
// sells: medicines, alcohol and tobacco.
func drugsSpendingPie(parent string) *Node {
	s := drugsSpending2025
	total := drugsTotal()
	alcohol := s.AlcoholHome.total() + s.AlcoholMeals
	n := &Node{ID: parent + "/legal-spending", Name: "Spending on legal drugs", Unit: "dollars",
		Figure: billions(total*1e6) + " in 2025",
		Title:  "What Americans spent on medicines, alcohol and tobacco in 2025, " + billions(total*1e6),
		About: fmt.Sprintf("The legal drugs in Americans' personal spending, by the national accounts: %s, %s of all their spending, %s. ", billions(total*1e6), drugsShare(total, s.AllSpending), billions(s.AllSpending*1e6)) +
			"Alcohol and tobacco are legal drugs that the Controlled Substances Act leaves out of its schedules by name (21 U.S.C. 802(6)).",
		Note:   fmt.Sprintf("The national accounts count prescription drugs their own way: %s in 2024, where the national health accounts count %s of retail prescription drugs, the figure the pie of who paid uses. The two value and bound the spending differently.", billions(s.Rx2024*1e6), drugsBillions(drugsRxTotal2024)),
		Source: "drugs-bea-pce", Where: "Table 2.4.5U, 2025", More: []string{"drugs-cms-nhe", "drugs-usc-802"},
	}
	home := &Node{ID: n.ID + "/alcohol/home", Name: "Bought to take home", Value: s.AlcoholHome.total() * 1e6, Unit: "dollars",
		Figure: billions(s.AlcoholHome.total() * 1e6),
		Title:  "Alcohol bought to take home in 2025, by kind",
		About:  "\"Alcoholic beverages purchased for off-premises consumption\": from stores, to drink elsewhere.",
		Source: "drugs-bea-pce", Where: "Table 2.4.5U, lines 99 to 102",
		Parts: []*Node{
			{ID: n.ID + "/alcohol/home/beer", Name: "Beer", Value: s.AlcoholHome.Beer * 1e6, Figure: billions(s.AlcoholHome.Beer * 1e6), Source: "drugs-bea-pce", Where: "Table 2.4.5U, line 102"},
			{ID: n.ID + "/alcohol/home/wine", Name: "Wine", Value: s.AlcoholHome.Wine * 1e6, Figure: billions(s.AlcoholHome.Wine * 1e6), Source: "drugs-bea-pce", Where: "Table 2.4.5U, line 101"},
			{ID: n.ID + "/alcohol/home/spirits", Name: "Spirits", Value: s.AlcoholHome.Spirits * 1e6, Figure: billions(s.AlcoholHome.Spirits * 1e6), Source: "drugs-bea-pce", Where: "Table 2.4.5U, line 100"},
		}}
	meals := &Node{ID: n.ID + "/alcohol/meals", Name: "With meals and drinks out", Value: s.AlcoholMeals * 1e6,
		Figure: billions(s.AlcoholMeals * 1e6),
		About:  "\"Alcohol in purchased meals\": the drinks bought at restaurants, bars and other places that serve them.",
		Source: "drugs-bea-pce", Where: "Table 2.4.5U, line 245"}
	n.Parts = []*Node{
		{ID: n.ID + "/prescription", Name: "Prescription drugs", Value: s.Rx * 1e6,
			Figure: billions(s.Rx * 1e6),
			About:  "Prescription drugs, as the national accounts count Americans' spending on them, whoever paid: the pie of who paid uses the national health accounts' own figure.",
			Source: "drugs-bea-pce", Where: "Table 2.4.5U, line 123"},
		{ID: n.ID + "/alcohol", Name: "Alcohol", Value: alcohol * 1e6, Unit: "dollars",
			Figure: billions(alcohol * 1e6),
			Title:  "Alcohol in Americans' spending in 2025, " + billions(alcohol*1e6) + ", by where it was bought",
			About:  "Beer, wine and spirits, bought to take home or with meals and drinks out.",
			Source: "drugs-bea-pce", Where: "Table 2.4.5U, lines 99 and 245",
			Parts: []*Node{home, meals}},
		{ID: n.ID + "/nonprescription", Name: "Nonprescription drugs", Value: s.OTC * 1e6,
			Figure: billions(s.OTC * 1e6),
			About:  "Medicines sold without a prescription.",
			Source: "drugs-bea-pce", Where: "Table 2.4.5U, line 124"},
		{ID: n.ID + "/tobacco", Name: "Tobacco", Value: s.Tobacco * 1e6,
			Figure: billions(s.Tobacco * 1e6),
			Source: "drugs-bea-pce", Where: "Table 2.4.5U, line 141"},
	}
	sortParts(n.Parts)
	return n
}

// drugsShare writes a as a share of b, to a tenth of a percent.
func drugsShare(a, b float64) string { return fmt.Sprintf("%.1f%%", 100*a/b) }
