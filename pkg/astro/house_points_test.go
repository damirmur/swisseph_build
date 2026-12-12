package astro

import (
	"reflect"
	"testing"
)

func TestHousePointIDAndName(t *testing.T) {
	cases := []struct {
		house int
		id    int
		name  string
	}{
		{1, 101, "Asc"},
		{4, 104, "IC"},
		{7, 107, "Ds"},
		{10, 110, "Mc"},
		{12, 112, "XII"},
	}
	for _, c := range cases {
		if got := HousePointID(c.house); got != c.id {
			t.Errorf("HousePointID(%d) = %d, ожидалось %d", c.house, got, c.id)
		}
		if got := HousePointName(c.house); got != c.name {
			t.Errorf("HousePointName(%d) = %q, ожидалось %q", c.house, got, c.name)
		}
		if h, ok := IsHousePointID(c.id); !ok || h != c.house {
			t.Errorf("IsHousePointID(%d) = (%d,%v), ожидалось (%d,true)", c.id, h, ok, c.house)
		}
	}
	if _, ok := IsHousePointID(0); ok {
		t.Error("IsHousePointID(0) не должен распознаваться как куспид")
	}
	if _, ok := IsHousePointID(113); ok {
		t.Error("IsHousePointID(113) не должен распознаваться как куспид")
	}
}

func TestBuildHousePoints(t *testing.T) {
	houses := []House{
		{Number: 1, Longitude: 10},
		{Number: 2, Longitude: 40},
		{Number: 10, Longitude: 280},
	}
	got := BuildHousePoints(houses, []int{10, 1, 1, 5, 0, 13})
	want := []Position{
		{ID: 101, Name: "Asc", Longitude: 10},
		{ID: 110, Name: "Mc", Longitude: 280},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("BuildHousePoints = %#v, ожидалось %#v", got, want)
	}
	if got := BuildHousePoints(nil, []int{1}); got != nil {
		t.Errorf("без домов ожидался nil, получено %#v", got)
	}
}

func TestBuildAspectsToHousePoints(t *testing.T) {
	planets := []Position{{ID: 0, Name: "Sun", Longitude: 10}}
	cusps := []Position{
		{ID: 101, Name: "Asc", Longitude: 12},
		{ID: 102, Name: "II", Longitude: 40},
	}
	got := BuildAspectsToHousePoints(planets, cusps)
	if len(got) != 1 {
		t.Fatalf("ожидался один аспект, получено %d: %#v", len(got), got)
	}
	a := got[0]
	if a.Planet1ID != 0 || a.Planet2ID != 101 || a.Planet1 != "Sun" || a.Planet2 != "Asc" || a.Type != "Conjunction" {
		t.Fatalf("неожиданный аспект: %#v", a)
	}
	if a.Orb != 2 {
		t.Fatalf("орб = %v, ожидалось 2", a.Orb)
	}
}

func TestApplyFilterKeepsHouseAspects(t *testing.T) {
	res := &AstroResult{
		Aspects: []Aspect{
			{Planet1ID: 0, Planet2ID: 1, Planet1: "Sun", Planet2: "Moon", Type: "Conjunction", Orb: 1},
			{Planet1ID: 0, Planet2ID: 101, Planet1: "Sun", Planet2: "Asc", Type: "Conjunction", Orb: 2},
			{Planet1ID: 0, Planet2ID: 102, Planet1: "Sun", Planet2: "II", Type: "Sextile", Orb: 1},
			{Planet1ID: 3, Planet2ID: 110, Planet1: "Venus", Planet2: "Mc", Type: "Square", Orb: 1},
			{Planet1ID: 3, Planet2ID: 102, Planet1: "Venus", Planet2: "II", Type: "Trine", Orb: 1},
		},
	}
	orb := 3.0
	res.ApplyFilter(FilterConfig{
		MaxOrb:      &orb,
		Planets:     map[string]bool{"Sun": true},
		HousePoints: map[int]bool{1: true, 10: true},
	})
	got := make([]int, 0, len(res.Aspects))
	for _, a := range res.Aspects {
		got = append(got, a.Planet2ID)
	}
	// Луна и Венера отсечены планетным фильтром, куспид II — фильтром домов.
	want := []int{101}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("после фильтра остались %v, ожидалось %v", got, want)
	}
}

func TestApplyFilterWithoutHousePointsKeepsCusps(t *testing.T) {
	res := &AstroResult{
		Aspects: []Aspect{
			{Planet1ID: 0, Planet2ID: 101, Planet1: "Sun", Planet2: "Asc", Type: "Conjunction", Orb: 2},
		},
	}
	res.ApplyFilter(FilterConfig{Planets: map[string]bool{"Sun": true}})
	if len(res.Aspects) != 1 {
		t.Fatalf("аспект к куспиду не должен отсекаться планетным фильтром: %#v", res.Aspects)
	}
}
