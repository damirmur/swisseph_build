package astro

import (
	"encoding/json"
	"reflect"
	"testing"
)

// chartLons собирает 10 планет (Солнце…Плутон) из долгот в порядке id 0..9.
func chartLons(lons ...float64) []PlanetPoint {
	out := make([]PlanetPoint, len(lons))
	for i, lon := range lons {
		out[i] = PlanetPoint{ID: i, Longitude: lon}
	}
	return out
}

// jonesFixtures — эталонные карты для всех 7 типов фигур Джонса.
// Долготы: Солнце, Луна, Меркурий, Венера, Марс, Юпитер, Сатурн, Уран, Нептун, Плутон.
var jonesFixtures = []struct {
	name      string
	lons      []float64
	typ       string
	base      string
	handle    string
	span      float64
	gap       float64
	gaps      []float64
	ambiguous []string
}{
	{
		name: "bundle", lons: []float64{10, 15, 20, 30, 40, 50, 60, 70, 80, 100},
		typ: JonesBundle, span: 90, gap: 270, ambiguous: []string{},
	},
	{
		name: "bowl", lons: []float64{0, 15, 30, 45, 60, 75, 90, 105, 120, 150},
		typ: JonesBowl, span: 150, gap: 210, ambiguous: []string{},
	},
	{
		name: "locomotive", lons: []float64{0, 25, 50, 75, 100, 125, 150, 175, 200, 205},
		typ: JonesLocomotive, span: 205, gap: 155, ambiguous: []string{},
	},
	{
		// Марс (310°) — ручка, остальные девять в дуге 155° (Чаша).
		name: "bucket_bowl", lons: []float64{15, 40, 22, 60, 310, 95, 130, 150, 170, 110},
		typ: JonesBucket, base: JonesBowl, handle: "Mars",
		span: 155, gap: 140, gaps: []float64{140, 65}, ambiguous: []string{},
	},
	{
		// Марс (295°) — ручка, база 195° (Локомотив).
		name: "bucket_locomotive", lons: []float64{0, 24, 48, 72, 295, 96, 120, 144, 170, 195},
		typ: JonesBucket, base: JonesLocomotive, handle: "Mars",
		span: 195, gap: 100, gaps: []float64{100, 65}, ambiguous: []string{},
	},
	{
		name: "seesaw", lons: []float64{0, 10, 20, 30, 40, 180, 190, 200, 210, 220},
		typ: JonesSeesaw, span: 220, gap: 140, ambiguous: []string{},
	},
	{
		name: "splash", lons: []float64{0, 36, 72, 108, 144, 180, 216, 252, 288, 324},
		typ: JonesSplash, span: 324, gap: 36, ambiguous: []string{},
	},
	{
		name: "splay", lons: []float64{0, 10, 20, 100, 110, 125, 205, 215, 295, 305},
		typ: JonesSplay, span: 280, gap: 80, ambiguous: []string{},
	},
	{
		// Занятая дуга 185° — в 5° от границы Bowl (180), сдвиг +10 даёт bowl.
		name: "ambiguous_bowl", lons: []float64{0, 15, 30, 45, 60, 80, 100, 125, 150, 185},
		typ: JonesLocomotive, span: 185, gap: 175, ambiguous: []string{JonesBowl},
	},
}

func TestJonesFigures(t *testing.T) {
	for _, f := range jonesFixtures {
		t.Run(f.name, func(t *testing.T) {
			set := DetectPatterns(chartLons(f.lons...))
			want := JonesFigure{
				Type:      f.typ,
				Base:      f.base,
				Handle:    f.handle,
				Span:      f.span,
				Gap:       f.gap,
				Gaps:      f.gaps,
				Ambiguous: f.ambiguous,
			}
			if !reflect.DeepEqual(set.Jones, want) {
				t.Fatalf("jones = %+v, ожидалось %+v", set.Jones, want)
			}
			if set.Schema != PatternsSchema {
				t.Fatalf("schema = %d, ожидалось %d", set.Schema, PatternsSchema)
			}
		})
	}
}

