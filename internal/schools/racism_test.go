package schools

import (
	"strings"
	"testing"
	"time"

	"github.com/irie-people/irie/internal/founding"
)

// racismAll are all the texts Manufactured racism quotes.
func racismAll() []RacismText {
	var all []RacismText
	for _, xs := range [][]RacismText{RacismLines, RacismStates, RacismCourt, RacismChanges, RacismLater} {
		all = append(all, xs...)
	}
	return all
}

// TestTheRacismTexts: every text is named once, dated, cited and quoted,
// with a source; the words of every text the repository keeps, and the
// record's words on what changed it, are in the kept copy word for word;
// each later text is later than the one it changed; and every pie's texts
// run in order of date.
func TestTheRacismTexts(t *testing.T) {
	kept := files(t, founding.Skill)
	sources := map[string]bool{}
	for _, s := range AllSources() {
		sources[s.ID] = true
	}
	seen := map[string]RacismText{}
	for _, x := range racismAll() {
		if _, dup := seen[x.ID]; dup || x.ID == "" || x.ID != slug(x.ID) {
			t.Errorf("%q: named twice, or not a slug", x.ID)
		}
		seen[x.ID] = x
		// A day, or a year where the text was made over years (its span).
		if _, err := time.Parse("2006-01-02", x.When); err != nil && (x.Span == "" || len(x.When) != 4 || !strings.HasPrefix(x.Span, x.When)) {
			t.Errorf("%s: dated %q (%q)", x.ID, x.When, x.Span)
		}
		if x.Name == "" || x.Cite == "" || x.Where == "" || len(x.Words) == 0 || !sources[x.Source] {
			t.Errorf("%s: name %q, cite %q, where %q, %d passages, source %q", x.ID, x.Name, x.Cite, x.Where, len(x.Words), x.Source)
		}
		if !strings.Contains(" Signed Ratified Approved Passed Issued Made Decided Adopted Repealed ", " "+x.Done+" ") {
			t.Errorf("%s: %q on its day", x.ID, x.Done)
		}
		for _, w := range x.Words {
			if strings.TrimSpace(w) != w || w == "" || strings.ContainsAny(w, "“”") {
				t.Errorf("%s: the passage %q", x.ID, w)
			}
			if x.Kept != "" && !strings.Contains(string(kept[x.Kept]), w) {
				t.Errorf("%s: %q is not in %s", x.ID, w, x.Kept)
			}
		}
	}
	for _, x := range racismAll() {
		for _, th := range x.Then {
			later, ok := seen[th.ID]
			if !ok || th.Word < 0 || th.Word >= len(later.Words) || later.When <= x.When {
				t.Errorf("%s: then %+v, which is %+v", x.ID, th, later)
				continue
			}
			// The record's words on how: the National Archives' notes in
			// the kept Constitution, or the later text's own.
			for _, q := range quoted(th.How) {
				if !strings.Contains(string(kept["constitution.md"]), q) && !strings.Contains(strings.Join(later.Words, " "), q) && !strings.Contains(later.Context, q) {
					t.Errorf("%s: %q is in neither the kept notes nor %s", x.ID, q, later.ID)
				}
			}
		}
	}
	// Every later text the cards quote without a slice is quoted on one.
	used := map[string]bool{}
	for _, x := range racismAll() {
		for _, th := range x.Then {
			used[th.ID] = true
		}
	}
	for _, x := range RacismLater {
		if !used[x.ID] {
			t.Errorf("%s: no card quotes it", x.ID)
		}
	}
	// The pie of later texts is cut by what each governed.
	for _, x := range RacismChanges {
		if x.Governed == "" {
			t.Errorf("%s: what it governed", x.ID)
		}
	}
	// A card that says a text's words name no race or ancestry is right.
	for _, x := range racismAll() {
		if !strings.Contains(x.Context, "name no race or ancestry") {
			continue
		}
		for _, w := range x.Words {
			for _, word := range []string{"race", "racial", "ancestry", "descent", "Japanese", "color", "white", "Negro"} {
				if strings.Contains(w, word) {
					t.Errorf("%s: its words have %q", x.ID, word)
				}
			}
		}
	}
}

