package tests

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/damirmur/swisseph_build/pkg/astro"
)

func derivedCalc(t *testing.T) (*astro.Calculator, func()) {
	t.Helper()
	ephePath := os.Getenv("SE_EPHE_PATH")
	if ephePath == "" {
		ephePath, _ = filepath.Abs("../ephe")
	}
	if _, err := os.Stat(ephePath); err != nil {
		t.Skipf("каталог эфемерид %q не найден — тест пропущен", ephePath)
	}
	c := astro.NewCalculator(ephePath)
	return c, c.Close
}

func TestParseBodiesAndPoints(t *testing.T) {
	def, err := astro.ParseBodies("")
	if err != nil {
		t.Fatalf("default: %v", err)
	}
	if len(def) != 5 {
		t.Fatalf("по умолчанию ожидались Хирон + 4 астероида, получено %d", len(def))
	}
	all, err := astro.ParseBodies("default,vertex,fortune,spirit,asteroid:eros")
	if err != nil {
		t.Fatalf("bodies: %v", err)
	}
	seen := map[string]bool{}
	for _, b := range all {
		seen[b.Code] = true
	}
	for _, want := range []string{"chiron", "ceres", "pallas", "juno", "vesta", "vertex", "fortune", "spirit", "asteroid_433"} {
		if !seen[want] {
			t.Errorf("в наборе нет %q: %+v", want, all)
		}
	}
	// Голое «eros» — жребий Эроса; астероид Эрос — только с префиксом asteroid: или номером.
	lot, err := astro.ParseBodies("eros")
	if err != nil || len(lot) != 1 || lot[0].Category != "lot" {
		t.Errorf("eros должен быть жребием: %+v (%v)", lot, err)
	}
	ast, err := astro.ParseBodies("asteroid:eros")
	if err != nil || len(ast) != 1 || ast[0].Category != "extra_asteroid" || ast[0].Number != 433 {
		t.Errorf("asteroid:eros должен быть астероидом 433: %+v (%v)", ast, err)
	}
	if _, err := astro.ParseBodies("nonsense_body"); err == nil {
		t.Error("неизвестное тело должно давать ошибку")
	}
}

