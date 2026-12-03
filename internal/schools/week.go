package schools

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// The school week: the hours of a week in grades 1 to 4 of the public
// schools, by subject, as their teachers reported them to the Schools and
// Staffing Survey of the National Center for Education Statistics (NCES).
// Its pie is 2007–08's, from NCES's table of the survey's years 1987–88 to
// 2007–08 (sass0708_041, the 41st of its tables of 2007–08), which prints
// all six slices for 1987–88 and 2003–04 too; the later tables' four
// subjects are in its note. The research on the owner's question of
// 2026-11-25, on basic reading and math in the public schools, proposed
// it, and the owner said to build it. Every figure was read at its source
// on 2026-12-02 and is given as printed, to a tenth; the tests hold each
// one to NCES's spreadsheet of the same table, which gives it unrounded.

func init() {
	pieSources = append(pieSources, weekSources...)
}

// weekSlices are the pie's six slices, named as NCES's table names its
// rows: the four core subjects, the rest of the teachers' instruction, and
// the rest of the student school week.
var weekSlices = []struct{ ID, Name string }{
	{"english", "English, reading, or language arts"},
	{"mathematics", "Arithmetic or mathematics"},
	{"social-studies", "Social studies or history"},
	{"science", "Science"},
	{"other-subjects", "Other subjects"},
	{"non-instructional", "Non-instructional activities"},
}

// weekYear is one year's columns of the table as it prints them, to a
// tenth: the six slices' average hours a week and NCES's percentages of
// the student school week; the rows the last two slices are worked out
// from, the four core subjects together, all instruction and the student
// school week; and, from NCES's table of the same teachers by classroom
// organization, how many taught self-contained classes, and what
// percentage they were of all the regular full-time public school teachers
// of grades 1 through 4.
type weekYear struct {
	Year                    string
	Hours, Percent          [6]float64
	Core, Instruction, Week float64
	Teachers                int64
	TeachersPercent         float64
}

// weekYears are the three years the table prints all six slices for, the
// pie's own, 2007–08, first.
var weekYears = []weekYear{
	{"2007–08", [6]float64{11.7, 5.6, 2.3, 2.3, 9.2, 1.8}, [6]float64{35.6, 16.9, 7.1, 7.1, 27.9, 5.3}, 21.9, 31.2, 33.0, 687065, 62.9},
	{"1987–88", [6]float64{11.0, 4.9, 2.8, 2.6, 6.7, 3.7}, [6]float64{35.0, 15.4, 8.7, 8.1, 21.2, 11.6}, 21.2, 27.9, 31.6, 543710, 67.8},
	{"2003–04", [6]float64{11.6, 5.4, 2.5, 2.3, 7.8, 3.1}, [6]float64{35.5, 16.5, 7.6, 7.1, 24.0, 9.4}, 21.8, 29.6, 32.6, 723046, 66.2},
}

// weekErrors are the standard errors of 2007–08's six slices, in hours, to
// a hundredth, from NCES's file of them beside the table.
var weekErrors = [6]float64{0.10, 0.05, 0.04, 0.05, 0.18, 0.13}

// weekLater are the four subjects in NCES's later tables, as they print
// them, with their total, all instruction and the student school week: the
// Schools and Staffing Survey's last year, and the National Teacher and
// Principal Survey's, which was redesigned from it. They have no rows for
// the other two slices.
var weekLater = []struct {
	Year        string
	Subjects    [4]float64
	Four        float64
	Instruction float64
	Week        float64
}{
	{"2011–12", [4]float64{11.4, 5.9, 2.4, 2.5}, 22.2, 31.7, 33.3},
	{"2015–16", [4]float64{10.3, 5.8, 2.1, 2.2}, 20.4, 28.6, 33.8},
}

// NCES's words, as its table prints them: its note on rounding, and its
// footnotes to the two slices it worked out by subtraction and to the
// student school week, their quotation marks nested in ours.
const (
	weekRounding  = "Detail may not sum to totals because of rounding."
	weekIncludes  = "Includes teachers who teach students in any of grades 1 through 4, regardless of whether they teach students in additional grades."
	weekOtherNote = "Hours in ‘other subjects’ was calculated by subtracting ‘core subjects’ from ‘hours spent delivering instruction.’"
	weekRestNote  = "‘Hours spent on non-instructional activities’ was calculated by subtracting ‘hours spent delivering instruction’ from ‘hours in a student school week.’"
	weekWeekNote  = "‘Hours in a student school week’ was not collected from teachers, but from schools. Because of school non-response, ‘hours in a student school week’ was based on between 90 and 97 percent of the teachers, depending on the year."
)

// NCES's brief on the same figures to 2003–04 (NCES 2007-305): what a
// self-contained class is, and what the teachers were asked.
const (
	weekSelfContained = "instruct the same group of students all or most of the day in multiple subjects"
	weekAsked         = "were asked to report the amount of instruction they provided in four subjects, which is not necessarily the amount of instruction that their students received. Students may have received additional instruction in these subjects outside the classroom."
	weekRedesigned    = "Redesigned from the Schools and Staffing Survey"
)

