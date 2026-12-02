package schools

import (
	"math"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestMoralsLawsCountTheStates: every list is the states of its year, each
// once, and counts as its source prints: Loving's 16 that banned such
// marriages and 14 that had repealed their bans; the 19th Amendment's 36
// ratifications by 18 August 1920, 8 rejections and 4 states yet to act,
// all 12 ratifying later; the 18th's 46 ratifications, 38 of them by the
// day it was completed, 5 on that day, and 2 rejections; the 21st's 38,
// 36 by the day it was completed, 2 refusals and 8 with no act; CRS's 15
// states with full suffrage; Appendix B's 11 and 5; Dobbs's 37 states of
// 1868, 28 of them by 1868 and all but one of the other 9 by 1910, and its
// 13 later states, from Hawaii in 1850 to New Mexico in 1919; Roe's 30
// states like Texas, the three of them its note 36 names, 14 on the ALI's
// model, 4 that had repealed their penalties, and Alabama; and BJS's 21
// states without the death penalty and 29 with it.
func TestMoralsLawsCountTheStates(t *testing.T) {
	once := func(what string, year int, lists ...[]string) {
		seen := map[string]int{}
		for _, l := range lists {
			for _, s := range l {
				seen[s]++
			}
		}
		for _, s := range moralsStates(year) {
			if seen[s] != 1 {
				t.Errorf("%s: %s %d times", what, s, seen[s])
			}
			delete(seen, s)
		}
		for s := range seen {
			t.Errorf("%s: %s isn't one of the %d states of %d", what, s, len(moralsStates(year)), year)
		}
	}
	if n := len(moralsStates(1920)); n != 48 || len(moralsStates(1967)) != 50 {
		t.Fatalf("%d states in 1920, %d in 1967", n, len(moralsStates(1967)))
	}
	if len(moralsLovingBans) != 16 || len(moralsLovingRepeals) != 14 || moralsLovingBans[0] != "Virginia" {
		t.Errorf("Loving: %d banning, %d repealing", len(moralsLovingBans), len(moralsLovingRepeals))
	}
	once("Loving", 1967, moralsLovingBans, moralsLovingRepeals, moralsOthers(1967, moralsLovingBans, moralsLovingRepeals))

	dated := func(what, after string, acts []moralsAct) {
		for _, a := range acts {
			if _, err := time.Parse("2006-01-02", a.Date); err != nil || a.Date < after {
				t.Errorf("%s: %s on %q, before Congress passed it on %s", what, a.State, a.Date, after)
			}
		}
	}
	by, later := moralsSplit(moralsNineteenth, "1920-08-18")
	if len(by) != 36 || len(later) != 12 || len(moralsNineteenthRejected) != 8 || by[len(by)-1].State != "Tennessee" {
		t.Errorf("the 19th: %d by 18 August 1920, %d later, %d rejected", len(by), len(later), len(moralsNineteenthRejected))
	}
	for _, r := range moralsNineteenthRejected {
		if !slices.Contains(moralsNames(later), r.State) || r.Date > "1920-08-18" {
			t.Errorf("the 19th: %s rejected it on %s and never ratified it", r.State, r.Date)
		}
	}
	dated("the 19th", "1919-06-04", append(moralsNineteenth, moralsNineteenthRejected...))
	once("the 19th", 1920, moralsNames(moralsNineteenth))

	by, later = moralsSplit(moralsEighteenth, "1919-01-16")
	if len(moralsEighteenth) != 46 || len(by) != 38 || len(later) != 8 || moralsOn(by, "1919-01-16") != 5 {
		t.Errorf("the 18th: %d ratified, %d by 16 January 1919, %d on it, %d later", len(moralsEighteenth), len(by), moralsOn(by, "1919-01-16"), len(later))
	}
	dated("the 18th", "1917-12-18", moralsEighteenth)
	once("the 18th", 1919, moralsNames(moralsEighteenth), moralsEighteenthRejected)

	by, later = moralsSplit(moralsTwentyFirst, "1933-12-05")
	refused := []string{"South Carolina", "North Carolina"}
	none := moralsOthers(1933, moralsNames(moralsTwentyFirst), refused)
	if len(moralsTwentyFirst) != 38 || len(by) != 36 || len(later) != 2 || len(none) != 8 || len(moralsTwentyFirstRefused) != len(refused) {
		t.Errorf("the 21st: %d ratified, %d by 5 December 1933, %d later, %d with no act", len(moralsTwentyFirst), len(by), len(later), len(none))
	}
	dated("the 21st", "1933-02-20", moralsTwentyFirst)
	once("the 21st", 1933, moralsNames(moralsTwentyFirst), refused, none)

	var full []string
	eras := 0
	for _, s := range moralsFullSuffrage {
		full = append(full, s.State)
		for _, e := range moralsSuffrageEras {
			if s.Year >= e.From && s.Year <= e.To {
				eras++
			}
		}
	}
	if len(full) != 15 || eras != 15 {
		t.Errorf("full suffrage: %d states, %d in the eras", len(full), eras)
	}
	once("suffrage", 1919, full, moralsOthers(1919, full))

	var courts []string
	for _, c := range moralsObergefellCourts {
		courts = append(courts, c[:strings.Index(c, ":")])
	}
	if len(moralsObergefellLaws) != 11 || len(courts) != 5 {
		t.Errorf("Appendix B: %d laws, %d decisions", len(moralsObergefellLaws), len(courts))
	}
	once("Appendix B", 2015, moralsObergefellLaws, courts, moralsOthers(2015, moralsObergefellLaws, courts))

	enacted := func(what string, es []moralsEnacted) (names []string) {
		for i, e := range es {
			names = append(names, e.State)
			if i > 0 && e.Year < es[i-1].Year {
				t.Errorf("%s: %s's %d after %s's %d", what, e.State, e.Year, es[i-1].State, es[i-1].Year)
			}
		}
		return names
	}
	byYear, after := moralsEnactedBy(moralsDobbsA, 1868)
	by1910, _ := moralsEnactedBy(after, 1910)
	b := moralsDobbsB
	if len(moralsDobbsA) != 37 || len(byYear) != 28 || len(after) != 9 || len(by1910) != 8 || len(b) != 13 ||
		b[0] != (moralsEnacted{"Hawaii", 1850}) || b[len(b)-1] != (moralsEnacted{"New Mexico", 1919}) {
		t.Errorf("Dobbs: %d states of 1868, %d by 1868, %d after, %d of them by 1910; %d later states", len(moralsDobbsA), len(byYear), len(after), len(by1910), len(b))
	}
	once("Dobbs", 2022, enacted("Appendix A", moralsDobbsA), enacted("Appendix B", moralsDobbsB))
	// The Senate: "Nebraska became the 37th state in the Union on March 1,
	// 1867", and "Colorado became the 38th state in the Union on August 1,
	// 1876". So the 37 of Appendix A are the states of 1868 if each of
	// Appendix B's 13 became a state after 1868, as its notes say.
	for _, e := range moralsDobbsB {
		if y := moralsDobbsAdmitted[e.State]; y <= 1868 {
			t.Errorf("Dobbs: %s, a state from %d, isn't one of the last 13", e.State, y)
		}
	}
	if len(moralsDobbsAdmitted) != len(moralsDobbsB) {
		t.Errorf("Dobbs: %d states' admissions for Appendix B's %d", len(moralsDobbsAdmitted), len(moralsDobbsB))
	}
	if p := moralsDobbsPie("x"); len(p.Parts) != 3 || p.Parts[0].Value != 28 || p.Parts[1].Value != 9 || p.Parts[2].Value != 13 {
		t.Errorf("Dobbs's pie: %+v", p.Parts)
	}

	if len(moralsRoeLike) != 30 || len(moralsRoeALI) != 14 || len(moralsRoeRepealed) != 4 || len(moralsRoeHealth) != 1 {
		t.Errorf("Roe: %d like Texas's, %d ALI, %d repealed, %d for health", len(moralsRoeLike), len(moralsRoeALI), len(moralsRoeRepealed), len(moralsRoeHealth))
	}
	for _, s := range moralsRoeThree {
		if !slices.Contains(moralsRoeLike, s) {
			t.Errorf("Roe: %s is in note 36, not note 2", s)
		}
	}
	once("Roe", 1973, moralsRoeLike, []string{"Texas"}, moralsRoeALI, moralsRoeRepealed, moralsRoeHealth)

	if len(moralsNoDeathPenalty) != 21 || len(moralsOthers(2023, moralsNoDeathPenalty)) != 29 {
		t.Errorf("BJS: %d states without, %d with", len(moralsNoDeathPenalty), len(moralsOthers(2023, moralsNoDeathPenalty)))
	}
	once("BJS", 2023, moralsNoDeathPenalty, moralsOthers(2023, moralsNoDeathPenalty))
}

// TestMoralsVotesAddUp: each chamber's members by party make its printed
// yeas, nays and the rest.
func TestMoralsVotesAddUp(t *testing.T) {
	sum := func(counts []moralsVoteCount, word string) (n int) {
		for _, c := range counts {
			if strings.HasSuffix(c.Name, word) {
				n += c.N
			}
		}
		return n
	}
	all := func(counts []moralsVoteCount) (n int) {
		for _, c := range counts {
			n += c.N
		}
		return n
	}
	if sum(moralsSenateVote, " for") != moralsSenateYeas || sum(moralsSenateVote, " against") != moralsSenateNays ||
		all(moralsSenateVote) != moralsSenateYeas+moralsSenateNays+moralsSenateNotVoting || all(moralsSenateVote) != 100 {
		t.Errorf("the Senate: %+v", moralsSenateVote)
	}
	if sum(moralsHouseVote, " for") != moralsHouseYeas || sum(moralsHouseVote, " against") != moralsHouseNays ||
		all(moralsHouseVote) != moralsHouseYeas+moralsHouseNays+moralsHousePresent+moralsHouseNV {
		t.Errorf("the House: %+v", moralsHouseVote)
	}
}

// TestMoralsQuoteTheirTexts: every quotation on a card that names its
// texts is in one of them word for word, and wherever a pie counts what
// its parent counts, its slices make its size.
func TestMoralsQuoteTheirTexts(t *testing.T) {
	root := morals()
	if len(root.Parts) != 6 {
		t.Fatalf("%d subjects", len(root.Parts))
	}
	texts := 0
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
					texts++
					if !strings.Contains(all, strings.TrimSuffix(q, ".")) {
						t.Errorf("%s: %q isn't in %v", n.ID, q, n.Texts)
					}
				}
			}
		}
		if parent != nil && parent.Unit == n.Unit && n.Unit != "subjects" && len(n.Parts) > 0 {
			var s float64
			for _, p := range n.Parts {
				s += p.Value
			}
			if math.Abs(s-n.Value) > 0.1+1e-9 {
				t.Errorf("%s: its slices hold %v, its size %v", n.ID, s, n.Value)
			}
		}
	})
	if texts < 3 {
		t.Errorf("%d quotations checked against the Constitution", texts)
	}
}