// TestManufacturedRacism: its pies hold every text they gather, each
// slice once, and none folds; their cards say they count only what they
// gather; and every text's card gives its words and its day as the record
// does, beside the later texts the record sets beside it.
func TestManufacturedRacism(t *testing.T) {
	n := racism()
	if n.ID != slug(n.Name) || len(n.Parts) != 4 {
		t.Fatalf("%s: %d pies", n.ID, len(n.Parts))
	}
	sum := func(ps []*Node) (v float64) {
		for _, p := range ps {
			v += p.Value
		}
		return v
	}
	lines, states, court, changes := n.Parts[0], n.Parts[1], n.Parts[2], n.Parts[3]
	for _, c := range []struct {
		pie   *Node
		texts []RacismText
	}{{lines, RacismLines}, {states, RacismStates}, {court, RacismCourt}, {changes, RacismChanges}} {
		if sum(c.pie.Parts) != float64(len(c.texts)) {
			t.Errorf("%s: %v slices' worth, %d texts", c.pie.ID, sum(c.pie.Parts), len(c.texts))
		}
		for _, a := range c.pie.Also {
			if sum(a.Parts) != float64(len(c.texts)) {
				t.Errorf("%s: %v of %d", a.ID, sum(a.Parts), len(c.texts))
			}
		}
		if !strings.Contains(c.pie.About, "this pie gathers") {
			t.Errorf("%s: its card doesn't say it counts what it gathers: %s", c.pie.ID, c.pie.About)
		}
	}
	walk(n, nil, func(x, _ *Node) {
		if len(x.Parts) == 1 || len(x.Parts) > 6 {
			t.Errorf("%s: %d slices, which its pie would fold or not draw", x.ID, len(x.Parts))
		}
		if x != n && (x.Value <= 0 || x.Name == "" || x.Figure == "") {
			t.Errorf("%s: value %v, name %q, figure %q", x.ID, x.Value, x.Name, x.Figure)
		}
	})
	if !strings.Contains(n.About, "the laws and orders this pie gathers") {
		t.Errorf("the card: %s", n.About)
	}
	// Every text has a card in its own words and on its day, and every
	// text the record sets later texts beside opens into a pie of its own
	// words and of them, each on its day and in the words that bear on it.
	var nodes []*Node
	walk(n, nil, func(x, _ *Node) { nodes = append(nodes, x) })
	card := func(x RacismText, parts bool) *Node {
		for _, c := range nodes {
			if (len(c.Parts) > 0) == parts && c.Figure == x.Done+" "+x.date()+", "+x.Cite && strings.HasPrefix(c.About, x.quote()) {
				return c
			}
		}
		return nil
	}
	for _, x := range append(append(append(append([]RacismText{}, RacismLines...), RacismStates...), RacismCourt...), RacismChanges...) {
		if card(x, false) == nil {
			t.Errorf("%s: no card in its words, %s %s", x.ID, x.Done, x.date())
		}
		if len(x.Then) == 0 {
			continue
		}
		pie := card(x, true)
		if pie == nil || len(pie.Parts) != 1+len(x.Then) {
			t.Errorf("%s: no pie of it and its %d later texts", x.ID, len(x.Then))
			continue
		}
		for i, th := range x.Then {
			later, _ := racismFind(th.ID)
			p := pie.Parts[i+1]
			if p.Name != later.Name || p.Figure != later.Done+" "+later.date()+", "+later.Cite || !strings.HasPrefix(p.About, "“"+later.Words[th.Word]+"”") {
				t.Errorf("%s: its slice %s: %q, %q", x.ID, p.ID, p.Figure, p.About)
			}
		}
	}
}

