package schools

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/irie-people/irie/internal/founding"
)

// TestEventsWarsAddUp: the fact sheet's wars make its printed totals of
// battle deaths, other deaths in the theater and other deaths in service
// outside it; each of the casualty report's rows makes its own total, and
// each operation's servicemembers and civilians its printed totals; and
// the wars' pie holds every death in them.
func TestEventsWarsAddUp(t *testing.T) {
	var battle, in, out int
	for _, w := range eventsWars {
		battle += w.Battle
		in += w.InTheater
		out += w.NonTheater
		if w.Battle <= 0 {
			t.Errorf("%s %s: no battle deaths", w.War, w.Side)
		}
	}
	if battle != eventsBattleDeaths || in != eventsInTheaterDeaths || out != eventsNonTheaterDeaths {
		t.Errorf("the wars: %d battle, %d in the theater, %d outside; the sheet prints %d, %d and %d",
			battle, in, out, eventsBattleDeaths, eventsInTheaterDeaths, eventsNonTheaterDeaths)
	}
	var military int
	for _, o := range eventsOperations {
		rows := append(append([][4]int{}, o.Military...), o.Civilians, o.Totals)
		for _, r := range rows {
			if r[0] != r[1]+r[2]+r[3] {
				t.Errorf("%s: a row of %d is %d hostile, %d non-hostile and %d pending", o.Name, r[0], r[1], r[2], r[3])
			}
		}
		m := o.military()
		for i := range m {
			if m[i]+o.Civilians[i] != o.Totals[i] {
				t.Errorf("%s, column %d: %d servicemembers and %d civilians, but the report prints %d", o.Name, i, m[i], o.Civilians[i], o.Totals[i])
			}
		}
		military += m[0]
	}
	if military != 7070 {
		t.Errorf("the operations: %d servicemembers' deaths, want 7,070", military)
	}
	wars := eventsWarsPie("historical-life-changing-events")
	if want := float64(battle + in + out + military); eventsSum(wars.Parts) != want {
		t.Errorf("the wars' pie holds %v deaths, want %v", eventsSum(wars.Parts), want)
	}
	if len(wars.Also) != 1 || eventsSum(wars.Also[0].Parts) != float64(battle+in+out) {
		t.Errorf("the wars by kind: %+v", wars.Also)
	}
}

// TestEventsPandemicsAddUp: COVID-19's deaths by year make NCHS's total, and
// each influenza pandemic's deaths are in CDC's own words for it.
func TestEventsPandemicsAddUp(t *testing.T) {
	sum := 0
	for _, y := range eventsCovid {
		sum += y.Deaths
	}
	if sum != eventsCovidDeaths {
		t.Errorf("COVID-19's years make %d; NCHS's total is %d", sum, eventsCovidDeaths)
	}
	for _, p := range eventsPandemics {
		if !strings.Contains(p.Quote, num(p.Deaths)) {
			t.Errorf("%s: %d deaths, but CDC says %q", p.Name, p.Deaths, p.Quote)
		}
		if _, ok := SourceByID(p.Source); !ok {
			t.Errorf("%s: no source %q", p.Name, p.Source)
		}
	}
	pie := eventsPandemicsPie("historical-life-changing-events")
	if len(pie.Parts) != len(eventsPandemics)+1 || eventsSum(pie.Parts) != pie.Value {
		t.Errorf("the pandemics' pie: %d slices, %v of %v", len(pie.Parts), eventsSum(pie.Parts), pie.Value)
	}
}

// TestEventsDepressionAddsUp: each year's employed, in agriculture and out,
// and unemployed make BLS's civilian labor force, its unemployment rate is
// theirs to a tenth, the rate is highest in 1933, and the pie holds the
// labor force.
func TestEventsDepressionAddsUp(t *testing.T) {
	if len(eventsDepression) != 11 || eventsDepression[0].Year != 1929 {
		t.Fatalf("%d years from %d", len(eventsDepression), eventsDepression[0].Year)
	}
	top := eventsDepression[0]
	for i, e := range eventsDepression {
		if e.Year != 1929+i {
			t.Errorf("year %d at %d", e.Year, i)
		}
		if e.Agriculture+e.Other+e.Unemployed != e.Civilian {
			t.Errorf("%d: %d + %d + %d isn't %d", e.Year, e.Agriculture, e.Other, e.Unemployed, e.Civilian)
		}
		if r := math.Round(1000*float64(e.Unemployed)/float64(e.Civilian)) / 10; r != e.Rate {
			t.Errorf("%d: %d of %d is %.1f%%; BLS gives %.1f%%", e.Year, e.Unemployed, e.Civilian, r, e.Rate)
		}
		if e.Rate > top.Rate {
			top = e
		}
	}
	if top.Year != 1933 {
		t.Errorf("the highest rate is %d's", top.Year)
	}
	pie := eventsDepressionPie("historical-life-changing-events")
	if eventsSum(pie.Parts) != float64(top.Civilian*1000) || len(pie.List) != len(eventsDepression) {
		t.Errorf("the Depression's pie: %v people, %d years listed", eventsSum(pie.Parts), len(pie.List))
	}
}