func TestNatalWithBodiesLotsAndVertex(t *testing.T) {
	calc, closeFn := derivedCalc(t)
	defer closeFn()
	bodies, err := astro.ParseBodies("default,vertex,fortune,spirit,asteroid:eros")
	if err != nil {
		t.Fatal(err)
	}
	birth := time.Date(1990, 5, 15, 9, 30, 0, 0, time.UTC) // 12:30 МСК
	nb, err := calc.ComputeNatalWithBodies(t.Context(), birth, 55.75, 37.62, "P", bodies, nil, astro.AspectOptions{}, false)
	if err != nil {
		t.Fatalf("расчёт: %v", err)
	}
	if nb.Sect != "day" && nb.Sect != "night" {
		t.Errorf("секта: %q", nb.Sect)
	}
	byCode := map[string]astro.PointPosition{}
	for _, p := range nb.Points {
		byCode[p.Code] = p
	}
	fort, okF := byCode["fortune"]
	spir, okS := byCode["spirit"]
	vert, okV := byCode["vertex"]
	if !okF || !okS || !okV {
		t.Fatalf("нет жребиев/Вертекса: %+v", nb.Points)
	}
	// Формулы жребиев: Fortune + Spirit = 2*Asc (mod 360).
	sum := astro.Norm360((fort.Longitude + spir.Longitude) / 2)
	asc := astro.Norm360(nb.Asc)
	if d := math.Abs(astro.Norm360(sum - asc)); d > 1e-6 && 360-d > 1e-6 {
		t.Errorf("Fortune+Spirit не сходятся с 2*Asc: %.6f vs %.6f (%.6f)", sum, asc, d)
	}
	if math.Abs(astro.Norm360(vert.Longitude-nb.Vertex)) > 1e-9 {
		t.Errorf("Вертекс не совпадает с ascmc[3]: %.6f vs %.6f", vert.Longitude, nb.Vertex)
	}
	if fort.Formula == "" || spir.Formula == "" {
		t.Error("у жребиев не заполнена формула")
	}
	if _, ok := byCode["asteroid_433"]; !ok {
		t.Error("нет астероида Эрос в points")
	}
	// Космограмма: жребии/Вертекс не считаются, тела остаются.
	nb2, err := calc.ComputeNatalWithBodies(t.Context(), birth, 55.75, 37.62, "P", bodies, nil, astro.AspectOptions{}, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range nb2.Points {
		if p.Category == "lot" || p.Category == "pseudo" {
			t.Errorf("в космограмме не должно быть %s (%s)", p.Code, p.Category)
		}
	}
	if len(nb2.Result.Houses) != 0 {
		t.Error("в космограмме не должно быть куспидов")
	}
}

func TestProfectionsCycle(t *testing.T) {
	calc, closeFn := derivedCalc(t)
	defer closeFn()
	birth := time.Date(1990, 5, 15, 9, 30, 0, 0, time.UTC)
	target := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	res, err := calc.ComputeProfections(t.Context(), birth, 55.75, 37.62, "P", target, 12)
	if err != nil {
		t.Fatalf("профекции: %v", err)
	}
	if res.Age != 36 {
		t.Errorf("возраст %d, ожидался 36", res.Age)
	}
	if res.House != 1 {
		t.Errorf("дом года %d, ожидался 1 (36 mod 12 + 1)", res.House)
	}
	if res.Lord != astro.TraditionalRuler(res.Sign) {
		t.Errorf("владыка года %d не соответствует знаку %d", res.Lord, res.Sign)
	}
	if len(res.Months) != 12 || len(res.Years) != 12 || len(res.Cycle) != 12 {
		t.Fatalf("таблицы: месяцы %d, годы %d, цикл %d", len(res.Months), len(res.Years), len(res.Cycle))
	}
	if res.Cycle[0].House != 1 || res.Cycle[11].House != 12 {
		t.Errorf("цикл должен идти от 1-го к 12-му дому")
	}
	if !res.YearFrom.Before(target) || !res.YearTo.After(target) {
		t.Errorf("целевая дата не внутри профекционного года: %v — %v", res.YearFrom, res.YearTo)
	}
}

func TestProgressionsAndDirections(t *testing.T) {
	calc, closeFn := derivedCalc(t)
	defer closeFn()
	birth := time.Date(1990, 5, 15, 9, 30, 0, 0, time.UTC)
	target := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	cfgs := []astro.AspectConfig{
		{Name: "Conjunction", Angle: 0, Orb: 1}, {Name: "Sextile", Angle: 60, Orb: 1},
		{Name: "Square", Angle: 90, Orb: 1}, {Name: "Trine", Angle: 120, Orb: 1}, {Name: "Opposition", Angle: 180, Orb: 1},
	}
	pr, err := calc.ComputeProgressions(t.Context(), birth, target, 55.75, 37.62, "P", cfgs)
	if err != nil {
		t.Fatalf("прогрессии: %v", err)
	}
	if math.Abs(pr.AgeYears-36.62) > 0.05 {
		t.Errorf("возраст прогрессии %.2f", pr.AgeYears)
	}
	if pr.MoonPhase == "" || pr.ProgressedSun == 0 {
		t.Errorf("нет фазы/Солнца прогрессии")
	}
	// Солнечная дуга = прогрессивное Солнце − натальное.
	wantArc := astro.Norm360(pr.ProgressedSun - pr.NatalSunLon)
	if math.Abs(astro.Norm360(pr.SolarArc-wantArc)) > 1e-6 {
		t.Errorf("солнечная дуга %.4f, ожидалась %.4f", pr.SolarArc, wantArc)
	}
	ev, err := calc.ComputeProgressedEvents(t.Context(), birth, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2028, 1, 1, 0, 0, 0, 0, time.UTC), 55.75, 37.62, "P", nil, []int{0, 1}, cfgs)
	if err != nil {
		t.Fatalf("события прогрессий: %v", err)
	}
	if len(ev) == 0 {
		t.Error("ожидались точные события прогрессий за 2 года")
	}
	for _, e := range ev {
		if e.Date.Year() < 2026 || e.Date.Year() > 2028 {
			t.Errorf("событие вне окна: %v", e.Date)
		}
	}
	// Дирекции: ключ Птолемея = 1°/год.
	dr, err := calc.ComputeDirections(t.Context(), birth, target, 55.75, 37.62, "P", "ptolemy", cfgs)
	if err != nil {
		t.Fatalf("дирекции: %v", err)
	}
	if math.Abs(dr.Arc-pr.AgeYears) > 1e-9 {
		t.Errorf("дуга Птолемея %.4f ≠ возрасту %.4f", dr.Arc, pr.AgeYears)
	}
	solar, err := calc.ComputeDirections(t.Context(), birth, target, 55.75, 37.62, "P", "solar_arc", cfgs)
	if err != nil {
		t.Fatalf("солнечные дуги: %v", err)
	}
	arcDiff := math.Abs(astro.Norm360(solar.Arc - pr.SolarArc))
	if arcDiff > 180 {
		arcDiff = 360 - arcDiff
	}
	if arcDiff > 0.01 {
		t.Errorf("солнечная дуга дирекций %.4f ≠ прогрессивной %.4f", solar.Arc, pr.SolarArc)
	}
}

