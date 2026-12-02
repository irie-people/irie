package schools

import (
	"strings"
	"testing"
)

// TestTheOutlaysAddUp: Table 3's outlay lines make its printed total of
// fiscal 2026, within the half-million each line may round by, and its
// receipts less its outlays make its printed deficit; Table 9's functions
// make the same total; and the fifteen departments' lines are fifteen.
func TestTheOutlaysAddUp(t *testing.T) {
	sum, depts := 0, map[string]bool{}
	for _, o := range executiveOutlays {
		sum += o.Millions
		if o.Kind == executiveDepartment {
			depts[o.Agency] = true
		}
		if o.Kind == executiveReceipts && o.Millions >= 0 || o.Millions == 0 {
			t.Errorf("%+v", o)
		}
	}
	if d := sum - executiveOutlaysTotal; d < -len(executiveOutlays)/2 || d > len(executiveOutlays)/2 {
		t.Errorf("Table 3's lines add to %d; it prints %d", sum, executiveOutlaysTotal)
	}
	if executiveReceiptsAll-executiveOutlaysTotal != -executiveDeficit {
		t.Errorf("receipts %d less outlays %d; the deficit is %d", executiveReceiptsAll, executiveOutlaysTotal, executiveDeficit)
	}
	if len(depts) != 15 {
		t.Errorf("%d departments in Table 3", len(depts))
	}
	fn := 0
	for _, f := range executiveFunctions {
		fn += f.Millions
	}
	if d := fn - executiveOutlaysTotal; d < -len(executiveFunctions)/2 || d > len(executiveFunctions)/2 {
		t.Errorf("Table 9's functions add to %d; it prints %d", fn, executiveOutlaysTotal)
	}
}

// TestTheOrdersAddUp: each presidency's orders by year make the Federal
// Register's printed total for it, its years run from its first to its
// last, one presidency follows another, and all of them make the tables'
// orders to Executive Order 14439.
func TestTheOrdersAddUp(t *testing.T) {
	total := 0
	for i, p := range executivePresidencies {
		sum := 0
		for _, k := range p.Years {
			if k < 1 {
				t.Errorf("%d–%d: a year of %d", p.From, p.To, k)
			}
			sum += k
		}
		if sum != p.Total || len(p.Years) != p.To-p.From+1 {
			t.Errorf("%s, %d–%d: %d orders in %d years; the table prints %d", p.Party, p.From, p.To, sum, len(p.Years), p.Total)
		}
		if p.Party != "Democratic" && p.Party != "Republican" {
			t.Errorf("%d–%d: party %q", p.From, p.To, p.Party)
		}
		if i > 0 && p.From != executivePresidencies[i-1].To {
			t.Errorf("%d–%d follows %d", p.From, p.To, executivePresidencies[i-1].To)
		}
		total += sum
	}
	// The tables' grand total, the sixteen presidencies' printed totals
	// added: 2,023 + 906 + ... + 293.
	if total != 6941 || executivePresidencies[0].From != 1937 || executivePresidencies[len(executivePresidencies)-1].To != 2026 {
		t.Errorf("%d orders", total)
	}
}

// TestTheExecutiveBranch: its pies say what the figures do. The spending
// pie's slices hold every line above nothing, each kind its agencies'; the
// functions pie every function above nothing; the orders pie every order,
// each decade its years and each year of two presidents its parties; and
// the orders by party the same total.
func TestTheExecutiveBranch(t *testing.T) {
	n := executive()
	if len(n.Parts) != 3 {
		t.Fatalf("%d pies", len(n.Parts))
	}
	sum := func(ps []*Node) (v float64) {
		for _, p := range ps {
			v += p.Value
		}
		return v
	}
	var spending, orders *Node
	for _, p := range n.Parts {
		switch p.ID {
		case "executive-branch/spending":
			spending = p
		case "executive-branch/orders":
			orders = p
		}
	}
	positive := 0
	for _, o := range executiveOutlays {
		if o.Millions > 0 {
			positive += o.Millions
		}
	}
	if sum(spending.Parts) != float64(positive)*1e6 {
		t.Errorf("spending: %v of %d million", sum(spending.Parts), positive)
	}
	for _, root := range []*Node{spending, orders} {
		walk(root, nil, func(c, parent *Node) {
			if parent != nil && len(c.Parts) > 0 && sum(c.Parts) != c.Value {
				t.Errorf("%s: its slices hold %v, it %v", c.ID, sum(c.Parts), c.Value)
			}
		})
	}
	if sum(orders.Parts) != 6941 || len(orders.Also) != 1 || sum(orders.Also[0].Parts) != 6941 {
		t.Errorf("orders: %v", sum(orders.Parts))
	}
	if !strings.Contains(n.About, "\"The executive Power shall be vested in a President of the United States of America.\"") {
		t.Errorf("the root's card does not quote Article II: %s", n.About)
	}
}

// TestTheWorkforceAddsUp: each department's five largest units and the
// rest make its count in OPM's file, Defense's four parts make its count,
// the fifteen departments and the other agencies make the 2,017,021 OPM's
// page prints, and the departments' pie holds them all, each slice its
// units.
func TestTheWorkforceAddsUp(t *testing.T) {
	staff := func(d executiveStaff) {
		sum := d.OtherEmployees
		for _, u := range d.Units {
			if u.Employees < 1 {
				t.Errorf("%s: %+v", d.Name, u)
			}
			sum += u.Employees
		}
		if (d.Others == 0) != (d.OtherEmployees == 0) || len(d.Units) > 5 {
			t.Errorf("%s: %d units, %d others with %d", d.Name, len(d.Units), d.Others, d.OtherEmployees)
		}
		if d.Units != nil && sum != d.Employees {
			t.Errorf("%s: its units hold %d, it %d", d.Name, sum, d.Employees)
		}
	}
	total, defense := 0, 0
	for _, d := range executiveDepartments {
		staff(d)
		total += d.Employees
		if d.Name == "Defense" {
			defense = d.Employees
		}
	}
	parts := 0
	for _, p := range executiveDefense {
		staff(p)
		parts += p.Employees
	}
	if len(executiveDepartments) != 15 || parts != defense {
		t.Errorf("%d departments; Defense %d, its parts %d", len(executiveDepartments), defense, parts)
	}
	if total+executiveOtherStaff != executiveEmployees {
		t.Errorf("%d in the departments and %d beyond them; OPM prints %d", total, executiveOtherStaff, executiveEmployees)
	}
	agencies := 0
	for _, a := range executiveAgencies {
		agencies += a.Employees
	}
	if agencies >= executiveOtherStaff || executiveOtherBodies <= len(executiveAgencies) {
		t.Errorf("the five largest other agencies hold %d of %d", agencies, executiveOtherStaff)
	}
	n := executiveDepartmentsPie("executive-branch")
	sum := func(ps []*Node) (v float64) {
		for _, p := range ps {
			v += p.Value
		}
		return v
	}
	if sum(n.Parts) != float64(total) || sum(n.Also[0].Parts) != executiveEmployees {
		t.Errorf("the departments' pie holds %v, its other way %v", sum(n.Parts), sum(n.Also[0].Parts))
	}
	for _, root := range []*Node{n, n.Also[0]} {
		walk(root, nil, func(c, parent *Node) {
			if parent != nil && len(c.Parts) > 0 && sum(c.Parts) != c.Value {
				t.Errorf("%s: its slices hold %v, it %v", c.ID, sum(c.Parts), c.Value)
			}
		})
	}
}
