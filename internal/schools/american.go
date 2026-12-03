package schools

import (
	"fmt"

	"github.com/irie-people/irie/internal/brand"
)

// American Pie is Irie People's overarching graph
// (docs/proposals/american-pie.md): America cut into the twelve slices of
// the owner's sketch, in its words and clockwise from its top, each
// opening into smaller pies as Common Schools' do. A slice is built once
// its own file puts its pie in built; the others are drawn grey, planned.

// PieSlices are the sketch's twelve slices, clockwise from its top.
var PieSlices = []string{
	"Legislative branch", "Judicial branch", "Executive branch", "Manufactured racism",
	"American culture", "Race", "Drugs, legal and federal", "Historical life-changing events",
	"Industrial military complex", "Politics", "Education", "Moral shifts through time",
}

// built are the built slices' pies, by the sketch's names. Each slice's
// own file adds its pie in an init, and its sources to pieSources, so
// slices built side by side never edit the same line. A slice's pie has
// the id slug(name), and every id under it starts with that and a slash.
var built = map[string]func() *Node{}

// pieSources are the built slices' sources, which AllSources lists.
var pieSources []Source

// PieLenses are American Pie's pies: one, the whole pie, whose slices
// open into the rest.
func PieLenses() []Lens {
	return []Lens{{ID: "american-pie", Name: "American Pie", Root: americanPie()}}
}

func americanPie() *Node {
	root := &Node{ID: "american-pie", Name: "American Pie", Unit: "subjects", Every: true,
		Title: "American Pie: America, in twelve slices",
		About: "America at the centre, cut into twelve slices: the slices of " + brand.Name + " People's sketch, in its words, clockwise from its top. Each built slice opens into smaller pies, as Common Schools does, and every figure names its source."}
	n := 0
	for _, name := range PieSlices {
		s := &Node{ID: slug(name), Name: name, Figure: "Planned", Planned: true,
			About: "Planned: a slice still to be researched and graphed, every figure from a named public source."}
		if build, ok := built[name]; ok {
			s = build()
			n++
		}
		s.Value = 1
		root.Parts = append(root.Parts, s)
	}
	root.Figure = fmt.Sprintf("%d slices", len(PieSlices))
	if n < len(PieSlices) {
		root.Figure += fmt.Sprintf(", %d built", n)
		root.About += " The grey slices are planned."
	}
	return root
}

func init() { built["Education"] = education }

// education is Common Schools' five pies, each named as its choice is.
func education() *Node {
	n := &Node{ID: "education", Name: "Education", Unit: "subjects",
		Title: "Education: Common Schools, America's public schools",
		About: "Common Schools: America's public schools in five pies. How they began, with the land Congress gave the states for their schools and the laws that began them, word for word; what the buildings need, and how far districts fall short; the full-size school buses; church and state, from the Supreme Court's decisions on religion in public schools; and the school week in grades 1 to 4, by the hours their teachers gave each subject."}
	for _, l := range Lenses() {
		r := l.Root
		r.Name, r.Value = l.Name, 1
		n.Parts = append(n.Parts, r)
	}
	n.Figure = fmt.Sprintf("Common Schools, in %d pies", len(n.Parts))
	return n
}