// TestMoralsPollsAddUp: every year's shares of a General Social Survey
// question make 100% to within a tenth of rounding; the first and last
// years' counts make the number who answered, each weighted share within
// three points of its unweighted one, so a share given to the wrong answer
// shows; and the 2024 counts give the shares NORC's codebook prints for
// them, unweighted.
func TestMoralsPollsAddUp(t *testing.T) {
	for v, d := range moralsPollData {
		if _, ok := moralsPolls[v]; !ok {
			t.Errorf("%s has no card", v)
		}
		before := 0
		for _, y := range d.Years {
			if y.Year <= before || len(y.Shares) != len(d.Answers) {
				t.Errorf("%s %d: out of order, or %d shares for %d answers", v, y.Year, len(y.Shares), len(d.Answers))
			}
			before = y.Year
			var sum float64
			for _, s := range y.Shares {
				sum += s
			}
			if math.Abs(sum-100) > 0.1+1e-9 {
				t.Errorf("%s %d: shares make %.1f%%", v, y.Year, sum)
			}
			if y.Counts == nil {
				continue
			}
			n := 0
			for i, c := range y.Counts {
				n += c
				if u := 100 * float64(c) / float64(y.N); math.Abs(u-y.Shares[i]) > 3 {
					t.Errorf("%s %d, %s: %d of %d is %.1f%%, weighted %.1f%%", v, y.Year, d.Answers[i], c, y.N, u, y.Shares[i])
				}
			}
			if n != y.N {
				t.Errorf("%s %d: counts make %d, not %d", v, y.Year, n, y.N)
			}
		}
		if d.Years[0].Counts == nil || d.Years[len(d.Years)-1].Counts == nil {
			t.Errorf("%s: no counts for its first or last year", v)
		}
	}
	// NORC's 2024 codebook, its column "PCT Excl. Reserve Codes".
	printed := map[string][]float64{
		"MARBLK":  {26.9, 9.3, 56.8, 4.6, 2.4},
		"FEPOL":   {18.4, 81.6},
		"HOMOSEX": {34.9, 4.0, 6.4, 54.7, 0},
		"MARSAME": {40.8, 23.2, 15.5, 7.4, 13.0},
		"CAPPUN":  {60.1, 39.9},
		"ABHLTH":  {92.4, 7.6},
	}
	// ABANY's 2024 answers are those the codebook counts under ABANY, less
	// those it counts under ABANYG too, the grid test's: yes 1,281 and 431,
	// no 859 and 216.
	ys := moralsPollData["ABANY"].Years
	if y := ys[len(ys)-1]; y.Year != 2024 || !slices.Equal(y.Counts, []int{1281 - 431, 859 - 216}) {
		t.Errorf("ABANY %d: counts %v; the codebook's ABANY less its ABANYG make %v", y.Year, y.Counts, []int{1281 - 431, 859 - 216})
	}
	for v, want := range printed {
		ys := moralsPollData[v].Years
		y := ys[len(ys)-1]
		for i, c := range y.Counts {
			if got := math.Round(1000*float64(c)/float64(y.N)) / 10; y.Year != 2024 || got != want[i] {
				t.Errorf("%s %d, %s: %.1f%% unweighted; the codebook prints %.1f%%", v, y.Year, moralsPollData[v].Answers[i], got, want[i])
			}
		}
	}
}

