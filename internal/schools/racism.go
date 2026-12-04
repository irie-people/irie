package schools

import (
	"fmt"
	"sort"
	"strings"

	"github.com/irie-people/irie/internal/brand"
)

// Manufactured racism's pies (docs/proposals/american-pie.md): the
// owner's term, built from the record alone. The federal laws and official
// orders it gathers on slavery, race, ancestry and Indians, the states'
// laws at issue in the Supreme Court's decisions it gathers that can be
// read in the state's own print, the Court's decisions, and the later
// amendments, acts and proclamation that ended or changed them, each in
// its own words from its official print, or from the copy Irie keeps, and
// dated. A card says one text repealed, superseded, modified or terminated
// another only where the record says so, in the record's words; otherwise
// it gives the later text as later. The pies count only the texts
// gathered here, and say so.

func init() {
	built["Manufactured racism"] = racism
	pieSources = append(pieSources, racismSources...)
}

// RacismText is a law, order, policy or decision, in its own words.
type RacismText struct {
	// ID is its slug, once among all of them.
	ID string
	// Name is its name as cited.
	Name string
	// Maker is who made it: "The Constitution", "Amendments", "Congress",
	// "The executive branch", "The Supreme Court" or a state, by name.
	Maker string
	// Governed is what a later text governed, in the words of the texts
	// so grouped, which the pie of later texts is cut by.
	Governed string
	// Done is what was done on When: "Signed", "Ratified", "Approved",
	// "Passed", "Issued", "Made", "Decided", "Adopted" or, where the
	// record gives no more than a repeal and its year, "Repealed".
	Done string
	// When is the day, as RFC 3339 writes a date, or the year a text made
	// over years began; Span, if set, is what the card prints instead.
	When, Span string
	// Cite is its citation in the official print.
	Cite string
	// Words are passages of it, each word for word as printed, with
	// double quotation marks inside a passage set as single ones.
	Words []string
	// Source is where the words are, and Where the page or section.
	Source, Where string
	// Kept is the founding-documents file whose copy holds the words,
	// which the tests read.
	Kept string
	// Context is what its card says after the words: where they come
	// from, and the record's own words, quoted, where it says more. More
	// are its other sources.
	Context string
	More    []string
	// NamedIn is the decision, by ID, that names a state's law, and Named
	// how it cites or names it, in its words.
	NamedIn, Named string
	// Then are the later texts set beside it.
	Then []RacismThen
}

// RacismThen is a later text, by ID, the passage of it to set beside the
// earlier one (an index into its Words), and what more the record says of
// the two: its words, quoted, or "" where it says nothing more.
type RacismThen struct {
	ID   string
	Word int
	How  string
}

// date is the day a text prints, or its span.
func (x RacismText) date() string {
	if x.Span != "" {
		return x.Span
	}
	return niceDate(x.When)
}

// year is the year it was made, or its span began.
func (x RacismText) year() int {
	y := 0
	fmt.Sscanf(x.When, "%4d", &y)
	return y
}

// quote is its words, each in curly quotes.
func (x RacismText) quote() string {
	var q []string
	for _, w := range x.Words {
		q = append(q, "“"+w+"”")
	}
	return strings.Join(q, " … ")
}

// racismFind is the text with the id, among all of them.
func racismFind(id string) (RacismText, bool) {
	for _, xs := range [][]RacismText{RacismLines, RacismStates, RacismCourt, RacismChanges, RacismLater} {
		for _, x := range xs {
			if x.ID == id {
				return x, true
			}
		}
	}
	return RacismText{}, false
}

// racismText is a text's slice at id: its date and citation and its
// words. A text the record sets later texts beside opens into a pie of it,
// in its own words, and of them, each in the words that bear on it.
func racismText(id string, x RacismText) *Node {
	n := racismWords(id, x.Name, x)
	if len(x.Then) == 0 {
		return n
	}
	n.Unit = "subjects"
	n.Title = x.Name + " and the later texts set beside it"
	n.Parts = []*Node{racismWords(id+"/in-its-own-words", "In its own words", x)}
	for _, t := range x.Then {
		later, ok := racismFind(t.ID)
		if !ok {
			continue
		}
		p := &Node{ID: id + "/" + later.ID, Name: later.Name, Value: 1,
			Figure: later.Done + " " + later.date() + ", " + later.Cite,
			About:  "“" + later.Words[t.Word] + "”", Source: later.Source, Where: later.Where,
			More: append([]string(nil), later.More...)}
		if t.How != "" {
			p.About += " " + t.How
		} else if racismLaterOnly(later.ID) && later.Context != "" {
			p.About += " " + later.Context
		}
		if later.Kept == "constitution.md" {
			p.Texts = []string{"constitution"}
		}
		n.Parts = append(n.Parts, p)
	}
	return n
}

// racismWords is a text's card at id: its date and citation, its words,
// and what the record says around them.
func racismWords(id, name string, x RacismText) *Node {
	n := &Node{ID: id, Name: name, Value: 1,
		Figure: x.Done + " " + x.date() + ", " + x.Cite,
		About:  x.quote(), Source: x.Source, Where: x.Where,
		More: append([]string(nil), x.More...)}
	if x.Context != "" {
		n.About += " " + x.Context
	}
	if d, ok := racismFind(x.NamedIn); ok {
		n.About += " " + d.Name + " names it: “" + x.Named + "”."
		n.More = append(n.More, d.Source)
	}
	if x.Kept == "constitution.md" {
		n.Texts = []string{"constitution"}
	}
	return n
}

// racismLaterOnly says a text has no card of its own but the ones that
// quote it.
func racismLaterOnly(id string) bool {
	for _, x := range RacismLater {
		if x.ID == id {
			return true
		}
	}
	return false
}

// racismByDate is texts by date, the order given where two share one.
func racismByDate(xs []RacismText) []RacismText {
	ts := append([]RacismText(nil), xs...)
	sort.SliceStable(ts, func(i, j int) bool { return ts[i].When < ts[j].When })
	return ts
}

// racismBy are texts in groups by key, the groups in the order they first
// come and each group's texts by date, every text a slice. A group of one
// text is that text's slice, named for both.
func racismBy(id string, xs []RacismText, key func(RacismText) string) []*Node {
	var keys []string
	of := map[string][]RacismText{}
	for _, x := range xs {
		k := key(x)
		if _, ok := of[k]; !ok {
			keys = append(keys, k)
		}
		of[k] = append(of[k], x)
	}
	var out []*Node
	for _, k := range keys {
		ts := racismByDate(of[k])
		gid := id + "/" + slug(k)
		if len(ts) == 1 {
			p := racismText(gid, ts[0])
			p.Name = k + ": " + p.Name
			out = append(out, p)
			continue
		}
		g := &Node{ID: gid, Name: k, Unit: "subjects", Value: float64(len(ts)),
			Figure: racismCount(len(ts), "texts") + ", " + racismSpan(ts),
			Title:  k + ": the texts this pie gathers, " + racismSpan(ts), Source: ts[0].Source}
		var names []string
		for _, x := range ts {
			g.Parts = append(g.Parts, racismText(gid+"/"+x.ID, x))
			names = append(names, x.Name+" ("+fmt.Sprint(x.year())+")")
		}
		g.About = fmt.Sprintf("%s: the %d texts this pie gathers, %s: %s.", k, len(ts), racismSpan(ts), strings.Join(names, "; "))
		out = append(out, g)
	}
	return out
}

// racismListBy is another way to count texts: in groups by key, each
// group a slice that lists its texts by date.
func racismListBy(parent, id, name, title, about string, xs []RacismText, key func(RacismText) string) *Node {
	n := &Node{ID: parent + "/" + id, Name: name, Unit: "texts", Value: float64(len(xs)),
		Figure: racismCount(len(xs), "texts") + ", " + strings.ToLower(name), Whole: racismCount(len(xs), "texts"),
		Title: title, About: about, Source: xs[0].Source}
	of := map[string]*Node{}
	for _, x := range racismByDate(xs) {
		k := key(x)
		g := of[k]
		if g == nil {
			g = &Node{ID: n.ID + "/" + slug(k), Name: k, Source: x.Source}
			of[k] = g
			n.Parts = append(n.Parts, g)
		}
		g.Value++
		g.List = append(g.List, x.date()+": "+x.Name)
	}
	for _, g := range n.Parts {
		g.Figure = racismCount(int(g.Value), "texts")
	}
	return n
}

// racismSpan is the years texts were made in: "1787" or "1790–1924".
func racismSpan(xs []RacismText) string {
	lo, hi := xs[0].year(), xs[0].year()
	for _, x := range xs {
		lo, hi = min(lo, x.year()), max(hi, x.year())
	}
	if lo == hi {
		return fmt.Sprint(lo)
	}
	return fmt.Sprintf("%d–%d", lo, hi)
}

