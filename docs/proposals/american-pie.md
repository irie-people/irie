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
- People stay unnamed in Irie's words, as everywhere in the repository (AGENTS.md, "No personal data"): the cards count seats, votes and offices and link to the official lists that name who holds them. The owner said "name them" of posts about the maps; whether the pages should name people too waits on their word.
- `TestTheAmericanPie` walks the whole pie under every slice with Common Schools' rules, and `TestAmericanPieRuns` drives the page in a headless Chromium.

## Education

Common Schools' four pies, how they began, the buildings, the buses, and church and state, each named as its choice is on Common Schools' own page, with their addresses unchanged: "#began/section-16" opens the same pie on both pages.

## Legislative branch

Congress, in three pies, quoting the Constitution's own words from the charters' copy (Article I, Section 1; the Fourteenth Amendment, Section 2; the Seventeenth and Twentieth Amendments):

- **The House**: its 435 voting seats by the Census Bureau's divisions, each division by its states' seats from the 2020 census, and each state whose seats are split by who held them on the Clerk's list of 30 November 2026. Another way to count it: the 435 by party, 218 Republicans, 214 Democrats, 1 independent who caucuses with the Republicans, 2 vacant, each slice listing its states. The six members outside the 435, the delegates and Puerto Rico's Resident Commissioner, are named on its card by the places they represent.
- **The Senate**: its 100 seats by the people their states hold, the states in fifths of ten, each with twenty senators: the 10 largest states hold 54.2% of the people the 2020 census counted in the 50 states, the 10 smallest 2.9%, and the 25 smallest, with half the seats, 16.2%. Another way to count it: the 100 by party, 53 Republicans, 45 Democrats, 2 independents.
- **The laws**: what became of the 118th Congress's 16,565 bills and joint resolutions, the last Congress to have run its two years: 274 became law, 1.7%, by the chamber each began in and by kind. The 119th's count comes after its terms end on 3 January 2027.

The figures are `internal/schools/congress.go`'s, the pies `internal/schools/legislative.go`'s; `go run ./tools/schools` writes the page's site copy, `site/american-pie/index.html`. The Congressional Record's résumé of activity for 2023 counts 63 public bills enacted where Congress.gov lists 34 signed in that session, and 274 for the whole Congress; the pie uses Congress.gov's list, which names every law.

## Judicial branch

Four pies, opening with Article III's first section. The courts: the 890 judgeships Congress has created, 870 under Article III and 20 under Article I, on the Administrative Office of the U.S. Courts' table, by court; the district courts' 673 open by circuit and district, with the 24 vacancies (all in district courts) and the 10 nominees pending on 2 December 2026; the courts of appeals' 179, none vacant, open by circuit into the party of the president who appointed each judge. The judges: the 846 in active service on the Federal Judicial Center's directory, 468 appointed by Democratic presidents and 378 by Republican, by court. They fill exactly the seats the vacancy table leaves filled; the two sources differ by one judge in four districts, netting to zero, so party is shown only by court and circuit.

The caseload: 985,598 filings in the year to 30 September 2025, from Judicial Business 2025, each court's by its own kind of filing. The Supreme Court's October Term 2025: its 73 opinions by how the justices divided, from each opinion's line-up, partial dissenters counted with the majority (30 at 9–0, 21 at 6–3, 8 at 5–4); the card names the four that would move otherwise. Its one decision on religion in the public schools, Mirabelli v. Bonta, held that the parents who seek religious exemptions from California's student gender policies were likely to succeed on their free exercise claim; it is pointed to, not copied: the card sends the reader to Education's pie of church and state, where Mahmoud v. Taylor is. Judges and justices are counted, never named (`internal/schools/judicial.go`).

## Executive branch

Three pies, opening with Article II's vesting clause and the President's duties to require the departments' opinions and to "take Care that the Laws be faithfully executed". The departments: the fifteen executive departments of 5 U.S.C. § 101 by their 1,881,911 civilian employees on 30 September 2026, as the Office of Personnel Management's Federal Workforce Data counts them, each opening into its largest units, Defense into the Navy, Army, Air Force and its own agencies; another way to count them gives all 2,017,021 civilian employees OPM counts. OPM leaves out the armed forces, the Postal Service, the intelligence agencies and some others, and its September 2026 data lack about 10,000 Defense records; the cards say both.

The spending: fiscal 2026's $7,395.8 billion in net outlays, from the Treasury's final Monthly Treasury Statement, by the department or agency that spent them, and by function as another way to count them; the note says what the offsetting receipts take off the slices' sum. The orders: the 6,941 executive orders signed since 1937, from the Federal Register's disposition tables, by span, decade and year; a year of two presidents is split by party, and the orders by party are another way to count them. Presidents are known by party and years, never named (`internal/schools/executive.go`).

## The other slices

Each is researched and built on a branch of its own, then merged here: Politics and the Industrial military complex; Race and Manufactured racism; Drugs (legal and federal) and American culture; Historical life-changing events and Moral shifts through time. Where the maps already hold something a slice can draw on, it does: the charters' texts, Markets' companies and boards, Common Schools' Supreme Court decisions.

## On the web

At the owner's word, as Common Schools went: the site's copy, `site/american-pie/index.html`, and a site of its own. Nothing is published before they say so.

## Sources

PROVENANCE.md lists every source with what it was used for; the Legislative branch's:

- U.S. Census Bureau, Table 1. Apportionment Population and Number of Representatives by State: 2020 Census: https://www2.census.gov/programs-surveys/decennial/2020/data/apportionment/apportionment-2020-table01.xlsx
- Office of the Clerk, U.S. House of Representatives, member data: https://clerk.house.gov/xml/lists/MemberData.xml
- United States Senate, senators: https://www.senate.gov/general/contact_information/senators_cfm.xml
- Congress.gov, Library of Congress, the 118th Congress's bills, joint resolutions and public laws, through its API: https://www.congress.gov/public-laws/118th-congress
- The Congressional Record, Résumé of Congressional Activity, 118th Congress: https://www.senate.gov/reference/resources/pdf/Resumes/118_1.pdf and https://www.senate.gov/reference/resources/pdf/Resumes/118_2.pdf