func TestJonesIgnoresNonPlanets(t *testing.T) {
	base := chartLons(jonesFixtures[3].lons...) // bucket_bowl
	withExtra := append([]PlanetPoint{}, base...)
	withExtra = append(withExtra,
		PlanetPoint{ID: 10, Longitude: 0},   // Mean Node
		PlanetPoint{ID: 11, Longitude: 180}, // North Node
		PlanetPoint{ID: 12, Longitude: 270}, // Lilith
		PlanetPoint{ID: 13, Longitude: 90},  // Osc. Apogee
		PlanetPoint{ID: 20, Longitude: 5},   // произвольный id вне 0–9
	)
	withExtra = append(withExtra, PlanetPoint{ID: 0, Longitude: 123}) // дубль Sun игнорируется
	got := DetectPatterns(withExtra)
	want := DetectPatterns(base)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("точки вне 0–9 повлияли на результат:\n got=%+v\nwant=%+v", got, want)
	}
}

func TestDetectPatternsTooFewBodies(t *testing.T) {
	set := DetectPatterns([]PlanetPoint{{ID: 0, Longitude: 10}, {ID: 1, Longitude: 20}})
	if set.Schema != PatternsSchema || set.Jones.Type != "" || len(set.Configurations) != 0 {
		t.Fatalf("неожиданный результат: %+v", set)
	}
	if set.Configurations == nil {
		t.Fatal("configurations должен быть пустым массивом, а не null")
	}
	if set.Jones.Ambiguous == nil {
		t.Fatal("ambiguous должен быть пустым массивом, а не null")
	}
}

func TestConfigurations(t *testing.T) {
	fixtures := []struct {
		name     string
		lons     []float64
		typ      string
		planets  []string
		apex     string
		sign     string
		strength float64
		count    int // сколько всего конфигураций ожидается в этой карте; 0 = одна
	}{
		{
			// Солнце 0°, Марс 92°, Сатурн 182°: квадрат с орбом 2 (0.6),
			// оппозиция с орбом 2 (0.5), квадрат Марс–Сатурн точный (1.0) → min 0.5.
			name: "t_square", lons: []float64{0, 320, 352, 102, 92, 149, 182, 350, 84, 66},
			typ: ConfigTSquare, planets: []string{"Sun", "Mars", "Saturn"},
			apex: "Mars", strength: 0.5,
		},
		{
			name: "grand_trine", lons: []float64{0, 120, 151, 320, 352, 240, 102, 149, 350, 84},
			typ: ConfigGrandTrine, planets: []string{"Sun", "Moon", "Jupiter"},
			strength: 1,
		},
		{
			name: "grand_cross", lons: []float64{0, 90, 352, 22, 180, 270, 232, 156, 68, 121},
			typ: ConfigGrandCross, planets: []string{"Sun", "Moon", "Mars", "Jupiter"},
			strength: 1, count: 5, // крест + 4 тау-квадрата
		},
		{
			// Марс 300° напротив Луны 120°, в секстиле к Солнцу 0° и Юпитеру 240°.
			name: "kite", lons: []float64{0, 120, 162, 224, 300, 240, 157, 291, 191, 73},
			typ: ConfigKite, planets: []string{"Sun", "Moon", "Mars", "Jupiter"},
			apex: "Mars", strength: 1, count: 2, // кайт + его большой трин
		},
		{
			// Солнце 0° — вершина: 150° к Луне (150°) и Марсу (210°), секстиль Луна–Марс.
			name: "yod", lons: []float64{0, 150, 245, 292, 210, 165, 112, 280, 180, 256},
			typ: ConfigYod, planets: []string{"Sun", "Moon", "Mars"},
			apex: "Sun", strength: 1,
		},
		{
			// Три планеты в Рыбах: разброс 15° → сила 1 - 15/30 = 0.5.
			name: "stellium", lons: []float64{335, 345, 350, 31, 108, 293, 304, 139, 131, 245},
			typ: ConfigStellium, planets: []string{"Sun", "Moon", "Mercury"},
			sign: "Pisces", strength: 0.5,
		},
	}
	for _, f := range fixtures {
		t.Run(f.name, func(t *testing.T) {
			set := DetectPatterns(chartLons(f.lons...))
			var found *Configuration
			for i := range set.Configurations {
				c := &set.Configurations[i]
				if c.Type == f.typ && reflect.DeepEqual(c.Planets, f.planets) &&
					c.Apex == f.apex && c.Sign == f.sign && c.Strength == f.strength {
					found = c
					break
				}
			}
			if found == nil {
				b, _ := json.Marshal(set.Configurations)
				t.Fatalf("не найдена конфигурация %s %v apex=%q sign=%q strength=%v; получено %s",
					f.typ, f.planets, f.apex, f.sign, f.strength, b)
			}
			wantCount := f.count
			if wantCount == 0 {
				wantCount = 1
			}
			if len(set.Configurations) != wantCount {
				b, _ := json.Marshal(set.Configurations)
				t.Fatalf("лишние/недостающие конфигурации: len=%d, ожидалось %d: %s",
					len(set.Configurations), wantCount, b)
			}
		})
	}
}