// racismCount is n of a plural unit, singular for one.
func racismCount(n int, unit string) string {
	if n == 1 {
		return "1 " + strings.TrimSuffix(unit, "s")
	}
	return fmt.Sprintf("%d %s", n, unit)
}

// racismCentury is the century a text was made in: "18th century".
func racismCentury(x RacismText) string {
	c := (x.year()-1)/100 + 1
	suffix := "th"
	if c%100 < 11 || c%100 > 13 {
		if s, ok := map[int]string{1: "st", 2: "nd", 3: "rd"}[c%10]; ok {
			suffix = s
		}
	}
	return fmt.Sprintf("%d%s century", c, suffix)
}

// racismOf counts the texts a maker made.
func racismOf(xs []RacismText, maker string) int {
	n := 0
	for _, x := range xs {
		if x.Maker == maker {
			n++
		}
	}
	return n
}

func racism() *Node {
	n := &Node{ID: "manufactured-racism", Name: "Manufactured racism", Unit: "subjects"}
	n.Parts = []*Node{racismLinesPie(n.ID), racismStatesPie(n.ID), racismCourtPie(n.ID), racismChangesPie(n.ID)}
	for _, p := range n.Parts {
		p.Value = 1
	}
	all := append(append(append(append([]RacismText{}, RacismLines...), RacismStates...), RacismCourt...), RacismChanges...)
	n.Figure = fmt.Sprintf("%d federal laws and orders, %s, %d decisions, %d later texts", len(RacismLines), racismCount(len(RacismStates), "states' laws"), len(RacismCourt), len(RacismChanges))
	n.Title = "Laws and orders on slavery, race, ancestry and Indians, the states' laws, the Supreme Court, and what ended or changed them, " + racismSpan(all)
	n.About = fmt.Sprintf("The federal laws and official orders this pie gathers on slavery, race, ancestry and Indians, %s; %d of the states' laws at issue in the Supreme Court's decisions it gathers, %s, each read in the state's own print, beside the state's later text that repealed or amended it; the Court's decisions, %s; and the later federal amendments, acts and proclamation in the pie What ended or changed them, %s. Each is quoted word for word from its official print, or from the copy "+brand.Name+" keeps, and dated; the other states' laws are as the Court's decisions quote or describe them. A card says that one text repealed, superseded, modified or terminated another only where the record says so, in the record's words; otherwise it gives the later text as later. The pies count only what they gather: the laws and orders this pie gathers are %d federal and %d of the states', not every law that drew a line by race. The census's racial categories over time are Race's, in its pie The question, 1790–2020.",
		racismSpan(RacismLines), len(RacismStates), racismSpan(RacismStates), racismSpan(RacismCourt), racismSpan(RacismChanges), len(RacismLines), len(RacismStates))
	n.Source = "racism-constitution"
	return n
}

func racismLinesPie(parent string) *Node {
	id := parent + "/the-laws"
	n := &Node{ID: id, Name: "The federal laws and orders", Unit: "texts",
		Figure: fmt.Sprintf("%d laws and orders, %s", len(RacismLines), racismSpan(RacismLines)),
		Title:  "The federal laws and orders this pie gathers, " + racismSpan(RacismLines) + ", by who made them",
		Source: RacismLines[0].Source}
	var alone []string
	for _, x := range RacismLines {
		if len(x.Then) == 0 {
			alone = append(alone, x.Name)
		}
	}
	n.About = fmt.Sprintf("The laws and orders this pie gathers: %d federal texts, %s, by who made them, each in its own words. Of these, %d open into a pie of their words and the later texts set beside them", len(RacismLines), racismSpan(RacismLines), len(RacismLines)-len(alone))
	if len(alone) == 1 {
		n.About += "; 1 has none: " + alone[0]
	} else if len(alone) > 1 {
		n.About += fmt.Sprintf("; %d have none: %s", len(alone), strings.Join(alone, "; "))
	}
	n.About += fmt.Sprintf(". It counts these %d, not every law that drew a line by race.", len(RacismLines))
	n.Parts = racismBy(id, RacismLines, func(x RacismText) string { return x.Maker })
	n.Also = []*Node{racismListBy(id, "by-century", "By century", "The same laws and orders, by the century each was made in",
		"The same laws and orders this pie gathers, by the century each was made in, each century listing them by date.", RacismLines, racismCentury)}
	return n
}

func racismCourtPie(parent string) *Node {
	id := parent + "/the-supreme-court"
	n := &Node{ID: id, Name: "The Supreme Court", Unit: "subjects",
		Figure: fmt.Sprintf("%d decisions, %s", len(RacismCourt), racismSpan(RacismCourt)),
		Title:  "The Supreme Court's decisions this pie gathers, " + racismSpan(RacismCourt),
		About:  fmt.Sprintf("The Supreme Court's decisions this pie gathers: %d, %s, each named as it is cited and quoted from the United States Reports as the Library of Congress serves them, with the states' laws they quote or describe, and the later texts the record sets beside them.", len(RacismCourt), racismSpan(RacismCourt)),
		Source: RacismCourt[0].Source}
	for _, x := range racismByDate(RacismCourt) {
		n.Parts = append(n.Parts, racismText(id+"/"+x.ID, x))
	}
	return n
}

// racismStatesPie is the states' laws this pie gathers, by state: those
// at issue in the Supreme Court's decisions it gathers that can be read in
// the state's own print. Its card names the others, which it doesn't.
func racismStatesPie(parent string) *Node {
	id := parent + "/the-states"
	xs := RacismStates
	maker := func(x RacismText) string { return x.Maker }
	states := racismKeys(xs, maker)
	var by []string
	for _, d := range racismByDate(RacismCourt) {
		k := 0
		for _, x := range xs {
			if x.NamedIn == d.ID {
				k++
			}
		}
		if k > 0 {
			by = append(by, d.Name)
		}
	}
	n := &Node{ID: id, Name: "The states' laws", Unit: "subjects",
		Figure: fmt.Sprintf("%s of %s, %s", racismCount(len(xs), "laws"), racismList(states), racismSpan(xs)),
		Title:  "The states' laws this pie gathers, " + racismSpan(xs) + ", by state",
		About: fmt.Sprintf("The states' laws this pie gathers: %d, of %s, %s, each at issue in %s, which names it. Each is quoted word for word from the state's own print, its session laws or its constitution, and dated, beside the decision's words and the state's later text that repealed or amended it. ",
			len(xs), racismList(states), racismSpan(xs), racismList(by)) + racismStatesLeft,
		Source: xs[0].Source}
	n.Parts = racismBy(id, xs, maker)
	// A state's one law opens into a pie titled, as its slice is named,
	// with its state.
	const beside = " and the later texts set beside it"
	for _, p := range n.Parts {
		if strings.HasSuffix(p.Title, beside) {
			p.Title = p.Name + beside
		}
	}
	return n
}

// racismStatesLeft is what the states' card says of the states' laws at
// issue in the decisions that it doesn't gather, and of the rest.
const racismStatesLeft = "The other states' laws at issue in the decisions this pie gathers are not gathered here: Louisiana's act of 1890, in Plessy v. Ferguson, whose card quotes words of its first section as the opinion prints them; South Carolina's and Virginia's, and Delaware's Revised Code, § 2631, in the first footnote of Brown v. Board of Education; and Virginia's, in Loving v. Virginia, whose card quotes section 20-59 as the opinion prints it. These are not every such law: Loving says “Virginia is now one of 16 States which prohibit and punish marriages on the basis of racial classifications.”"

// racismKeys are texts' keys, each once, in the order they first come.
func racismKeys(xs []RacismText, key func(RacismText) string) []string {
	var keys []string
	seen := map[string]bool{}
	for _, x := range xs {
		if k := key(x); !seen[k] {
			seen[k] = true
			keys = append(keys, k)
		}
	}
	return keys
}

// racismList is names in a list: "A", "A and B", "A, B and C".
func racismList(xs []string) string {
	if len(xs) < 2 {
		return strings.Join(xs, "")
	}
	return strings.Join(xs[:len(xs)-1], ", ") + " and " + xs[len(xs)-1]
}

func racismChangesPie(parent string) *Node {
	id := parent + "/what-changed-them"
	xs := RacismChanges
	n := &Node{ID: id, Name: "What ended or changed them", Unit: "texts",
		Figure: fmt.Sprintf("%d later texts, %s", len(xs), racismSpan(xs)),
		Title:  "The later texts this pie gathers, " + racismSpan(xs) + ", by what they governed",
		About: fmt.Sprintf("The later texts this pie gathers: %d, %s, %d amendments, %d acts of Congress and %s of the executive branch, by what they governed, each in its own words. Where one is set beside a law or order this pie gathers, that law's or order's pie shows it, and its card says one repealed, superseded, modified or terminated another only where the record says so.",
			len(xs), racismSpan(xs), racismOf(xs, "Amendments"), racismOf(xs, "Congress"), racismCount(racismOf(xs, "The executive branch"), "proclamations")),
		Source: xs[0].Source}
	n.Parts = racismBy(id, xs, func(x RacismText) string { return x.Governed })
	n.Also = []*Node{
		racismListBy(id, "by-maker", "By who made them", "The same later texts, by who made them",
			"The same later texts this pie gathers, by who made them, each listing them by date.", xs, func(x RacismText) string { return x.Maker }),
		racismListBy(id, "by-century", "By century", "The same later texts, by the century each was made in",
			"The same later texts this pie gathers, by the century each was made in, each century listing them by date.", xs, racismCentury),
	}
	return n
}

