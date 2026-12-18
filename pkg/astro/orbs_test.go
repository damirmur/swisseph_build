package astro

import "testing"

func TestAspectConfigsWithOrbs(t *testing.T) {
	cfgs := AspectConfigsWithOrbs([]float64{0, 45, 90, 90, 999, -1}, map[float64]float64{45: 2.5, 90: 8}, 3)
	if len(cfgs) != 3 {
		t.Fatalf("ожидалось 3 конфигурации, получено %d: %#v", len(cfgs), cfgs)
	}
	if cfgs[0].Angle != 0 || cfgs[0].Orb != 3 || cfgs[0].Name != "Conjunction" {
		t.Fatalf("соединение: %#v", cfgs[0])
	}
	if cfgs[1].Angle != 45 || cfgs[1].Orb != 2.5 || cfgs[1].Name != "Semisquare" {
		t.Fatalf("полуквадрат: %#v", cfgs[1])
	}
	if cfgs[2].Angle != 90 || cfgs[2].Orb != 8 || cfgs[2].Name != "Square" {
		t.Fatalf("квадрат: %#v", cfgs[2])
	}
}

func TestBuildAspectsWithCustomOrbsAndMinor(t *testing.T) {
	planets := []Position{
		{ID: 0, Name: "Sun", Longitude: 10},
		{ID: 1, Name: "Moon", Longitude: 57},     // 47° — полуквадрат 45° с орбом 2°
		{ID: 2, Name: "Mercury", Longitude: 100}, // 90° от Солнца — квадрат
	}
	cfgs := AspectConfigsWithOrbs([]float64{45, 90}, map[float64]float64{45: 2.5, 90: 9}, 0)
	got := buildAspectsWithConfigs(planets, cfgs)
	foundMinor := false
	for _, a := range got {
		if a.Planet1ID == 0 && a.Planet2ID == 1 && a.Type == "Semisquare" && a.Orb == 2 {
			foundMinor = true
		}
	}
	if !foundMinor {
		t.Fatalf("не найден полуквадрат с орбом 2°, аспекты: %#v", got)
	}
	// Без 45° в конфигурациях полуквадрат не должен находиться.
	gotMajorOnly := buildAspectsWithConfigs(planets, AspectConfigsForOrbs(map[float64]float64{90: 9}))
	for _, a := range gotMajorOnly {
		if a.Type == "Semisquare" {
			t.Fatalf("полуквадрат не должен находиться без 45°: %#v", a)
		}
	}
}

func TestBuildAspectsToHousePointsWithConfigs(t *testing.T) {
	planets := []Position{{ID: 0, Name: "Sun", Longitude: 10}}
	cusps := []Position{{ID: 101, Name: "Asc", Longitude: 52}} // 42° — полуквадрат 45° (орб 3°)
	cfgs := AspectConfigsForOrbs(map[float64]float64{45: 4})
	got := BuildAspectsToHousePointsWithConfigs(planets, cusps, cfgs)
	if len(got) != 1 || got[0].Type != "Semisquare" || got[0].Orb != 3 {
		t.Fatalf("аспект к куспиду: %#v", got)
	}
}

func TestPatternConfigWithOrbs(t *testing.T) {
	cfg := PatternConfigWithOrbs(map[float64]float64{0: 8, 60: 4, 90: 5, 120: 6, 150: 2, 180: 8})
	if len(cfg.AspectOrbs) != 6 {
		t.Fatalf("ожидалось 6 аспектов фигур: %#v", cfg.AspectOrbs)
	}
	for _, a := range cfg.AspectOrbs {
		if a.Angle == 150 && (a.Orb != 2 || a.Name != "Quincunx") {
			t.Fatalf("150°: %#v", a)
		}
		if a.Angle == 0 && a.Orb != 8 {
			t.Fatalf("0°: %#v", a)
		}
	}
	lons := []float64{0, 150, 245, 292, 210, 165, 112, 280, 180, 256}
	pts := chartLons(lons...)
	// С орбом 3° йод находится; без 150° в конфиге — нет.
	if set := DetectPatternsWithOrbs(pts, map[float64]float64{0: 6, 60: 4, 90: 5, 120: 6, 150: 3, 180: 4}); len(set.Configurations) == 0 {
		t.Fatalf("йод/конфигурации не найдены с орбисами профиля: %#v", set)
	}
	if set := DetectPatternsWithOrbs(pts, map[float64]float64{0: 6, 60: 4, 90: 5, 120: 6, 180: 4}); len(set.Configurations) != 0 {
		// без 150° йода нет, но другие конфигурации в фикстуре могут быть — проверяем именно йод
		for _, c := range set.Configurations {
			if c.Type == ConfigYod {
				t.Fatalf("йод не должен находиться без 150°: %#v", c)
			}
		}
	}
}
