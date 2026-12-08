package ipc

import (
	"slices"
	"testing"
)

func TestTheNightsOrderPlacesTheUsersFirstThenTheArchAgentsThenTheRest(t *testing.T) {
	s := ArchSleep{Order: []string{"wren", "gabriel"}, Sleepers: []Sleeper{
		{Name: "gabriel", Due: true},
		{Name: "raphael", Due: true},
		{Name: "wren", Job: true, Due: true},
		{Name: "finch", Job: true, Due: true},
		{Name: "owl", Job: true},
	}}
	for _, c := range []struct {
		name string
		own  bool
		want int
	}{{"wren", false, 0}, {"gabriel", true, 1}, {"raphael", true, 2}, {"finch", false, 3}, {"chain", false, 3}} {
		if got := s.Place(c.name, c.own); got != c.want {
			t.Errorf("%s: place %d, want %d", c.name, got, c.want)
		}
	}
	names := func(xs []Sleeper) []string {
		var n []string
		for _, x := range xs {
			n = append(n, x.Name)
		}
		return n
	}
	for name, want := range map[string][]string{
		"wren":    nil,
		"gabriel": {"wren"},
		"raphael": {"gabriel", "wren"},
		"chain":   {"gabriel", "raphael", "wren"},
	} {
		if got := names(s.Ahead(name, name == "gabriel" || name == "raphael")); !slices.Equal(got, want) {
			t.Errorf("ahead of %s: %v, want %v", name, got, want)
		}
	}
}