// RacismLines are the laws and orders this pie gathers, by who made them.
var RacismLines = []RacismText{
	{ID: "article-i-section-2", Name: "Article I, section 2", Maker: "The Constitution", Done: "Signed", When: "1787-09-17",
		Cite:   "Constitution of the United States, Article I, section 2",
		Words:  []string{"Representatives and direct Taxes shall be apportioned among the several States which may be included within this Union, according to their respective Numbers, which shall be determined by adding to the whole Number of free Persons, including those bound to Service for a Term of Years, and excluding Indians not taxed, three fifths of all other Persons."},
		Source: "racism-constitution", Where: "Article I, section 2", Kept: "constitution.md",
		Context: "Of the first census, taken under it, the Census Bureau writes: “The racial categorization in the first decennial census of 1790 was a reflection of Article 1, Sect. 2, of the newly ratified U.S. Constitution.”",
		More:    []string{"race-mread"},
		Then:    []RacismThen{{ID: "amendment-xiv", Word: 1, How: "The National Archives notes: “Article I, section 2, of the Constitution was modified by section 2 of the 14th amendment.”"}}},
	{ID: "article-i-section-9", Name: "Article I, section 9", Maker: "The Constitution", Done: "Signed", When: "1787-09-17",
		Cite:   "Constitution of the United States, Article I, section 9",
		Words:  []string{"The Migration or Importation of such Persons as any of the States now existing shall think proper to admit, shall not be prohibited by the Congress prior to the Year one thousand eight hundred and eight, but a Tax or duty may be imposed on such Importation, not exceeding ten dollars for each Person."},
		Source: "racism-constitution", Where: "Article I, section 9", Kept: "constitution.md",
		Context: "Article V adds that “no Amendment which may be made prior to the Year One thousand eight hundred and eight shall in any Manner affect the first and fourth Clauses in the Ninth Section of the first Article”.",
		Then:    []RacismThen{{ID: "slave-trade-1807"}}},
	{ID: "article-iv-section-2", Name: "Article IV, section 2", Maker: "The Constitution", Done: "Signed", When: "1787-09-17",
		Cite:   "Constitution of the United States, Article IV, section 2",
		Words:  []string{"No Person held to Service or Labour in one State, under the Laws thereof, escaping into another, shall, in Consequence of any Law or Regulation therein, be discharged from such Service or Labour, but shall be delivered up on Claim of the Party to whom such Service or Labour may be due."},
		Source: "racism-constitution", Where: "Article IV, section 2", Kept: "constitution.md",
		Then: []RacismThen{{ID: "amendment-xiii", How: "The National Archives notes: “A portion of Article IV, section 2, of the Constitution was superseded by the 13th amendment.”"}}},
	{ID: "naturalization-1790", Name: "Naturalization Act of 1790", Maker: "Congress", Done: "Approved", When: "1790-03-26",
		Cite: "chapter 3, 1 Stat. 103",
		Words: []string{
			"An Act to establish an uniform Rule of Naturalization.",
			"That any alien, being a free white person, who shall have resided within the limits and under the jurisdiction of the United States for the term of two years, may be admitted to become a citizen thereof",
		},
		Source: "racism-stat-1790", Where: "1 Stat. 103: its title and section 1",
		Then: []RacismThen{
			{ID: "naturalization-1795", Word: 1, How: "Its section 1: “That any alien, being a free white person, may be admitted to become a citizen of the United States, or any of them, on the following conditions, and not otherwise”"},
			{ID: "naturalization-1870"},
			{ID: "nationality-1940"},
			{ID: "immigration-nationality-1952"},
		}},
	{ID: "indian-removal-1830", Name: "Indian Removal Act", Maker: "Congress", Done: "Approved", When: "1830-05-28",
		Cite: "chapter 148, 4 Stat. 411",
		Words: []string{
			"An Act to provide for an exchange of lands with the Indians residing in any of the states or territories, and for their removal west of the river Mississippi.",
			"That it shall and may be lawful for the President of the United States to cause so much of any territory belonging to the United States, west of the river Mississippi, not included in any state or organized territory, and to which the Indian title has been extinguished, as he may judge necessary, to be divided into a suitable number of districts, for the reception of such tribes or nations of Indians as may choose to exchange the lands where they now reside, and remove there",
		},
		Source: "racism-stat-1830", Where: "4 Stat. 411–412: its title and section 1",
		Context: "The U.S. Code, in effect through Public Law 119-149 of 23 November 2026, holds 25 U.S.C. 174: “The President is authorized to exercise general superintendence and care over any tribe or nation which was removed upon an exchange of territory under authority of the act of May 28, 1830”. Its note: “R.S. § 2114 derived from act May 28, 1830, ch. 148, §§ 7, 8, 4 Stat. 412.”",
		More:    []string{"racism-uscode-25-174"}},
	{ID: "fugitive-slave-1850", Name: "Fugitive Slave Act of 1850", Maker: "Congress", Done: "Approved", When: "1850-09-18",
		Cite: "chapter 60, 9 Stat. 462",
		Words: []string{
			"when a person held to service or labor in any State or Territory of the United States, has heretofore or shall hereafter escape into another State or Territory of the United States, the person or persons to whom such service or labor may be due",
			"may pursue and reclaim such fugitive person",
			"In no trial or hearing under this act shall the testimony of such alleged fugitive be admitted in evidence",
		},
		Source: "racism-stat-1850", Where: "9 Stat. 463–464: section 6",
		Then: []RacismThen{{ID: "fugitive-slave-repeal-1864"}, {ID: "amendment-xiii"}}},
	{ID: "chinese-exclusion-1882", Name: "Chinese Exclusion Act", Maker: "Congress", Done: "Approved", When: "1882-05-06",
		Cite: "chapter 126, 22 Stat. 58",
		Words: []string{
			"An act to execute certain treaty stipulations relating to Chinese.",
			"Whereas, in the opinion of the Government of the United States the coming of Chinese laborers to this country endangers the good order of certain localities within the territory thereof",
			"That from and after the expiration of ninety days next after the passage of this act, and until the expiration of ten years next after the passage of this act, the coming of Chinese laborers to the United States be, and the same is hereby, suspended; and during such suspension it shall not be lawful for any Chinese laborer to come, or, having so come after the expiration of said ninety days, to remain within the United States.",
			"That hereafter no State court or court of the United States shall admit Chinese to citizenship; and all laws in conflict with this act are hereby repealed.",
		},
		Source: "racism-stat-1882", Where: "22 Stat. 58–61: its title, its preamble and sections 1 and 14",
		More: []string{"racism-nara-chinese-exclusion"},
		Then: []RacismThen{{ID: "chinese-exclusion-repeal-1943"}}},
	{ID: "immigration-1924", Name: "Immigration Act of 1924", Maker: "Congress", Done: "Approved", When: "1924-05-26",
		Cite: "chapter 190, 43 Stat. 153",
		Words: []string{
			"The annual quota of any nationality for the fiscal year beginning July 1, 1927, and for each fiscal year thereafter, shall be a number which bears the same ratio to 150,000 as the number of inhabitants in continental United States in 1920 having that national origin (ascertained as hereinafter provided in this section) bears to the number of inhabitants in continental United States in 1920, but the minimum quota of any nationality shall be 100.",
			"For the purpose of subdivisions (b) and (c) the term ‘inhabitants in continental United States in 1920’ does not include (1) immigrants from the geographical areas specified in subdivision (c) of section 4 or their descendants, (2) aliens ineligible to citizenship or their descendants, (3) the descendants of slave immigrants, or (4) the descendants of American aborigines.",
			"No alien ineligible to citizenship shall be admitted to the United States unless such alien (1) is admissible as a non-quota immigrant under the provisions of subdivision (b), (d), or (e) of section 4, or (2) is the wife, or the unmarried child under 18 years of age, of an immigrant admissible under such subdivision (d), and is accompanying or following to join him, or (3) is not an immigrant as defined in section 3.",
			"The term ‘ineligible to citizenship,’ when used in reference to any individual, includes an individual who is debarred from becoming a citizen of the United States under section 2169 of the Revised Statutes, or under section 14 of the Act entitled ‘An Act to execute certain treaty stipulations relating to Chinese,’ approved May 6, 1882, or under section 1996, 1997, or 1998 of the Revised Statutes, as amended, or under section 2 of the Act entitled ‘An Act to authorize the President to increase temporarily the Military Establishment of the United States,’ approved May 18, 1917, as amended, or under law amendatory of, supplementary to, or in substitution for, any of such sections",
		},
		Source: "racism-stat-1924", Where: "43 Stat. 159, 162 and 168: sections 11(b), 11(d), 13(c) and 28(c)",
		Then: []RacismThen{
			{ID: "immigration-nationality-1952", Word: 1, How: "Its item (23): “Act of May 26, 1924 (43 Stat. 153);”"},
			{ID: "immigration-nationality-1965", How: "The U.S. Code's note on it: “Pub. L. 89-236 substituted provisions setting up a 170,000 maximum on total annual immigration and 45,000 maximum on total quarterly immigration without regard to national origins, for provisions setting an annual quota for quota areas which allowed admission of one-sixth of one per centum of portion of national population of continental United States in 1920 attributable by national origin of that quota area and setting a minimum quota of 100 for each quota area.”"},
		}},
	{ID: "residential-security-maps", Name: "Residential Security maps", Maker: "The executive branch", Done: "Made", When: "1935", Span: "1935–1940",
		Cite: "Home Owners' Loan Corporation",
		Words: []string{
			"The purpose of the Residential Security Map is to graphically reflect the trend of desirability in neighborhoods from a residential view-point.",
			"The code letters and colors are A, B, C and D, and Green, Blue, Yellow and Red respectively.",
			"The Fourth grade or D areas represent those neighborhoods in which the things that are now taking place in the C neighborhoods, have already happened. They are characterized by detrimental influences in a pronounced degree, undesirable population or an infiltration of it.",
			"1. POPULATION: a. Increasing ____ Decreasing ____ Static ____ b. Class and Occupation ____ c. Foreign Families ____ % Nationalities ____ d. Negro ____ % e. Shifting or Infiltration ____",
		},
		Source: "racism-nara-city-survey", Where: "the Explanation of the map of Duluth, Minnesota, images 2–3, and an Area Description of St. Louis, 1940, image 120",
		Context: "The first three passages are the corporation's typed Explanation of its map of Duluth, Minnesota, which names no race; the last is item 1 of its printed AREA DESCRIPTION form, “____” a dotted line for an entry, as on sheets for St. Louis (1940) and Kansas City (1939). The National Archives lists among the corporation's records “City maps showing sought-after versus declining neighborhoods, and locations of black population, 1933-39 (13 items)”, and describes its City Survey Files as including “‘Residential Security’ maps (later known as ‘redlining’ maps) for cities and metropolitan areas which contain color-coded ratings of economic health and mortgage lending risk by geographic location”.",
		More:    []string{"racism-nara-holc-explanation", "racism-nara-holc-form", "racism-nara-rg195"},
		Then:    []RacismThen{{ID: "housing-1953"}, {ID: "fair-housing-act", Word: 2}}},
	{ID: "executive-order-9066", Name: "Executive Order 9066", Maker: "The executive branch", Done: "Issued", When: "1942-02-19",
		Cite:   "7 Fed. Reg. 1407",
		Words:  []string{"I hereby authorize and direct the Secretary of War, and the Military Commanders whom he may from time to time designate, whenever he or any designated Commander deems such action necessary or desirable, to prescribe military areas in such places and of such extent as he or the appropriate Military Commander may determine, from which any or all persons may be excluded, and with respect to which, the right of any person to enter, remain in, or leave shall be subject to whatever restrictions the Secretary of War or the appropriate Military Commander may impose in his discretion."},
		Source: "racism-fr-1942", Where: "7 Fed. Reg. 1407, 25 February 1942",
		Context: "The order's own words name no race or ancestry.",
		Then: []RacismThen{
			{ID: "proclamation-4417", Word: 1, How: "It says: “Over one hundred thousand persons of Japanese ancestry were removed from their homes, detained in special camps, and eventually relocated.”"},
			{ID: "civil-liberties-act", Word: 2},
		}},
}

