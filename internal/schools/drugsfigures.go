package schools

import "github.com/irie-people/irie/internal/brand"

// The figures for American Pie's Drugs, legal and federal
// (docs/proposals/american-pie.md): the federal schedules' entries in the
// regulations, with the findings the law requires for each; the states'
// cannabis laws; 2024's drug overdose deaths; 2024's retail prescription
// drug spending by who paid; and 2025's spending on medicines, alcohol
// and tobacco. The tests hold them to their sources' printed totals and
// to each other.

// drugsCFRDate is the day the eCFR's copy of 21 CFR part 1308 stood at
// when read on 2 December 2026: the latest it had for Title 21.
const drugsCFRDate = "2026-11-30"

// drugsSchedule is one of the five schedules: the findings 21 U.S.C.
// 812(b) requires for it, word for word, a few of its entries by the
// names the regulations give them, and its entries by the lettered
// paragraph of its section of 21 CFR 1308 that lists them.
type drugsSchedule struct {
	Name, Section, Findings, Among string
	Paras                          []drugsPara
}

// drugsPara is a lettered paragraph of a schedule: its heading, shortened
// where it is long, and the entries it lists.
type drugsPara struct {
	Letter, Name string
	Entries      int
	About        string
}

func (s drugsSchedule) entries() int {
	n := 0
	for _, p := range s.Paras {
		n += p.Entries
	}
	return n
}

// drugsScheduleTotals are the schedules' entries as we counted them,
// which their paragraphs must add up to.
var drugsScheduleTotals = map[string]int{"Schedule I": 303, "Schedule II": 70, "Schedule III": 123, "Schedule IV": 83, "Schedule V": 14}

// drugsEntriesTotal is the five schedules' entries together.
const drugsEntriesTotal = 593

