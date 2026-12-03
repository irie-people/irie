package schools

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

// weekTenths is x in tenths, whole, so that figures printed to a tenth compare
// exactly.
func weekTenths(x float64) int { return int(math.Round(x * 10)) }

// TestTheWeekAddsUp: each year's six slices, as printed, make its student
// school week, and the rows NCES worked them out from agree with them,
// give or take a tenth of an hour, for NCES's note to the table: "Detail
// may not sum to totals because of rounding." The four core subjects make
// the core subjects' row; with other subjects, all instruction; and with
// non-instructional activities, the week. The later tables' four subjects
// make their own totals the same way.
func TestTheWeekAddsUp(t *testing.T) {
	near := func(what string, got, want float64) {
		if d := weekTenths(got) - weekTenths(want); d < -1 || d > 1 {
			t.Errorf("%s: %.1f, the table %.1f", what, got, want)
		}
	}
	for _, y := range weekYears {
		var six, four float64
		for i, h := range y.Hours {
			if !(h > 0) {
				t.Errorf("%s, %s: %v hours", y.Year, weekSlices[i].Name, h)
			}
			six += h
			if i < 4 {
				four += h
			}
		}
		near(y.Year+": the six slices against the week", six, y.Week)
		near(y.Year+": the four core subjects against their row", four, y.Core)
		near(y.Year+": the four and other subjects against all instruction", four+y.Hours[4], y.Instruction)
		near(y.Year+": all instruction and non-instructional activities against the week", y.Instruction+y.Hours[5], y.Week)
	}
	for _, l := range weekLater {
		var four float64
		for _, h := range l.Subjects {
			four += h
		}
		near(l.Year+": the four subjects against their total", four, l.Four)
	}
}

// weekSheet is what NCES's spreadsheet of the table gives, unrounded, to
// six significant figures, for every figure the pie prints from it:
// https://nces.ed.gov/surveys/sass/xls/sass0708_041_t1n.xls, read
// 2026-12-02. Hours are the six slices, then core subjects, all
// instruction and the week; Percent the six slices' percentages of the
// week. Teachers and TeachersPercent are the self-contained classes' row
// of the spreadsheet of NCES's table by classroom organization,
// https://nces.ed.gov/surveys/sass/xls/sass0708_042_t1n.xls, read the same
// day, which gives 1987–88's and 2003–04's percentages already rounded.
var weekSheet = map[string]struct {
	Hours           [9]float64
	Percent         [6]float64
	Teachers        float64
	TeachersPercent float64
}{
	"2007–08": {[9]float64{11.6803, 5.59961, 2.34184, 2.32644, 9.21790, 1.75337, 21.9481, 31.1660, 32.9831},
		[6]float64{35.6046, 16.9434, 7.13628, 7.06946, 27.9302, 5.31596}, 687065.352, 62.8741},
	"1987–88": {[9]float64{11.0240, 4.85906, 2.77478, 2.55734, 6.66335, 3.67669, 21.2151, 27.8785, 31.5631},
		[6]float64{34.9857, 15.3506, 8.70862, 8.06960, 21.2367, 11.6487}, 543710, 67.8},
	"2003–04": {[9]float64{11.6117, 5.37208, 2.47387, 2.30732, 7.81053, 3.05825, 21.7649, 29.5754, 32.6351},
		[6]float64{35.4565, 16.4710, 7.60757, 7.11930, 23.9746, 9.37104}, 723046, 66.2},
}

// weekSheetErrors are 2007–08's six slices' standard errors as NCES's file
// of them gives them, to six significant figures:
// https://nces.ed.gov/surveys/sass/xls/sass0708_041_t1nse.xls, read
// 2026-12-02.
var weekSheetErrors = [6]float64{0.102044, 0.0515313, 0.0409832, 0.0465155, 0.182283, 0.130275}

// weekLaterPrinted are the later tables' four subjects, their total, all
// instruction and the week: 2011–12's as its spreadsheet gives them,
// https://nces.ed.gov/surveys/sass/xls/sass1112_20161012001_t1n.xlsx, and
// 2015–16's as its web table prints them, its spreadsheet's link leading
// to no file, both read 2026-12-02.
var weekLaterPrinted = map[string][7]float64{
	"2011–12": {11.4, 5.9, 2.4, 2.5, 22.2, 31.7, 33.3},
	"2015–16": {10.3, 5.8, 2.1, 2.2, 20.4, 28.6, 33.8},
}