func TestCompositeDavisonAndMidpoints(t *testing.T) {
	calc, closeFn := derivedCalc(t)
	defer closeFn()
	a := astro.ChartInput{Time: time.Date(1990, 5, 15, 9, 30, 0, 0, time.UTC), Lat: 55.75, Lon: 37.62}
	b := astro.ChartInput{Time: time.Date(1992, 8, 20, 4, 0, 0, 0, time.UTC), Lat: 48.2, Lon: 16.37}
	cfgs := []astro.AspectConfig{{Name: "Conjunction", Angle: 0, Orb: 6}}
	comp, err := calc.ComputeComposite(t.Context(), a, b, "P", cfgs)
	if err != nil {
		t.Fatalf("композит: %v", err)
	}
	if len(comp.Planets) < 10 || len(comp.Houses) != 12 {
		t.Fatalf("композит: планет %d, домов %d", len(comp.Planets), len(comp.Houses))
	}
	if comp.Method != "composite" {
		t.Errorf("метод %q", comp.Method)
	}
	// Середина Луны композита — середина короткой дуги лун обоих наталов.
	na, _ := calc.ComputeNatal(t.Context(), a.Time, a.Lat, a.Lon, "P")
	nb, _ := calc.ComputeNatal(t.Context(), b.Time, b.Lat, b.Lon, "P")
	var moonA, moonB float64
	for _, p := range na.Planets {
		if p.ID == 1 {
			moonA = p.Longitude
		}
	}
	for _, p := range nb.Planets {
		if p.ID == 1 {
			moonB = p.Longitude
		}
	}
	for _, p := range comp.Planets {
		if p.ID == 1 {
			if want := astro.MidpointLon(moonA, moonB); astro.MidpointArc(p.Longitude, want) > 1e-6 {
				t.Errorf("Луна композита %.4f ≠ середине %.4f", p.Longitude, want)
			}
		}
	}
	dav, err := calc.ComputeDavison(t.Context(), a, b, "P", cfgs)
	if err != nil {
		t.Fatalf("Дэвисон: %v", err)
	}
	if dav.Method != "davison" || !dav.Moment.Equal(a.Time.Add(b.Time.Sub(a.Time)/2)) {
		t.Errorf("момент Дэвисона: %v", dav.Moment)
	}
	if dav.Lat <= 0 || dav.Lon <= 0 {
		t.Errorf("место Дэвисона: %.3f, %.3f", dav.Lat, dav.Lon)
	}
	mp, err := calc.ComputeMidpoints(t.Context(), a.Time, a.Lat, a.Lon, "P", 0, 1.5, true)
	if err != nil {
		t.Fatalf("средние точки: %v", err)
	}
	if mp.Count != 66 || len(mp.Points) != 66 {
		t.Errorf("средних точек %d/%d, ожидалось 66 (12 точек = 10 планет + Asc + MC)", mp.Count, len(mp.Points))
	}
	if mp.Focus != "Sun" || len(mp.Tree) == 0 || len(mp.Pictures) == 0 {
		t.Errorf("дерево/картины пусты: focus=%q tree=%d pictures=%d", mp.Focus, len(mp.Tree), len(mp.Pictures))
	}
	for _, p := range mp.Pictures {
		if p.Orb > 1.5 {
			t.Errorf("картина вне орбиса: %+v", p)
		}
	}
	for _, h := range mp.Tree {
		if h.Orb > 1.5 {
			t.Errorf("дерево средней точки вне орбиса: %+v", h)
		}
	}
}
