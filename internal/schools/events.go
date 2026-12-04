package schools

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf16"

	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/founding"
)

// Historical life-changing events (docs/proposals/american-pie.md), in
// five pies, each counted from its official record: the servicemembers
// who died in the nation's wars, by the Department of Veterans Affairs'
// fact sheet and the Defense Department's casualty report; the deaths in
// five pandemics since 1918, by CDC's estimates and the National Center
// for Health Statistics' count; the Great Depression's unemployment, by
// the Bureau of Labor Statistics' estimates for 1929–1939; the
// Constitution's 27 amendments, by when they were ratified, quoted from
// the charters' copy; and the rights and ideas the charters name, by when
// each first appears in them, read from the charters' own graph
// (internal/founding). The tests hold every figure to its source's
// printed totals, and every idea to the texts.

func init() {
	built["Historical life-changing events"] = events
	pieSources = append(pieSources, eventsSources...)
}

func events() *Node {
	n := &Node{ID: slug("Historical life-changing events"), Name: "Historical life-changing events", Unit: "subjects",
		Figure: "Wars, pandemics, the Depression, the amendments, the charters' ideas",
		Title:  "Historical life-changing events: wars, pandemics, the Depression, the amendments and the charters' ideas",
		About:  "Five kinds of event that changed Americans' lives, each counted from its record: the servicemembers who died in the nation's wars, from the Revolution to the operations since 2001; the deaths in five pandemics, from the influenza of 1918 to COVID-19; the Great Depression, by the share of the labor force out of work; the Constitution's 27 amendments, by when each was ratified; and the rights and ideas the charters name, by when each first appears in them.",
	}
	n.Parts = []*Node{eventsWarsPie(n.ID), eventsPandemicsPie(n.ID), eventsDepressionPie(n.ID), eventsAmendmentsPie(n.ID), eventsIdeasPie(n.ID)}
	for _, p := range n.Parts {
		p.Value = 1
	}
	return n
}

// ---- The wars ---------------------------------------------------------------

// eventsWar is one of the nation's wars on the VA's fact sheet, or one
// side of it, with the servicemembers who died in it by the sheet's
// kinds: battle deaths, other deaths in the theater of war, and other
// deaths in service outside it. A kind the sheet gives no figure for is 0.
type eventsWar struct {
	War, Side, Years              string
	Battle, InTheater, NonTheater int
	// Note is what the sheet's notes say of its figures.
	Note string
}

// Deaths are all its deaths, of every kind.
func (w eventsWar) Deaths() int { return w.Battle + w.InTheater + w.NonTheater }

// eventsWars are the wars of 1775–1991 on the VA's fact sheet, in its
// order; the Civil War is in two, the Union's and the Confederacy's, as
// the sheet gives them.
var eventsWars = []eventsWar{
	{"American Revolution", "", "1775–1783", 4435, 0, 0, ""},
	{"War of 1812", "", "1812–1815", 2260, 0, 0, ""},
	{"Indian Wars", "", "about 1817–1898", 1000, 0, 0, "The battle deaths are the VA's estimate."},
	{"Mexican War", "", "1846–1848", 1733, 11550, 0, ""},
	{"Civil War", "The Union", "1861–1865", 140414, 224097, 0,
		"The VA's page prints the Union's other deaths as 244,097; its own total of other deaths in the theater, 308,800, and its fact sheet of November 2023 give 224,097, which the pie uses."},
	{"Civil War", "The Confederacy", "1861–1865", 74524, 59297, 0,
		"The sheet's Confederate deaths are “based on incomplete returns”, and do not include “26,000 to 31,000 who died in Union prisons”."},
	{"Spanish-American War", "", "1898–1902", 385, 0, 2061, ""},
	{"World War I", "", "1917–1918", 53402, 0, 63114, ""},
	{"World War II", "", "1941–1945", 291557, 0, 113842, ""},
	{"Korean War", "", "1950–1953", 33739, 2835, 17672, ""},
	{"Vietnam War", "", "1964–1975", 47434, 10786, 32000, "The sheet's deaths cover 1 November 1955 to 15 May 1975."},
	{"Desert Shield and Desert Storm", "", "1990–1991", 148, 235, 1565, ""},
}

// The fact sheet's printed totals for America's wars, 1775–1991.
const (
	eventsBattleDeaths     = 651031
	eventsInTheaterDeaths  = 308800
	eventsNonTheaterDeaths = 230254
)

// eventsOperation is one of the operations on the Defense Department's
// casualty report, the report the VA's fact sheet points to for the
// Global War on Terror. Each row is as the report prints it: its deaths in
// all, then hostile, non-hostile and pending.
type eventsOperation struct {
	Name, Where string
	// Military are its rows of servicemembers (Enduring Freedom has two,
	// Afghanistan's and other places'), Civilians the Department's
	// civilians', and Totals the report's printed totals of both.
	Military          [][4]int
	Civilians, Totals [4]int
}

// eventsOperations are the five operations on the report of 30 January
// 2025, the largest first.
var eventsOperations = []eventsOperation{
	{"Operation Iraqi Freedom", "from 19 March 2003 to 31 August 2010, in Iraq and the countries and waters near it",
		[][4]int{{4419, 3482, 937, 0}}, [4]int{13, 9, 4, 0}, [4]int{4432, 3491, 941, 0}},
	{"Operation Enduring Freedom", "from 7 October 2001 to 31 December 2014, in Afghanistan and in fifteen other places the report lists",
		[][4]int{{2219, 1833, 385, 1}, {131, 12, 119, 0}}, [4]int{4, 2, 2, 0}, [4]int{2354, 1847, 506, 1}},
	{"Operation Inherent Resolve", "in Iraq, Syria and the countries and seas near them",
		[][4]int{{118, 23, 95, 0}}, [4]int{2, 0, 2, 0}, [4]int{120, 23, 97, 0}},
	{"Operation Freedom's Sentinel", "in Afghanistan after 31 December 2014",
		[][4]int{{109, 77, 32, 0}}, [4]int{2, 2, 0, 0}, [4]int{111, 79, 32, 0}},
	{"Operation New Dawn", "from 1 September 2010 to 31 December 2011, in Iraq and the countries and waters near it",
		[][4]int{{74, 38, 36, 0}}, [4]int{0, 0, 0, 0}, [4]int{74, 38, 36, 0}},
}