// RacismCourt are the Supreme Court's decisions this pie gathers.
var RacismCourt = []RacismText{
	{ID: "dred-scott-v-sandford", Name: "Dred Scott v. Sandford", Maker: "The Supreme Court", Done: "Decided", When: "1857-03-06",
		Cite: "60 U.S. (19 How.) 393",
		Words: []string{
			"The question is simply this: Can a negro, whose ancestors were imported into this country, and sold as slaves, become a member of the political community formed and brought into existence by the Constitution of the United States, and as such become entitled to all the rights, and privileges, and immunities, guarantied by that instrument to the citizen?",
			"it is the opinion of the court that the act of Congress which prohibited a citizen from holding and owning property of this kind in the territory of the United States north of the line therein mentioned, is not warranted by the Constitution, and is therefore void; and that neither Dred Scott himself, nor any of his family, were made free by being carried into this territory; even if they had been carried there by the owner, with the intention of becoming a permanent resident.",
			"it is the judgment of this court, that it appears by the record before us that the plaintiff in error is not a citizen of Missouri, in the sense in which that word is used in the Constitution; and that the Circuit Court of the United States, for that reason, had no jurisdiction in the case, and could give no judgment in it. Its judgment for the defendant must, consequently, be reversed, and a mandate issued, directing the suit to be dismissed for want of jurisdiction.",
		},
		Source: "racism-usrep-60", Where: "60 U.S., at 403, 452 and 454, the opinion of the court, December Term, 1856",
		Context: "The Reports print no day of decision; the National Archives dates the Court's judgment 6 March 1857.",
		More:    []string{"racism-nara-dred-scott"},
		Then:    []RacismThen{{ID: "amendment-xiv"}}},
	{ID: "plessy-v-ferguson", Name: "Plessy v. Ferguson", Maker: "The Supreme Court", Done: "Decided", When: "1896-05-18",
		Cite: "163 U.S. 537",
		Words: []string{
			"that all railway companies carrying passengers in their coaches in this State, shall provide equal but separate accommodations for the white, and colored races",
			"Gauged by this standard, we cannot say that a law which authorizes or even requires the separation of the two races in public conveyances is unreasonable, or more obnoxious to the Fourteenth Amendment than the acts of Congress requiring separate schools for colored children in the District of Columbia, the constitutionality of which does not seem to have been questioned, or the corresponding acts of state legislatures.",
			"The judgment of the court below is, therefore, Affirmed.",
		},
		Source: "racism-usrep-163", Where: "163 U.S., at 540, 550–551 and 552, the opinion of the court",
		Context: "The first words quoted are section 1 of Louisiana's act of 1890, “Acts 1890, No. 111, p. 152”, as the opinion quotes it.",
		Then:    []RacismThen{{ID: "brown-v-board-of-education", Word: 1}}},
	{ID: "korematsu-v-united-states", Name: "Korematsu v. United States", Maker: "The Supreme Court", Done: "Decided", When: "1944-12-18",
		Cite: "323 U.S. 214",
		Words: []string{
			"The petitioner, an American citizen of Japanese descent, was convicted in a federal district court for remaining in San Leandro, California, a ‘Military Area,’ contrary to Civilian Exclusion Order No. 34 of the Commanding General of the Western Command, U. S. Army, which directed that after May 9, 1942, all persons of Japanese ancestry should be excluded from that area.",
			"It should be noted, to begin with, that all legal restrictions which curtail the civil rights of a single racial group are immediately suspect. That is not to say that all such restrictions are unconstitutional. It is to say that courts must subject them to the most rigid scrutiny. Pressing public necessity may sometimes justify the existence of such restrictions; racial antagonism never can.",
			"Exclusion Order No. 34, which the petitioner knowingly and admittedly violated, was one of a number of military orders and proclamations, all of which were substantially based upon Executive Order No. 9066, 7 Fed. Reg. 1407.",
			"We uphold the exclusion order as of the time it was made and when the petitioner violated it.",
		},
		Source: "racism-usrep-323", Where: "323 U.S., at 215–217 and 219, the opinion of the Court",
		Then: []RacismThen{{ID: "trump-v-hawaii"}}},
	{ID: "brown-v-board-of-education", Name: "Brown v. Board of Education", Maker: "The Supreme Court", Done: "Decided", When: "1954-05-17",
		Cite: "347 U.S. 483",
		Words: []string{
			"Does segregation of children in public schools solely on the basis of race, even though the physical facilities and other ‘tangible’ factors may be equal, deprive the children of the minority group of equal educational opportunities? We believe that it does.",
			"Any language in Plessy v. Ferguson contrary to this finding is rejected.",
			"We conclude that in the field of public education the doctrine of ‘separate but equal’ has no place. Separate educational facilities are inherently unequal.",
		},
		Source: "racism-usrep-347", Where: "347 U.S., at 486–487 n. 1, 493 and 494–495, the opinion of the Court",
		Context: "Its first footnote gives the laws the four cases challenged: in Kansas, “a Kansas statute which permits, but does not require, cities of more than 15,000 population to maintain separate school facilities for Negro and white students”; in South Carolina, Virginia and Delaware, “provisions in the state constitution and statutory code which require the segregation of Negroes and whites in public schools”."},
	{ID: "loving-v-virginia", Name: "Loving v. Virginia", Maker: "The Supreme Court", Done: "Decided", When: "1967-06-12",
		Cite: "388 U.S. 1",
		Words: []string{
			"Section 20–59, which defines the penalty for miscegenation, provides: ‘Punishment for marriage.—If any white person intermarry with a colored person, or any colored person intermarry with a white person, he shall be guilty of a felony and shall be punished by confinement in the penitentiary for not less than one nor more than five years.’",
			"There can be no doubt that restricting the freedom to marry solely because of racial classifications violates the central meaning of the Equal Protection Clause.",
			"These convictions must be reversed.",
		},
		Source: "racism-usrep-388", Where: "388 U.S., at 4, 12, the opinion of the Court"},
}