// drugsScheduleList are the five schedules. The findings are the 2024
// edition of the United States Code's, checked word for word against
// Cornell's Legal Information Institute's copy.
var drugsScheduleList = []drugsSchedule{
	{Name: "Schedule I", Section: "21 CFR 1308.11",
		Findings: "(A) The drug or other substance has a high potential for abuse. (B) The drug or other substance has no currently accepted medical use in treatment in the United States. (C) There is a lack of accepted safety for use of the drug or other substance under medical supervision.",
		Among:    "Among its entries: Heroin, Lysergic acid diethylamide, Marihuana, 3,4-methylenedioxymethamphetamine (MDMA), Peyote and Psilocybin.",
		Paras: []drugsPara{
			{"b", "Opiates", 121, "\"Opiates\": among them Acetyl fentanyl, Furanyl fentanyl and dozens more named for fentanyl, Isotonitazene and other nitazenes, and U-47700."},
			{"c", "Opium derivatives", 23, "\"Opium derivatives\": among them Heroin, Desomorphine and Pholcodine."},
			{"d", "Hallucinogenic substances", 118, "\"Hallucinogenic substances\": among them Lysergic acid diethylamide, Marihuana, Marihuana Extract, Tetrahydrocannabinols, 3,4-methylenedioxymethamphetamine (MDMA), Mescaline, Peyote and Psilocybin, and synthetic cathinones and cannabinoids by their chemical names."},
			{"e", "Depressants", 8, "\"Depressants\": Clonazolam, Diclazepam, Etizolam, Flualprazolam, Flubromazolam, gamma-hydroxybutyric acid (GHB), Mecloqualone and Methaqualone."},
			{"f", "Stimulants", 14, "\"Stimulants\": among them Cathinone, Methcathinone, Aminorex, N-Benzylpiperazine and Fenethylline."},
			{"g", "Cannabimimetic agents", 1, "\"Cannabimimetic agents\": one entry for a class, \"any substance that is a cannabinoid receptor type 1 (CB1 receptor) agonist as demonstrated by binding studies and functional assays within any of the following structural classes\", the five classes of synthetic cannabinoids the paragraph names by their chemistry."},
			{"h", "Temporary listings", 18, "\"Temporary listing of substances subject to emergency scheduling\": among them fentanyl-related substances, as a class, and O-desmethyltramadol."},
		}},
	{Name: "Schedule II", Section: "21 CFR 1308.12",
		Findings: "(A) The drug or other substance has a high potential for abuse. (B) The drug or other substance has a currently accepted medical use in treatment in the United States or a currently accepted medical use with severe restrictions. (C) Abuse of the drug or other substances may lead to severe psychological or physical dependence.",
		Among:    "Among its entries: Oxycodone, Hydrocodone, Morphine, Fentanyl, Methadone, cocaine, Amphetamine, Methamphetamine and Methylphenidate.",
		Paras: []drugsPara{
			{"b", "Opium, coca and their products", 23, "\"Substances, vegetable origin or chemical synthesis\": opium and its opiates, among them Codeine, Hydrocodone, Morphine and Oxycodone; Opium poppy and poppy straw; and Coca leaves, \"including cocaine\"."},
			{"c", "Opiates", 30, "\"Opiates\": among them Fentanyl, Carfentanil, Methadone, Remifentanil, Sufentanil and Tapentadol."},
			{"d", "Stimulants", 5, "\"Stimulants\": Amphetamine, Methamphetamine, Phenmetrazine, Methylphenidate and Lisdexamfetamine."},
			{"e", "Depressants", 5, "\"Depressants\": Amobarbital, Glutethimide, Pentobarbital, Phencyclidine and Secobarbital."},
			{"f", "Hallucinogenic substances", 2, "\"Hallucinogenic substances\": Nabilone, and Dronabinol in an oral solution in a drug product the Food and Drug Administration approved."},
			{"g", "Immediate precursors", 5, "\"Immediate precursors\": the chemicals one step from amphetamine and methamphetamine, phencyclidine (PCP) and fentanyl, such as Phenylacetone and 4-anilino-N-phenethylpiperidine (ANPP)."},
		}},
	{Name: "Schedule III", Section: "21 CFR 1308.13",
		Findings: "(A) The drug or other substance has a potential for abuse less than the drugs or other substances in schedules I and II. (B) The drug or other substance has a currently accepted medical use in treatment in the United States. (C) Abuse of the drug or other substance may lead to moderate or low physical dependence or high psychological dependence.",
		Among:    "Among its entries: Ketamine, Buprenorphine, testosterone and the other anabolic steroids, and, since 28 April 2026, marijuana in a product the Food and Drug Administration approved or subject to a state medical marijuana license.",
		Paras: []drugsPara{
			{"b", "Stimulants", 6, "\"Stimulants\": among them Benzphetamine and Phendimetrazine."},
			{"c", "Depressants", 19, "\"Depressants\": among them Ketamine, Perampanel, Tiletamine and zolazepam, drug products containing gamma hydroxybutyric acid that the Food and Drug Administration approved, and derivatives of barbituric acid."},
			{"d", "Nalorphine", 1, "\"Nalorphine\", a paragraph of its own."},
			{"e", "Narcotic drugs", 7, "\"Narcotic drugs\": limited amounts of codeine, dihydrocodeine, ethylmorphine, opium and morphine mixed with other active ingredients, and Buprenorphine."},
			{"f", "Anabolic steroids", 86, "\"Anabolic steroids\": the 86 the paragraph names, among them testosterone, nandrolone, stanozolol and trenbolone."},
			{"g", "Hallucinogenic substances", 4, "\"Hallucinogenic substances\": Dronabinol (synthetic) in sesame oil in a soft gelatin capsule the Food and Drug Administration approved, and, since 28 April 2026, Marijuana, Marijuana extract and Naturally derived delta-9-tetrahydrocannabinols \"in a U.S. Food and Drug Administration approved product or subject to a state medical marijuana license\"."},
		}},
	{Name: "Schedule IV", Section: "21 CFR 1308.14",
		Findings: "(A) The drug or other substance has a low potential for abuse relative to the drugs or other substances in schedule III. (B) The drug or other substance has a currently accepted medical use in treatment in the United States. (C) Abuse of the drug or other substance may lead to limited physical dependence or psychological dependence relative to the drugs or other substances in schedule III.",
		Among:    "Among its entries: Alprazolam, Diazepam, Lorazepam, Zolpidem, Phenobarbital, tramadol and Modafinil.",
		Paras: []drugsPara{
			{"b", "Narcotic drugs", 3, "\"Narcotic drugs\": limited amounts of difenoxin with atropine, Dextropropoxyphene, and tramadol."},
			{"c", "Depressants", 61, "\"Depressants\": among them Alprazolam, Clonazepam, Diazepam, Lorazepam, Midazolam, Phenobarbital, Zolpidem and Carisoprodol."},
			{"e", "Lorcaserin", 1, "\"Lorcaserin\", a paragraph of its own."},
			{"f", "Stimulants", 15, "\"Stimulants\": among them Modafinil, Phentermine and Solriamfetol."},
			{"g", "Other substances", 3, "\"Other substances\": Pentazocine, Butorphanol and Eluxadoline."},
		}},
	{Name: "Schedule V", Section: "21 CFR 1308.15",
		Findings: "(A) The drug or other substance has a low potential for abuse relative to the drugs or other substances in schedule IV. (B) The drug or other substance has a currently accepted medical use in treatment in the United States. (C) Abuse of the drug or other substance may lead to limited physical dependence or psychological dependence relative to the drugs or other substances in schedule IV.",
		Among:    "Among its entries: cough medicines with \"Not more than 200 milligrams of codeine per 100 milliliters or per 100 grams\", Pregabalin and Lacosamide. Its paragraph (b), narcotic drugs, has only reserved numbers.",
		Paras: []drugsPara{
			{"c", "Narcotic mixtures", 6, "\"Narcotic drugs containing non-narcotic active medicinal ingredients\": small amounts of codeine, dihydrocodeine, ethylmorphine, diphenoxylate, opium and difenoxin, mixed with other medicines."},
			{"d", "Stimulants", 1, "\"Stimulants\": Pyrovalerone."},
			{"e", "Depressants", 7, "\"Depressants\": Brivaracetam, Cenobamate, Ezogabine, Ganaxolone, Lacosamide, Lasmiditan and Pregabalin."},
		}},
}

