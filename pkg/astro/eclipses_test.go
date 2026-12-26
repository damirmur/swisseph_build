package astro

import (
	"context"
	"testing"
	"time"
)

func TestComputeEclipses2026(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	evs := computeEclipses(start, end, time.UTC)
	want := []struct {
		date string
		typ  string
		kind string
	}{
		{"2026-02-17T12:11", EventEclipseSolar, EclipseAnnular},
		{"2026-03-03T11:33", EventEclipseLunar, EclipseTotal},
		{"2026-08-12T17:45", EventEclipseSolar, EclipseTotal},
		{"2026-08-28T04:12", EventEclipseLunar, EclipsePartial},
	}
	if len(evs) != len(want) {
		t.Fatalf("затмений %d, ожидалось %d: %+v", len(evs), len(want), evs)
	}
	for i, w := range want {
		e := evs[i]
		if e.Date != w.date || e.Type != w.typ || e.Aspect != w.kind {
			t.Errorf("событие %d: got {%s %s %s}, want {%s %s %s}", i, e.Date, e.Type, e.Aspect, w.date, w.typ, w.kind)
		}
		if len(e.Degrees) != 2 || e.Degrees[0] < 0 || e.Degrees[0] > 359 || e.Degrees[1] < 0 || e.Degrees[1] > 359 {
			t.Errorf("событие %d: странные долготы %v", i, e.Degrees)
		}
		if len(e.Planets) != 2 || e.Planets[0] != "0" || e.Planets[1] != "1" {
			t.Errorf("событие %d: планеты %v", i, e.Planets)
		}
	}
}

// Затмения в ComputeCalendar попадают в события и сортируются по дате.
func TestComputeCalendarHasEclipses(t *testing.T) {
	calc := NewCalculator("")
	defer calc.Close()
	start := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	res, err := calc.ComputeCalendar(context.Background(), start, end, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range res.Events {
		if e.Type == EventEclipseSolar || e.Type == EventEclipseLunar {
			got = append(got, e.Date+" "+e.Type)
		}
	}
	if len(got) != 2 || got[0] != "2026-02-17T12:11 eclS" || got[1] != "2026-03-03T11:33 eclL" {
		t.Fatalf("затмения в календаре: %v", got)
	}
}
