package schools

import (
	"fmt"
	"strings"

	"github.com/irie-people/irie/internal/brand"
)

// American culture (docs/proposals/american-pie.md): how people spend a
// day, what Americans spend on recreation, who goes to the arts, and the
// languages they speak at home, each from the federal survey or account
// that counts it. The figures are culturefigures.go's.

func init() {
	built["American culture"] = culture
	pieSources = append(pieSources, cultureSources...)
}

func culture() *Node {
	n := &Node{ID: "american-culture", Name: "American culture", Unit: "subjects",
		Figure: "A day's hours, recreation, the arts, languages",
		Title:  "American culture: a day, recreation, the arts and the languages at home",
		About:  "Culture as the federal statistics count it, in four pies: how people 15 and over spent an average day in 2025, by the American Time Use Survey; what Americans spent on recreation in 2025, by the national accounts; how many adults went to an arts event in the year to July 2022, by the Survey of Public Participation in the Arts; and the languages people 5 and over spoke at home in 2025, by the American Community Survey.",
	}
	n.Parts = []*Node{cultureDayPie(n.ID), cultureRecreationPie(n.ID), cultureArtsPie(n.ID), cultureLanguagesPie(n.ID)}
	for _, p := range n.Parts {
		p.Value = 1
	}
	return n
}

// cultureHours writes hours a day as the survey prints them.
func cultureHours(h float64) string { return fmt.Sprintf("%.2f hours a day", h) }

// cultureDayPie is an average day's 24 hours by what people did, in
// minutes, so the page can write each slice's amount whole.
func cultureDayPie(parent string) *Node {
	n := &Node{ID: parent + "/a-day", Name: "A day", Unit: "minutes",
		Figure: "24 hours, by what people did",
		Whole:  "24 hours: 1,440 minutes",
		Title:  "An average day in 2025, for people 15 and over: 24 hours by what they did",
		About:  "The American Time Use Survey asks each person it samples, once, by telephone, what they did on the day before, from 4 a.m. to 4 a.m., and averages their days over the whole year and everyone 15 and over, those who did an activity and those who did not. A primary activity is a person's main one: what they did at the same time is left out. Each slice is the hours the survey prints, in minutes.",
		Note: "The federal government's shutdown stopped the survey from 1 October to 12 November 2025, so it has no diaries for 30 September to 11 November; the Bureau of Labor Statistics weighted the rest of the quarter's diaries to stand for those days, and says \"It is not possible to quantify the effect of the shutdown on the ATUS estimates.\" " +
			"The activities' printed hours add to 23.99, the table's total 24.00, by their rounding.",
		Source: "culture-bls-atus-2025", Where: "Table 1, 2025 annual averages"}
	for _, a := range cultureDay2025 {
		n.Parts = append(n.Parts, cultureActivityNode(n.ID, a))
	}
	sortParts(n.Parts)
	return n
}

func cultureActivityNode(parent string, a cultureActivity) *Node {
	where := "Table 1"
	if parent != "american-culture/a-day" {
		where = "Table 11A"
		if strings.HasSuffix(parent, "/personal-care") {
			where = "Table 1"
		}
	}
	n := &Node{ID: parent + "/" + slug(a.Name), Name: a.Name, Value: a.Hours * 60,
		Figure: cultureHours(a.Hours),
		About:  a.About,
		Source: "culture-bls-atus-2025", Where: where}
	if len(a.Parts) > 0 {
		n.Unit, n.Title = "minutes", a.Name+": "+cultureHours(a.Hours)+", by activity"
		for _, p := range a.Parts {
			n.Parts = append(n.Parts, cultureActivityNode(n.ID, p))
		}
		sortParts(n.Parts)
	}
	return n
}

// cultureRecreationPie is recreation's share of Americans' spending in
// 2025, by the national accounts' functions.
func cultureRecreationPie(parent string) *Node {
	n := &Node{ID: parent + "/recreation", Name: "Recreation spending", Unit: "dollars",
		Figure: billions(cultureRecreationTotal*1e6) + " in 2025",
		Title:  "Americans' spending on recreation in 2025, " + billions(cultureRecreationTotal*1e6) + ", by what it bought",
		About: fmt.Sprintf("Recreation in the national accounts' personal consumption expenditures by function: %s of the %s Americans spent in 2025, %s. ", billions(cultureRecreationTotal*1e6), billions(cultureAllSpending*1e6), drugsShare(cultureRecreationTotal, cultureAllSpending)) +
			"The companies behind much of it, in streaming, pay TV, film studios, music, audiobooks and the platforms that pay creators, are on " + brand.Name + " People's Markets map, in its Media & creators markets.",
		Note:   "The lines are in millions of dollars, and each adds to the line above it give or take a million, by BEA's rounding.",
		Source: "culture-bea-pce-function", Where: "Table 2.5.5, line 73", More: []string{"culture-markets-media"}}
	for _, l := range cultureRecreation2025 {
		n.Parts = append(n.Parts, cultureRecreationNode(n.ID, l))
	}
	sortParts(n.Parts)
	return n
}