// TestTheWeekIsNCESs: every figure the pie prints is NCES's, rounded as the
// table rounds it, and every slice of every year's pie carries its own.
func TestTheWeekIsNCESs(t *testing.T) {
	round := func(x float64, places int) float64 {
		p := math.Pow(10, float64(places))
		return math.Round(x*p) / p
	}
	same := func(what string, got, sheet float64, places int) {
		if math.Abs(got-round(sheet, places)) > 1e-9 {
			t.Errorf("%s: %v, the spreadsheet %v", what, got, sheet)
		}
	}
	if len(weekYears) != len(weekSheet) {
		t.Fatalf("%d years, the spreadsheet %d", len(weekYears), len(weekSheet))
	}
	for _, y := range weekYears {
		s, ok := weekSheet[y.Year]
		if !ok {
			t.Fatalf("%s isn't one of the spreadsheet's years", y.Year)
		}
		for i := range y.Hours {
			same(y.Year+" "+weekSlices[i].ID+" hours", y.Hours[i], s.Hours[i], 1)
			same(y.Year+" "+weekSlices[i].ID+" percent", y.Percent[i], s.Percent[i], 1)
		}
		same(y.Year+" core subjects", y.Core, s.Hours[6], 1)
		same(y.Year+" all instruction", y.Instruction, s.Hours[7], 1)
		same(y.Year+" the week", y.Week, s.Hours[8], 1)
		same(y.Year+" teachers of self-contained classes", float64(y.Teachers), s.Teachers, 0)
		same(y.Year+" their percentage", y.TeachersPercent, s.TeachersPercent, 1)
	}
	for i := range weekErrors {
		same("2007–08 "+weekSlices[i].ID+" standard error", weekErrors[i], weekSheetErrors[i], 2)
	}
	for _, l := range weekLater {
		p, ok := weekLaterPrinted[l.Year]
		if !ok {
			t.Fatalf("%s isn't one of the later tables' years", l.Year)
		}
		got := [7]float64{l.Subjects[0], l.Subjects[1], l.Subjects[2], l.Subjects[3], l.Four, l.Instruction, l.Week}
		if got != p {
			t.Errorf("%s: %v, the table %v", l.Year, got, p)
		}
	}

	root := week()
	pies := append([]*Node{root}, root.Also...)
	if len(pies) != len(weekYears) {
		t.Fatalf("%d pies, %d years", len(pies), len(weekYears))
	}
	for k, n := range pies {
		y := weekYears[k]
		if n.Unit != "hours" || len(n.Parts) != len(weekSlices) || !strings.Contains(n.Title, y.Year) {
			t.Errorf("%s: unit %q, %d slices, title %q", n.ID, n.Unit, len(n.Parts), n.Title)
			continue
		}
		if k > 0 && n.ID != "week/"+slug(y.Year) {
			t.Errorf("%s: want week/%s", n.ID, slug(y.Year))
		}
		for i, p := range n.Parts {
			pct := fmt.Sprintf("%.1f%% of the student school week", y.Percent[i])
			if p.ID != n.ID+"/"+weekSlices[i].ID || p.Name != weekSlices[i].Name || p.Value != y.Hours[i] ||
				p.Figure != fmt.Sprintf("%.1f hours a week", y.Hours[i]) || !strings.Contains(p.About, pct) {
				t.Errorf("%s: %q, %v, %q, %q", p.ID, p.Name, p.Value, p.Figure, p.About)
			}
		}
		if !strings.Contains(n.Note, fmt.Sprintf("the week of %.1f", y.Week)) {
			t.Errorf("%s: its note doesn't give the week: %q", n.ID, n.Note)
		}
		teachers := fmt.Sprintf("%s teachers", commas(int64(math.Round(weekSheet[y.Year].Teachers))))
		if !strings.Contains(n.About, teachers) || !strings.Contains(n.About, fmt.Sprintf("%.1f%%", y.TeachersPercent)) {
			t.Errorf("%s: its about doesn't count the teachers: %q", n.ID, n.About)
		}
	}
	if !strings.Contains(root.About, "from 0.04 hours for social studies or history to 0.18 for other subjects") {
		t.Errorf("the standard errors: %q", root.About)
	}
	for year, p := range weekLaterPrinted {
		words := fmt.Sprintf("English %.1f hours, mathematics %.1f, social studies %.1f and science %.1f, %.1f in all, of %.1f hours of instruction in a %.1f-hour week", p[0], p[1], p[2], p[3], p[4], p[5], p[6])
		if i, j := strings.Index(root.Note, "In "+year+", "), strings.Index(root.Note, words); i < 0 || j < i {
			t.Errorf("%s: the note doesn't give %q", year, words)
		}
	}
}