// drugsCannabisGroup is the states whose laws allow cannabis alike: Kind
// is "adult", "medical", "limited" or "none".
type drugsCannabisGroup struct {
	Kind, Name, About string
	States            []string
}

// The cannabis tally's date, source and place in it: the Congressional
// Research Service's count of 1 March 2026, with Georgia moved by its law
// in effect from 1 July 2026.
const (
	drugsCannabisAsOf   = "2026-12-02"
	drugsCannabisSource = "drugs-crs-if12270"
	drugsCannabisWhere  = "Medical Marijuana in States; Recreational Marijuana in States, as of 1 March 2026"
)

// drugsCannabisGroups are the 50 states by what their laws allow. The
// Congressional Research Service counts them without naming them; the
// medical states' names are the Marijuana Policy Project's list's.
var drugsCannabisGroups = []drugsCannabisGroup{
	{Kind: "adult", Name: "Adult use and medical", About: "States whose laws allow adults to use marijuana, not only patients: \"Recreational marijuana legalization measures remove state-imposed penalties for specified activities involving marijuana and allow for its non-medical use by adults.\" Each also has a comprehensive medical law.",
		States: []string{"Alaska", "Arizona", "California", "Colorado", "Connecticut", "Delaware", "Illinois", "Maine", "Maryland", "Massachusetts", "Michigan", "Minnesota", "Missouri", "Montana", "Nevada", "New Jersey", "New Mexico", "New York", "Ohio", "Oregon", "Rhode Island", "Vermont", "Virginia", "Washington"}},
	{Kind: "medical", Name: "Medical only", About: "States with \"comprehensive laws and policies allowing for the medicinal use of marijuana\", and no adult use. Georgia joined them on 1 July 2026, when its Act 712 renamed its low THC oil medical cannabis.",
		States: []string{"Alabama", "Arkansas", "Florida", "Georgia", "Hawaii", "Kentucky", "Louisiana", "Mississippi", "Nebraska", "New Hampshire", "North Dakota", "Oklahoma", "Pennsylvania", "South Dakota", "Texas", "Utah", "West Virginia"}},
	{Kind: "limited", Name: "Low-THC or CBD only", About: "States that allow only \"limited-access medical cannabis\", which \"refers to low-THC cannabis or CBD oil\".",
		States: []string{"Indiana", "Iowa", "North Carolina", "South Carolina", "Tennessee", "Wisconsin", "Wyoming"}},
	{Kind: "none", Name: "Neither", About: "The states that \"do not allow for the use of medical marijuana or low-THC cannabis\", by the Congressional Research Service. The Marijuana Policy Project counts Kansas's law, a defence in court for CBD oil low in THC, as a CBD law without access.",
		States: []string{"Idaho", "Kansas"}},
}