// military is an operation's servicemembers' deaths: in all, hostile,
// non-hostile and pending.
func (o eventsOperation) military() (m [4]int) {
	for _, r := range o.Military {
		for i := range m {
			m[i] += r[i]
		}
	}
	return m
}

// eventsDeaths says how many deaths: "1 death", "4,435 deaths".
func eventsDeaths(n int) string {
	if n == 1 {
		return "1 death"
	}
	return num(n) + " deaths"
}

// eventsWarsPie is the servicemembers who died in the nation's wars, by
// war: each war a pie of its deaths by kind, the Civil War of its two
// sides, and the Global War on Terror of its operations.
func eventsWarsPie(parent string) *Node {
	n := &Node{ID: parent + "/wars", Name: "Wars", Unit: "deaths",
		Title:  "The servicemembers who died in America's wars, by war",
		Source: "events-va-wars", Where: "each war's statistics and the war totals, 1775–1991",
		More: []string{"events-va-wars-2023", "events-dod-casualties"}}
	var sheet int
	byWar := map[string][]eventsWar{}
	var order []string
	for _, w := range eventsWars {
		if _, ok := byWar[w.War]; !ok {
			order = append(order, w.War)
		}
		byWar[w.War] = append(byWar[w.War], w)
		sheet += w.Deaths()
	}
	for _, name := range order {
		ws := byWar[name]
		if len(ws) == 1 {
			n.Parts = append(n.Parts, eventsWarNode(n.ID, ws[0]))
			continue
		}
		wn := &Node{ID: n.ID + "/" + slug(name), Name: name, Unit: "deaths",
			Title: "The " + name + "'s dead, by side", Source: "events-va-wars", Where: "the " + name + "'s statistics",
			More: []string{"events-va-wars-2023"}}
		var all int
		var sides []string
		for _, w := range ws {
			wn.Parts = append(wn.Parts, eventsWarNode(wn.ID, w))
			all += w.Deaths()
			sides = append(sides, strings.ToLower(w.Side[:1])+w.Side[1:]+"'s "+num(w.Deaths()))
		}
		wn.Value, wn.Figure = float64(all), eventsDeaths(all)
		wn.About = fmt.Sprintf("The %s (%s): %s servicemembers died, %s. The VA's war totals count both sides.",
			name, ws[0].Years, num(all), strings.Join(sides, " and "))
		n.Parts = append(n.Parts, wn)
	}
	gwot := eventsTerrorPie(n.ID)
	n.Parts = append(n.Parts, gwot)
	sortParts(n.Parts)
	all := sheet + int(gwot.Value)
	n.Figure = eventsDeaths(all) + " in service"
	n.About = fmt.Sprintf("The Department of Veterans Affairs' fact sheet America's Wars counts, from the Department of Defense's figures, the servicemembers who died in each of the nation's wars from the Revolution to Desert Storm: %s battle deaths, %s other deaths in the theater of war and %s other deaths in service outside it, %s in all. For the Global War on Terror it points to the Defense Department's casualty report, which counts %s servicemembers' deaths in five operations up to 30 January 2025.",
		num(eventsBattleDeaths), num(eventsInTheaterDeaths), num(eventsNonTheaterDeaths), num(sheet), num(int(gwot.Value)))
	n.Note = "For the Revolution, the War of 1812 and the Indian Wars the sheet gives battle deaths alone."
	n.Also = []*Node{eventsWarKinds(n.ID, sheet)}
	return n
}

// eventsWarNode is a war, or one side of one, as a pie of its deaths by
// kind where it has more than one.
func eventsWarNode(parent string, w eventsWar) *Node {
	name, id := w.War, parent+"/"+slug(w.War)
	if w.Side != "" {
		name, id = w.Side, parent+"/"+slug(w.Side)
	}
	n := &Node{ID: id, Name: name, Value: float64(w.Deaths()), Figure: eventsDeaths(w.Deaths()),
		Source: "events-va-wars", Where: "the " + w.War + "'s statistics", Note: w.Note}
	if w.Side == "The Union" {
		n.More = []string{"events-va-wars-2023"}
	}
	kinds := []struct {
		id, name string
		n        int
	}{
		{"battle", "Battle deaths", w.Battle},
		{"in-theater", "Other deaths in the theater", w.InTheater},
		{"non-theater", "Other deaths in service outside the theater", w.NonTheater},
	}
	var said []string
	for _, k := range kinds {
		if k.n == 0 {
			continue
		}
		said = append(said, num(k.n)+" "+strings.ToLower(k.name[:1])+k.name[1:])
		n.Parts = append(n.Parts, &Node{ID: id + "/" + k.id, Name: k.name, Value: float64(k.n), Figure: eventsDeaths(k.n),
			Source: n.Source, Where: n.Where, More: n.More})
	}
	who := w.War
	if w.Side != "" {
		who = w.Side + " in the " + w.War
	}
	n.About = fmt.Sprintf("%s (%s): %s.", who, w.Years, strings.Join(said, ", "))
	if len(n.Parts) < 2 {
		n.Parts = nil
		n.About = fmt.Sprintf("%s (%s): %s; the sheet gives no other deaths.", who, w.Years, said[0])
		return n
	}
	n.Unit, n.Title = "deaths", who+", by kind of death"
	return n
}