// weekTenth writes x to a tenth, as the tables print it: "33.0".
func weekTenth(x float64) string { return strconv.FormatFloat(x, 'f', 1, 64) }

// weekSum is a year's six slices added up as printed, to a tenth.
func weekSum(y weekYear) float64 {
	var s float64
	for _, h := range y.Hours {
		s += h
	}
	return math.Round(s*10) / 10
}

// weekAddsUp says how a year's six slices, as printed, add up against its
// week, in NCES's words on rounding.
func weekAddsUp(y weekYear) string {
	sum := weekSum(y)
	how := "just"
	switch d := int(math.Round((sum - y.Week) * 10)); {
	case d == -1:
		how = "a tenth short of"
	case d == 1:
		how = "a tenth over"
	case d < 0:
		how = strconv.Itoa(-d) + " tenths short of"
	case d > 0:
		how = strconv.Itoa(d) + " tenths over"
	}
	return fmt.Sprintf("The six slices as printed add to %s hours, %s the week of %s; NCES: “%s”", weekTenth(sum), how, weekTenth(y.Week), weekRounding)
}

// weekPie is a year's pie of its six slices, as the table prints them.
func weekPie(id string, y weekYear) *Node {
	n := &Node{ID: id, Name: y.Year, Value: y.Week, Unit: "hours",
		Title:  "The school week in grades 1 to 4 of the public schools, by subject, " + y.Year,
		Figure: weekTenth(y.Week) + " hours a week, " + y.Year,
		Source: "sass-0708-t41", Where: "the " + y.Year + " columns",
	}
	for i, s := range weekSlices {
		about := fmt.Sprintf("NCES puts it at %s%% of the student school week.", weekTenth(y.Percent[i]))
		switch s.ID {
		case "other-subjects":
			about = "The rest of the teachers' hours of instruction, past the four core subjects. NCES: “" + weekOtherNote + "” " + about
		case "non-instructional":
			about = "The rest of the student school week, past the hours the teachers reported teaching. NCES: “" + weekRestNote + "” " + about
		}
		n.Parts = append(n.Parts, &Node{ID: id + "/" + s.ID, Name: s.Name, Value: y.Hours[i],
			Figure: weekTenth(y.Hours[i]) + " hours a week", About: about})
	}
	return n
}

// weekLaterYears are the later tables' four subjects, as a sentence.
func weekLaterYears() string {
	names := []string{"English", "mathematics", "social studies", "science"}
	var b strings.Builder
	for i, l := range weekLater {
		var subjects []string
		for k, h := range l.Subjects {
			s := names[k] + " " + weekTenth(h)
			if k == 0 {
				s += " hours"
			}
			subjects = append(subjects, s)
		}
		last := len(subjects) - 1
		list := strings.Join(subjects[:last], ", ") + " and " + subjects[last]
		switch i {
		case 0:
			fmt.Fprintf(&b, "NCES's later tables print the four subjects, all instruction and the week, with no rows for the other two slices. In %s, the Schools and Staffing Survey's last year: %s, %s in all, of %s hours of instruction in a %s-hour week. ", l.Year, list, weekTenth(l.Four), weekTenth(l.Instruction), weekTenth(l.Week))
		default:
			fmt.Fprintf(&b, "In %s, from the National Teacher and Principal Survey, “%s”: %s, %s in all, of %s hours of instruction in a %s-hour week. ", l.Year, weekRedesigned, list, weekTenth(l.Four), weekTenth(l.Instruction), weekTenth(l.Week))
		}
	}
	first, last := weekLater[0], weekLater[len(weekLater)-1]
	fmt.Fprintf(&b, "That is a different survey, and NCES's links to its table's spreadsheet and standard errors led to no file on 2 December 2026, so whether English truly fell from %s hours to %s can't be said.", weekTenth(first.Subjects[0]), weekTenth(last.Subjects[0]))
	return b.String()
}

