package astro

import (
	"fmt"
	"testing"
)

// Направление применения аспекта для обеих сторон (±угол): раньше для
// 360-angle знак applying инвертировался.
func TestAspectsOuterToInnerApplyingBothSides(t *testing.T) {
	inner := []Position{{ID: 0, Longitude: 0, Speed: 0}}
	cfgs := []AspectConfig{{Name: "Sextile", Angle: 60, Orb: 1}}
	cases := []struct {
		name     string
		outerLon float64
		speed    float64
		want     bool // applying
		ok       bool
	}{
		{"сближается со стороны +60", 59, 1, true, true},
		{"расходится от +60", 61, 1, false, true},
		{"сближается со стороны −60 (300°)", 299, 1, true, true},
		{"расходится от −60 (300°)", 301, 1, false, true},
		{"ретроградная сближается с +60", 61, -1, true, true},
	}
	for _, c := range cases {
		outer := []Position{{ID: 1, Longitude: Norm360(c.outerLon), Speed: c.speed}}
		got := aspectsOuterToInner(outer, inner, cfgs, true)
		if c.ok && len(got) == 0 {
			t.Errorf("%s: аспект не найден", c.name)
			continue
		}
		if len(got) > 0 && got[0].Applying != c.want {
			t.Errorf("%s: applying=%v, ожидалось %v (orb %.2f)", c.name, got[0].Applying, c.want, got[0].Orb)
		}
	}
}

func TestParseBodiesLargeAsteroidNumbers(t *testing.T) {
	for _, tok := range []string{"1181", "asteroid:1181", "136199"} {
		list, err := ParseBodies(tok)
		if err != nil {
			t.Fatalf("%s: %v", tok, err)
		}
		if len(list) != 1 || list[0].Category != "extra_asteroid" {
			t.Fatalf("%s: получено %+v", tok, list)
		}
		n := list[0].Number
		if tok == "1181" || tok == "asteroid:1181" {
			if n != 1181 {
				t.Errorf("%s: номер искажён до %d", tok, n)
			}
		} else if n != 136199 {
			t.Errorf("%s: номер искажён до %d", tok, n)
		}
		if list[0].ID != ExtraAsteroidID(n) {
			t.Errorf("%s: id=%d, ожидался %d", tok, list[0].ID, ExtraAsteroidID(n))
		}
	}
	// Голое имя «eros» остаётся жребием Эроса, астероид — только с префиксом/номером.
	lot, _ := ParseBodies("eros")
	if len(lot) != 1 || lot[0].Category != "lot" {
		t.Errorf("eros должен быть жребием: %+v", lot)
	}
	ast, _ := ParseBodies("asteroid:eros")
	if len(ast) != 1 || ast[0].Number != 433 {
		t.Errorf("asteroid:eros должен быть астероидом 433: %+v", ast)
	}
	_ = fmt.Sprint(ExtraAsteroidID(433))
}