func cultureRecreationNode(parent string, l cultureRecreationLine) *Node {
	n := &Node{ID: parent + "/" + slug(l.Name), Name: l.Name, Value: l.Millions * 1e6,
		Figure: billions(l.Millions * 1e6),
		About:  l.About,
		Source: "culture-bea-pce-function", Where: fmt.Sprintf("Table 2.5.5, line %d", l.Line)}
	if len(l.Parts) > 0 {
		n.Unit, n.Title = "dollars", l.Name+" in 2025, "+billions(l.Millions*1e6)
		for _, p := range l.Parts {
			n.Parts = append(n.Parts, cultureRecreationNode(n.ID, p))
		}
		sortParts(n.Parts)
	}
	return n
}

// cultureArtsPie is the adults who went to at least one arts event in
// the year to July 2022, and those who did not.
func cultureArtsPie(parent string) *Node {
	a := cultureArts2022
	var ways, events, others []string
	for _, w := range cultureArtsWays {
		ways = append(ways, fmt.Sprintf("%s: %d%% of adults, %d million", w.Name, w.Percent, w.Millions))
	}
	for _, e := range cultureArtsEvents {
		line := fmt.Sprintf("%s: %.1f%%", e.Name, e.Percent)
		if e.Arts {
			events = append(events, line)
		} else {
			others = append(others, line)
		}
	}
	n := &Node{ID: parent + "/the-arts", Name: "The arts", Unit: "percent",
		Figure: fmt.Sprintf("%.1f%% of adults went to an arts event", a.Attended),
		Title:  "Adults who went to at least one arts event in person in the year to July 2022",
		About: fmt.Sprintf("The National Endowment for the Arts' survey, run with the Census Bureau every five years or so: %.1f%% of adults went in person to at least one arts event in the year to July 2022, against %.1f%% in 2017 and %.1f%% in 2012. More of them made art than went to it. The survey's year still had the COVID-19 pandemic in it. Its sample was 40,718 adults, and its questions on going to the arts were asked of 6,578.",
			a.Attended, a.Attended2017, a.Attended2012),
		List:   ways,
		Note:   "The ways adults took part in the arts that year, below, are each counted apart: one adult can be in several, so they add to more than all adults.",
		Source: "culture-nea-sppa-2022", Where: "Figures 1 to 3, and Methods"}
	n.Parts = []*Node{
		{ID: n.ID + "/went", Name: "Went to an arts event", Value: a.Attended,
			Figure: fmt.Sprintf("%.1f%% of adults", a.Attended),
			About:  "Adults who went to at least one of the arts events the survey names, by the share who went to each. Movies and film festivals, which the survey also asked about, are not among the arts events it counts: " + strings.Join(others, "; ") + ".",
			List:   events,
			Source: "culture-nea-sppa-2022", Where: "Figures 2 and 3"},
		{ID: n.ID + "/did-not", Name: "Did not go", Value: 100 - a.Attended,
			Figure: fmt.Sprintf("%.1f%% of adults", 100-a.Attended),
			About:  "The rest of adults: our subtraction from 100%.",
			Source: "culture-nea-sppa-2022", Where: "Figure 2"},
	}
	return n
}