// TestMoralsPollCardsSayTheirShares: every share a poll's card gives is one of
// its question's shares, the first and last years' for its figure among
// them, and every card quotes its question.
func TestMoralsPollCardsSayTheirShares(t *testing.T) {
	share := regexp.MustCompile(`\d+\.\d%`)
	for v, p := range moralsPolls {
		d := moralsPollData[v]
		has := map[string]bool{}
		for _, y := range d.Years {
			for _, s := range y.Shares {
				has[moralsTenth(s)] = true
			}
		}
		first, last := d.Years[0], d.Years[len(d.Years)-1]
		for _, s := range []float64{first.Shares[p.Key], last.Shares[p.Key]} {
			if !strings.Contains(p.About, moralsTenth(s)) {
				t.Errorf("%s: the card doesn't give %s", v, moralsTenth(s))
			}
		}
		for _, s := range share.FindAllString(p.About+p.Note, -1) {
			if !has[s] {
				t.Errorf("%s: %s is none of its shares", v, s)
			}
		}
		if len(quoted(p.About)) == 0 {
			t.Errorf("%s: the card doesn't quote its question", v)
		}
	}
}

// TestMoralsCDCAddsUp: CDC's weeks of gestation make the total its Table 10
// prints, 457,485, which is 99.6% of the 459,517 reported in its 41 areas;
// each count makes its printed share, and together they make the report's
// 78.6% at 9 weeks or fewer and 92.8% at 13 or fewer.
func TestMoralsCDCAddsUp(t *testing.T) {
	sum, upTo := 0, map[int]int{}
	for i, w := range moralsCDCWeeks {
		sum += w.N
		upTo[i] = sum
		if s := 100 * float64(w.N) / moralsCDCKnown; math.Abs(s-w.Share) > 0.05 {
			t.Errorf("%s: %d is %.2f%%, printed %.1f%%", w.Name, w.N, s, w.Share)
		}
	}
	if sum != moralsCDCKnown || len(moralsCDCWeeks) != 7 {
		t.Errorf("CDC: %d weeks make %d, printed %d", len(moralsCDCWeeks), sum, moralsCDCKnown)
	}
	for _, c := range []struct {
		got  string
		want string
	}{
		{pct(moralsCDCKnown, moralsCDCAreas), "99.6%"}, {pct(upTo[1], moralsCDCKnown), "78.6%"}, {pct(upTo[2], moralsCDCKnown), "92.8%"},
	} {
		if c.got != c.want {
			t.Errorf("CDC: %s, printed %s", c.got, c.want)
		}
	}
	if p := moralsCDCPie("x"); p.Figure != "92.8% at 13 weeks or fewer, of 457,485" || len(p.Parts) != 7 {
		t.Errorf("CDC's pie: %q, %d slices", p.Figure, len(p.Parts))
	}
}