// eventsTerrorPie is the Global War on Terror's servicemembers' deaths
// by the report's operations, each a pie of hostile, non-hostile and
// pending.
func eventsTerrorPie(parent string) *Node {
	n := &Node{ID: parent + "/global-war-on-terror", Name: "Global War on Terror", Unit: "deaths",
		Title:  "The Global War on Terror's servicemembers' deaths, by operation",
		Source: "events-dod-casualties", Where: "its military rows, as of 10 a.m. EST, 30 January 2025",
		More: []string{"events-va-wars"}}
	var mil, civ [4]int
	for _, o := range eventsOperations {
		m := o.military()
		for i := range mil {
			mil[i] += m[i]
			civ[i] += o.Civilians[i]
		}
		on := &Node{ID: n.ID + "/" + slug(o.Name), Name: o.Name, Value: float64(m[0]), Figure: eventsDeaths(m[0]),
			About:  fmt.Sprintf("%s, %s: %s servicemembers died, %s.", o.Name, o.Where, num(m[0]), eventsKinds(m)),
			Source: "events-dod-casualties", Unit: "deaths", Title: o.Name + "'s servicemembers' deaths, hostile and not"}
		for _, k := range []struct {
			id, name string
			n        int
		}{{"hostile", "Hostile deaths", m[1]}, {"non-hostile", "Non-hostile deaths", m[2]}, {"pending", "Pending", m[3]}} {
			if k.n > 0 {
				on.Parts = append(on.Parts, &Node{ID: on.ID + "/" + k.id, Name: k.name, Value: float64(k.n), Figure: eventsDeaths(k.n), Source: "events-dod-casualties"})
			}
		}
		n.Parts = append(n.Parts, on)
	}
	sortParts(n.Parts)
	n.Value, n.Figure = float64(mil[0]), eventsDeaths(mil[0])
	n.About = fmt.Sprintf("The VA's fact sheet dates the Global War on Terror from October 2001 to September 2021 and, for its figures, points to the Defense Department's casualty report. The report counts %s servicemembers who died in five operations, up to its own date, 30 January 2025: %s. It counts %s of the Department's civilians besides, whom the pie leaves out.",
		num(mil[0]), eventsKinds(mil), num(civ[0]))
	return n
}

// eventsKinds says how a row of the report's deaths divide: "3,482
// hostile and 937 non-hostile", with any pending.
func eventsKinds(m [4]int) string {
	s := num(m[1]) + " hostile"
	if m[3] == 0 {
		return s + " and " + num(m[2]) + " non-hostile"
	}
	return s + ", " + num(m[2]) + " non-hostile and " + num(m[3]) + " pending"
}

// eventsWarKinds is the fact sheet's wars of 1775–1991 by kind of death,
// its own war totals.
func eventsWarKinds(parent string, sheet int) *Node {
	n := &Node{ID: parent + "/by-kind", Name: "By kind of death", Unit: "deaths", Value: float64(sheet),
		Figure: eventsDeaths(sheet) + ", 1775–1991",
		Title:  "The fact sheet's war totals, 1775–1991, by kind of death",
		About:  "The VA's totals for its wars from the Revolution to Desert Storm, the Union's and the Confederacy's dead among them, by kind of death.",
		Source: "events-va-wars", Where: "America's Wars Total (1775–1991)"}
	for _, k := range []struct {
		id, name string
		n        int
	}{
		{"battle", "Battle deaths", eventsBattleDeaths},
		{"in-theater", "Other deaths in the theater", eventsInTheaterDeaths},
		{"non-theater", "Other deaths in service outside the theater", eventsNonTheaterDeaths},
	} {
		n.Parts = append(n.Parts, &Node{ID: n.ID + "/" + k.id, Name: k.name, Value: float64(k.n), Figure: eventsDeaths(k.n),
			Source: "events-va-wars", Where: "America's Wars Total (1775–1991)"})
	}
	return n
}

// ---- The pandemics ----------------------------------------------------------

// eventsPandemic is one of the influenza pandemics since 1918, with the
// deaths in the United States CDC estimates for it, and CDC's own words.
type eventsPandemic struct {
	Name, Years   string
	Deaths        int
	Source, Quote string
	Note          string
}

// eventsPandemics are the four influenza pandemics since 1918.
var eventsPandemics = []eventsPandemic{
	{"1918 influenza", "1918–1919", 675000, "events-cdc-1918",
		"The number of deaths was estimated to be at least 50 million worldwide with about 675,000 occurring in the United States.", ""},
	{"1957 influenza", "1957–1958", 116000, "events-cdc-timeline",
		"There are about 1.1 million deaths globally, with about 116,000 in the U.S.", ""},
	{"1968 influenza", "1968", 100000, "events-cdc-timeline",
		"resulting in roughly 100,000 deaths in the U.S. and 1 million worldwide", ""},
	{"2009 influenza", "2009–2010", 12469, "events-cdc-2009",
		"From April 12, 2009 to April 10, 2010, CDC estimated there were 60.8 million cases (range: 43.3-89.3 million), 274,304 hospitalizations (range: 195,086-402,719), and 12,469 deaths (range: 8868-18,306) in the United States due to the (H1N1)pdm09 virus.",
		"12,469 is CDC's central estimate, within a range of 8,868 to 18,306."},
}