// drugsCannabisCRS are the Congressional Research Service's counts of 1
// March 2026: adult use, comprehensive medical laws, limited access, and
// neither.
var drugsCannabisCRS = struct{ Adult, Medical, Limited, Neither int }{24, 40, 8, 2}

// drugsOverdoses2024 are NCHS's final figures for 2024, from Data Brief
// 549: deaths of U.S. residents whose underlying cause was a drug
// overdose, with rates per 100,000, age-adjusted.
var drugsOverdoses2024 = struct {
	Deaths, Deaths2023, Deaths2022 int
	Rate                           float64
	AnyOpioid, Synthetic           int
	Male, Female                   int
	MaleRate, FemaleRate           float64
	// The shares by intent, in percent.
	Unintentional, Suicide, Undetermined float64
}{
	Deaths: 79384, Deaths2023: 105007, Deaths2022: 107941, Rate: 23.1,
	AnyOpioid: 54045, Synthetic: 47735,
	Male: 55076, Female: 24308, MaleRate: 32.2, FemaleRate: 14.1,
	Unintentional: 91.6, Suicide: 5.6, Undetermined: 2.7,
}

// drugsInvolved2024 are the deaths involving each drug the brief counts,
// by its ICD-10 code: one death can be under several.
var drugsInvolved2024 = []struct {
	Name, Code string
	Deaths     int
}{
	{"synthetic opioids other than methadone, such as fentanyl", "T40.4", 47735},
	{"psychostimulants with abuse potential, such as methamphetamine", "T43.6", 28722},
	{"cocaine", "T40.5", 21945},
	{"natural and semisynthetic opioids, such as oxycodone", "T40.2", 7989},
	{"methadone", "T40.3", 3229},
	{"heroin", "T40.1", 2743},
}

// drugsOverdoseAges2024 are the deaths in the brief's age groups, with
// their rates per 100,000 people of that age.
var drugsOverdoseAges2024 = []struct {
	Ages   string
	Deaths int
	Rate   float64
}{
	{"15–24", 3810, 8.5}, {"25–34", 14131, 30.4}, {"35–44", 20116, 44.2},
	{"45–54", 16735, 41.0}, {"55–64", 16087, 38.6}, {"65 and older", 8195, 13.4},
}

// drugsProvisional are NCHS's provisional counts for the United States,
// the 12 months ending in December 2024 and 2025 and in June 2026, as
// reported, before its adjustment for delay.
var drugsProvisional = struct{ Year2024, Year2025, ToJune2026 int }{80860, 70646, 64433}

// The national health accounts' retail prescription drug spending in
// 2024, in billions: the total, and what health insurance paid.
const (
	drugsRxTotal2024     = 467.0
	drugsRxInsurance2024 = 405.7
)

