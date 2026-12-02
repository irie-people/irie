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

// TestEventsQuoteTheirTexts: every quotation on a card that names its
// texts is in one of them word for word, and the slice's four pies are
// each in its parent's unit, adding up wherever a pie counts what its
// parent counts.
func TestEventsQuoteTheirTexts(t *testing.T) {
	root := events()
	if len(root.Parts) != 4 {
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