// eventsCovid are the deaths involving COVID-19 in the United States, by
// year, as NCHS counted them on 25 November 2026: 2026's to 21 November.
var eventsCovid = []struct {
	Year   string
	Deaths int
}{
	{"2020", 385676}, {"2021", 463267}, {"2022", 246297}, {"2023", 76055},
	{"2024", 47540}, {"2025", 20685}, {"2026", 8045},
}

// eventsCovidDeaths is NCHS's total of deaths involving COVID-19 in the
// United States from 1 January 2020 to 21 November 2026, its data as of
// 25 November 2026.
const eventsCovidDeaths = 1247565

// eventsPandemicsPie is the deaths in the United States in five
// pandemics: the four influenza pandemics since 1918, by CDC's
// estimates, and COVID-19, by NCHS's count, as a pie of its years.
func eventsPandemicsPie(parent string) *Node {
	n := &Node{ID: parent + "/pandemics", Name: "Pandemics", Unit: "deaths",
		Title:  "Deaths in the United States in five pandemics since 1918",
		Source: "events-nchs-covid", More: []string{"events-cdc-1918", "events-cdc-timeline", "events-cdc-2009", "events-cdc-1997"}}
	cv := &Node{ID: n.ID + "/covid-19", Name: "COVID-19", Value: eventsCovidDeaths, Figure: eventsDeaths(eventsCovidDeaths), Unit: "deaths",
		Title: "Deaths involving COVID-19 in the United States, by year",
		About: fmt.Sprintf("NCHS counts the deaths in the United States whose death certificates name COVID-19 (ICD-10 code U07.1), as the underlying cause or another: %s from 1 January 2020 to 21 November 2026, by its data of 25 November 2026. Its counts are provisional: they are “the total number of deaths received and coded as of the date of analysis, and do not represent all deaths that occurred in that period.”",
			num(eventsCovidDeaths)),
		Source: "events-nchs-covid", Where: "the rows for the United States, by year and in total"}
	for _, y := range eventsCovid {
		cv.Parts = append(cv.Parts, &Node{ID: cv.ID + "/" + y.Year, Name: y.Year, Value: float64(y.Deaths), Figure: eventsDeaths(y.Deaths),
			Source: "events-nchs-covid", Where: "the row for the United States, " + y.Year})
	}
	cv.Parts[len(cv.Parts)-1].Note = "2026's count runs to 21 November, and its latest weeks' certificates are still coming in."
	n.Parts = append(n.Parts, cv)
	all := eventsCovidDeaths
	for _, p := range eventsPandemics {
		all += p.Deaths
		n.Parts = append(n.Parts, &Node{ID: n.ID + "/" + slug(p.Name), Name: p.Name, Value: float64(p.Deaths), Figure: eventsDeaths(p.Deaths) + ", CDC's estimate",
			About:  fmt.Sprintf("The influenza pandemic of %s. CDC: “%s”", p.Years, p.Quote),
			Note:   p.Note,
			Source: p.Source})
	}
	sortParts(n.Parts)
	n.Value, n.Figure = float64(all), fmt.Sprintf("about %.1f million deaths", float64(all)/1e6)
	n.About = fmt.Sprintf("The deaths in the United States in the five pandemics since 1918: the four influenza pandemics, 1918's, 1957's, 1968's and 2009's, by CDC's estimates; and COVID-19's, %s by the National Center for Health Statistics' count of death certificates, as of 25 November 2026.", num(eventsCovidDeaths))
	n.Note = "The influenza deaths are CDC's estimates; COVID-19's are death certificates that name it, a count still provisional. The pages that give the influenza estimates are on CDC's archive, last reviewed in 2019; CDC's fact sheet of 1997 gave lower ones, “at least 500,000” for 1918, 70,000 for 1957–58 and 34,000 for 1968–69. The pie uses the later."
	return n
}

// ---- The Great Depression ---------------------------------------------------

// eventsYear is the civilian labor force in a year of the Great
// Depression, in thousands, by BLS's estimates: those employed in
// agriculture and outside it, and those unemployed; and the unemployment
// rate BLS gives for it, in percent.
type eventsYear struct {
	Year                                     int
	Civilian, Agriculture, Other, Unemployed int
	Rate                                     float64
}

// eventsDepression are BLS's estimates for 1929–1939, from Table 1 of its
// article of July 1948, with its database's rates.
var eventsDepression = []eventsYear{
	{1929, 49180, 10450, 37180, 1550, 3.2},
	{1930, 49820, 10340, 35140, 4340, 8.7},
	{1931, 50420, 10290, 32110, 8020, 15.9},
	{1932, 51000, 10170, 28770, 12060, 23.6},
	{1933, 51590, 10090, 28670, 12830, 24.9},
	{1934, 52230, 9900, 30990, 11340, 21.7},
	{1935, 52870, 10110, 32150, 10610, 20.1},
	{1936, 53440, 10000, 34410, 9030, 16.9},
	{1937, 54000, 9820, 36480, 7700, 14.3},
	{1938, 54610, 9690, 34530, 10390, 19.0},
	{1939, 55230, 9610, 36140, 9480, 17.2},
}

// eventsYearOf is the Depression's year y.
func eventsYearOf(y int) eventsYear {
	for _, e := range eventsDepression {
		if e.Year == y {
			return e
		}
	}
	return eventsYear{}
}

