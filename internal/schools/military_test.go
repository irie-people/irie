package schools

import (
	"math"
	"strings"
	"testing"
)

// militaryRounds holds a sum of figures rounded to the million to its
// printed total, which "may not add due to rounding": each figure may be
// off by half a million, so n of them by n halves, and the total by one
// more.
func militaryRounds(t *testing.T, what string, n, sum, total int) {
	t.Helper()
	if d := sum - total; 2*d > n+1 || 2*d < -(n+1) {
		t.Errorf("%s: %d figures add to $%d million; the table prints $%d million", what, n, sum, total)
	}
}

// militaryAll are all seven titles, the Defense Bill's and the Military
// Construction Bill's.
func militaryAll() []militaryTitle {
	return append(append([]militaryTitle{}, militaryTitles...), militaryConstruction...)
}

// TestMilitaryBudgetAddsUp holds the budget to Appendix A's totals: the
// titles of fiscal year 2026 to Table A-1's bills and total and Table
// A-4's, each title's departments to it (Table A-3), each department's
// titles to Table A-2, the discretionary to the Green Book's Table 2-1,
// and the request for 2027 to Table A-1's columns.
func TestMilitaryBudgetAddsUp(t *testing.T) {
	all := militaryAll()
	enacted := func(m militaryTitle) int { return m.Enacted }
	disc := func(m militaryTitle) int { return m.Discretionary }
	militaryRounds(t, "the Defense Bill's titles", len(militaryTitles), militarySum(militaryTitles, enacted), militaryDefenseBill)
	militaryRounds(t, "the Military Construction Bill's titles", len(militaryConstruction), militarySum(militaryConstruction, enacted), militaryConstructionBill)
	militaryRounds(t, "the titles", len(all), militarySum(all, enacted), militaryEnacted)
	if militaryDefenseBill+militaryConstructionBill != militaryEnacted {
		t.Errorf("the bills add to %d; Table A-1's total is %d", militaryDefenseBill+militaryConstructionBill, militaryEnacted)
	}
	militaryRounds(t, "the discretionary Defense Bill", len(militaryTitles), militarySum(militaryTitles, disc), militaryDiscDefense)
	militaryRounds(t, "the discretionary Military Construction Bill", len(militaryConstruction), militarySum(militaryConstruction, disc), militaryDiscConstruction)
	militaryRounds(t, "the discretionary titles", len(all), militarySum(all, disc), militaryDiscretionary)
	if militaryDiscDefense+militaryDiscConstruction != militaryDiscretionary {
		t.Errorf("the discretionary bills add to %d; Table A-4's total is %d", militaryDiscDefense+militaryDiscConstruction, militaryDiscretionary)
	}

	// The Green Book's Table 2-1, a second copy of Table A-4.
	green := 0
	for _, m := range all {
		g, ok := militaryGreenBook[m.Name]
		if !ok || g != m.Discretionary {
			t.Errorf("%s: discretionary $%d million; the Green Book's Table 2-1 prints $%d million", m.Name, m.Discretionary, g)
		}
		green += g
	}
	if len(militaryGreenBook) != len(all) || green != militaryGreenBookTotal || militaryGreenBookTotal != militaryDiscretionary {
		t.Errorf("the Green Book's titles add to %d of its %d; Table A-4's total is %d", green, militaryGreenBookTotal, militaryDiscretionary)
	}

	// By military department, each way.
	var byDepartment [4]int
	for _, m := range all {
		if m.Discretionary > m.Enacted {
			t.Errorf("%s: more discretionary than enacted", m.Name)
		}
		sum, n := 0, 0
		for i, d := range m.Departments {
			sum += d
			byDepartment[i] += d
			if d > 0 {
				n++
			}
		}
		militaryRounds(t, m.Name+" by department", n, sum, m.Enacted)
	}
	total := 0
	for i, d := range byDepartment {
		militaryRounds(t, militaryDepartments[i]+"'s titles", len(all), d, militaryDepartmentTotals[i])
		total += militaryDepartmentTotals[i]
	}
	militaryRounds(t, "Table A-2's departments", 4, total, militaryEnacted)

	// The request for 2027.
	for _, m := range all {
		militaryRounds(t, m.Name+" asked", 2, m.Disc27+m.Mand27, m.Asked)
	}
	asked := func(m militaryTitle) int { return m.Asked }
	militaryRounds(t, "the titles asked", len(all), militarySum(all, asked), militaryAsked)
	militaryRounds(t, "the Defense Bill asked", len(militaryTitles), militarySum(militaryTitles, asked), militaryAskedDefense)
	militaryRounds(t, "the Military Construction Bill asked", len(militaryConstruction), militarySum(militaryConstruction, asked), militaryAskedConstruction)
	militaryRounds(t, "the discretionary asked", len(all), militarySum(all, func(m militaryTitle) int { return m.Disc27 }), militaryAskedDisc)
	militaryRounds(t, "the mandatory asked", len(all), militarySum(all, func(m militaryTitle) int { return m.Mand27 }), militaryAskedMand)
	if militaryAskedDisc+militaryAskedMand != militaryAsked || militaryAskedDefense+militaryAskedConstruction != militaryAsked {
		t.Errorf("the request's columns or bills don't add to its total, $%d million", militaryAsked)
	}
	// Table A-1's change from 2026 to 2027: +440,894.
	if militaryAsked-militaryEnacted != 440894 {
		t.Errorf("the request is $%d million more than 2026's; Table A-1 prints +440,894", militaryAsked-militaryEnacted)
	}
}