func TestGrandCrossContainsFourTSquares(t *testing.T) {
	set := DetectPatterns(chartLons(0, 90, 352, 22, 180, 270, 232, 156, 68, 121))
	cross, tsq := 0, 0
	for _, c := range set.Configurations {
		switch c.Type {
		case ConfigGrandCross:
			cross++
		case ConfigTSquare:
			tsq++
		}
	}
	if cross != 1 || tsq != 4 {
		t.Fatalf("grand_cross=%d t_square=%d, ожидалось 1 и 4", cross, tsq)
	}
}

func TestConfigurationsSortedAndCapped(t *testing.T) {
	// Крест даёт 1 крест + 4 тау-квадрата; лимит 2 обрезает и поднимает флаг.
	cfg := DefaultPatternConfig()
	cfg.MaxConfigurations = 2
	set := DetectPatternsWith(chartLons(0, 90, 352, 22, 180, 270, 232, 156, 68, 121), cfg)
	if !set.Truncated || len(set.Configurations) != 2 {
		t.Fatalf("truncated=%v len=%d, ожидалось true и 2", set.Truncated, len(set.Configurations))
	}
	for i := 1; i < len(set.Configurations); i++ {
		if set.Configurations[i-1].Strength < set.Configurations[i].Strength {
			t.Fatalf("нарушен порядок по силе: %+v", set.Configurations)
		}
	}
	// При равной силе крест идёт раньше своих тау-квадратов и не теряется при обрезке.
	if set.Configurations[0].Type != ConfigGrandCross {
		t.Fatalf("при лимите 2 первой должна остаться grand_cross: %+v", set.Configurations)
	}
}

func TestPatternThresholdBoundaries(t *testing.T) {
	// Каждая пара — на границе порога и на 0.01° за ней.
	cases := []struct {
		name        string
		lons        []float64
		typ         string
		checkBase   string
		checkHandle string
	}{
		{
			// Занятая дуга ровно 120° → bundle, 120.01° → bowl.
			name: "bundle_bowl", lons: []float64{0, 10, 20, 30, 40, 50, 60, 70, 80, 120},
			typ: JonesBundle,
		},
		{
			name: "bowl_locomotive", lons: []float64{0, 20, 40, 60, 80, 100, 120, 140, 160, 180},
			typ: JonesBowl,
		},
		{
			// Ровно 240° → locomotive, 240.01° → splay.
			name: "locomotive_splay", lons: []float64{0, 25, 50, 75, 100, 125, 150, 175, 200, 240},
			typ: JonesLocomotive,
		},
		{
			// Одна дуга ровно 60° считается большой → splay, 59.9° → splash.
			name: "splay_splash", lons: []float64{0, 33, 66, 100, 133, 166, 200, 233, 266, 300},
			typ: JonesSplay,
		},
		{
			// Ручка: пустоты ровно 50° и 100° (сумма 150°), база 210° → bucket.
			name: "bucket_min_gap_50", lons: []float64{0, 24, 48, 72, 96, 120, 144, 168, 210, 260},
			typ: JonesBucket, checkBase: JonesLocomotive, checkHandle: "Pluto",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			set := DetectPatterns(chartLons(c.lons...))
			fig := set.Jones
			if fig.Type != c.typ || fig.Base != c.checkBase || fig.Handle != c.checkHandle {
				t.Fatalf("на границе: %+v, ожидалось type=%s base=%s handle=%s",
					fig, c.typ, c.checkBase, c.checkHandle)
			}
		})
	}

	// Чуть за порогом — другой тип.
	outOfBoundary := []struct {
		name string
		lons []float64
		typ  string
	}{
		{"bundle_over_120", []float64{0, 10, 20, 30, 40, 50, 60, 70, 80, 120.01}, JonesBowl},
		{"bowl_over_180", []float64{0, 20, 40, 60, 80, 100, 120, 140, 160, 180.01}, JonesLocomotive},
		{"locomotive_over_240", []float64{0, 25, 50, 75, 100, 125, 150, 175, 200, 240.01}, JonesSplay},
		{"splash_gap_59_9", []float64{0, 33, 66, 100, 133, 166, 200, 233, 266, 300.1}, JonesSplash},
		// Ручка: пустота 49.9° < HandleMinGap (50) → уже не bucket, а splay.
		{"bucket_gap_49_9", []float64{0, 24, 48, 72, 96, 120, 144, 168, 210, 259.9}, JonesSplay},
		// Ручка: пустоты 50° и 99.9° — сумма 149.9° < HandleMinSum (150).
		{"bucket_sum_149_9", []float64{0, 24, 48, 72, 96, 120, 144, 168, 210.1, 260.1}, JonesSplay},
	}
	for _, c := range outOfBoundary {
		t.Run(c.name, func(t *testing.T) {
			got := DetectPatterns(chartLons(c.lons...)).Jones.Type
			if got != c.typ {
				t.Fatalf("за границей: type=%s, ожидалось %s", got, c.typ)
			}
		})
	}
}