// eventsLabor is a year's civilian labor force, as a pie of the
// unemployed and the employed, in agriculture and outside it.
func eventsLabor(id string, e eventsYear) *Node {
	n := &Node{ID: id, Name: fmt.Sprintf("%d", e.Year), Unit: "people", Value: float64(e.Civilian * 1000),
		Figure: fmt.Sprintf("%.1f%% unemployed", e.Rate),
		Whole:  num(e.Civilian*1000) + " in the civilian labor force",
		Title:  fmt.Sprintf("The civilian labor force in %d, by BLS's estimates", e.Year),
		About: fmt.Sprintf("In %d, by BLS's estimates, %s people of 14 and over worked or sought work, outside the armed forces: %s were employed, %s in agriculture and %s outside it, and %s were unemployed, %.1f%%.",
			e.Year, num(e.Civilian*1000), num((e.Agriculture+e.Other)*1000), num(e.Agriculture*1000), num(e.Other*1000), num(e.Unemployed*1000), e.Rate),
		Source: "events-bls-1948", Where: "Table 1, page 51", More: []string{"events-bls-series"}}
	for _, k := range []struct {
		id, name string
		n        int
	}{
		{"unemployed", "Unemployed", e.Unemployed},
		{"employed-outside-agriculture", "Employed outside agriculture", e.Other},
		{"employed-in-agriculture", "Employed in agriculture", e.Agriculture},
	} {
		n.Parts = append(n.Parts, &Node{ID: id + "/" + k.id, Name: k.name, Value: float64(k.n * 1000), Figure: num(k.n*1000) + " people",
			Source: "events-bls-1948", Where: "Table 1, page 51"})
	}
	return n
}

// eventsDepressionPie is the civilian labor force of 1933, the year of the
// Great Depression when unemployment was highest, by BLS's estimates,
// with 1929's beside it.
func eventsDepressionPie(parent string) *Node {
	worst, first := eventsYearOf(1933), eventsYearOf(1929)
	n := eventsLabor(parent+"/great-depression", worst)
	n.Name = "The Great Depression"
	n.Figure = fmt.Sprintf("%.1f%% unemployed in %d", worst.Rate, worst.Year)
	n.Title = fmt.Sprintf("The civilian labor force in %d, when unemployment was highest, by BLS's estimates", worst.Year)
	n.About = fmt.Sprintf("The Bureau of Labor Statistics' estimates for 1929–1939, made in the 1940s “in order to fill a gap in the official statistics”: the household survey that gives the official unemployment rate began only in 1940. By them, %s people were unemployed in 1929, %.1f%% of the civilian labor force of 14 and over; %s in %d, %.1f%%, the most; and still %s in 1939, %.1f%%. Each year's rate is in the list below.",
		num(first.Unemployed*1000), first.Rate, num(worst.Unemployed*1000), worst.Year, worst.Rate,
		num(eventsYearOf(1939).Unemployed*1000), eventsYearOf(1939).Rate)
	n.Note = "BLS: “Note that the 1929–1939 data do not come from the monthly household survey that provides the official unemployment rate.” Its estimates subtract those employed from the labor force; the article warns that “even slight errors in the estimation of employment or labor force may produce relatively great errors in the estimates of unemployment.”"
	n.More = []string{"events-bls-series", "events-bls-years"}
	for _, e := range eventsDepression {
		n.List = append(n.List, fmt.Sprintf("%d: %.1f%% unemployed, %s people", e.Year, e.Rate, num(e.Unemployed*1000)))
	}
	n.Also = []*Node{eventsLabor(n.ID+"/1929", first)}
	n.Also[0].Name = "1929"
	return n
}

// ---- The amendments ---------------------------------------------------------

// eventsAmendment is one of the Constitution's amendments: its number,
// the day it was ratified, and what it does, quoting its words.
type eventsAmendment struct {
	Number, Ratified, What string
}

// eventsAmendments are the 27, in order, ratified on the days the
// National Archives gives, as the charters' copy of the Constitution
// does.
var eventsAmendments = []eventsAmendment{
	{"I", "1791-12-15", "religion, speech, the press, assembly and petition"},
	{"II", "1791-12-15", "“the right of the people to keep and bear Arms”"},
	{"III", "1791-12-15", "no soldier quartered in a house in peacetime without its owner's consent"},
	{"IV", "1791-12-15", "no “unreasonable searches and seizures”"},
	{"V", "1791-12-15", "grand juries, double jeopardy, no witness against oneself, “due process of law”"},
	{"VI", "1791-12-15", "“a speedy and public trial, by an impartial jury”, and counsel"},
	{"VII", "1791-12-15", "trial by jury in suits at common law"},
	{"VIII", "1791-12-15", "“Excessive bail shall not be required, nor excessive fines imposed, nor cruel and unusual punishments inflicted.”"},
	{"IX", "1791-12-15", "rights “retained by the people”"},
	{"X", "1791-12-15", "powers “reserved to the States respectively, or to the people”"},
	{"XI", "1795-02-07", "no federal suit against a state by citizens of another state or of a foreign one"},
	{"XII", "1804-06-15", "the electors' separate votes for President and Vice President"},
	{"XIII", "1865-12-06", "“Neither slavery nor involuntary servitude, except as a punishment for crime whereof the party shall have been duly convicted, shall exist within the United States”"},
	{"XIV", "1868-07-09", "citizenship for “All persons born or naturalized in the United States”, due process and “the equal protection of the laws”"},
	{"XV", "1870-02-03", "no denial of the vote “on account of race, color, or previous condition of servitude”"},
	{"XVI", "1913-02-03", "“taxes on incomes”"},
	{"XVII", "1913-04-08", "senators “elected by the people thereof”"},
	{"XVIII", "1919-01-16", "prohibition of “the manufacture, sale, or transportation of intoxicating liquors”, repealed by the 21st"},
	{"XIX", "1920-08-18", "no denial of the vote “on account of sex”"},
	{"XX", "1933-01-23", "the President's term to end “at noon on the 20th day of January”, Congress's “at noon on the 3d day of January”"},
	{"XXI", "1933-12-05", "“The eighteenth article of amendment to the Constitution of the United States is hereby repealed.”"},
	{"XXII", "1951-02-27", "“No person shall be elected to the office of the President more than twice”"},
	{"XXIII", "1961-03-29", "electors of President for the District of Columbia"},
	{"XXIV", "1964-01-23", "no denial of the vote in federal elections “by reason of failure to pay any poll tax or other tax”"},
	{"XXV", "1967-02-10", "the Vice President's succession, and a President's inability to serve"},
	{"XXVI", "1971-07-01", "the vote for citizens “eighteen years of age or older”"},
	{"XXVII", "1992-05-07", "no change in Congress's pay to take effect “until an election of Representatives shall have intervened”"},
}

