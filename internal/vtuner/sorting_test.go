package vtuner

import (
	"slices"
	"testing"

	"denon/internal/radiobrowser"
)

func names(nc []radiobrowser.NameCount) (out []string) {
	for _, n := range nc {
		out = append(out, n.Name)
	}
	return out
}

func TestSorting(t *testing.T) {
	in := []radiobrowser.NameCount{{Name: "The Netherlands"}, {Name: "sweden"}, {Name: "Norway"}, {Name: "Austria"}}
	if got, want := names(countriesByName(in)), []string{"Austria", "Netherlands", "Norway", "sweden"}; !slices.Equal(got, want) {
		t.Errorf("countries: %q", got)
	}
	if in[0].Name != "The Netherlands" {
		t.Error("input was modified")
	}

	st := stationsByName([]radiobrowser.Station{
		{Name: "Sveriges Radio P3"}, {Name: "Sveriges Radio P1", UUID: "a"}, {Name: "sveriges radio - P2"},
		{Name: " Sveriges Radio - P1", UUID: "b"}, {Name: "Östersund"}, {Name: "*Bandit"},
	})
	var got []string
	for _, s := range st {
		got = append(got, s.Name+s.UUID)
	}
	want := []string{"*Bandit", "Sveriges Radio P1a", " Sveriges Radio - P1b", "sveriges radio - P2", "Sveriges Radio P3", "Östersund"}
	if !slices.Equal(got, want) {
		t.Errorf("stations: %q", got)
	}
}
