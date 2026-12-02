package schools

import (
	"math"
	"slices"
	"testing"
)

// TestTheDayAddsUp: the activities make Table 1's 24.00 hours, and each
// activity's own activities make its hours, give or take half a
// hundredth of an hour each for the survey's rounding.
func TestTheDayAddsUp(t *testing.T) {
	var check func(name string, want float64, as []cultureActivity)
	check = func(name string, want float64, as []cultureActivity) {
		sum := 0.0
		for _, a := range as {
			if a.Hours <= 0 || a.Name == "" {
				t.Errorf("%s: %q, %.2f hours", name, a.Name, a.Hours)
			}
			sum += a.Hours
			if len(a.Parts) > 0 {
				check(a.Name, a.Hours, a.Parts)
			}
		}
		if math.Abs(sum-want) > 0.005*float64(len(as))+1e-9 {
			t.Errorf("%s: its activities make %.2f hours, the table %.2f", name, sum, want)
		}
	}
	check("the day", cultureDayHours, cultureDay2025)
}

// TestTheRecreationAddsUp: recreation's lines make line 73's total, and
// each line's own lines make it, give or take a million each for BEA's
// rounding.
func TestTheRecreationAddsUp(t *testing.T) {
	lines := map[int]bool{}
	var check func(name string, want float64, ls []cultureRecreationLine)
	check = func(name string, want float64, ls []cultureRecreationLine) {
		sum := 0.0
		for _, l := range ls {
			if lines[l.Line] || l.Line < 74 || l.Line > 94 {
				t.Errorf("%s: line %d", l.Name, l.Line)
			}
			lines[l.Line] = true
			sum += l.Millions
			if len(l.Parts) > 0 {
				check(l.Name, l.Millions, l.Parts)
			}
		}
		if math.Abs(sum-want) > float64(len(ls)) {
			t.Errorf("%s: its lines make %.0f million, the table %.0f", name, sum, want)
		}
	}
	check("recreation", cultureRecreationTotal, cultureRecreation2025)
	if cultureRecreationTotal >= cultureAllSpending {
		t.Errorf("recreation %.0f of %.0f", cultureRecreationTotal, cultureAllSpending)
	}
}

// TestTheArtsAddUp: the adults who went and those who did not make all
// of them; the share who went rounds to Figure 1's 48%; and each event
// had fewer adults than went to any.
func TestTheArtsAddUp(t *testing.T) {
	p := cultureArtsPie("american-culture")
	if sum := p.Parts[0].Value + p.Parts[1].Value; math.Abs(sum-100) > 1e-9 {
		t.Errorf("the arts pie makes %v%%", sum)
	}
	a := cultureArts2022
	found := false
	for _, w := range cultureArtsWays {
		if w.Name == "Attended arts events in person" {
			found = float64(w.Percent) == math.Round(a.Attended)
		}
	}
	if !found {
		t.Errorf("Figure 1's attendance and Figure 2's %.1f%% disagree", a.Attended)
	}
	for _, e := range cultureArtsEvents {
		if e.Arts && e.Percent >= a.Attended || e.Percent <= 0 {
			t.Errorf("%s: %.1f%%", e.Name, e.Percent)
		}
	}
}

// TestTheLanguagesAddUp: Table C16001's languages and those who speak
// only English make its total; each language's English "very well" and
// less than "very well" make its speakers; and Table B16001's forty-two
// make C16001's lines, each in one of the four groups.
func TestTheLanguagesAddUp(t *testing.T) {
	sum := cultureOnlyEnglish
	for _, l := range cultureC16001 {
		sum += l.People
		if l.Well+l.NotWel != l.People {
			t.Errorf("%s: %d and %d make %d, not %d", l.Name, l.Well, l.NotWel, l.Well+l.NotWel, l.People)
		}
		b := 0
		for _, x := range cultureLanguages {
			if x.C16001 == l.Name {
				b += x.People
			}
		}
		if b != l.People {
			t.Errorf("%s: B16001's languages make %d, C16001 prints %d", l.Name, b, l.People)
		}
	}
	if sum != culturePeople5 {
		t.Errorf("C16001's lines make %d, its total %d", sum, culturePeople5)
	}
	if len(cultureLanguages) != 42 {
		t.Errorf("%d languages; the classification has 42", len(cultureLanguages))
	}
	names, b := map[string]bool{}, 0
	for _, x := range cultureLanguages {
		if names[x.Group+x.Name] || !slices.Contains(cultureLanguageGroups, x.Group) {
			t.Errorf("%s in %q", x.Name, x.Group)
		}
		names[x.Group+x.Name] = true
		b += x.People
	}
	if b != culturePeople5-cultureOnlyEnglish {
		t.Errorf("the forty-two make %d", b)
	}
	p := cultureLanguagesPie("american-culture")
	total := 0.0
	for _, x := range p.Parts {
		total += x.Value
	}
	if total != culturePeople5 {
		t.Errorf("the pie makes %v people", total)
	}
}