// eventsEras group the amendments by when they were ratified: the first
// of each, by its number, with what the group is.
var eventsEras = []struct {
	First, Name, About string
}{
	{"I", "1791", "The Bill of Rights: ten of the twelve amendments the First Congress proposed on 25 September 1789, all ratified on 15 December 1791."},
	{"XI", "1795–1804", "Two amendments: on suits against a state in the federal courts, and on how the electors vote for President and Vice President."},
	{"XIII", "1865–1870", "The three amendments ratified after the Civil War: on slavery, on citizenship and the equal protection of the laws, and on the vote."},
	{"XVI", "1913–1933", "Six amendments in twenty years: the income tax, the direct election of senators, prohibition and its repeal, women's vote, and the terms' start in January."},
	{"XXII", "1951–1971", "Five amendments in twenty years: the President's two terms, the District of Columbia's electors, the poll tax, succession, and the vote at eighteen."},
	{"XXVII", "1992", "Proposed by the First Congress with the first ten on 25 September 1789, and ratified on 7 May 1992, 202 years and 7 months later."},
}

// eventsDay writes a date as the cards do: "15 December 1791".
func eventsDay(d string) string {
	t, err := time.Parse("2006-01-02", d)
	if err != nil {
		return d
	}
	return t.Format("2 January 2006")
}

// eventsAmendmentsPie is the Constitution's 27 amendments by when they
// were ratified, each era listing its amendments, their days and what
// they do.
func eventsAmendmentsPie(parent string) *Node {
	n := &Node{ID: parent + "/amendments", Name: "The amendments", Unit: "amendments",
		Figure: fmt.Sprintf("%d amendments, 1791–1992", len(eventsAmendments)),
		Title:  "The Constitution's 27 amendments, by when they were ratified",
		About:  "An amendment becomes part of the Constitution “when ratified by the Legislatures of three fourths of the several States, or by Conventions in three fourths thereof” (Article V). Twenty-seven have been ratified, from the Bill of Rights in 1791 to the 27th in 1992, each on the day the National Archives gives and the charters' copy of the Constitution records.",
		Source: "events-nara-amendments", More: []string{"events-nara-bill-of-rights"}, Texts: []string{"constitution"}}
	for i, era := range eventsEras {
		from, to := eventsAmendmentIndex(era.First), len(eventsAmendments)
		if i+1 < len(eventsEras) {
			to = eventsAmendmentIndex(eventsEras[i+1].First)
		}
		as := eventsAmendments[from:to]
		en := &Node{ID: n.ID + "/" + slug(era.Name), Name: era.Name, Value: float64(len(as)),
			Figure: fmt.Sprintf("%d %s", len(as), map[bool]string{true: "amendment", false: "amendments"}[len(as) == 1]),
			About:  era.About, Source: "events-nara-amendments", Texts: []string{"constitution"}}
		if era.First == "I" {
			en.Source, en.Texts = "events-nara-bill-of-rights", []string{"rights", "constitution"}
		}
		for _, a := range as {
			en.List = append(en.List, a.Number+", "+eventsDay(a.Ratified)+": "+a.What)
		}
		if len(as) > 1 {
			en.Name = era.Name + ": " + as[0].Number + "–" + as[len(as)-1].Number
		} else {
			en.Name = era.Name + ": " + as[0].Number
		}
		n.Parts = append(n.Parts, en)
	}
	return n
}

// eventsAmendmentIndex is where amendment number is in eventsAmendments.
func eventsAmendmentIndex(number string) int {
	for i, a := range eventsAmendments {
		if a.Number == number {
			return i
		}
	}
	return -1
}

// ---- The charters' ideas ----------------------------------------------------

// eventsIdea is where one of the rights and ideas the charters name
// (internal/founding, ideas.go) first appears in them: the first text, by
// its date, in whose own words the charters' graph finds the idea, each
// of the Constitution's amendments dated by the day it was ratified, and
// the words found there, as the text has them.
type eventsIdea struct {
	Idea  founding.Idea
	Doc   string // the text's id
	Title string // the text's title
	Lane  string // where the text was made, as the graph's lanes name it
	Date  string // the text's date, or its amendment's
	Part  string // the amendment, where the words are in one
	Words []string
}

// eventsIdeas are the charters' ideas, each where it first appears, in the
// order the charters list them, read once from the charters' graph: its
// texts are built into the program and never change while it runs.
var eventsIdeas = sync.OnceValues(eventsFindIdeas)

