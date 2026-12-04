package schools

import (
	"math"
	"slices"
	"strings"
	"testing"
)

// TestTheSchedulesAddUp: each schedule's paragraphs add up to the entries
// we counted in its section of the regulations, and the five schedules to
// 593; every schedule quotes the law's three findings for it, and lists
// each lettered paragraph once.
func TestTheSchedulesAddUp(t *testing.T) {
	if len(drugsScheduleList) != 5 {
		t.Fatalf("%d schedules", len(drugsScheduleList))
	}
	total := 0
	for i, s := range drugsScheduleList {
		want, ok := drugsScheduleTotals[s.Name]
		if !ok || s.entries() != want {
			t.Errorf("%s: its paragraphs add to %d; we counted %d", s.Name, s.entries(), want)
		}
		if s.Section != "21 CFR 1308.1"+string(rune('1'+i)) {
			t.Errorf("%s: section %q", s.Name, s.Section)
		}
		for _, f := range []string{"(A) The drug", "(B) The drug", "(C) "} {
			if !strings.Contains(s.Findings, f) {
				t.Errorf("%s: its findings lack %q", s.Name, f)
			}
		}
		seen := map[string]bool{}
		for _, p := range s.Paras {
			if seen[p.Letter] || p.Letter < "b" || p.Letter > "h" || p.Entries < 1 || p.About == "" {
				t.Errorf("%s(%s) %s: %d entries", s.Section, p.Letter, p.Name, p.Entries)
			}
			seen[p.Letter] = true
		}
		total += s.entries()
	}
	if total != drugsEntriesTotal || drugsEntries() != drugsEntriesTotal {
		t.Errorf("the schedules hold %d entries; we counted %d", total, drugsEntriesTotal)
	}
}

// TestTheCannabisStatesAddUp: the four groups hold the 50 states once
// each, and their counts are the Congressional Research Service's of 1
// March 2026 with Georgia moved from limited access to medical.
func TestTheCannabisStatesAddUp(t *testing.T) {
	seen := map[string]string{}
	for _, g := range drugsCannabisGroups {
		for _, s := range g.States {
			if seen[s] != "" {
				t.Errorf("%s in %q and %q", s, seen[s], g.Name)
			}
			seen[s] = g.Name
			if !slices.ContainsFunc(States, func(x StateSeats) bool { return x.State == s }) {
				t.Errorf("%q isn't a state", s)
			}
		}
	}
	if len(seen) != 50 {
		t.Errorf("%d states", len(seen))
	}
	c := drugsCannabisCRS
	if drugsCannabisCount("adult") != c.Adult || drugsCannabisCount("adult")+drugsCannabisCount("medical") != c.Medical+1 ||
		drugsCannabisCount("limited") != c.Limited-1 || drugsCannabisCount("none") != c.Neither {
		t.Errorf("the groups: %d, %d, %d, %d; CRS counted %+v, before Georgia's law", drugsCannabisCount("adult"), drugsCannabisCount("medical"), drugsCannabisCount("limited"), drugsCannabisCount("none"), c)
	}
	if c.Medical+c.Limited+c.Neither != 50 {
		t.Errorf("CRS's counts make %d states", c.Medical+c.Limited+c.Neither)
	}
	for s, g := range map[string]string{"Georgia": "Medical only", "Idaho": "Neither", "Kansas": "Neither"} {
		if seen[s] != g {
			t.Errorf("%s in %q; want %q", s, seen[s], g)
		}
	}
}

// TestTheOverdoseDeathsAddUp: the deaths by sex make the brief's total,
// its age groups fall short of it by the deaths under 15 or of no stated
// age, and no drug's deaths are more than the deaths involving any
// opioid, where the brief's tables say they are among them, or than all.
func TestTheOverdoseDeathsAddUp(t *testing.T) {
	o := drugsOverdoses2024
	if o.Male+o.Female != o.Deaths {
		t.Errorf("by sex %d + %d; the total is %d", o.Male, o.Female, o.Deaths)
	}
	ages := 0
	for _, a := range drugsOverdoseAges2024 {
		ages += a.Deaths
	}
	if rest := o.Deaths - ages; rest <= 0 || rest > 1000 {
		t.Errorf("the age groups make %d of %d", ages, o.Deaths)
	}
	if !(o.Synthetic < o.AnyOpioid && o.AnyOpioid < o.Deaths) {
		t.Errorf("synthetic %d, any opioid %d, all %d", o.Synthetic, o.AnyOpioid, o.Deaths)
	}
	opioids := map[string]bool{"T40.1": true, "T40.2": true, "T40.3": true, "T40.4": true}
	for _, d := range drugsInvolved2024 {
		if d.Deaths <= 0 || d.Deaths > o.Deaths || opioids[d.Code] && d.Deaths > o.AnyOpioid {
			t.Errorf("%s: %d deaths", d.Name, d.Deaths)
		}
		if d.Code == "T40.4" && d.Deaths != o.Synthetic {
			t.Errorf("synthetic opioids: %d and %d", d.Deaths, o.Synthetic)
		}
	}
	if s := o.Unintentional + o.Suicide + o.Undetermined; s < 99 || s > 100 {
		t.Errorf("the intents make %.1f%%, homicides the rest, under 1%%", s)
	}
	p := drugsOverdosePie("drugs-legal-and-federal")
	if sum := p.Parts[0].Value + p.Parts[1].Value; sum != float64(o.Deaths) {
		t.Errorf("the pie's slices make %v deaths", sum)
	}
	for _, a := range p.Also {
		sum := 0.0
		for _, x := range a.Parts {
			sum += x.Value
		}
		if sum != float64(o.Deaths) {
			t.Errorf("%s: %v deaths", a.ID, sum)
		}
	}
}

// TestThePrescriptionPayersAddUp: who paid makes Table 16's total for 2024,
// and the health insurers its health insurance, to a tenth of a billion.
func TestThePrescriptionPayersAddUp(t *testing.T) {
	all, insurers := 0.0, 0.0
	for _, p := range drugsRxPayers2024 {
		all += p.Billions
		if p.Insurer {
			insurers += p.Billions
		}
	}
	if math.Abs(all-drugsRxTotal2024) > 0.05 || math.Abs(insurers-drugsRxInsurance2024) > 0.05 {
		t.Errorf("payers %.1f, insurers %.1f; Table 16 prints %.1f and %.1f", all, insurers, drugsRxTotal2024, drugsRxInsurance2024)
	}
}

// TestTheLegalDrugSpendingAddsUp: beer, wine and spirits make line 99's
// alcohol bought to take home, and prescription and nonprescription drugs
// line 122's pharmaceutical products, to the million.
func TestTheLegalDrugSpendingAddsUp(t *testing.T) {
	s := drugsSpending2025
	if s.AlcoholHome.total() != s.AlcoholHomePrinted {
		t.Errorf("beer, wine and spirits: %.0f; line 99 prints %.0f", s.AlcoholHome.total(), s.AlcoholHomePrinted)
	}
	if s.Rx+s.OTC != s.Pharmaceutical {
		t.Errorf("prescription and nonprescription: %.0f; line 122 prints %.0f", s.Rx+s.OTC, s.Pharmaceutical)
	}
	if drugsTotal() >= s.AllSpending || s.Rx2024 >= s.Rx {
		t.Errorf("total %.0f of %.0f; prescriptions %.0f in 2024, %.0f in 2025", drugsTotal(), s.AllSpending, s.Rx2024, s.Rx)
	}
}
