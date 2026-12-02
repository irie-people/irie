# American Pie

On 2026-12-02 the owner asked for posts about "charters, markets, and american pie(which we havent quite finished)", put a photo of their sketch of the finished pie where agents could read it ("so u have reference to the finished pie, still needs research and graphing"), and said: "We started it off with the shools", and "But american pie will be our overarching graph". Later that day: "lets subdivide work to other ochestrator agents to finish the american pie graph".

American Pie is that graph: America at the centre, cut into the twelve slices of the sketch, each opening into smaller pies the way Common Schools' do ([common-schools.md](common-schools.md)). Common Schools is its Education slice.

## The whole pie

The page opens on one pie of twelve slices, the sketch's, in its words, clockwise from its top: Legislative branch, Judicial branch, Executive branch, Manufactured racism, American culture, Race, Drugs (legal and federal), Historical life-changing events, Industrial military complex, Politics, Education, Moral shifts through time. They are subjects, not shares, so every slice is the same size, and the table beside the pie says what each holds instead of a share. A built slice takes a colour and opens into its pies; a planned one is grey, and its card says it is planned.

A pie still has at most six slices, the rest folded into one, except this one: the sketch has twelve, and the page draws them all (`Every` on the root). Only the built slices take colours, so the whole pie never needs more than the six it has; the test fails a seventh.

## How a slice is built

- A slice is a file of its own in `internal/schools` beside `internal/schools/american.go`, with a function that returns its pie, put in `built` under the sketch's name by an `init`, with its sources added to `pieSources` there too. Slices built side by side, on branches of their own, so never edit the same line.
- Its pie's id is the slice's name as a slug (legislative-branch), and every id under it starts with that and a slash, so the page's address says where a reader is: "#legislative-branch/house/pacific/california".
- Its figures each come from a public source, named on the card beside them and read there on the day; its tests hold them to the source's printed totals, as Common Schools' do. Words are plain and the source's own where they can be; a law or a text is quoted word for word from the copy Irie keeps.
- Public officials and candidates are named in their public roles, as the official record names them, with the source and the day it was read: the members of Congress, the justices, the President and the cabinet, and the candidates. The owner decided so on 2 December 2026, and AGENTS.md's "No personal data" makes them its one exception. Everyone else stays unnamed: the cards count them and link to the official lists.
- `TestTheAmericanPie` walks the whole pie under every slice with Common Schools' rules, and `TestAmericanPieRuns` drives the page in a headless Chromium.

## Education

Common Schools' four pies, how they began, the buildings, the buses, and church and state, each named as its choice is on Common Schools' own page, with their addresses unchanged: "#began/section-16" opens the same pie on both pages.

## Legislative branch

Congress, in three pies, quoting the Constitution's own words from the charters' copy (Article I, Section 1; the Fourteenth Amendment, Section 2; the Seventeenth and Twentieth Amendments):

- **The House**: its 435 voting seats by the Census Bureau's divisions, each division by its states' seats from the 2020 census, and each state whose seats are split by who held them on the Clerk's list of 30 November 2026; each state names its members by district, as that list does. Another way to count it: the 435 by party, 218 Republicans, 214 Democrats, 1 independent who caucuses with the Republicans, 2 vacant, each slice listing its states. The six members outside the 435, the delegates and Puerto Rico's Resident Commissioner, are named on its card with the places they represent.
- **The Senate**: its 100 seats by the people their states hold, the states in fifths of ten, each with twenty senators: the 10 largest states hold 54.2% of the people the 2020 census counted in the 50 states, the 10 smallest 2.9%, and the 25 smallest, with half the seats, 16.2%. Each state's slice names its two senators, from the Senate's own list. Another way to count it: the 100 by party, 53 Republicans, 45 Democrats, 2 independents.
- **The laws**: what became of the 118th Congress's 16,565 bills and joint resolutions, the last Congress to have run its two years: 274 became law, 1.7%, by the chamber each began in and by kind. The 119th's count comes after its terms end on 3 January 2027.