// RacismChanges are the later texts this pie gathers that ended or
// changed the lines, each with what it governed.
var RacismChanges = []RacismText{
	{ID: "fugitive-slave-repeal-1864", Name: "An Act to repeal the Fugitive Slave Act", Maker: "Congress", Governed: "Slavery", Done: "Approved", When: "1864-06-28",
		Cite:   "chapter 166, 13 Stat. 200",
		Words:  []string{"An Act to repeal the Fugitive Slave Act of eighteen hundred and fifty, and all Acts and Parts of Acts for the Rendition of Fugitive Slaves."},
		Source: "racism-stat-1864", Where: "13 Stat. 200: its title"},
	{ID: "amendment-xiii", Name: "13th Amendment", Maker: "Amendments", Governed: "Slavery", Done: "Ratified", When: "1865-12-06",
		Cite:   "Constitution of the United States, Amendment XIII, section 1",
		Words:  []string{"Neither slavery nor involuntary servitude, except as a punishment for crime whereof the party shall have been duly convicted, shall exist within the United States, or any place subject to their jurisdiction."},
		Source: "racism-amendments", Where: "Amendment XIII, passed by Congress January 31, 1865", Kept: "constitution.md"},
	{ID: "amendment-xiv", Name: "14th Amendment", Maker: "Amendments", Governed: "Citizenship and naturalization", Done: "Ratified", When: "1868-07-09",
		Cite: "Constitution of the United States, Amendment XIV, sections 1 and 2",
		Words: []string{
			"All persons born or naturalized in the United States, and subject to the jurisdiction thereof, are citizens of the United States and of the State wherein they reside. No State shall make or enforce any law which shall abridge the privileges or immunities of citizens of the United States; nor shall any State deprive any person of life, liberty, or property, without due process of law; nor deny to any person within its jurisdiction the equal protection of the laws.",
			"Representatives shall be apportioned among the several States according to their respective numbers, counting the whole number of persons in each State, excluding Indians not taxed.",
		},
		Source: "racism-amendments", Where: "Amendment XIV, passed by Congress June 13, 1866", Kept: "constitution.md"},
	{ID: "naturalization-1870", Name: "An Act to amend the Naturalization Laws", Maker: "Congress", Governed: "Citizenship and naturalization", Done: "Approved", When: "1870-07-14",
		Cite:   "chapter 254, section 7, 16 Stat. 256",
		Words:  []string{"That the naturalization laws are hereby extended to aliens of African nativity and to persons of African descent."},
		Source: "racism-stat-1870", Where: "16 Stat. 254 and 256: section 7"},
	{ID: "immigration-nationality-1952", Name: "Immigration and Nationality Act", Maker: "Congress", Governed: "Citizenship and naturalization", Done: "Passed", When: "1952-06-27",
		Cite: "Public Law 414, 66 Stat. 163",
		Words: []string{
			"The right of a person to become a naturalized citizen of the United States shall not be denied or abridged because of race or sex or because such person is married.",
			"The following Acts and all amendments thereto and parts of Acts and all amendments thereto are repealed:",
			"(23) Act of May 26, 1924 (43 Stat. 153);",
			"(42) Act of October 14, 1940 (54 Stat. 1137);",
		},
		Source: "racism-stat-1952", Where: "66 Stat. 239 and 279–280: sections 311 and 403(a); its passage at 281–282",
		Context: "Its print has no line of approval: it records that the House on 26 June and the Senate on 27 June 1952 resolved “That the said bill pass”, the bill having been “returned by the President of the United States with his objections”."},
	{ID: "amendment-xv", Name: "15th Amendment", Maker: "Amendments", Governed: "The right to vote", Done: "Ratified", When: "1870-02-03",
		Cite:   "Constitution of the United States, Amendment XV, section 1",
		Words:  []string{"The right of citizens of the United States to vote shall not be denied or abridged by the United States or by any State on account of race, color, or previous condition of servitude"},
		Source: "racism-amendments", Where: "Amendment XV, passed by Congress February 26, 1869", Kept: "constitution.md"},
	{ID: "voting-rights-act", Name: "Voting Rights Act of 1965", Maker: "Congress", Governed: "The right to vote", Done: "Approved", When: "1965-08-06",
		Cite: "Public Law 89-110, 79 Stat. 437",
		Words: []string{
			"To enforce the fifteenth amendment to the Constitution of the United States, and for other purposes.",
			"No voting qualification or prerequisite to voting, or standard, practice, or procedure shall be imposed or applied by any State or political subdivision to deny or abridge the right of any citizen of the United States to vote on account of race or color.",
		},
		Source: "racism-voting-rights-act", Where: "its title and section 2", Kept: "voting-rights-act.md"},
	{ID: "chinese-exclusion-repeal-1943", Name: "An Act to repeal the Chinese Exclusion Acts", Maker: "Congress", Governed: "Immigration", Done: "Approved", When: "1943-12-17",
		Cite:   "chapter 344, 57 Stat. 600",
		Words:  []string{"That the following Acts or parts of Acts relating to the exclusion or deportation of persons of the Chinese race are hereby repealed: May 6, 1882 (22 Stat. L. 58)"},
		Source: "racism-stat-1943", Where: "57 Stat. 600–601: sections 1 and 3",
		Context: "Its list names 14 more acts or parts of acts, the last “that portion of the Act of June 23, 1913 (38 Stat. L. 4, 65)”. Its section 3 amended section 303 of the Nationality Act of 1940, adding “and Chinese persons or persons of Chinese descent”."},
	{ID: "immigration-nationality-1965", Name: "An Act to amend the Immigration and Nationality Act", Maker: "Congress", Governed: "Immigration", Done: "Approved", When: "1965-10-03",
		Cite: "Public Law 89-236, 79 Stat. 911",
		Words: []string{
			"The immigration pool and the quotas of quota areas shall terminate June 30, 1968.",
			"No person shall receive any preference or priority or be discriminated against in the issuance of an immigrant visa because of his race, sex, nationality, place of birth, or place of residence, except as specifically provided in section 101(a)(27), section 201(b), and section 203",
		},
		Source: "racism-stat-1965", Where: "79 Stat. 911–912: sections 1 and 2, as new sections 201(e) and 202(a) of the Immigration and Nationality Act",
		Context: "The U.S. Code's note on 8 U.S.C. 1151: “Pub. L. 89-236 substituted provisions setting up a 170,000 maximum on total annual immigration and 45,000 maximum on total quarterly immigration without regard to national origins, for provisions setting an annual quota for quota areas which allowed admission of one-sixth of one per centum of portion of national population of continental United States in 1920 attributable by national origin of that quota area and setting a minimum quota of 100 for each quota area.”",
		More:    []string{"racism-uscode-8-1151"}},
	{ID: "civil-rights-act", Name: "Civil Rights Act of 1964", Maker: "Congress", Governed: "Public accommodation, programs and housing", Done: "Approved", When: "1964-07-02",
		Cite: "Public Law 88-352, 78 Stat. 241",
		Words: []string{
			"All persons shall be entitled to the full and equal enjoyment of the goods, services, facilities, privileges, advantages, and accommodations of any place of public accommodation, as defined in this section, without discrimination or segregation on the ground of race, color, religion, or national origin.",
			"No person in the United States shall, on the ground of race, color, or national origin, be excluded from participation in, be denied the benefits of, or be subjected to discrimination under any program or activity receiving Federal financial assistance.",
		},
		Source: "racism-civil-rights-act", Where: "sections 201(a) and 601", Kept: "civil-rights-act.md"},
	{ID: "fair-housing-act", Name: "Fair Housing Act", Maker: "Congress", Governed: "Public accommodation, programs and housing", Done: "Approved", When: "1968-04-11",
		Cite: "Public Law 90-284, title VIII, 82 Stat. 81",
		Words: []string{
			"It is the policy of the United States to provide, within constitutional limitations, for fair housing throughout the United States.",
			"As made applicable by section 803 and except as exempted by sections 803(b) and 807, it shall be unlawful— (a) To refuse to sell or rent after the making of a bona fide offer, or to refuse to negotiate for the sale or rental of, or otherwise make unavailable or deny, a dwelling to any person because of race, color, religion, or national origin.",
			"After December 31, 1968, it shall be unlawful for any bank, building and loan association, insurance company or other corporation, association, firm or enterprise whose business consists in whole or in part in the making of commercial real estate loans, to deny a loan or other financial assistance to a person applying therefor for the purpose of purchasing, constructing, improving, repairing, or maintaining a dwelling, or to discriminate against him in the fixing of the amount, interest rate, duration, or other terms or conditions of such loan or other financial assistance, because of the race, color, religion, or national origin of such person",
		},
		Source: "racism-stat-1968", Where: "82 Stat. 81–84: sections 801, 804(a) and 805",
		Context: "Sections added on 13 September 1988 say the act “may be cited as the ‘Civil Rights Act of 1968’” and its title VIII, headed “FAIR HOUSING”, “may be cited as the ‘Fair Housing Act’”.",
		More:    []string{"racism-uscode-42-3601"}},
	{ID: "proclamation-4417", Name: "Proclamation 4417", Maker: "The executive branch", Governed: "Relocation and internment", Done: "Issued", When: "1976-02-19",
		Cite: "41 Fed. Reg. 7741",
		Words: []string{
			"February 19th is the anniversary of a sad day in American history. It was on that date in 1942, in the midst of the response to the hostilities that began on December 7, 1941, that Executive Order No. 9066 was issued, subsequently enforced by the criminal penalties of a statute enacted March 21, 1942, resulting in the uprooting of loyal Americans. Over one hundred thousand persons of Japanese ancestry were removed from their homes, detained in special camps, and eventually relocated.",
			"do hereby proclaim that all the authority conferred by Executive Order No. 9066 terminated upon the issuance of Proclamation No. 2714, which formally proclaimed the cessation of the hostilities of World War II on December 31, 1946.",
		},
		Source: "racism-fr-1976", Where: "41 Fed. Reg. 7741, 20 February 1976"},
	{ID: "civil-liberties-act", Name: "Civil Liberties Act of 1988", Maker: "Congress", Governed: "Relocation and internment", Done: "Approved", When: "1988-08-10",
		Cite: "Public Law 100-383, 102 Stat. 903",
		Words: []string{
			"The Congress recognizes that, as described by the Commission on Wartime Relocation and Internment of Civilians, a grave injustice was done to both citizens and permanent resident aliens of Japanese ancestry by the evacuation, relocation, and internment of civilians during World War II. As the Commission documents, these actions were carried out without adequate security reasons and without any acts of espionage or sabotage documented by the Commission, and were motivated largely by racial prejudice, wartime hysteria, and a failure of political leadership. The excluded individuals of Japanese ancestry suffered enormous damages, both material and intangible, and there were incalculable losses in education and job training, all of which resulted in significant human suffering for which appropriate compensation has not been made. For these fundamental violations of the basic civil liberties and constitutional rights of these individuals of Japanese ancestry, the Congress apologizes on behalf of the Nation.",
			"the Attorney General shall, subject to the availability of funds appropriated to the Fund for such purpose, pay out of the Fund to each eligible individual the sum of $20,000, unless such individual refuses, in the manner described in paragraph (4), to accept the payment.",
			"the term ‘eligible individual’ means any individual of Japanese ancestry who is living on the date of the enactment of this Act and who, during the evacuation, relocation, and internment period— (A) was a United States citizen or a permanent resident alien; and (B)(i) was confined, held in custody, relocated, or otherwise deprived of liberty or property as a result of— (I) Executive Order Numbered 9066, dated February 19, 1942;",
		},
		Source: "racism-stat-1988", Where: "102 Stat. 903–906 and 910: sections 2(a), 105(a)(1) and 108(2)"},
}