// TestMoralsGAOCountsTheStates: GAO's four kinds hold the 50 states and the
// District of Columbia once each, 14, 11 and 13 and 13, as the total row of
// its Table 2 prints them, 51 in all; the five states it names as more
// restrictive than federal law are among the 14 that prohibit coverage.
func TestMoralsGAOCountsTheStates(t *testing.T) {
	printed := []int{14, 11, 13, 13}
	seen, total := map[string]int{}, 0
	for i, k := range moralsGAOCoverage {
		if len(k.States) != printed[i] {
			t.Errorf("GAO, %s: %d states, printed %d", k.Name, len(k.States), printed[i])
		}
		for _, s := range k.States {
			seen[s]++
		}
		total += len(k.States)
	}
	if len(moralsGAOCoverage) != len(printed) || total != moralsGAOTotal {
		t.Errorf("GAO: %d kinds make %d, printed %d", len(moralsGAOCoverage), total, moralsGAOTotal)
	}
	for _, s := range append(moralsStates(2026), "District of Columbia") {
		if seen[s] != 1 {
			t.Errorf("GAO: %s %d times", s, seen[s])
		}
		delete(seen, s)
	}
	for s := range seen {
		t.Errorf("GAO: %s is neither a state nor the District of Columbia", s)
	}
	for _, s := range []string{"Kansas", "Kentucky", "Missouri", "North Dakota", "Oklahoma"} {
		if !slices.Contains(moralsGAOCoverage[0].States, s) {
			t.Errorf("GAO: %s, more restrictive than federal law, isn't among those prohibiting coverage", s)
		}
	}
	qhps, covering := 0, 0
	for _, k := range moralsGAOCoverage {
		if k.Covering > k.QHPs {
			t.Errorf("GAO, %s: %d of %d plans", k.Name, k.Covering, k.QHPs)
		}
		qhps += k.QHPs
		covering += k.Covering
	}
	if qhps != moralsGAOQHPs || covering != moralsGAOCovering {
		t.Errorf("GAO's plans: %d of %d, printed %d of %d", covering, qhps, moralsGAOCovering, moralsGAOQHPs)
	}
	pie := moralsGAOPie("x")
	var sum float64
	for _, p := range pie.Parts {
		sum += p.Value
	}
	if sum != moralsGAOTotal || len(pie.Parts) != 4 {
		t.Errorf("GAO's pie holds %v in %d slices, printed %d in 4", sum, len(pie.Parts), moralsGAOTotal)
	}
	if want := "14 states prohibit the plans' coverage, 13 generally require it"; pie.Figure != want {
		t.Errorf("GAO's pie says %q, want %q", pie.Figure, want)
	}
	for _, want := range []string{"1,609 of 1,620", "110 of 691"} {
		if !strings.Contains(pie.Parts[2].About+pie.Parts[3].About, want) {
			t.Errorf("GAO's slices don't say %q", want)
		}
	}
}