The figures are `internal/schools/congress.go`'s, the members `internal/schools/congressmembers.go`'s, from the Clerk's and the Senate's lists as they stood on 2 December 2026, and the pies `internal/schools/legislative.go`'s; the tests hold each state's members to its seats by party; `go run ./tools/schools` writes the page's site copy, `site/american-pie/index.html`. The Congressional Record's résumé of activity for 2023 counts 63 public bills enacted where Congress.gov lists 34 signed in that session, and 274 for the whole Congress; the pie uses Congress.gov's list, which names every law.

## Judicial branch

Four pies, opening with Article III's first section. The courts: the 890 judgeships Congress has created, 870 under Article III and 20 under Article I, on the Administrative Office of the U.S. Courts' table, by court; the district courts' 673 open by circuit and district, with the 24 vacancies (all in district courts) and the 10 nominees pending on 2 December 2026; the courts of appeals' 179, none vacant, open by circuit into the party of the president who appointed each judge. The judges: the 846 in active service on the Federal Judicial Center's directory, 468 appointed by Democratic presidents and 378 by Republican, by court. They fill exactly the seats the vacancy table leaves filled; the two sources differ by one judge in four districts, netting to zero, so party is sliced only by court and circuit, and each district's card gives its own in words.

The caseload: 985,598 filings in the year to 30 September 2025, from Judicial Business 2025, each court's by its own kind of filing. The Supreme Court's October Term 2025: its 73 opinions by how the justices divided, from each opinion's line-up, partial dissenters counted with the majority (30 at 9–0, 21 at 6–3, 8 at 5–4); the card names the four that would move otherwise. Its one decision on religion in the public schools, Mirabelli v. Bonta, held that the parents who seek religious exemptions from California's student gender policies were likely to succeed on their free exercise claim; it is pointed to, not copied: the card sends the reader to Education's pie of church and state, where Mahmoud v. Taylor is. The Supreme Court's card names the nine justices as the Court's list of its current members prints them, each with the year they took their seat and the president who appointed them. Each court of appeals' and the Court of International Trade's party slices name their 188 judges as the FJC's directory prints them, each with the president who appointed them. Each district's card names its judges in active service the same way, 649 in the 673 judgeships less the 24 vacant, with how many each party's presidents appointed; a judge who serves two or three districts of a state is named once, on the card of the judgeship they share. So every Article III judge in active service is named, and the judges' pie names the seven presidents who appointed the 846, with how many each appointed, by party and by court. The four districts where the directory and the AO differ by a judge say why on their cards, from both: in Northern Illinois and Southern Florida a judge serves as Counselor to the Chief Justice or Director of the FJC, offices for which 28 U.S.C. § 133(b), quoted on the card, calls for "an additional judge for the court on which such judge serves", and the directory gives each court a new seat authorized by the act that added § 133(b); Alaska's newest judge was confirmed on 30 November 2026 but has no commission yet; and Colorado's seat, left by an elevation to the Tenth Circuit on 20 November 2026, is not yet on the vacancy list (`internal/schools/judicial.go`).

## Executive branch

Three pies, opening with Article II's vesting clause and the President's duties to require the departments' opinions and to "take Care that the Laws be faithfully executed". The departments: the fifteen executive departments of 5 U.S.C. § 101 by their 1,881,911 civilian employees on 30 September 2026, as the Office of Personnel Management's Federal Workforce Data counts them, each opening into its largest units, Defense into the Navy, Army, Air Force and its own agencies; another way to count them gives all 2,017,021 civilian employees OPM counts. OPM leaves out the armed forces, the Postal Service, the intelligence agencies and some others, and its September 2026 data lack about 10,000 Defense records; the cards say both. The branch's card names the President and the Vice President as the White House's page does. The departments' card lists the fifteen heads on 2 December 2026, each as the department's own page prints the name, none of them acting, and each department's card names its own. The Administrators of the Environmental Protection Agency and the Small Business Administration, whom the White House lists in the Cabinet, are named on their agencies' cards.

The spending: fiscal 2026's $7,395.8 billion in net outlays, from the Treasury's final Monthly Treasury Statement, by the department or agency that spent them, and by function as another way to count them; the note says what the offsetting receipts take off the slices' sum. The orders: the 6,941 executive orders signed since 1937, from the Federal Register's disposition tables, by span, decade and year; a year of two presidents is split by party, and the orders by party are another way to count them. Each year's card names the president who signed its orders, as the Federal Register's tables print the names, and each party's card lists its eight presidencies with the orders each signed (`internal/schools/executive.go`).