// RacismLater are later texts the cards quote that have no slice of
// their own.
var RacismLater = []RacismText{
	{ID: "naturalization-1795", Name: "Naturalization Act of 1795", Maker: "Congress", Done: "Approved", When: "1795-01-29",
		Cite: "chapter 20, 1 Stat. 414",
		Words: []string{
			"That any alien, being a free white person, may be admitted to become a citizen of the United States, or any of them, on the following conditions, and not otherwise",
			"That the act intituled ‘An act to establish an uniform rule of naturalization,’ passed the twenty-sixth day of March, one thousand seven hundred and ninety, be, and the same is hereby repealed.",
		},
		Source: "racism-stat-1795", Where: "1 Stat. 414–415: sections 1 and 4"},
	{ID: "slave-trade-1807", Name: "An Act to prohibit the importation of Slaves", Maker: "Congress", Done: "Approved", When: "1807-03-02",
		Cite:   "chapter 22, 2 Stat. 426",
		Words:  []string{"That from and after the first day of January, one thousand eight hundred and eight, it shall not be lawful to import or bring into the United States or the territories thereof from any foreign kingdom, place, or country, any negro, mulatto, or person of colour, with intent to hold, sell, or dispose of such negro, mulatto, or person of colour, as a slave, or to be held to service or labour."},
		Source: "racism-stat-1807", Where: "2 Stat. 426: section 1"},
	{ID: "nationality-1940", Name: "Nationality Act of 1940", Maker: "Congress", Done: "Approved", When: "1940-10-14",
		Cite:   "chapter 876, 54 Stat. 1137",
		Words:  []string{"The right to become a naturalized citizen under the provisions of this Act shall extend only to white persons, persons of African nativity or descent, and descendants of races indigenous to the Western Hemisphere"},
		Source: "racism-stat-1940", Where: "54 Stat. 1140: section 303"},
	{ID: "housing-1953", Name: "Housing Amendments of 1953", Maker: "Congress", Done: "Approved", When: "1953-06-30",
		Cite:   "chapter 170, 67 Stat. 121",
		Words:  []string{"The Home Owners’ Loan Corporation created pursuant to section 4 of the Home Owners’ Loan Act of 1933, as amended (referred to in this section as the ‘Corporation’), shall cease to exist and shall for all purposes be considered dissolved and abolished, except as otherwise provided in this section, one hundred and eighty days after the date the Home Loan Bank Board publishes in the Federal Register a notice to that effect"},
		Source: "racism-stat-1953", Where: "67 Stat. 126: section 21(a)",
		Context: "The Board published the notice on 7 August 1953, and the National Archives gives the corporation's end as “effective February 3, 1954”.",
		More:    []string{"racism-fr-1953"}},
	{ID: "trump-v-hawaii", Name: "Trump v. Hawaii", Maker: "The Supreme Court", Done: "Decided", When: "2018-06-26",
		Cite:   "585 U.S. 667",
		Words:  []string{"Korematsu was gravely wrong the day it was decided, has been overruled in the court of history, and—to be clear—‘has no place in law under the Constitution.’"},
		Source: "racism-usrep-585", Where: "585 U.S., at 710, the opinion of the Court"},
	{ID: "kansas-repeal-1957", Name: "Laws of 1957, chapter 389", Maker: "Kansas", Done: "Repealed", When: "1957", Span: "1957",
		Cite:   "L. 1957, ch. 389, § 1",
		Words:  []string{"Repealed, L. 1957, ch. 389, § 1; June 29."},
		Source: "racism-ks-revisor-72-1724", Where: "the history of section 72-1724",
		Context: "So the Revisor of Statutes ends the history of section 72-1724; the act of 1957 itself isn't quoted here."},
	{ID: "delaware-amendment-1995", Name: "70 Del. Laws, c.\u00a0277", Maker: "Delaware", Done: "Approved", When: "1995-07-01",
		Cite: "Laws of Delaware, volume 70, chapter 277",
		Words: []string{
			"AN ACT CONCURRING IN A PROPOSED AMENDMENT TO §2, ARTICLE X OF THE DELAWARE CONSTITUTION RELATING TO ELIMINATING THE UNCONSTITUTIONAL REQUIREMENT OF RACIALLY SEGREGATED SCHOOLS.",
			"Amend §2, Article X of the Delaware Constitution by deleting the phrase ‘, and separate schools for white and colored children shall be maintained’.",
		},
		Source: "racism-de-laws-70", Where: "page 674 (PDF page 762): its title and section 1",
		Context: "It concurs in the amendment that 69 Del. Laws, c. 431, approved 1 July 1994, proposed in the same words. The Delaware Code's notes to Article X, section 2 list both acts, and the section as the Code prints it now reads “provided, however, that in such apportionment, no distinction shall be made on account of race or color.”",
		More:    []string{"racism-de-laws-69", "racism-de-code-article-x"}},
}