// drugsRxPayers2024 are who paid, in billions, as Table 16 prints them.
var drugsRxPayers2024 = []struct {
	Name     string
	Billions float64
	Insurer  bool
	About    string
}{
	{"Private health insurance", 172.1, true, "In the accounts, \"premiums paid to traditional managed care, self-insured health plans and indemnity plans\"."},
	{"Medicare", 162.8, true, ""},
	{"Out of pocket", 55.0, false, "What people paid themselves: \"coinsurance, deductibles, and any amounts not covered by insurance\"."},
	{"Medicaid", 53.9, true, ""},
	{"Other health insurance programs", 16.9, true, "\"Children's Health Insurance Program (Titles XIX and XXI), Department of Defense, and Department of Veterans Affairs.\""},
	{"Other third party payers", 6.3, false, "Among them \"worksite health care, other private revenues, Indian Health Service, workers' compensation\" and other public programs."},
}

// drugsAlcoholHome is alcohol bought to take home, in millions.
type drugsAlcoholHome struct{ Spirits, Wine, Beer float64 }

func (a drugsAlcoholHome) total() float64 { return a.Spirits + a.Wine + a.Beer }

// drugsSpending2025 is 2025's personal consumption expenditures, in
// millions of dollars, from the national accounts' Table 2.4.5U.
var drugsSpending2025 = struct {
	Rx, OTC, Tobacco, AlcoholMeals float64
	AlcoholHome                    drugsAlcoholHome
	// AlcoholHomePrinted is line 99, which its kinds add up to.
	AlcoholHomePrinted float64
	// Pharmaceutical is line 122, prescription and nonprescription.
	Pharmaceutical float64
	AllSpending    float64
	Rx2024         float64
}{
	Rx: 593519, OTC: 126040, Tobacco: 111574, AlcoholMeals: 170935,
	AlcoholHome:        drugsAlcoholHome{Spirits: 55168, Wine: 72860, Beer: 104894},
	AlcoholHomePrinted: 232922, Pharmaceutical: 719559,
	AllSpending: 20870150, Rx2024: 548975,
}

// drugsTotal is the medicines, alcohol and tobacco together, in millions.
func drugsTotal() float64 {
	s := drugsSpending2025
	return s.Rx + s.OTC + s.Tobacco + s.AlcoholMeals + s.AlcoholHome.total()
}