## Drugs, legal and federal

The drugs federal law controls and the ones it leaves to the market, in five pies, quoting the Controlled Substances Act's own words (21 U.S.C. 802(6) and 812(b), United States Code, 2024 edition, checked against a second copy):

- **The federal schedules**: the 593 entries of 21 CFR 1308.11 to 1308.15 as the regulations stood on 30 November 2026: Schedule I 303, II 70, III 123, IV 83 and V 14, each opening into the lettered paragraphs that list them, each card quoting the three findings its schedule needs. The regulations print no total; the count is ours, of each numbered line that names a drug, a substance or a class of them.
- **Cannabis, state and federal**: the 50 states by what their laws allow: adult use and medical 24, medical only 17, low-THC or CBD only 7, and Idaho and Kansas neither. That is the Congressional Research Service's count of 1 March 2026, with Georgia moved by its Act 712, in effect from 1 July 2026; the states' names come from the Marijuana Policy Project's list. Its card sets out the federal side: marijuana stays in Schedule I, apart from the Schedule III listing of 28 April 2026 for marijuana in an FDA-approved product or under a state medical license, and the hearing on moving all of it was briefed to 5 November, with no final rule by 2 December 2026.
- **Overdose deaths, 2024**: NCHS's final 79,384, an opioid involved in 54,045 (47,735 of them a synthetic opioid such as fentanyl) and none in 25,339, with the deaths involving each drug listed; by sex and by age are other ways to count them.
- **Prescriptions, who paid**: CMS's $467.0 billion of retail prescription drugs in 2024, by six payers: private insurance $172.1 billion, Medicare $162.8 billion, Medicaid $53.9 billion, and $55.0 billion out of pocket. The card points to the Markets map's Health care and copies none of its figures.
- **Spending on legal drugs**: BEA's $1,235 billion of 2025: prescription drugs $594 billion, alcohol $404 billion, nonprescription drugs $126 billion and tobacco $112 billion; the Act leaves alcohol and tobacco out of its schedules by name.

The figures are `internal/schools/drugsfigures.go`'s, the pies `internal/schools/drugs.go`'s. The national accounts count 2024's prescription drugs at $549 billion where the health accounts count $467.0 billion: each pie uses its own source's figure, and its card names the other. NCHS's provisional count for 2024, 80,860, is of the deaths that occurred in the 50 states and DC; the pie uses the final 79,384.

## American culture

Culture as the federal statistics count it, in four pies:

- **A day**: the 24 hours of an average day in 2025 for people 15 and over, by the American Time Use Survey's 12 activities: personal care 9.80 hours, 9.03 of them asleep; leisure and sports 5.16, with watching TV 2.61 and reading 0.27; working 3.32; household activities 1.99; eating and drinking 1.21. The 2025 survey has no diaries for 30 September to 11 November, while the government was shut down.
- **Recreation spending**: the $1,956 billion Americans spent on recreation in 2025, 9.4% of their spending, by the national accounts' nine lines (Table 2.5.5): video, audio and computers $581 billion, sports and recreational goods $459 billion, clubs, parks, theaters and museums $306 billion, gambling $214 billion, pets $192 billion, and magazines, newspapers and books $159 billion. The card points to the Markets map's Media & creators and copies none of its figures.
- **The arts**: the 47.9% of adults who went in person to at least one arts event in the year to July 2022, against 53.8% in 2017 and 50.2% in 2012, by the Survey of Public Participation in the Arts, still the latest; the events and the five ways adults took part are listed.
- **Languages at home**: the 323,581,343 people 5 and over in 2025, by the American Community Survey: 77.1% speak only English at home and 44.9 million speak Spanish; the Census Bureau's three other groups open into their 41 languages and groups of languages. Another way to count it: the 74.2 million who speak another language, by how well they speak English.

The figures are `internal/schools/culturefigures.go`'s, the pies `internal/schools/culture.go`'s. Each source matches its own totals to within its rounding (the survey's activities add to 23.99 hours of its 24.00, BEA's lines to within a million dollars each), and the tests allow exactly those gaps.

## Historical life-changing events

Four pies, each counted from its official record, the amendments quoting the charters' copy of the Constitution:

- **Wars**: the 1,197,155 servicemembers who died in the nation's wars, by war, each by kind of death: the VA's America's Wars for 1775–1991 (651,031 battle deaths, 308,800 other deaths in the theater, 230,254 in service outside it) and, as the VA directs, the Defense Department's casualty report of 30 January 2025 for the five operations since 2001 (7,070). The Civil War, both sides, is 42% of them, the Second World War 34%. Another way to count it: the 1,190,085 deaths of 1775–1991 by kind.
- **Pandemics**: about 2.2 million deaths in the United States: COVID-19's 1,247,565 by NCHS's count of death certificates to 21 November 2026, by year, and CDC's estimates for the influenza pandemics of 1918 (about 675,000), 1957 (116,000), 1968 (100,000) and 2009 (12,469).
- **The Great Depression**: the civilian labor force in 1933 by BLS's estimates, when 12,830,000 people, 24.9%, had no work; another way to count it is 1929's, 3.2%, and every year's rate from 1929 to 1939 is listed.
- **The amendments**: the 27 by when they were ratified, in six eras: ten in 1791, two by 1804, three from 1865 to 1870, six from 1913 to 1933, five from 1951 to 1971, and the 27th in 1992, 202 years and 7 months after Congress proposed it.

The figures and pies are `internal/schools/events.go`'s. The VA's page prints the Union's other deaths in the theater as 244,097; its own total, and its fact sheet of November 2023, need 224,097, which the pie uses. CDC's influenza estimates are those of its pages last reviewed in 2019; its fact sheet of 1997 gave lower ones, which the card gives beside them.

## Moral shifts through time

Five subjects on which American law changed, each with its pies of the states from the official record, and beside four of them what Americans answered NORC's General Social Survey, asked in the same words over the decades; the amendments are quoted from the charters' copy of the Constitution:

- **Women and the vote**: the 48 states before the 19th Amendment, the 15 with full suffrage in the Congressional Research Service's table (1869–1918) against the other 33; and the 48 on 18 August 1920, when Tennessee's ratification was the 36th, with 8 that had rejected it and 4 that had not acted, all ratifying it later, the last in 1984. Beside them, whether most men are better suited emotionally for politics (46.5% agreed in 1974, 17.8% in 2024) and whether people would vote for a qualified woman for President (73.2% yes in 1972, 96.4% in 2010).
- **Interracial marriage**: Loving v. Virginia's count of 1967: 16 states that banned it, 14 that had repealed their bans in the 15 years before, and 20 on neither list. Beside it, laws against marriages between Black and white people (37.4% yes in 1972, 11.2% in 2002) and a close relative marrying a Black person (32.3% strongly opposed in 1990, 2.3% in 2024).
- **Prohibition**: the 18th Amendment's 46 ratifications, 38 by 16 January 1919, and its 2 rejections; the 21st's 36 conventions by 5 December 1933, 2 later, South Carolina's rejection, North Carolina's refusal to hold a convention, and 8 states with no act recorded.
- **Same-sex marriage**: Obergefell v. Hodges's Appendix B: 11 states and the District of Columbia by law, and 5 states by their highest courts. The Respect for Marriage Act's final votes by party, 258 to 169 in the House and, another way to count it, 61 to 36 in the Senate. Beside them, same-sex relations "not wrong at all" (11.8% in 1973, 55.7% in 2024) and the right to marry (3.0% strongly agreed in 1988, 40.2% in 2024).
- **The death penalty**: the Bureau of Justice Statistics' 29 states with a death penalty statute at the end of 2023 and 21 without. Beside them, 65.9% in favor for murder in 1974, 80.2% in 1994 and 62.1% in 2024.

The figures and pies are `internal/schools/morals.go`'s. NORC prints its tables unweighted, so the survey's shares are computed from its cumulative data file with its weight WTSSPS; the tests tie the 2024 counts to the codebook's printed percentages. Each card quotes the question as NORC prints it, and NORC's caution on the years since 2021. The House Manual dates Tennessee's ratification of the 19th 28 August 1920; the pie uses 18 August, as the Constitution Annotated and the National Archives do. The House Manual both lists a Connecticut ratification of the 18th and says Connecticut rejected it; the pie follows that sentence and the Constitution Annotated's list.