// racismStat is the Library of Congress's print of the Statutes at Large
// for a Congress.
func racismStat(congress string) string {
	return "https://tile.loc.gov/storage-services/service/ll/llsl//llsl-" + congress + "/llsl-" + congress + ".pdf"
}

// racismUSReports is the Library of Congress's print of a case in the
// United States Reports.
func racismUSReports(volume, file string) string {
	return "https://tile.loc.gov/storage-services/service/ll/usrep/usrep" + volume + "/" + file + "/" + file + ".pdf"
}

const (
	racismLOC     = "Library of Congress"
	racismGovinfo = "Government Publishing Office, govinfo"
	racismOLRC    = "Office of the Law Revision Counsel, U.S. House of Representatives"
	racismNARA    = "National Archives"
)

// racismSources are Manufactured racism's sources.
var racismSources = []Source{
	{ID: "racism-constitution", Title: "The Constitution of the United States: A Transcription, as " + brand.Name + "'s founding-documents skill keeps it (constitution.md)",
		By: racismNARA, URL: "https://www.archives.gov/founding-docs/constitution-transcript", Read: "2026-12-02"},
	{ID: "racism-amendments", Title: "The Constitution: Amendments 11–27, as " + brand.Name + "'s founding-documents skill keeps them (constitution.md), with the National Archives' notes",
		By: racismNARA, URL: "https://www.archives.gov/founding-docs/amendments-11-27", Read: "2026-12-02"},
	{ID: "racism-civil-rights-act", Title: "Civil Rights Act of 1964, Public Law 88-352, 78 Stat. 241, as " + brand.Name + "'s founding-documents skill keeps it (civil-rights-act.md)",
		By: racismGovinfo + ", the Statutes at Large", URL: "https://www.govinfo.gov/app/details/STATUTE-78/STATUTE-78-Pg241", Read: "2026-12-02"},
	{ID: "racism-voting-rights-act", Title: "Voting Rights Act of 1965, Public Law 89-110, 79 Stat. 437, as " + brand.Name + "'s founding-documents skill keeps it (voting-rights-act.md)",
		By: racismGovinfo + ", the Statutes at Large", URL: "https://www.govinfo.gov/app/details/STATUTE-79/STATUTE-79-Pg437", Read: "2026-12-02"},
	{ID: "racism-stat-1790", Title: "United States Statutes at Large, 1st Congress: An Act to establish an uniform Rule of Naturalization, chapter 3, 1 Stat. 103 (PDF pages 222–223)",
		By: racismLOC, URL: racismStat("c1"), Read: "2026-12-02"},
	{ID: "racism-stat-1795", Title: "United States Statutes at Large, 3rd Congress: An Act to establish an uniform rule of Naturalization; and to repeal the act heretofore passed on that subject, chapter 20, 1 Stat. 414 (PDF pages 74–75)",
		By: racismLOC, URL: racismStat("c3"), Read: "2026-12-02"},
	{ID: "racism-stat-1807", Title: "United States Statutes at Large, 9th Congress: An Act to prohibit the importation of Slaves, chapter 22, 2 Stat. 426 (PDF page 79)",
		By: racismLOC, URL: racismStat("c9"), Read: "2026-12-02"},
	{ID: "racism-stat-1830", Title: "United States Statutes at Large, volume 4, page 411: An Act to provide for an exchange of lands with the Indians residing in any of the states or territories, and for their removal west of the river Mississippi, chapter 148",
		By: racismOLRC + ", Statutes at Large viewer", URL: "https://uscode.house.gov/statviewer.html?volume=4&page=411", Read: "2026-12-02"},
	{ID: "racism-uscode-25-174", Title: "United States Code, title 25, section 174, with its notes, in effect through Public Law 119-149 (November 23, 2026)",
		By: racismOLRC, URL: "https://uscode.house.gov/us/usc/t25/s174/", Read: "2026-12-02"},
	{ID: "racism-stat-1850", Title: "United States Statutes at Large, 31st Congress: the Fugitive Slave Act, chapter 60, 9 Stat. 462 (PDF pages 42–45)",
		By: racismLOC, URL: racismStat("c31"), Read: "2026-12-02"},
	{ID: "racism-stat-1864", Title: "United States Statutes at Large, 38th Congress: An Act to repeal the Fugitive Slave Act of eighteen hundred and fifty, chapter 166, 13 Stat. 200 (PDF page 230)",
		By: racismLOC, URL: racismStat("c38"), Read: "2026-12-02"},
	{ID: "racism-stat-1870", Title: "United States Statutes at Large, 41st Congress: An Act to amend the Naturalization Laws and to punish Crimes against the same, chapter 254, 16 Stat. 254 (section 7 at PDF page 292)",
		By: racismLOC, URL: racismStat("c41"), Read: "2026-12-02"},
	{ID: "racism-stat-1882", Title: "United States Statutes at Large, 47th Congress: An act to execute certain treaty stipulations relating to Chinese, chapter 126, 22 Stat. 58 (PDF pages 85–88)",
		By: racismLOC, URL: racismStat("c47"), Read: "2026-12-02"},
	{ID: "racism-nara-chinese-exclusion", Title: "Chinese Exclusion Act (1882), Milestone Documents: a transcript of the enrolled act",
		By: racismNARA, URL: "https://www.archives.gov/milestone-documents/chinese-exclusion-act", Read: "2026-12-02"},
	{ID: "racism-stat-1924", Title: "United States Statutes at Large, 68th Congress: the Immigration Act of 1924, chapter 190, 43 Stat. 153 (PDF pages 184–200)",
		By: racismLOC, URL: racismStat("c68"), Read: "2026-12-02"},
	{ID: "racism-stat-1940", Title: "United States Statutes at Large, volume 54, page 1140: the Nationality Act of 1940, chapter 876, section 303",
		By: racismLOC, URL: "https://tile.loc.gov/image-services/iiif/service:ll:llsalvol:llsal_054:11741140/full/pct:100/0/default.jpg", Read: "2026-12-02"},
	{ID: "racism-stat-1943", Title: "United States Statutes at Large, 78th Congress: An Act to repeal the Chinese Exclusion Acts, to establish quotas, and for other purposes, chapter 344, 57 Stat. 600 (PDF pages 613–614)",
		By: racismLOC, URL: racismStat("c78s1"), Read: "2026-12-02"},
	{ID: "racism-stat-1952", Title: "Immigration and Nationality Act, Public Law 414, chapter 477, 66 Stat. 163 (section 311 at page 239, section 403 at pages 279–280)",
		By: racismGovinfo + ", the Statutes at Large", URL: "https://www.govinfo.gov/content/pkg/STATUTE-66/pdf/STATUTE-66-Pg163.pdf", Read: "2026-12-02"},
	{ID: "racism-stat-1953", Title: "Housing Amendments of 1953, Public Law 94, chapter 170, 67 Stat. 121 (section 21 at page 126)",
		By: racismOLRC + ", Statutes at Large viewer", URL: "https://uscode.house.gov/statviewer.html?volume=67&page=126", Read: "2026-12-02"},
	{ID: "racism-fr-1953", Title: "Federal Register, 7 August 1953, 18 FR 4696: Notice of Dissolution of the Home Owners' Loan Corporation",
		By: racismGovinfo, URL: "https://www.govinfo.gov/content/pkg/FR-1953-08-07/pdf/FR-1953-08-07.pdf", Read: "2026-12-02"},
	{ID: "racism-stat-1965", Title: "Public Law 89-236, An Act to amend the Immigration and Nationality Act, and for other purposes, 79 Stat. 911",
		By: racismGovinfo + ", the Statutes at Large", URL: "https://www.govinfo.gov/content/pkg/STATUTE-79/pdf/STATUTE-79-Pg911.pdf", Read: "2026-12-02"},
	{ID: "racism-uscode-8-1151", Title: "United States Code, title 8, section 1151, with its amendment notes, in effect through Public Law 119-149 (November 23, 2026)",
		By: racismOLRC, URL: "https://uscode.house.gov/us/usc/t8/s1151/", Read: "2026-12-02"},
	{ID: "racism-stat-1968", Title: "Public Law 90-284, title VIII, Fair Housing, 82 Stat. 81 (sections 801–805 at pages 81–84)",
		By: racismGovinfo + ", the Statutes at Large", URL: "https://www.govinfo.gov/content/pkg/STATUTE-82/pdf/STATUTE-82-Pg73.pdf", Read: "2026-12-02"},
	{ID: "racism-uscode-42-3601", Title: "United States Code, title 42, section 3601, with its notes on short titles, in effect through Public Law 119-149 (November 23, 2026)",
		By: racismOLRC, URL: "https://uscode.house.gov/us/usc/t42/s3601/", Read: "2026-12-02"},
	{ID: "racism-stat-1988", Title: "Civil Liberties Act of 1988, Public Law 100-383, 102 Stat. 903",
		By: racismGovinfo + ", the Statutes at Large", URL: "https://www.govinfo.gov/content/pkg/STATUTE-102/pdf/STATUTE-102-Pg903.pdf", Read: "2026-12-02"},
	{ID: "racism-fr-1942", Title: "Federal Register, 25 February 1942, 7 FR 1407: Executive Order 9066, Authorizing the Secretary of War to Prescribe Military Areas",
		By: racismGovinfo, URL: "https://www.govinfo.gov/content/pkg/FR-1942-02-25/pdf/FR-1942-02-25.pdf", Read: "2026-12-02"},
	{ID: "racism-fr-1976", Title: "Federal Register, 20 February 1976, 41 FR 7741: Proclamation 4417, An American Promise",
		By: racismGovinfo, URL: "https://www.govinfo.gov/content/pkg/FR-1976-02-20/pdf/FR-1976-02-20.pdf", Read: "2026-12-02"},
	{ID: "racism-nara-city-survey", Title: "City Survey Files, 1935–1940, Records of the Federal Home Loan Bank Board, Record Group 195 (National Archives Identifier 720357)",
		By: racismNARA + " Catalog", URL: "https://catalog.archives.gov/id/720357", Read: "2026-12-02"},
	{ID: "racism-nara-holc-explanation", Title: "Duluth, Minnesota, Area Descriptions and Map No. 2, City Survey Files, images 2–3: the Explanation of the Residential Security Map (National Archives Identifier 326751312)",
		By: racismNARA + " Catalog", URL: "https://catalog.archives.gov/id/326751312", Read: "2026-12-02"},
	{ID: "racism-nara-holc-form", Title: "Metropolitan St. Louis, MO and Illinois, Security Map and Area Descriptions No. 2, City Survey Files, image 120: an Area Description (National Archives Identifier 326752485)",
		By: racismNARA + " Catalog", URL: "https://catalog.archives.gov/id/326752485", Read: "2026-12-02"},
	{ID: "racism-nara-rg195", Title: "Guide to Federal Records: Records of the Federal Home Loan Bank Board, Record Group 195, 195.3 Records of the Home Owners' Loan Corporation",
		By: racismNARA, URL: "https://www.archives.gov/research/guide-fed-records/groups/195.html", Read: "2026-12-02"},
	{ID: "racism-usrep-60", Title: "United States Reports, volume 60 (19 Howard), December Term, 1856: Dred Scott v. Sandford, 60 U.S. 393",
		By: racismLOC, URL: racismUSReports("060", "usrep060393a"), Read: "2026-12-02"},
	{ID: "racism-nara-dred-scott", Title: "Dred Scott v. Sandford (1857), Milestone Documents, with its citation of the Court's judgment",
		By: racismNARA, URL: "https://www.archives.gov/milestone-documents/dred-scott-v-sandford", Read: "2026-12-02"},
	{ID: "racism-usrep-163", Title: "United States Reports, volume 163: Plessy v. Ferguson, 163 U.S. 537",
		By: racismLOC, URL: racismUSReports("163", "usrep163537"), Read: "2026-12-02"},
	{ID: "racism-usrep-323", Title: "United States Reports, volume 323: Korematsu v. United States, 323 U.S. 214",
		By: racismLOC, URL: racismUSReports("323", "usrep323214"), Read: "2026-12-02"},
	{ID: "racism-usrep-347", Title: "United States Reports, volume 347: Brown v. Board of Education, 347 U.S. 483",
		By: racismLOC, URL: racismUSReports("347", "usrep347483"), Read: "2026-12-02"},
	{ID: "racism-usrep-388", Title: "United States Reports, volume 388: Loving v. Virginia, 388 U.S. 1",
		By: racismLOC, URL: racismUSReports("388", "usrep388001"), Read: "2026-12-02"},
	{ID: "racism-ks-laws-1905", Title: "State of Kansas, Session Laws, 1905 (Topeka: Geo. A. Clark, State Printer, 1905), chapter 414, a scan of a library copy",
		By: "Internet Archive", URL: "https://archive.org/details/generallawsstat03kansgoog/page/n751/mode/1up", Read: "2026-12-02"},
	{ID: "racism-ks-revisor-72-1724", Title: "Kansas Statutes, 72-1724, its history (repealed)",
		By: "Kansas Office of Revisor of Statutes", URL: "https://ksrevisor.gov/statutes/chapters/ch72/072_017_0024.html", Read: "2026-12-02"},
	{ID: "racism-de-convention-1897", Title: "Journal of the Constitutional Convention of the State of Delaware, convened and held at Dover, on Tuesday, the first day of December, A. D. 1896 (Georgetown, Del.: Sussex Journal Print, 1897), a scan of the Library of Congress's copy",
		By: "Internet Archive", URL: "https://archive.org/details/journalofconstit00dela/page/n573/mode/1up", Read: "2026-12-02"},
	{ID: "racism-de-laws-70", Title: "Laws of the State of Delaware, volume 70, part 1, chapter 277",
		By: "Delaware Public Archives", URL: "https://archivesfiles.delaware.gov/laws-of-de/vol_70_pt_1.pdf", Read: "2026-12-02"},
	{ID: "racism-de-laws-69", Title: "Laws of the State of Delaware, volume 69, part 2, chapter 431, page 901 (PDF page 470)",
		By: "Delaware Public Archives", URL: "https://archivesfiles.delaware.gov/laws-of-de/vol_69_pt_2.pdf", Read: "2026-12-02"},
	{ID: "racism-de-code-article-x", Title: "Delaware Constitution, Article X, Education, § 2, with its notes, as the Delaware Code prints it",
		By: "Delaware Code Online", URL: "https://delcode.delaware.gov/constitution/constitution-11.html", Read: "2026-12-02"},
	{ID: "racism-usrep-585", Title: "United States Reports, volume 585 (October Term 2017), bound volume: Trump v. Hawaii, 585 U.S. 667",
		By: "Supreme Court of the United States", URL: "https://www.supremecourt.gov/opinions/boundvolumes/585bv.pdf", Read: "2026-12-02"},
}