// TestMilitaryOutlaysAddUp holds the outlays to OMB's Historical Tables to
// the million: the superfunctions to Table 3.1's total, national
// defense's subfunctions to its line, subfunction 051's titles to its
// subtotal (Table 3.2), and each printed percentage to its figures.
func TestMilitaryOutlaysAddUp(t *testing.T) {
	sum := 0
	for _, s := range militarySuperfunctions {
		sum += s.Outlays
		if got := 100 * float64(s.Outlays) / militaryOutlays; math.Abs(got-s.Pct) > 0.05 {
			t.Errorf("%s: %.2f%% of outlays; Table 3.1 prints %.1f%%", s.Name, got, s.Pct)
		}
	}
	if sum != militaryOutlays {
		t.Errorf("the superfunctions add to $%d million; Table 3.1's total is $%d million", sum, militaryOutlays)
	}
	// The pie's two slices are national defense's printed percentage and
	// the rest of a hundred.
	if n := militaryOutlaysNode("x"); n.Parts[0].Value+n.Parts[1].Value != 100 || n.Parts[0].Value != militarySuperfunctions[0].Pct {
		t.Errorf("the outlays' pie: %v and %v percent", n.Parts[0].Value, n.Parts[1].Value)
	}
	defense := 0
	for _, s := range militarySubfunctions {
		defense += s.Outlays
	}
	if defense != militarySuperfunctions[0].Outlays {
		t.Errorf("national defense's subfunctions add to $%d million; Tables 3.1 and 3.2 print $%d million", defense, militarySuperfunctions[0].Outlays)
	}
	dod := 0
	for _, o := range militaryDoDOutlays {
		dod += o.Outlays
	}
	if dod != militarySubfunctions[0].Outlays {
		t.Errorf("subfunction 051's titles add to $%d million; Table 3.2 prints $%d million", dod, militarySubfunctions[0].Outlays)
	}
}

// TestMilitaryContractsAddUp: the registrations come largest first, the
// pie's slices add to USAspending's total to the cent, and the ten listed
// after the five fit in the rest.
func TestMilitaryContractsAddUp(t *testing.T) {
	for i := 1; i < len(militaryRegistrations); i++ {
		if militaryRegistrations[i].Obligated > militaryRegistrations[i-1].Obligated {
			t.Errorf("%s comes after a smaller registration", militaryRegistrations[i].UEI)
		}
	}
	n := militaryContractorsNode("industrial-military-complex")
	var sum, listed float64
	for _, p := range n.Parts {
		sum += p.Value
	}
	if math.Abs(sum-militaryContracts) > 0.005 {
		t.Errorf("the slices add to %.2f; USAspending's total is %.2f", sum, militaryContracts)
	}
	for _, r := range militaryRegistrations[militaryShown:] {
		listed += r.Obligated
	}
	if rest := n.Parts[len(n.Parts)-1]; listed >= rest.Value || len(rest.List) != len(militaryRegistrations)-militaryShown {
		t.Errorf("the ten listed come to %.2f of the rest's %.2f", listed, rest.Value)
	}
}

// TestMilitaryArmsAddUp holds the arms sales to the fact sheet's printed
// figures, in hundredths of a billion: Foreign Military Sales by who paid
// to their total, and they and Direct Commercial Sales to total sales.
func TestMilitaryArmsAddUp(t *testing.T) {
	fms := 0
	for _, p := range militaryFMSParts {
		fms += p.Hundredths
	}
	if fms != militaryFMS.Hundredths {
		t.Errorf("Foreign Military Sales by who paid: %d hundredths of a billion; the fact sheet prints %d", fms, militaryFMS.Hundredths)
	}
	if militaryFMS.Hundredths+militaryDCS.Hundredths != militaryArmsTotal {
		t.Errorf("Foreign Military Sales and Direct Commercial Sales: %d; total sales %d", militaryFMS.Hundredths+militaryDCS.Hundredths, militaryArmsTotal)
	}
	if got := militaryHundredths(militaryArmsTotal, 2); !strings.Contains(militaryArmsNode("x").About, got) {
		t.Errorf("the card's quotation doesn't give %s", got)
	}
}

// TestMilitaryPies: each of the slice's pies is the sum of its slices,
// within the tables' rounding to the million, and the root's card quotes
// the address.
func TestMilitaryPies(t *testing.T) {
	root := militaryComplex()
	if root.ID != slug("Industrial military complex") || len(root.Parts) != 4 {
		t.Fatalf("Industrial military complex: %q with %d pies", root.ID, len(root.Parts))
	}
	for _, q := range []string{militaryConjunction, militaryCouncils, militaryPosture} {
		if !strings.Contains(root.About, q) {
			t.Errorf("the card leaves out %q", q)
		}
	}
	walk(root, nil, func(n, parent *Node) {
		if len(n.Parts) == 0 || n.Unit != "dollars" || n.Value <= 100 {
			return
		}
		var sum float64
		for _, p := range n.Parts {
			sum += p.Value
		}
		// Up to seven figures, each rounded to the million.
		if math.Abs(sum-n.Value) > 4e6 {
			t.Errorf("%s: its slices come to %.0f, its whole %.0f", n.ID, sum, n.Value)
		}
	})
}