// cultureLanguagesPie is the people 5 and over by the language they speak
// at home, in the Census Bureau's four groups and forty-two languages.
func cultureLanguagesPie(parent string) *Node {
	other := culturePeople5 - cultureOnlyEnglish
	n := &Node{ID: parent + "/languages", Name: "Languages at home", Unit: "people",
		Figure: num(other) + " speak another language than English",
		Whole:  num(culturePeople5) + " people 5 and over",
		Title:  "The languages people 5 and over spoke at home in 2025",
		About: fmt.Sprintf("The American Community Survey asks whether each person 5 and over speaks a language other than English at home, and which: the one spoken most often, for those who speak several. In 2025, %s spoke only English at home, %s, and %s spoke another language, %s. ",
			num(cultureOnlyEnglish), pct(cultureOnlyEnglish, culturePeople5), num(other), pct(other, culturePeople5)) +
			"The Census Bureau sorts the more than 1,300 languages it codes into four groups and forty-two languages and groups of them.",
		Note:   "The figures are estimates from a sample, each with a margin of error: at 90% confidence, ±275,286 for those who speak only English and ±177,787 for Spanish.",
		Source: "culture-acs-c16001", Where: "Table C16001, United States", More: []string{"culture-acs-b16001", "culture-acs-definitions"}}
	n.Parts = append(n.Parts, &Node{ID: n.ID + "/only-english", Name: "Only English", Value: float64(cultureOnlyEnglish),
		Figure: num(cultureOnlyEnglish) + " people",
		About:  "People who speak only English at home, or another language only at school or in a few expressions or slang.",
		Source: "culture-acs-c16001", Where: "Table C16001, line 2", More: []string{"culture-acs-definitions"}})
	for _, g := range cultureLanguageGroups {
		n.Parts = append(n.Parts, cultureLanguageGroupNode(n.ID, g))
	}
	sortParts(n.Parts)
	n.Also = []*Node{cultureEnglishAbility(n.ID)}
	return n
}

func cultureLanguageGroupNode(parent, group string) *Node {
	var ls []cultureLanguage
	people := 0
	for _, l := range cultureLanguages {
		if l.Group == group {
			ls = append(ls, l)
			people += l.People
		}
	}
	n := &Node{ID: parent + "/" + slug(group), Name: group, Value: float64(people), Unit: "people",
		Figure: num(people) + " people",
		Source: "culture-acs-b16001", Where: "Table B16001, United States", More: []string{"culture-acs-definitions"}}
	if group == "Spanish" {
		s := cultureC16001[0]
		n.Title = "Spanish speakers at home in 2025, by how well they speak English"
		n.About = "Spanish, which the Census Bureau counts with Ladino: the language other than English that the most people speak at home."
		n.Source, n.Where = "culture-acs-c16001", "Table C16001, lines 3 to 5"
		n.Parts = []*Node{
			{ID: n.ID + "/very-well", Name: "Speak English \"very well\"", Value: float64(s.Well),
				Figure: num(s.Well) + " people", Source: "culture-acs-c16001", Where: "Table C16001, line 4"},
			{ID: n.ID + "/less-than-very-well", Name: "Speak English less than \"very well\"", Value: float64(s.NotWel),
				Figure: num(s.NotWel) + " people", Source: "culture-acs-c16001", Where: "Table C16001, line 5"},
		}
		return n
	}
	n.Title = group + " spoken at home in 2025, by language"
	n.About = fmt.Sprintf("The Census Bureau's group of %d languages and groups of languages, by the people 5 and over who speak each at home.", len(ls))
	for _, l := range ls {
		ln := &Node{ID: n.ID + "/" + slug(l.Name), Name: l.Name, Value: float64(l.People),
			Figure: num(l.People) + " people",
			Source: "culture-acs-b16001", Where: "Table B16001, United States"}
		if l.Examples != "" {
			ln.About = "Among them, by the Census Bureau's examples: " + l.Examples + "."
			ln.More = []string{"culture-acs-definitions"}
		}
		n.Parts = append(n.Parts, ln)
	}
	sortParts(n.Parts)
	return n
}

// cultureEnglishAbility is the people who speak another language at home
// by how well they speak English, Table C16001's lines added up.
func cultureEnglishAbility(parent string) *Node {
	well, not := 0, 0
	for _, l := range cultureC16001 {
		well += l.Well
		not += l.NotWel
	}
	n := &Node{ID: parent + "/english-ability", Name: "How well they speak English", Unit: "people", Value: float64(well + not),
		Figure: num(well+not) + " who speak another language, by their English",
		Title:  "People who speak a language other than English at home, by how well they speak English, 2025",
		About:  fmt.Sprintf("Each person who speaks another language at home is asked how well they speak English: %s say \"very well\", %s. The Census Bureau counts the rest, who say \"well\", \"not well\" or \"not at all\", as speaking English less than \"very well\". Our sums of Table C16001's twelve lines of languages.", num(well), pct(well, well+not)),
		Source: "culture-acs-c16001", Where: "Table C16001, United States"}
	n.Parts = []*Node{
		{ID: n.ID + "/very-well", Name: "\"Very well\"", Value: float64(well), Figure: num(well) + " people", Source: "culture-acs-c16001", Where: "Table C16001"},
		{ID: n.ID + "/less-than-very-well", Name: "Less than \"very well\"", Value: float64(not), Figure: num(not) + " people", Source: "culture-acs-c16001", Where: "Table C16001"},
	}
	return n
}