## Industrial military complex

The slice keeps the sketch's word order, which the address itself uses once ("our industrial-military posture"). Its card quotes Eisenhower's farewell address of 17 January 1961, from the National Archives' transcript checked word for word against the White House press release the Eisenhower Library keeps, and gives the usual name, the military-industrial complex. Four pies:

- **The budget**: the Department of Defense's $1,009,106 million enacted for fiscal year 2026, by appropriation title, each title by military department: operation and maintenance $354.8 billion, procurement $219.2 billion, research and development $209.4 billion, military personnel $196.9 billion. Another way to count it: the $1,450,000 million requested for 2027. The Comptroller's documents say "Department of War", a secondary title Executive Order 14347 allows; the card quotes its words that the statutory names "remain controlling".
- **Defense in federal outlays**: national defense's $916 billion was 13.1% of the $7,011 billion paid out in fiscal year 2025, opening into its subfunctions and the Department's outlays by title.
- **The contractors**: the Department's $526.9 billion of contract obligations in fiscal year 2025, the five registrations it obligated the most to and all others. Registrations aren't added into companies, because USAspending's parent links differ from one registration to the next.
- **Arms sales**: fiscal year 2025's $331.18 billion: $226.8 billion of exports the State Department licensed, and $104.38 billion of Foreign Military Sales, by who paid.

The figures and pies are `internal/schools/military.go`'s. The Comptroller's titles add to a million less than its total, as its tables say rounding may; the Green Book agrees with its Table A-4 title by title, and OMB and the Green Book agree on outlays.

## Politics

The 2024 elections, the last federal ones to have run their two-year cycle, in three pies from the government's own counts:

- **The money**: what the committees that report to the FEC received from 1 January 2023 to 31 December 2024, by kind of filer: PACs $15,744.1 million, the candidates for Congress $3,801.5 million, the party committees $2,746.1 million in federal funds, and the candidates for President $2,012.0 million. The FEC prints no total of the four, since money one committee gives another is counted again. PACs open by kind, Congress by chamber and party, the parties by party and committee, the presidency by party and each party by candidate. The candidates are named as the FEC's tables print them: for President, the 24 that Presidential Table 1 itemizes, with each party's others in one row, 109 who filed in all, and the FEC's note on the committee renamed on 21 July 2024 in its words; for Congress, each chamber's ten campaigns that received the most, from Tables 8a and 6a. The FEC's chamber totals count some candidates more than once, among them the $176.6 million of three House members who ran for the Senate, and the Congress card says so. The money's card points to the Markets map for the largest companies' directors' donations.
- **Independent spending**: the $4,426.5 million spent for or against candidates without working with them, by who spent it: super PACs $2,723.8 million, hybrid PACs $1,372.3 million, party committees $177.5 million. The card quotes the law's definition (52 U.S.C. 30101(17)).
- **The vote**: the 236.1 million citizens of 18 and over in November 2024 by whether they said they voted: 154.3 million did, 65.3%, from 47.7% of those 18 to 24 to 75.2% of those 65 to 74. Other ways to count it: how they voted, and why the registered who didn't said so.

The figures and pies are `internal/schools/politics.go`'s. The FEC summary's millions and its tables' cents agree, and each party's candidates for President add to its receipts to the cent. Super PACs, organizations rather than people, are not named. Lobbying is left out: LDA.gov publishes every report but no total.

## Race

How the United States counts its people by race, in four pies, each in its source's own categories and words:

- **The 2020 census**: its 331,449,281 people in the 50 states and the District of Columbia by race (Table P1): six races alone and 33,848,943 people of two or more races, who open by how many races they marked, and the 31,890,339 of two races by the pair. Another way to count it is by Hispanic origin (Table P2): 62,080,044 Hispanic or Latino, of any race, and 269,369,237 not, by race. Its card quotes the race question, and the Census Bureau on "Some Other Race", the census's sixth race, which OMB's standards don't have.
- **The estimates for 2025**: the Census Bureau's Vintage 2025 estimates, released in June 2026, of the 341,784,857 people of 1 July 2025, by race and by Hispanic origin. Their notes, quoted on the card, say they fold the census's "Some Other Race" answers into the other races and rest on the 1997 standard, so the two pies aren't compared race by race.
- **The question, 1790–2020**: the 24 censuses in four spans, by who recorded race and how: households counted in columns (1790–1840), the census taker's entry (1850–1950), self-response with one race (1960–1990), and one race or more (2000–2020), each census's line in its own words. A note quotes the rule the Census Bureau proposed on 10 September 2026 (91 FR 57524); on 2 December 2026 it was still proposed.
- **The federal standard**: OMB's seven minimum categories as revised on 28 March 2024 (SPD 15, 89 FR 22182): six that the 1997 standard had too, and Middle Eastern or North African, new in 2024, each with its definition.