// TestTheWeekQuotesNCES: the pie quotes NCES's footnotes and notes word for
// word, as its tables print them, their quotation marks nested in ours,
// and each where it belongs: the footnotes to the two slices NCES worked
// out by subtraction on their cards, in every year's pie.
func TestTheWeekQuotesNCES(t *testing.T) {
	nested := strings.NewReplacer("‘", `"`, "’", `"`)
	printed := map[string]string{
		weekOtherNote:                     `Hours in "other subjects" was calculated by subtracting "core subjects" from "hours spent delivering instruction."`,
		weekRestNote:                      `"Hours spent on non-instructional activities" was calculated by subtracting "hours spent delivering instruction" from "hours in a student school week."`,
		weekWeekNote:                      `"Hours in a student school week" was not collected from teachers, but from schools. Because of school non-response, "hours in a student school week" was based on between 90 and 97 percent of the teachers, depending on the year.`,
		weekIncludes + " " + weekRounding: "Includes teachers who teach students in any of grades 1 through 4, regardless of whether they teach students in additional grades. Detail may not sum to totals because of rounding.",
		weekSelfContained:                 "instruct the same group of students all or most of the day in multiple subjects",
		weekAsked:                         "were asked to report the amount of instruction they provided in four subjects, which is not necessarily the amount of instruction that their students received. Students may have received additional instruction in these subjects outside the classroom.",
		weekRedesigned:                    "Redesigned from the Schools and Staffing Survey",
	}
	for ours, theirs := range printed {
		if nested.Replace(ours) != theirs {
			t.Errorf("%q\nisn't NCES's\n%q", ours, theirs)
		}
	}
	root := week()
	for _, n := range append([]*Node{root}, root.Also...) {
		for _, p := range n.Parts {
			switch {
			case strings.HasSuffix(p.ID, "/other-subjects") && !strings.Contains(p.About, "“"+weekOtherNote+"”"),
				strings.HasSuffix(p.ID, "/non-instructional") && !strings.Contains(p.About, "“"+weekRestNote+"”"):
				t.Errorf("%s doesn't quote its footnote: %q", p.ID, p.About)
			}
		}
		if !strings.Contains(n.Note, "“"+weekRounding+"”") {
			t.Errorf("%s: its note doesn't quote NCES on rounding: %q", n.ID, n.Note)
		}
	}
	for _, q := range []string{weekWeekNote, weekAsked, weekRedesigned} {
		if !strings.Contains(root.Note, "“"+q+"”") {
			t.Errorf("the note doesn't quote %q", q)
		}
	}
	for _, q := range []string{weekSelfContained, weekIncludes} {
		if !strings.Contains(root.About, "“"+q) {
			t.Errorf("the about doesn't quote %q", q)
		}
	}
}

// TestTheWeekIsALens: the school week is Common Schools' fifth pie, and so
// one of Education's in American Pie, and every source its cards name is
// one the page can name.
func TestTheWeekIsALens(t *testing.T) {
	ls := Lenses()
	if len(ls) != 5 || ls[4].ID != "week" || ls[4].Root.ID != "week" {
		t.Fatalf("lenses: %+v", ls)
	}
	walk(week(), nil, func(n, _ *Node) {
		for _, id := range append([]string{n.Source}, n.More...) {
			if _, ok := SourceByID(id); id != "" && !ok {
				t.Errorf("%s: no source %q", n.ID, id)
			}
		}
	})
	named := map[string]bool{}
	walk(week(), nil, func(n, _ *Node) {
		named[n.Source] = true
		for _, id := range n.More {
			named[id] = true
		}
	})
	for _, s := range weekSources {
		if !named[s.ID] {
			t.Errorf("source %s: no card names it", s.ID)
		}
	}
}
