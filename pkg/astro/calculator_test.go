package astro

import (
	"reflect"
	"testing"
)

// Гелиоцентрический режим не должен тянуть в выдачу Солнце, узлы и Лилит:
// SE возвращает для них нулевую долготу, и они портят графики и аспекты.
func TestHeliocentricPlanetIDs(t *testing.T) {
	got := GetHeliocentricPlanetIDs()
	want := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GetHeliocentricPlanetIDs = %v, ожидалось %v", got, want)
	}
	for _, id := range got {
		if id == 0 || id == 10 || id == 12 {
			t.Errorf("в гелиоцентрическом наборе не должно быть тела %d", id)
		}
	}
}

func TestPeriodFlagConstants(t *testing.T) {
	// Значения обязаны совпадать с swephexp.h (SEFLG_*).
	if FlagSwissEph != 2 || FlagMoshier != 4 || FlagHeliocentric != 8 || FlagSpeed != 256 {
		t.Fatalf("флаги SE разошлись с swephexp.h: %d %d %d %d",
			FlagSwissEph, FlagMoshier, FlagHeliocentric, FlagSpeed)
	}
}