The figures and pies are `internal/schools/race.go`'s, and its tests hold every count to its table's printed totals. The census and the estimates count 1 April 2020 differently, 331,449,281 people against an estimates base of 331,516,113; each pie keeps its own source's figures and categories.

## Manufactured racism

The owner's term, built from the record alone: the federal laws and official orders that drew lines by slavery, race, ancestry and Indian status; the Supreme Court's decisions on them and on states' laws; and the later texts set beside them. Each is quoted word for word from its official print, or from the copy Irie keeps, and dated. Three pies, one subject each:

- **The laws and orders**: 10, 1787–1942, by who made them: the Constitution's three clauses (Article I, sections 2 and 9; Article IV, section 2); five acts of Congress (naturalization 1790, Indian removal 1830, fugitive slaves 1850, Chinese exclusion 1882, the immigration quotas of 1924); and two of the executive branch (the Home Owners' Loan Corporation's Residential Security maps, 1935–1940, and Executive Order 9066). Another way to count them is by century.
- **The Supreme Court**: 5 decisions, 1857–1967, named as they are cited and quoted from the United States Reports as the Library of Congress serves them: Dred Scott v. Sandford, Plessy v. Ferguson, Korematsu v. United States, Brown v. Board of Education and Loving v. Virginia, with the states' laws as the opinions quote or describe them.
- **What ended or changed them**: 13 later amendments, acts and a proclamation, 1864–1988, by what they governed: slavery; citizenship and naturalization; the right to vote; immigration; public accommodation, programs and housing; relocation and internment. Other ways to count them are by who made them and by century.

Each law, order or decision with later texts set beside it opens into a pie of its own words and theirs. A card says that one text repealed, superseded, modified or terminated another only where the record says so, in the record's words; otherwise it gives the later text as later. The cards say the pies count only what they gather, not every law that drew a line by race; the census's racial categories are Race's. The texts are `internal/schools/racism.go`'s, and its tests hold each to a second copy of its day, citation and words, and the kept texts to Irie's copies.

## Left for later

States' own Jim Crow statutes, read in their own prints; abortion, among the moral shifts, which needs an official count of the states' laws; lobbying, which has no official total; and the charters' 42 ideas by when each first appears, which needs the amendments dated one by one. When the 120th Congress takes its seats on 3 January 2027, the House's and the Senate's seats by party need the Clerk's and the Senate's new lists.

## On the web

Published on 2 December 2026 at the owner's word, as Common Schools went: the site's copy, `site/american-pie/index.html`, at https://irie-people.github.io/irie/american-pie/, and a site of its own, irie-people/american-pie, at https://irie-people.github.io/american-pie/, whose page `go run ./tools/schools -book american-pie DIR` writes again from a checkout of it.

## Sources

PROVENANCE.md lists every source with what it was used for; the Legislative branch's:

- U.S. Census Bureau, Table 1. Apportionment Population and Number of Representatives by State: 2020 Census: https://www2.census.gov/programs-surveys/decennial/2020/data/apportionment/apportionment-2020-table01.xlsx
- Office of the Clerk, U.S. House of Representatives, member data: https://clerk.house.gov/xml/lists/MemberData.xml
- United States Senate, senators: https://www.senate.gov/general/contact_information/senators_cfm.xml
- Congress.gov, Library of Congress, the 118th Congress's bills, joint resolutions and public laws, through its API: https://www.congress.gov/public-laws/118th-congress
- The Congressional Record, Résumé of Congressional Activity, 118th Congress: https://www.senate.gov/reference/resources/pdf/Resumes/118_1.pdf and https://www.senate.gov/reference/resources/pdf/Resumes/118_2.pdf
