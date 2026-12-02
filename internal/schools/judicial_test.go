package schools

import (
	"fmt"
	"maps"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// TestTheJudgeshipsAddUp: the courts' judgeships make the Administrative
// Office's printed totals, 870 under Article III and 20 under Article I;
// the courts of appeals' make 167 and 12, and the district courts' 673 and
// the territories' 4, 677 together as the vacancy table prints them; the
// 24 vacancies and 10 nominees are where the vacancy list puts them, each
// for a reason; and the Federal Judicial Center's judges in active service
// fill exactly the judgeships the vacancy table leaves filled, court by
// court.
func TestTheJudgeshipsAddUp(t *testing.T) {
	if judicialSupreme+judicialRegional+judicialFederal+judicialDistrict+judicialTrade != judicialArticleIII {
		t.Errorf("Article III: %d", judicialSupreme+judicialRegional+judicialFederal+judicialDistrict+judicialTrade)
	}
	if judicialTerritorial+judicialClaims != judicialArticleI {
		t.Errorf("Article I: %d", judicialTerritorial+judicialClaims)
	}
	if len(judicialCircuits) != 13 || judicialCircuits[12].Name != "Federal Circuit" {
		t.Fatalf("%d courts of appeals", len(judicialCircuits))
	}
	regional, dem, rep := 0, 0, 0
	for i, c := range judicialCircuits {
		if c.Dem+c.Rep != c.Judgeships {
			t.Errorf("%s: %d judges in %d judgeships, none vacant", c.Name, c.Dem+c.Rep, c.Judgeships)
		}
		if i < 12 {
			regional += c.Judgeships
		}
		dem += c.Dem
		rep += c.Rep
	}
	if regional != judicialRegional || judicialCircuits[12].Judgeships != judicialFederal {
		t.Errorf("courts of appeals: %d regional, %d federal", regional, judicialCircuits[12].Judgeships)
	}
	var district, territorial, vacant, nominees, courts, shared int
	seen := map[string]bool{}
	for _, d := range judicialDistricts {
		if seen[d.Name] {
			t.Errorf("%s twice", d.Name)
		}
		seen[d.Name] = true
		if d.Judgeships < 1 || d.Vacant > d.Judgeships || d.Nominees > d.Vacant {
			t.Errorf("%+v", d)
		}
		switch {
		case d.Territorial:
			territorial += d.Judgeships
		case strings.Contains(d.Name, " and "):
			shared++
			district += d.Judgeships
		default:
			courts++
			district += d.Judgeships
		}
		vacant += d.Vacant
		nominees += d.Nominees
	}
	if district != judicialDistrict || territorial != judicialTerritorial || district+territorial != judicialDistrictTotal {
		t.Errorf("district courts: %d, territories %d", district, territorial)
	}
	// The nation's 94 district courts: 91 of the states, DC and Puerto
	// Rico, 3 of the territories; and 3 judgeships rows shared.
	if courts != 91 || shared != 3 || courts+3 != 94 {
		t.Errorf("%d district courts, %d shared rows", courts, shared)
	}
	if vacant != judicialVacant || nominees != judicialNominees {
		t.Errorf("%d vacant, %d nominees; the list counts %d and %d", vacant, nominees, judicialVacant, judicialNominees)
	}
	why := 0
	for _, w := range judicialWhy {
		why += w.Seats
	}
	if why != judicialVacant {
		t.Errorf("%d vacancies by reason", why)
	}
	// The directory's judges in active service fill the judgeships the
	// vacancy table leaves filled: every vacancy is a district court's.
	filled := map[string]int{
		"District courts":              judicialDistrict - judicialVacant,
		"Courts of appeals":            judicialRegional + judicialFederal,
		"Supreme Court":                judicialSupreme,
		"Court of International Trade": judicialTrade,
	}
	active := 0
	for _, a := range judicialActive {
		if a.Dem+a.Rep != filled[a.Court] {
			t.Errorf("%s: %d judges, %d judgeships filled", a.Court, a.Dem+a.Rep, filled[a.Court])
		}
		if a.Court == "Courts of appeals" && (a.Dem != dem || a.Rep != rep) {
			t.Errorf("courts of appeals: %d and %d, the circuits %d and %d", a.Dem, a.Rep, dem, rep)
		}
		active += a.Dem + a.Rep
	}
	if active != judicialArticleIII-judicialVacant || len(judicialActive) != len(filled) {
		t.Errorf("%d judges in active service", active)
	}
}

// TestTheCaseloadAddsUp: each court's filings by kind make its table's
// printed total, and the appeals by circuit make Table B's.
func TestTheCaseloadAddsUp(t *testing.T) {
	sum := func(ks []judicialKind) (n int) {
		for _, k := range ks {
			if k.Count < 1 {
				t.Errorf("%+v", k)
			}
			n += k.Count
		}
		return n
	}
	for _, c := range []struct {
		name  string
		kinds []judicialKind
		total int
	}{
		{"bankruptcy (F-2)", judicialChapters, judicialBankruptcy},
		{"civil (C-2)", judicialJurisdiction, judicialCivil},
		{"criminal (D-2)", judicialOffenses, judicialCriminal},
		{"appeals (B-1)", judicialProceedings, judicialAppeals},
	} {
		if got := sum(c.kinds); got != c.total {
			t.Errorf("%s: %d, the table prints %d", c.name, got, c.total)
		}
	}
	by := 0
	for _, k := range judicialAppealsBy {
		by += k
	}
	if by != judicialAppeals || len(judicialAppealsBy) != 12 {
		t.Errorf("Table B: %d appeals in %d circuits", by, len(judicialAppealsBy))
	}
	// The transfers the indicators count and Table D-2 leaves out, and the
	// business petitions within the bankruptcy courts'.
	if judicialTransfers < judicialCriminal || judicialBusiness > judicialBankruptcy || judicialVaccine > judicialClaimsFiled {
		t.Error("a part larger than its whole")
	}
	if judicialPaupers+judicialPaid+judicialOriginal != judicialDocket || judicialArgued > judicialDocket {
		t.Errorf("Table A-1: %d of %d", judicialPaupers+judicialPaid+judicialOriginal, judicialDocket)
	}
	// The Federal Circuit's five largest sources, as its card gives them.
	if 349+309+206+154+128 != 1146 || 1146 > judicialFedCircuit {
		t.Error("the Federal Circuit's sources")
	}
}

// TestTheJudicialBranch: its pies say what the figures do. The courts'
// pie holds the 890 judgeships, the district courts' and the courts of
// appeals' their own, and every circuit its districts; the filled and
// vacant pie holds the 870; the judges' pie the 846; the caseload pie
// every filing; and the term's pie every decision.
func TestTheJudicialBranch(t *testing.T) {
	n := judicial()
	if len(n.Parts) != 4 {
		t.Fatalf("%d pies", len(n.Parts))
	}
	sum := func(ps []*Node) (v float64) {
		for _, p := range ps {
			v += p.Value
		}
		return v
	}
	courts, judges, caseload := n.Parts[0], n.Parts[1], n.Parts[2]
	if sum(courts.Parts) != judicialArticleIII+judicialArticleI || len(courts.Parts) != 6 {
		t.Errorf("the courts: %v judgeships in %d courts", sum(courts.Parts), len(courts.Parts))
	}
	walk(courts, nil, func(c, parent *Node) {
		if len(c.Parts) > 0 && c.Unit != "subjects" && sum(c.Parts) != c.Value && parent != nil {
			t.Errorf("%s: its slices hold %v, it %v", c.ID, sum(c.Parts), c.Value)
		}
	})
	if len(courts.Also) != 1 || sum(courts.Also[0].Parts) != judicialArticleIII {
		t.Errorf("filled and vacant: %v", courts.Also)
	}
	if sum(judges.Parts) != judicialArticleIII-judicialVacant {
		t.Errorf("the judges: %v", sum(judges.Parts))
	}
	total := judicialBankruptcy + judicialCivil + judicialCriminal + judicialAppeals + judicialFedCircuit + judicialClaimsFiled + judicialTradeFiled
	if sum(caseload.Parts) != float64(total) {
		t.Errorf("the caseload: %v of %d", sum(caseload.Parts), total)
	}
	walk(caseload, nil, func(c, parent *Node) {
		if len(c.Parts) > 0 && sum(c.Parts) != c.Value && parent != nil {
			t.Errorf("%s: its slices hold %v, it %v", c.ID, sum(c.Parts), c.Value)
		}
	})
	if !strings.Contains(n.About, "\"The judicial Power of the United States, shall be vested in one supreme Court") {
		t.Errorf("the root's card does not quote Article III: %s", n.About)
	}
	for _, want := range []string{"The Southern District of New York", "Shared by the Eastern and Western Districts of Missouri", "The District Court of the Virgin Islands", "The District Court for the District of Columbia"} {
		found := false
		walk(n, nil, func(c, _ *Node) {
			if strings.Contains(c.About, want) {
				found = true
			}
		})
		if !found {
			t.Errorf("no card says %q", want)
		}
	}
}

// TestTheTermAddsUp: the Court's list for October Term 2025 numbers 73
// opinions, R-1 to R-73; each is listed once, in the term, by date; in
// each, the justices who joined the judgment and those who dissented make
// the nine, or eight in the one opinion a justice took no part in; and
// they divide as the opinions' line-ups were tallied: 30 at 9–0, 1 at
// 8–0, 9 at 8–1, 4 at 7–2, 21 at 6–3 and 8 at 5–4, 57 of them argued.
func TestTheTermAddsUp(t *testing.T) {
	if len(judicialTerm) != 73 {
		t.Fatalf("%d opinions", len(judicialTerm))
	}
	seen := map[string]bool{}
	splits := map[string]int{}
	argued, eight := 0, 0
	for i, o := range judicialTerm {
		if seen[o.Cite] {
			t.Errorf("%s twice", o.Cite)
		}
		seen[o.Cite] = true
		if o.Date < "2025-10-05" || o.Date > "2026-10-04" || i > 0 && o.Date < judicialTerm[i-1].Date {
			t.Errorf("%s: %s", o.Cite, o.Date)
		}
		switch o.Majority + o.Dissent {
		case 9:
		case 8:
			eight++
		default:
			t.Errorf("%s: %d–%d", o.Cite, o.Majority, o.Dissent)
		}
		if o.Majority <= o.Dissent {
			t.Errorf("%s: %d–%d", o.Cite, o.Majority, o.Dissent)
		}
		splits[fmt.Sprintf("%d-%d", o.Majority, o.Dissent)]++
		if o.Argued {
			argued++
		}
	}
	want := map[string]int{"9-0": 30, "8-0": 1, "8-1": 9, "7-2": 4, "6-3": 21, "5-4": 8}
	for k, v := range want {
		if splits[k] != v {
			t.Errorf("%s: %d opinions, the tally %d", k, splits[k], v)
		}
	}
	if len(splits) != len(want) || eight != 1 || argued != 57 {
		t.Errorf("%v; %d of eight; %d argued", splits, eight, argued)
	}
	n := judicialTermPie("judicial-branch")
	sum := 0.0
	for _, p := range n.Parts {
		sum += p.Value
	}
	if sum != 73 || len(n.Also) != 1 || n.Also[0].Parts[0].Value+n.Also[0].Parts[1].Value != 73 {
		t.Errorf("the term's pie holds %v", sum)
	}
}

// TestTheJudgesAreNamed: the justices are the nine the Court lists; every
// judge in active service is named, once; the named judges of each court
// of appeals, and of each kind of court, make its count by party; and
// every list of
// presidents under a party's slice holds as many judges as the slice,
// each appointed by a president of that party, with a name for each where
// it names them.
func TestTheJudgesAreNamed(t *testing.T) {
	if len(judicialJustices) != judicialSupreme {
		t.Fatalf("%d justices", len(judicialJustices))
	}
	party := map[string]string{}
	for _, p := range judicialPresidents {
		party[p.Name] = p.Party
	}
	type tally struct{ dem, rep int }
	byCourt, byKind := map[string]*tally{}, map[string]*tally{}
	seen := map[string]bool{}
	for _, j := range judicialServing() {
		if j.Name != "" {
			if seen[j.Name] {
				t.Errorf("%s twice", j.Name)
			}
			seen[j.Name] = true
		}
		if byCourt[j.Court] == nil {
			byCourt[j.Court] = &tally{}
		}
		if byKind[j.kind()] == nil {
			byKind[j.kind()] = &tally{}
		}
		switch party[j.President] {
		case "Democratic":
			byCourt[j.Court].dem++
			byKind[j.kind()].dem++
		case "Republican":
			byCourt[j.Court].rep++
			byKind[j.kind()].rep++
		default:
			t.Errorf("%s: no party for %s", j.Name, j.President)
		}
	}
	if len(seen) != judicialSupreme+judicialRegional+judicialFederal+judicialTrade+judicialDistrict-judicialVacant {
		t.Errorf("%d judges named", len(seen))
	}
	for _, c := range judicialCircuits {
		if got := byCourt[c.Name]; got == nil || got.dem != c.Dem || got.rep != c.Rep {
			t.Errorf("%s: named %+v, counted %d and %d", c.Name, got, c.Dem, c.Rep)
		}
	}
	for _, a := range judicialActive {
		if got := byKind[a.Court]; got == nil || got.dem != a.Dem || got.rep != a.Rep {
			t.Errorf("%s: %+v by president, counted %d and %d", a.Court, got, a.Dem, a.Rep)
		}
	}
	named := regexp.MustCompile(`^(.+) \(([^()]+)\)$`)
	counted := regexp.MustCompile(`^([^,:]+): (\d+) (judges?|justices?)$`)
	lists := 0
	walk(judicial(), nil, func(c, _ *Node) {
		if strings.HasSuffix(c.ID, "/courts/supreme-court") {
			if len(c.List) != judicialSupreme {
				t.Errorf("%s lists %d justices", c.ID, len(c.List))
			}
			for i, j := range judicialJustices {
				if i < len(c.List) && c.List[i] != fmt.Sprintf("%s, %s, since %d (%s)", j.Name, j.Title, j.Seated, j.President) {
					t.Errorf("%s: %q", c.ID, c.List[i])
				}
			}
			return
		}
		want := ""
		switch {
		case strings.Contains(c.ID, "/democratic"):
			want = "Democratic"
		case strings.Contains(c.ID, "/republican"):
			want = "Republican"
		default:
			return
		}
		if len(c.Parts) > 0 && !strings.HasSuffix(c.ID, "/"+strings.ToLower(want)) {
			return
		}
		lists++
		if strings.Contains(c.ID, "/courts/") {
			// A court's party: each judge by name, and how many each
			// president appointed.
			if float64(len(c.List)) != c.Value {
				t.Errorf("%s names %d of %v", c.ID, len(c.List), c.Value)
			}
			each := map[string]int{}
			for _, item := range c.List {
				m := named.FindStringSubmatch(item)
				if m == nil || party[m[2]] != want {
					t.Errorf("%s: %q", c.ID, item)
					continue
				}
				each[m[2]]++
			}
			// "Appointed by Democratic presidents: 8 by Joseph R. Biden, 5 by
			// Barack Obama and 3 by William J. Clinton. Each judge, ..."
			_, counts, _ := strings.Cut(c.About, " presidents: ")
			counts, _, _ = strings.Cut(counts, ". Each ")
			told := 0
			for _, part := range strings.Split(strings.ReplaceAll(counts, " and ", ", "), ", ") {
				k, president, _ := strings.Cut(part, " by ")
				n, err := strconv.Atoi(k)
				if err != nil || each[president] != n {
					t.Errorf("%s: %q, %d named", c.ID, part, each[president])
				}
				told += n
			}
			if float64(told) != c.Value {
				t.Errorf("%s: its card counts %d of %v", c.ID, told, c.Value)
			}
			return
		}
		// The judges' pie: how many each president appointed.
		sum := 0
		for _, item := range c.List {
			m := counted.FindStringSubmatch(item)
			if m == nil || party[m[1]] != want {
				t.Errorf("%s: %q", c.ID, item)
				continue
			}
			n, _ := strconv.Atoi(m[2])
			sum += n
		}
		if float64(sum) != c.Value {
			t.Errorf("%s: its list holds %d, the slice %v", c.ID, sum, c.Value)
		}
	})
	// The courts of appeals' 26, the Supreme Court's and the Court of
	// International Trade's 4, and the judges' pie's 2 and 8.
	if lists != 26+4+2+8 {
		t.Errorf("%d lists of presidents", lists)
	}
}

// TestTheDistrictJudgesAreNamed: the district courts' judges are named
// under the rows of the Administrative Office's table, as many in each as
// its judgeships less its vacancies, but in the four districts where the
// directory lists one more or one fewer, which net to none; 649 in all,
// the 673 judgeships less the 24 vacant, as many by each president as the
// directory's export counts. Each district's card lists its judges, one to
// a line with the president who appointed them, as many by each president
// and party as its card says, and only the four have a note on why.
func TestTheDistrictJudgesAreNamed(t *testing.T) {
	rows := map[string]judicialDistrictCourt{}
	for _, d := range judicialDistricts {
		rows[d.Name] = d
	}
	extra := map[string]int{}
	net := 0
	for _, x := range judicialDiffer {
		d, ok := rows[x.District]
		if !ok || d.Territorial || x.Extra != 1 && x.Extra != -1 || x.Why == "" || len(x.Sources) == 0 || extra[x.District] != 0 {
			t.Errorf("%+v", x)
		}
		extra[x.District] = x.Extra
		net += x.Extra
	}
	if len(judicialDiffer) != 4 || net != 0 {
		t.Errorf("%d districts differ, by %d", len(judicialDiffer), net)
	}
	in := map[string][]judicialJudge{}
	by := map[string]int{}
	for _, j := range judicialDistrictNamed {
		if d, ok := rows[j.Court]; !ok || d.Territorial || j.Name == "" || judicialParty(j.President) == "" || j.kind() != "District courts" {
			t.Errorf("%+v", j)
		}
		in[j.Court] = append(in[j.Court], j)
		by[j.President]++
	}
	for _, d := range judicialDistricts {
		if d.Territorial {
			continue
		}
		if want := d.Judgeships - d.Vacant + extra[d.Name]; len(in[d.Name]) != want {
			t.Errorf("%s: %d named; %d judgeships, %d vacant, %+d on the directory", d.Name, len(in[d.Name]), d.Judgeships, d.Vacant, extra[d.Name])
		}
	}
	if len(judicialDistrictNamed) != judicialDistrict-judicialVacant {
		t.Errorf("%d district judges named, of %d judgeships less %d vacant", len(judicialDistrictNamed), judicialDistrict, judicialVacant)
	}
	// The export's district judges in active service by the president who
	// appointed them, each counted once.
	export := map[string]int{"Ronald Reagan": 5, "George H.W. Bush": 2, "William J. Clinton": 17, "George W. Bush": 58, "Barack Obama": 172, "Donald J. Trump": 212, "Joseph R. Biden": 183}
	if !maps.Equal(by, export) {
		t.Errorf("by president: %v, the export %v", by, export)
	}

	slugs := map[string]judicialDistrictCourt{}
	for _, d := range judicialDistricts {
		slugs[slug(d.Name)] = d
	}
	named := regexp.MustCompile(`^(.+) \(([^()]+)\)$`)
	clause := regexp.MustCompile(`(\d+) (?:appointed )?by (?:a )?(Democratic|Republican) presidents? \(([^()]+)\)`)
	cards := 0
	walk(judicial(), nil, func(c, _ *Node) {
		if !strings.HasPrefix(c.ID, "judicial-branch/courts/district-courts/") || len(c.Parts) > 0 {
			return
		}
		d, ok := slugs[c.ID[strings.LastIndex(c.ID, "/")+1:]]
		if !ok {
			t.Errorf("%s: no district", c.ID)
			return
		}
		cards++
		judges := in[d.Name]
		want := map[string]int{}
		for _, j := range judges {
			want[j.President]++
		}
		listed := map[string]int{}
		for _, item := range c.List {
			m := named.FindStringSubmatch(item)
			if m == nil || judicialParty(m[2]) == "" {
				t.Errorf("%s: %q", c.ID, item)
				continue
			}
			listed[m[2]]++
		}
		if len(c.List) != len(judges) || !maps.Equal(listed, want) {
			t.Errorf("%s lists %d, %v; named %d, %v", c.ID, len(c.List), listed, len(judges), want)
		}
		// "20 appointed by Democratic presidents (11 by Barack Obama, 7 by
		// Joseph R. Biden, 2 by William J. Clinton) and 1 by a Republican
		// president (George W. Bush)".
		switch len(judges) {
		case 0:
		case 1:
			j := judges[0]
			if !strings.Contains(c.About, fmt.Sprintf("was appointed by a %s president, %s.", judicialParty(j.President), j.President)) {
				t.Errorf("%s: %s", c.ID, c.About)
			}
		default:
			told, total := map[string]int{}, 0
			for _, m := range clause.FindAllStringSubmatch(c.About, -1) {
				k, _ := strconv.Atoi(m[1])
				total += k
				if k == 1 {
					told[m[3]]++
					continue
				}
				sub := 0
				for _, part := range strings.Split(m[3], ", ") {
					n, president, _ := strings.Cut(part, " by ")
					x, err := strconv.Atoi(n)
					if err != nil || judicialParty(president) != m[2] {
						t.Errorf("%s: %q", c.ID, part)
					}
					told[president] += x
					sub += x
				}
				if sub != k {
					t.Errorf("%s: %q adds to %d", c.ID, m[0], sub)
				}
			}
			if total != len(judges) || !maps.Equal(told, want) {
				t.Errorf("%s: its card counts %d, %v; named %v", c.ID, total, told, want)
			}
		}
		if (extra[d.Name] != 0) != (c.Note != "") {
			t.Errorf("%s: note %q", c.ID, c.Note)
		}
	})
	// The 91 district courts and the 3 judgeships shared.
	if cards != 94 {
		t.Errorf("%d district cards", cards)
	}
}