// racismRecord is each text's day, its citation and words it says, typed
// again from its print, a second copy for the first to be held to.
var racismRecord = map[string][3]string{
	"article-i-section-2":           {"1787-09-17", "Article I, section 2", "three fifths of all other Persons"},
	"article-i-section-9":           {"1787-09-17", "Article I, section 9", "Importation of such Persons"},
	"article-iv-section-2":          {"1787-09-17", "Article IV, section 2", "No Person held to Service or Labour"},
	"naturalization-1790":           {"1790-03-26", "1 Stat. 103", "being a free white person"},
	"indian-removal-1830":           {"1830-05-28", "4 Stat. 411", "for their removal west of the river Mississippi"},
	"fugitive-slave-1850":           {"1850-09-18", "9 Stat. 462", "the testimony of such alleged fugitive be admitted in evidence"},
	"chinese-exclusion-1882":        {"1882-05-06", "22 Stat. 58", "the coming of Chinese laborers to the United States be, and the same is hereby, suspended"},
	"immigration-1924":              {"1924-05-26", "43 Stat. 153", "the descendants of slave immigrants"},
	"residential-security-maps":     {"1935", "Home Owners' Loan Corporation", "d. Negro ____ %"},
	"executive-order-9066":          {"1942-02-19", "7 Fed. Reg. 1407", "from which any or all persons may be excluded"},
	"dred-scott-v-sandford":         {"1857-03-06", "60 U.S. (19 How.) 393", "is not a citizen of Missouri"},
	"plessy-v-ferguson":             {"1896-05-18", "163 U.S. 537", "equal but separate accommodations for the white, and colored races"},
	"korematsu-v-united-states":     {"1944-12-18", "323 U.S. 214", "We uphold the exclusion order"},
	"brown-v-board-of-education":    {"1954-05-17", "347 U.S. 483", "Separate educational facilities are inherently unequal."},
	"loving-v-virginia":             {"1967-06-12", "388 U.S. 1", "These convictions must be reversed."},
	"fugitive-slave-repeal-1864":    {"1864-06-28", "13 Stat. 200", "to repeal the Fugitive Slave Act of eighteen hundred and fifty"},
	"amendment-xiii":                {"1865-12-06", "Amendment XIII", "Neither slavery nor involuntary servitude"},
	"amendment-xiv":                 {"1868-07-09", "Amendment XIV", "All persons born or naturalized in the United States"},
	"naturalization-1870":           {"1870-07-14", "16 Stat. 256", "aliens of African nativity and to persons of African descent"},
	"immigration-nationality-1952":  {"1952-06-27", "66 Stat. 163", "shall not be denied or abridged because of race or sex"},
	"amendment-xv":                  {"1870-02-03", "Amendment XV", "on account of race, color, or previous condition of servitude"},
	"voting-rights-act":             {"1965-08-06", "79 Stat. 437", "on account of race or color"},
	"chinese-exclusion-repeal-1943": {"1943-12-17", "57 Stat. 600", "persons of the Chinese race are hereby repealed: May 6, 1882 (22 Stat. L. 58)"},
	"immigration-nationality-1965":  {"1965-10-03", "79 Stat. 911", "The immigration pool and the quotas of quota areas shall terminate June 30, 1968."},
	"civil-rights-act":              {"1964-07-02", "78 Stat. 241", "without discrimination or segregation on the ground of race, color, religion, or national origin"},
	"fair-housing-act":              {"1968-04-11", "82 Stat. 81", "a dwelling to any person because of race, color, religion, or national origin"},
	"proclamation-4417":             {"1976-02-19", "41 Fed. Reg. 7741", "all the authority conferred by Executive Order No. 9066 terminated"},
	"civil-liberties-act":           {"1988-08-10", "102 Stat. 903", "the Congress apologizes on behalf of the Nation."},
	"naturalization-1795":           {"1795-01-29", "1 Stat. 414", "be, and the same is hereby repealed."},
	"slave-trade-1807":              {"1807-03-02", "2 Stat. 426", "it shall not be lawful to import or bring into the United States"},
	"nationality-1940":              {"1940-10-14", "54 Stat. 1137", "shall extend only to white persons"},
	"housing-1953":                  {"1953-06-30", "67 Stat. 121", "shall cease to exist"},
	"trump-v-hawaii":                {"2018-06-26", "585 U.S. 667", "Korematsu was gravely wrong the day it was decided"},
	"kansas-72-1724":                {"1905-02-22", "Laws of 1905, chapter 414", "to organize and maintain separate schools for the education of white and colored children"},
	"delaware-article-x-section-2":  {"1897-06-04", "Article X, section 2", "separate schools for white and colored children shall be maintained."},
	"kansas-repeal-1957":            {"1957", "L. 1957, ch. 389", "Repealed, L. 1957, ch. 389, § 1; June 29."},
	"delaware-amendment-1995":       {"1995-07-01", "volume 70, chapter 277", "by deleting the phrase ‘, and separate schools for white and colored children shall be maintained’."},
}