func eventsFindIdeas() ([]eventsIdea, error) {
	docs, err := founding.Load()
	if err != nil {
		return nil, err
	}
	g, err := founding.BuildGraph(docs)
	if err != nil {
		return nil, err
	}
	nodes := map[string]founding.GraphNode{}
	for _, n := range g.Nodes {
		nodes[n.ID] = n
	}
	// at is each text's place among the texts, which Load gives by date.
	at := map[string]int{}
	for i, d := range docs {
		at[d.ID] = i
	}
	lanes := map[string]string{}
	for _, l := range founding.Lanes {
		lanes[l.ID] = l.Name
	}
	first := map[string]eventsIdea{}
	for _, tie := range g.Ties {
		if tie.How != "names" {
			continue
		}
		from := nodes[tie.From]
		doc := from.ID
		if from.Kind == "part" {
			doc = from.Doc
		}
		i, ok := at[doc]
		if !ok {
			return nil, fmt.Errorf("the tie %s → %s names no text", tie.From, tie.To)
		}
		d := docs[i]
		e := eventsIdea{Doc: doc, Title: d.Title, Lane: lanes[nodes[doc].Lane], Date: d.When}
		if doc == "constitution" {
			for p := from; p.Kind == "part"; p = nodes[p.Up] {
				if a := eventsAmendmentIndex(strings.TrimPrefix(p.Name, "Amendment ")); p.Up == "constitution/amendments" && a >= 0 {
					e.Date, e.Part = eventsAmendments[a].Ratified, p.Name
				}
			}
		}
		if was, seen := first[tie.To]; seen && (was.Date < e.Date || was.Date == e.Date && at[was.Doc] <= i) {
			continue
		}
		for _, m := range tie.Marks {
			text := utf16.Encode([]rune(d.Blocks[m[0]].Text))
			w := string(utf16.Decode(text[m[1]:m[2]]))
			if !slices.ContainsFunc(e.Words, func(x string) bool { return strings.EqualFold(x, w) }) {
				e.Words = append(e.Words, w)
			}
		}
		first[tie.To] = e
	}
	var out []eventsIdea
	for _, idea := range founding.Ideas {
		e, ok := first[idea.ID]
		if !ok {
			return nil, fmt.Errorf("no text names %s", idea.ID)
		}
		e.Idea = idea
		out = append(out, e)
	}
	return out, nil
}

// eventsIdeasPie is the charters' rights and ideas by the century each
// first appears in them, and, another way to count them, by where the
// text it first appears in was made.
func eventsIdeasPie(parent string) *Node {
	ideas, err := eventsIdeas()
	if err != nil {
		panic(err)
	}
	ideas = slices.Clone(ideas)
	slices.SortStableFunc(ideas, func(a, b eventsIdea) int { return strings.Compare(a.Date, b.Date) })
	from, to := ideas[0].Date[:4], ideas[len(ideas)-1].Date[:4]
	n := &Node{ID: parent + "/the-charters-ideas", Name: "The charters' ideas", Unit: "ideas",
		Figure: fmt.Sprintf("%d rights and ideas, first named %s–%s", len(ideas), from, to),
		Title:  fmt.Sprintf("The %d rights and ideas the charters name, by the century each first appears in them", len(ideas)),
		About:  fmt.Sprintf("The charters are the %d texts of rights, from Magna Carta to the Convention on the Rights of Persons with Disabilities, kept word for word from the bodies that keep them, and their graph names %d rights and ideas in them, from freedom of speech to the right to alter or abolish a government, each where its words are in a text's own passages. Each idea is dated here by the first text, in the order of their dates, in which the graph finds it: a text by its date, and each of the Constitution's amendments by the day it was ratified. Each slice lists its ideas, with the text, its date and the words found.", len(founding.Documents), len(ideas)),
		Note:   "An idea is dated where its words first appear, which is not always where a right was first granted or guarded: the first passage on women is Magna Carta's “No one shall be arrested or imprisoned upon the appeal of a woman, for the death of any other than her husband.” The words for each idea are the graph's, chosen from the texts to find the passages that grant, guard or name it. The charters hold no text between Magna Carta's issue of 1297 and the Mayflower Compact of 1620.",
		Source: "events-charters"}
	n.Parts = eventsIdeasBy(n.ID, ideas, func(e eventsIdea) string { return fmt.Sprintf("The %s00s", e.Date[:2]) })
	where := &Node{ID: n.ID + "/where", Name: "Where the texts were made", Unit: "ideas", Value: float64(len(ideas)),
		Figure: fmt.Sprintf("%d rights and ideas", len(ideas)),
		Title:  fmt.Sprintf("The %d rights and ideas the charters name, by where the text each first appears in was made", len(ideas)),
		About:  "The places are the charters' graph's: each text is in the row of its timeline where it was made.",
		Source: "events-charters"}
	where.Parts = eventsIdeasBy(where.ID, ideas, func(e eventsIdea) string { return e.Lane })
	n.Also = []*Node{where}
	return n
}

// eventsIdeasBy groups ideas, in the order of their dates, each group a
// slice listing its ideas, in the order of the first idea of each.
func eventsIdeasBy(parent string, ideas []eventsIdea, group func(eventsIdea) string) []*Node {
	var out []*Node
	slice := map[string]*Node{}
	texts := map[string][]string{}
	count := map[string]int{}
	for _, e := range ideas {
		name := group(e)
		s, ok := slice[name]
		if !ok {
			s = &Node{ID: parent + "/" + slug(name), Name: name}
			slice[name] = s
			out = append(out, s)
		}
		s.Value++
		var quotes []string
		for _, w := range e.Words {
			quotes = append(quotes, "“"+w+"”")
		}
		at := e.Title + ", " + eventsDay(e.Date)
		if e.Part != "" {
			at = e.Title + ", " + e.Part + ", ratified " + eventsDay(e.Date)
		}
		s.List = append(s.List, e.Idea.Name+": "+eventsThe(at)+": "+strings.Join(quotes, ", "))
		if count[name+"|"+e.Title]++; count[name+"|"+e.Title] == 1 {
			texts[name] = append(texts[name], e.Title)
		}
	}
	for _, s := range out {
		s.Figure = fmt.Sprintf("%d %s", int(s.Value), map[bool]string{true: "idea", false: "ideas"}[s.Value == 1])
		var says []string
		for _, t := range texts[s.Name] {
			says = append(says, fmt.Sprintf("%s (%d)", eventsThe(t), count[s.Name+"|"+t]))
		}
		if k := len(says) - 1; k > 0 {
			says = append(says[:k-1], says[k-1]+" and "+says[k])
		}
		s.About = "First in " + strings.Join(says, ", ") + "."
	}
	return out
}