func TestDetectPatternsWithCustomConfig(t *testing.T) {
	bowl := chartLons(jonesFixtures[1].lons...) // дуга 150°
	cfg := DefaultPatternConfig()
	cfg.BundleSpan, cfg.BowlSpan, cfg.LocomotiveSpan = 100, 140, 200
	got := DetectPatternsWith(bowl, cfg).Jones
	if got.Type != JonesLocomotive || got.Span != 150 {
		t.Fatalf("кастомные пороги: %+v, ожидался locomotive (span 150)", got)
	}

	// AmbiguousShift=0 отключает список пограничных типов.
	ambiguous := chartLons(jonesFixtures[8].lons...) // ambiguous_bowl
	cfg = DefaultPatternConfig()
	cfg.AmbiguousShift = 0
	got = DetectPatternsWith(ambiguous, cfg).Jones
	if got.Type != JonesLocomotive || len(got.Ambiguous) != 0 {
		t.Fatalf("AmbiguousShift=0: %+v, ожидался locomotive без ambiguous", got)
	}
	if got.Ambiguous == nil {
		t.Fatal("ambiguous должен быть пустым массивом, а не nil")
	}
}

func TestAspectJustOutOfOrb(t *testing.T) {
	// В t_square-фикстуре Марс сдвинут на 95.1°: квадрат Солнце–Марс в орб 5°
	// не попадает (5.1°), поэтому тау-квадрата с вершиной Марс быть не должно.
	lons := []float64{0, 320, 352, 102, 95.1, 149, 182, 350, 84, 66}
	set := DetectPatterns(chartLons(lons...))
	for _, c := range set.Configurations {
		if c.Type == ConfigTSquare && c.Apex == "Mars" {
			t.Fatalf("аспект за орбом дал тау-квадрат: %+v", c)
		}
	}
}

func TestPatternsJSONShape(t *testing.T) {
	set := DetectPatterns(chartLons(jonesFixtures[3].lons...)) // bucket_bowl
	b, err := json.Marshal(set)
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"schema":1,"jones":{"type":"bucket","base":"bowl","handle":"Mars","span":155,"gap":140,"gaps":[140,65],"ambiguous":[]},"configurations":[{"type":"t_square","planets":["Moon","Mars","Saturn"],"apex":"Moon","strength":1}]}`
	if string(b) != want {
		t.Fatalf("JSON\n got: %s\nwant: %s", b, want)
	}

	empty, _ := json.Marshal(DetectPatterns(chartLons(jonesFixtures[1].lons...))) // bowl без конфигураций
	const wantEmpty = `{"schema":1,"jones":{"type":"bowl","span":150,"gap":210,"ambiguous":[]},"configurations":[]}`
	if string(empty) != wantEmpty {
		t.Fatalf("JSON без конфигураций\n got: %s\nwant: %s", empty, wantEmpty)
	}
}