// racismNamed is how the decision that names each state's law cites it,
// typed again from the United States Reports.
var racismNamed = map[string][2]string{
	"kansas-72-1724":               {"brown-v-board-of-education", "Kan. Gen. Stat. § 72–1724 (1949)"},
	"delaware-article-x-section-2": {"brown-v-board-of-education", "Del. Const., Art. X, § 2"},
}

// TestTheRacismRecord: every text is on the day, at the citation and in
// the words the second copy has.
func TestTheRacismRecord(t *testing.T) {
	all := racismAll()
	if len(all) != len(racismRecord) {
		t.Errorf("%d texts, %d in the record", len(all), len(racismRecord))
	}
	for _, x := range all {
		r, ok := racismRecord[x.ID]
		if !ok || x.When != r[0] || !strings.Contains(x.Cite, r[1]) || !strings.Contains(strings.Join(x.Words, " "), r[2]) {
			t.Errorf("%s: %s, %q, against the record's %q", x.ID, x.When, x.Cite, r)
		}
	}
}

// TestTheRacismStates: each state's law is a state's, named by a decision
// this pie gathers as the decision cites it, and set beside the decision
// and a later text of its own state; the states' card says what it
// gathers, what it leaves out, and that these are not every such law.
func TestTheRacismStates(t *testing.T) {
	court := map[string]bool{}
	for _, d := range RacismCourt {
		court[d.ID] = true
	}
	if len(RacismStates) != len(racismNamed) {
		t.Errorf("%d states' laws, %d named", len(RacismStates), len(racismNamed))
	}
	for _, x := range RacismStates {
		if strings.Contains(" The Constitution Amendments Congress The executive branch The Supreme Court ", " "+x.Maker+" ") || x.Maker == "" {
			t.Errorf("%s: made by %q", x.ID, x.Maker)
		}
		if r := racismNamed[x.ID]; !court[x.NamedIn] || x.NamedIn != r[0] || x.Named != r[1] {
			t.Errorf("%s: named in %q as %q, against %q", x.ID, x.NamedIn, x.Named, r)
		}
		if len(x.Then) < 2 || x.Then[0].ID != x.NamedIn {
			t.Errorf("%s: then %+v", x.ID, x.Then)
			continue
		}
		if own, ok := racismFind(x.Then[len(x.Then)-1].ID); !ok || own.Maker != x.Maker {
			t.Errorf("%s: its last later text is %+v", x.ID, own)
		}
	}
	states := racism().Parts[1]
	for _, w := range []string{"this pie gathers", "not gathered here", "These are not every such law", "Louisiana", "South Carolina", "Virginia", "§ 2631", "Loving v. Virginia"} {
		if !strings.Contains(states.About, w) {
			t.Errorf("the states' card doesn't say %q: %s", w, states.About)
		}
	}
}