// TestEventsAmendmentsAreTheConstitutions: the 27 amendments, in order, each
// ratified on the day the charters' copy of the Constitution gives; every
// era holds its amendments and is named by their years.
func TestEventsAmendmentsAreTheConstitutions(t *testing.T) {
	text := string(files(t, founding.Skill)["constitution.md"])
	head := regexp.MustCompile(`(?m)^### Amendment ([IVX]+)\n\n_(?:Passed by Congress|Originally proposed) .*?\. Ratified ([A-Z][a-z]+ \d{1,2}, \d{4})\.`)
	ratified := map[string]string{}
	for _, m := range head.FindAllStringSubmatch(text, -1) {
		d, err := time.Parse("January 2, 2006", m[2])
		if err != nil {
			t.Fatal(err)
		}
		ratified[m[1]] = d.Format("2006-01-02")
	}
	if !strings.Contains(text, "_The first ten, the Bill of Rights, were ratified on December 15, 1791.") {
		t.Error("the charters' copy no longer dates the Bill of Rights")
	}
	if len(eventsAmendments) != 27 {
		t.Fatalf("%d amendments", len(eventsAmendments))
	}
	for i, a := range eventsAmendments {
		if a.Number != eventsRoman(i+1) {
			t.Errorf("amendment %d is numbered %s", i+1, a.Number)
		}
		want := ratified[a.Number]
		if i < 10 {
			want = "1791-12-15"
		}
		if a.Ratified != want {
			t.Errorf("amendment %s: ratified %s, the Constitution's copy says %q", a.Number, a.Ratified, want)
		}
		if a.What == "" {
			t.Errorf("amendment %s says nothing", a.Number)
		}
	}
	pie := eventsAmendmentsPie("historical-life-changing-events")
	n := 0
	for _, era := range pie.Parts {
		n += int(era.Value)
		if len(era.List) != int(era.Value) {
			t.Errorf("%s: %d listed of %v", era.ID, len(era.List), era.Value)
		}
		first, last := era.List[0], era.List[len(era.List)-1]
		years := regexp.MustCompile(`\d{4}`)
		span := years.FindString(first)
		if y := years.FindString(last); y != span {
			span += "–" + y
		}
		if !strings.HasPrefix(era.Name, span+":") {
			t.Errorf("%s: named %q, its amendments ratified %s", era.ID, era.Name, span)
		}
	}
	if n != 27 {
		t.Errorf("the eras hold %d amendments", n)
	}
}