// eventsThe writes a title as a sentence has it, "The Mayflower Compact" as
// "the Mayflower Compact".
func eventsThe(s string) string {
	if t, ok := strings.CutPrefix(s, "The "); ok {
		return "the " + t
	}
	return s
}

// eventsSources are the sources of Historical life-changing events.
var eventsSources = []Source{
	{ID: "events-va-wars", Title: "America's Wars",
		By:  "U.S. Department of Veterans Affairs, its fact sheet on the web, from the Department of Defense's figures",
		URL: "https://department.va.gov/americas-wars/", Read: "2026-12-02"},
	{ID: "events-va-wars-2023", Title: "America's Wars (the fact sheet of November 2023)",
		By:  "U.S. Department of Veterans Affairs, Office of Public Affairs, as the Internet Archive kept it on 19 October 2023",
		URL: "https://web.archive.org/web/20231019071116/https://www.va.gov/opa/publications/factsheets/fs_americas_wars.pdf", Read: "2026-12-02"},
	{ID: "events-dod-casualties", Title: "Casualty Status, as of 10 a.m. EST Jan. 30, 2025",
		By:  "U.S. Department of Defense, the report the VA's fact sheet links for the Global War on Terror",
		URL: "https://www.defense.gov/casualty.pdf", Read: "2026-12-02"},
	{ID: "events-cdc-1918", Title: "1918 Pandemic (H1N1 virus)",
		By:  "Centers for Disease Control and Prevention, last reviewed 20 March 2019, on CDC's archive",
		URL: "https://archive.cdc.gov/www_cdc_gov/flu/pandemic-resources/1918-pandemic-h1n1.html", Read: "2026-12-02"},
	{ID: "events-cdc-timeline", Title: "Influenza Historic Timeline: 1930 and Beyond",
		By:  "Centers for Disease Control and Prevention, last reviewed 30 January 2019, on CDC's archive",
		URL: "https://archive.cdc.gov/www_cdc_gov/flu/pandemic-resources/pandemic-timeline-1930-and-beyond.htm", Read: "2026-12-02"},
	{ID: "events-cdc-2009", Title: "2009 H1N1 Pandemic (H1N1pdm09 virus)",
		By:  "Centers for Disease Control and Prevention, last reviewed 11 June 2019, on CDC's archive",
		URL: "https://archive.cdc.gov/www_cdc_gov/flu/pandemic-resources/2009-h1n1-pandemic.html", Read: "2026-12-02"},
	{ID: "events-cdc-1997", Title: "Emerging Infections: Influenza Pandemic Facts",
		By:  "CDC Media Relations, released 31 December 1997, on CDC's archive",
		URL: "https://archive.cdc.gov/www_cdc_gov/media/pressrel/panfacts.htm", Read: "2026-12-02"},
	{ID: "events-nchs-covid", Title: "Provisional COVID-19 Death Counts by Week Ending Date and State",
		By:  "National Center for Health Statistics, CDC, its data as of 25 November 2026",
		URL: "https://data.cdc.gov/National-Center-for-Health-Statistics/Provisional-COVID-19-Death-Counts-by-Week-Ending-D/r8kw-7aab", Read: "2026-12-02"},
	{ID: "events-bls-1948", Title: "Labor Force, Employment, and Unemployment, 1929–39: Estimating Methods",
		By:  "Bureau of Labor Statistics, Monthly Labor Review, July 1948",
		URL: "https://www.bls.gov/opub/mlr/1948/article/pdf/labor-force-employment-and-unemployment-1929-39-estimating-methods.pdf", Read: "2026-12-02"},
	{ID: "events-bls-series", Title: "Unemployment rate and level, civilian labor force 14 years and over, annual, 1929–1939 (series LFU21000100 and LFU22000100)",
		By:  "Bureau of Labor Statistics, its database",
		URL: "https://data.bls.gov/timeseries/LFU21000100&series_id=LFU22000100&from_year=1929&to_year=1939&periods_option=specific_periods&periods=Annual+Data", Read: "2026-12-02"},
	{ID: "events-bls-years", Title: "Where can I find the unemployment rate for previous years?",
		By:  "Bureau of Labor Statistics",
		URL: "https://www.bls.gov/cps/prev_yrs.htm", Read: "2026-12-02"},
	{ID: "events-nara-amendments", Title: "The Constitution: Amendments 11-27",
		By:  "National Archives",
		URL: "https://www.archives.gov/founding-docs/amendments-11-27", Read: "2026-12-02"},
	{ID: "events-nara-bill-of-rights", Title: "The Bill of Rights: A Transcription",
		By:  "National Archives",
		URL: "https://www.archives.gov/founding-docs/bill-of-rights-transcript", Read: "2026-12-02"},
	{ID: "events-charters", Title: "The charters: the texts of rights word for word, and their graph of the rights and ideas they name",
		By:  brand.Name + " People",
		URL: "https://irie-people.github.io/charters/", Read: "2026-12-02"},
}