// RacismStates are the states' laws this pie gathers: those at issue in
// the Supreme Court's decisions it gathers, as the decisions name them,
// that can be read in the state's own print.
var RacismStates = []RacismText{
	{ID: "kansas-72-1724", Name: "General Statutes, §\u00a072\u20111724", Maker: "Kansas", Done: "Approved", When: "1905-02-22",
		Cite: "Laws of 1905, chapter 414, section 1",
		Words: []string{
			"AN ACT relating to the government of schools in Kansas City, Kan., and to amend section 6290 of General Statutes of 1901.",
			"The board of education shall have power",
			"to organize and maintain separate schools for the education of white and colored children, including the high schools in Kansas City",
			"no discrimination on account of color shall be made in high schools, except as provided herein",
		},
		Source: "racism-ks-laws-1905", Where: "pages 676–677: its title and section 1",
		Context: "The words after its title are of section 6290 of the General Statutes of 1901 as the act's section 1 amends it to “read and be as follows”. The Revisor of Statutes gives the history of section 72-1724 as “G.S. 1868, ch. 18, § 75; L. 1879, ch. 81, § 1; L. 1905, ch. 414, § 1; R.S. 1923, 72-1724”.",
		More:    []string{"racism-ks-revisor-72-1724"},
		NamedIn: "brown-v-board-of-education", Named: "Kan. Gen. Stat. § 72–1724 (1949)",
		Then: []RacismThen{
			{ID: "brown-v-board-of-education", Word: 2, How: "Its first footnote names the Kansas case's law: “a Kansas statute which permits, but does not require, cities of more than 15,000 population to maintain separate school facilities for Negro and white students”."},
			{ID: "kansas-repeal-1957"},
		}},
	{ID: "delaware-article-x-section-2", Name: "Constitution, Article X, section 2", Maker: "Delaware", Done: "Adopted", When: "1897-06-04",
		Cite: "Constitution of the State of Delaware of 1897, Article X, section 2",
		Words: []string{
			"the General Assembly shall make provision for the annual payment of not less than one hundred thousand dollars for the benefit of the free public schools",
			"provided, however, that in such apportionment, no distinction shall be made on account of race or color, and separate schools for white and colored children shall be maintained.",
		},
		Source: "racism-de-convention-1897", Where: "pages 522 and 566: the adoption, and Article X, section 2",
		Context: "The Convention's Journal records the Constitution and Schedule “adopted, as follows:” on 4 June 1897, and the Constitution closes “Done in Convention, the fourth day of June in the year of our Lord one thousand eight hundred and ninety-seven”.",
		NamedIn: "brown-v-board-of-education", Named: "Del. Const., Art. X, § 2",
		Then: []RacismThen{
			{ID: "brown-v-board-of-education", Word: 2, How: "Its first footnote names the Delaware case's laws: “provisions in the state constitution and statutory code which require the segregation of Negroes and whites in public schools”."},
			{ID: "delaware-amendment-1995", Word: 1},
		}},
}