// week is the school week of 2007–08 in grades 1 to 4, by subject, with
// 1987–88 and 2003–04 as other ways to count it.
func week() *Node {
	y := weekYears[0]
	n := weekPie("week", y)
	n.Name = "The school week"
	n.Figure = weekTenth(y.Week) + " hours a week in grades 1 to 4, " + y.Year
	least, most := 0, 0
	for i, e := range weekErrors {
		if e < weekErrors[least] {
			least = i
		}
		if e > weekErrors[most] {
			most = i
		}
	}
	lower := func(i int) string { return strings.ToLower(weekSlices[i].Name) }
	n.About = fmt.Sprintf("The hours of a school week in grades 1 to 4 of the public schools in %s, by subject, as teachers reported them to the Schools and Staffing Survey of the National Center for Education Statistics (NCES). "+
		"NCES counted regular full-time public school teachers of grades 1 through 4 in self-contained classes, teachers who, in its words, “%s”: by its estimate %s teachers, %s%% of all the regular full-time public school teachers of those grades. Its table “%s” "+
		"The figures are survey estimates: averages from a sample of those teachers, each with a standard error that NCES gives beside the table, from %s hours for %s to %s for %s. "+
		"English, reading or language arts took %s hours of a %s-hour week, more than a third of it; arithmetic or mathematics %s; social studies or history %s, and science %s.",
		y.Year, weekSelfContained, commas(y.Teachers), weekTenth(y.TeachersPercent), weekIncludes,
		strconv.FormatFloat(weekErrors[least], 'f', 2, 64), lower(least), strconv.FormatFloat(weekErrors[most], 'f', 2, 64), lower(most),
		weekTenth(y.Hours[0]), weekTenth(y.Week), weekTenth(y.Hours[1]), weekTenth(y.Hours[2]), weekTenth(y.Hours[3]))
	n.Note = weekAddsUp(y) + " The pie is sized by the six. NCES worked out the last two by subtraction, as their cards quote, and the week came from the schools: “" + weekWeekNote + "” " +
		"So its percentages of the week, in each slice's card, are for the teachers whose schools reported the week, as its later tables say, and differ a little from the pie's shares. " +
		"Of the four subjects, NCES's brief on these figures to 2003–04: the teachers “" + weekAsked + "” " + weekLaterYears()
	n.More = []string{"sass-0708-t41-se", "sass-0708-t42", "nces-2007-305", "sass-1112-hours", "ntps-1516-hours", "ntps-about"}
	for _, y := range weekYears[1:] {
		a := weekPie("week/"+slug(y.Year), y)
		a.About = fmt.Sprintf("The same table's %s columns, counted the same way: by NCES's estimate %s teachers of self-contained classes that year, %s%% of the regular full-time public school teachers of grades 1 through 4. "+
			"Only for 1987–88, 2003–04 and 2007–08 does the table give the teachers' hours of instruction in all subjects, and so all six slices; for 1990–91, 1993–94 and 1999–2000 it prints the four subjects alone, the rest marked “Not available; data were not collected.”",
			y.Year, commas(y.Teachers), weekTenth(y.TeachersPercent))
		a.Note = weekAddsUp(y)
		a.More = []string{"sass-0708-t42"}
		n.Also = append(n.Also, a)
	}
	return n
}

var weekSources = []Source{
	{ID: "sass-0708-t41", Title: "Number and percentage distribution of hours spent in a typical week in self-contained classrooms by regular full-time public school teachers of grades 1 through 4, by type of activity: Selected years 1987-88 through 2007-08",
		By: "National Center for Education Statistics, Schools and Staffing Survey", URL: "https://nces.ed.gov/surveys/sass/tables/sass0708_041_t1n.asp", Read: "2026-12-02"},
	{ID: "sass-0708-t41-se", Title: "Standard errors for: Number and percentage distribution of hours spent in a typical week in self-contained classrooms by regular full-time public school teachers of grades 1 through 4, by type of activity: Selected years 1987-88 through 2007-08 (a spreadsheet)",
		By: "National Center for Education Statistics, Schools and Staffing Survey", URL: "https://nces.ed.gov/surveys/sass/xls/sass0708_041_t1nse.xls", Read: "2026-12-02"},
	{ID: "sass-0708-t42", Title: "Number and percentage of regular full-time public school teachers of grades 1 through 4, by classroom organization: Selected years 1987-88 through 2007-08",
		By: "National Center for Education Statistics, Schools and Staffing Survey", URL: "https://nces.ed.gov/surveys/sass/tables/sass0708_042_t1n.asp", Read: "2026-12-02"},
	{ID: "nces-2007-305", Title: "Changes in Instructional Hours in Four Subjects by Public School Teachers of Grades 1 Through 4 (Stats in Brief, NCES 2007-305, May 2007)",
		By: "Beth A. Morton and Ben Dalton, National Center for Education Statistics", URL: "https://nces.ed.gov/pubs2007/2007305.pdf", Read: "2026-12-02"},
	{ID: "sass-1112-hours", Title: "Average number of hours and percentage of the student school week that regular full-time public school teachers of first- through fourth-grade, self-contained classrooms spent on each of four subjects, total instruction hours per week on four subjects, total time spent delivering all instruction per week, and average length of student school week: Selected years 1987–88 through 2011–12",
		By: "National Center for Education Statistics, Schools and Staffing Survey", URL: "https://nces.ed.gov/surveys/sass/tables/sass1112_20161012001_t1n.asp", Read: "2026-12-02"},
	{ID: "ntps-1516-hours", Title: "Average number of hours and percentage of the student school week that regular full-time public school teachers of first- through fourth-grade, self-contained classrooms spent on each of four subjects, total instruction hours per week on four subjects, total time spent delivering all instruction per week, and average length of student school week: Selected years 1987–88 through 2015–16",
		By: "National Center for Education Statistics, National Teacher and Principal Survey", URL: "https://nces.ed.gov/surveys/ntps/tables/ntps1516_20180125001_t1n.asp", Read: "2026-12-02"},
	{ID: "ntps-about", Title: "National Teacher and Principal Survey (NTPS)/Schools and Staffing Survey (SASS)",
		By: "National Center for Education Statistics", URL: "https://nces.ed.gov/surveys/ntps/index.asp", Read: "2026-12-02"},
}