// drugsSources are the slice's sources, each read on 2 December 2026.
var drugsSources = []Source{
	{ID: "drugs-usc-812", Title: "21 U.S.C. 812, Schedules of controlled substances (United States Code, 2024 edition)", By: "Office of the Law Revision Counsel, U.S. House of Representatives, on govinfo.gov", URL: "https://www.govinfo.gov/content/pkg/USCODE-2024-title21/html/USCODE-2024-title21-chap13-subchapI-partB-sec812.htm", Read: "2026-12-02"},
	{ID: "drugs-usc-802", Title: "21 U.S.C. 802, Definitions (United States Code, 2024 edition)", By: "Office of the Law Revision Counsel, U.S. House of Representatives, on govinfo.gov", URL: "https://www.govinfo.gov/content/pkg/USCODE-2024-title21/html/USCODE-2024-title21-chap13-subchapI-partA-sec802.htm", Read: "2026-12-02"},
	{ID: "drugs-ecfr-1308", Title: "21 CFR part 1308, Schedules of Controlled Substances, sections 1308.11 to 1308.15, as of 30 November 2026", By: "Electronic Code of Federal Regulations, Office of the Federal Register", URL: "https://www.ecfr.gov/current/title-21/chapter-II/part-1308", Read: "2026-12-02"},
	{ID: "drugs-fr-rule-2026-08176", Title: "Schedules of Controlled Substances: Rescheduling of Food and Drug Administration Approved Products Containing Marijuana From Schedule I to Schedule III; Corresponding Change to Permit Requirements, final rule, 91 FR 22714, 28 April 2026", By: "Drug Enforcement Administration, Department of Justice, in the Federal Register", URL: "https://www.federalregister.gov/documents/2026/04/28/2026-08176/schedules-of-controlled-substances-rescheduling-of-food-and-drug-administration-approved-products", Read: "2026-12-02"},
	{ID: "drugs-fr-hearing-2026-08177", Title: "Schedules of Controlled Substances: Rescheduling of Marijuana, notice of hearing on proposed rulemaking, 91 FR 22777, 28 April 2026", By: "Drug Enforcement Administration, Department of Justice, in the Federal Register", URL: "https://www.federalregister.gov/documents/2026/04/28/2026-08177/schedules-of-controlled-substances-rescheduling-of-marijuana", Read: "2026-12-02"},
	{ID: "drugs-dea-order-2026-10-22", Title: "Proposed Rescheduling of Marijuana, DEA Docket No. 1362: Order Granting Motion to Admit GAO Report and Motion to File Supplemental Briefs; Order Denying Motion to Reopen Hearing, 22 October 2026", By: "Office of Administrative Law Judges, Drug Enforcement Administration", URL: "https://www.dea.gov/sites/default/files/2026-10/Proposed%20Marijuana%20Rescheduling_Order%20Granting%20Motion%20to%20Admit%20GAO%20Report%20and%20Briefs;%20Denying%20Motion%20to%20Reopen%20Hearing%20(002).pdf", Read: "2026-12-02"},
	{ID: "drugs-crs-if12270", Title: "The Federal Status of Marijuana and the Policy Gap with States, In Focus IF12270, updated 10 March 2026", By: "Congressional Research Service", URL: "https://www.congress.gov/crs-product/IF12270", Read: "2026-12-02"},
	{ID: "drugs-ga-sb220", Title: "SB 220, \"Putting Georgia's Patients First Act\", Act 712, signed 12 May 2026 and in effect from 1 July 2026", By: "Georgia General Assembly", URL: "https://www.legis.ga.gov/legislation/70559", Read: "2026-12-02"},
	{ID: "drugs-mpp-medical", Title: "Medical Cannabis Protections in the 50 States: its list of the states with effective medical cannabis laws, credited for the states' names alone", By: "Marijuana Policy Project, an advocacy group", URL: "https://www.mpp.org/issues/medical-marijuana/medical-marijuana-protections-in-the-50-states/", Read: "2026-12-02"},
	{ID: "drugs-nchs-db549", Title: "Drug Overdose Deaths in the United States, 2023–2024, NCHS Data Brief No. 549, 29 January 2026", By: "National Center for Health Statistics, Centers for Disease Control and Prevention", URL: "https://www.cdc.gov/nchs/products/databriefs/db549.htm", Read: "2026-12-02"},
	{ID: "drugs-nchs-provisional", Title: "VSRR Provisional Drug Overdose Death Counts", By: "National Center for Health Statistics, Centers for Disease Control and Prevention", URL: "https://www.cdc.gov/nchs/nvss/vsrr/drug-overdose-data.htm", Read: "2026-12-02"},
	{ID: "drugs-cms-nhe", Title: "National Health Expenditure Data, Historical: NHE Tables, Table 16, Retail Prescription Drugs Expenditures, 1970–2024", By: "Centers for Medicare & Medicaid Services, Office of the Actuary", URL: "https://www.cms.gov/data-research/statistics-trends-and-reports/national-health-expenditure-data/historical", Read: "2026-12-02"},
	{ID: "drugs-cms-nhe-definitions", Title: "Quick Definitions for National Health Expenditure Accounts (NHEA) Categories, and National Health Expenditures 2024 Highlights", By: "Centers for Medicare & Medicaid Services, Office of the Actuary", URL: "https://www.cms.gov/files/document/quick-definitions-national-health-expenditures-accounts-nhea-categories.pdf", Read: "2026-12-02"},
	{ID: "drugs-bea-pce", Title: "National Income and Product Accounts, Table 2.4.5U, Personal Consumption Expenditures by Type of Product, 2024 and 2025 (BEA's NIPA data files)", By: "Bureau of Economic Analysis, U.S. Department of Commerce", URL: "https://apps.bea.gov/national/Release/TXT/NipaDataA.txt", Read: "2026-12-02"},
	{ID: "drugs-markets", Title: "Markets: Health care, the drug makers, distributors, pharmacies and pharmacy benefit managers", By: brand.Name + " People", URL: "https://irie-people.github.io/markets/#market=pharma-companies", Read: "2026-12-02"},
}