// TestEventsIdeasFirstAppear: each of the charters' ideas is dated by the
// earliest text whose words the graph finds it in, an amendment of the
// Constitution by the day it was ratified; the words are in that text
// word for word; and both of the pie's ways of counting hold every idea
// once, in the slice its date or its text's place says.
func TestEventsIdeasFirstAppear(t *testing.T) {
	ideas, err := eventsIdeas()
	if err != nil {
		t.Fatal(err)
	}
	if len(ideas) != len(founding.Ideas) || len(ideas) != 42 {
		t.Fatalf("%d ideas dated, of %d; the doc counts 42", len(ideas), len(founding.Ideas))
	}
	docs, err := founding.Load()
	if err != nil {
		t.Fatal(err)
	}
	g, err := founding.BuildGraph(docs)
	if err != nil {
		t.Fatal(err)
	}
	when, file, all := map[string]string{}, map[string]string{}, ""
	fs := files(t, founding.Skill)
	for _, d := range founding.Documents {
		when[d.ID], file[d.ID] = d.When, string(fs[d.File])
		all += file[d.ID] + "\n"
	}
	doc := map[string]string{}
	for _, n := range g.Nodes {
		doc[n.ID] = n.Doc
		if n.Kind == "text" {
			doc[n.ID] = n.ID
		}
	}
	// The day each tie's words are of, the amendments' found by their ids.
	day := func(from string) string {
		if rest, ok := strings.CutPrefix(from, "constitution/amendments/amendment-"); ok {
			number, _, _ := strings.Cut(rest, "/")
			return eventsAmendments[eventsAmendmentIndex(strings.ToUpper(number))].Ratified
		}
		return when[doc[from]]
	}
	first := map[string]eventsIdea{}
	for i, e := range ideas {
		first[e.Idea.ID] = e
		if e.Idea.ID != founding.Ideas[i].ID {
			t.Errorf("idea %d is %s, not %s", i, e.Idea.ID, founding.Ideas[i].ID)
		}
		if len(e.Words) == 0 {
			t.Errorf("%s: no words", e.Idea.ID)
		}
		for _, w := range e.Words {
			if !strings.Contains(file[e.Doc], w) {
				t.Errorf("%s: %q isn't in %s", e.Idea.ID, w, e.Doc)
			}
		}
		if want := when[e.Doc]; e.Part == "" && e.Date != want || e.Part != "" && e.Date != eventsAmendments[eventsAmendmentIndex(strings.TrimPrefix(e.Part, "Amendment "))].Ratified {
			t.Errorf("%s: dated %s, in %s %s", e.Idea.ID, e.Date, e.Doc, e.Part)
		}
	}
	named, met := 0, map[string]bool{}
	for _, tie := range g.Ties {
		if tie.How != "names" {
			continue
		}
		named++
		e := first[tie.To]
		if day(tie.From) < e.Date {
			t.Errorf("%s: %s names it on %s, before %s's %s", tie.To, tie.From, day(tie.From), e.Doc, e.Date)
		}
		if day(tie.From) == e.Date && doc[tie.From] == e.Doc {
			met[tie.To] = true
		}
	}
	if named < len(ideas) {
		t.Fatalf("%d ties name an idea", named)
	}
	for _, e := range ideas {
		if !met[e.Idea.ID] {
			t.Errorf("%s: no tie from %s names it on %s", e.Idea.ID, e.Doc, e.Date)
		}
	}
	// Anchors: the oldest text, and the one idea an amendment dates.
	if e := first["idea/due-process"]; e.Doc != "magna-carta" || e.Date != "1215-06-15" {
		t.Errorf("due process: %s, %s", e.Doc, e.Date)
	}
	if e := first["idea/discrimination"]; e.Doc != "constitution" || e.Part != "Amendment XV" || e.Date != "1870-02-03" {
		t.Errorf("against discrimination: %s, %s, %s", e.Doc, e.Part, e.Date)
	}
	pie := eventsIdeasPie("historical-life-changing-events")
	for _, quote := range quoted(pie.About + pie.Note) {
		if !strings.Contains(all, quote) {
			t.Errorf("%q isn't in the charters", quote)
		}
	}
	if e := first["idea/women"]; e.Doc != "magna-carta" || !strings.Contains(pie.Note, "Magna Carta") {
		t.Errorf("the note names Magna Carta's chapter on women; women first appear in %s", e.Doc)
	}
	for _, p := range []*Node{pie, pie.Also[0]} {
		listed := map[string]int{}
		for _, s := range p.Parts {
			if len(s.List) != int(s.Value) {
				t.Errorf("%s: %d listed of %v", s.ID, len(s.List), s.Value)
			}
			for _, l := range s.List {
				name, _, _ := strings.Cut(l, ": ")
				listed[name]++
				for _, e := range ideas {
					if e.Idea.Name != name {
						continue
					}
					if want := fmt.Sprintf("The %s00s", e.Date[:2]); p == pie && s.Name != want {
						t.Errorf("%s: in %s, dated %s", name, s.Name, e.Date)
					}
					if p != pie && s.Name != e.Lane {
						t.Errorf("%s: in %s, its text in %s", name, s.Name, e.Lane)
					}
				}
			}
		}
		for _, e := range ideas {
			if listed[e.Idea.Name] != 1 {
				t.Errorf("%s: %s lists %s %d times", p.ID, p.Name, e.Idea.Name, listed[e.Idea.Name])
			}
		}
	}
}

// TestEventsQuoteTheirTexts: every quotation on a card that names its
// texts is in one of them word for word, and the slice's five pies are
// each in its parent's unit, adding up wherever a pie counts what its
// parent counts.
func TestEventsQuoteTheirTexts(t *testing.T) {
	root := events()
	if len(root.Parts) != 5 {
		t.Fatalf("%d pies", len(root.Parts))
	}
	walk(root, nil, func(n, parent *Node) {
		if len(n.Texts) > 0 {
			var all string
			for _, id := range n.Texts {
				d, ok := ByID(id)
				if !ok {
					t.Fatalf("%s: no text %s", n.ID, id)
				}
				all += string(files(t, d.skill())[d.File]) + "\n"
			}
			for _, s := range append([]string{n.About, n.Note}, n.List...) {
				for _, q := range quoted(s) {
					if !strings.Contains(all, strings.TrimSuffix(q, ".")) {
						t.Errorf("%s: %q isn't in %v", n.ID, q, n.Texts)
					}
				}
			}
		}
		if parent != nil && parent.Unit == n.Unit && len(n.Parts) > 0 {
			if s := eventsSum(n.Parts); s != n.Value {
				t.Errorf("%s: its slices hold %v, its slice %v", n.ID, s, n.Value)
			}
		}
	})
}

// eventsSum is the slices' values together.
func eventsSum(ps []*Node) (v float64) {
	for _, p := range ps {
		v += p.Value
	}
	return v
}

// eventsRoman writes 1 to 39 as Roman numerals.
func eventsRoman(n int) string {
	tens := []string{"", "X", "XX", "XXX"}
	ones := []string{"", "I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX"}
	if n < 1 || n > 39 {
		return fmt.Sprint(n)
	}
	return tens[n/10] + ones[n%10]
}
