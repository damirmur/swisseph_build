package astro

import (
	"math"
	"sort"
	"strconv"
	"strings"
)

// PatternsSchema — версия правил распознавания фигур. Поднимать при смене
// порогов или состава конфигураций: JSON попадает в промпты и кэши.
const PatternsSchema = 1

// PatternConfig — пороги фигур Джонса и аспектных конфигураций.
// Углы — в градусах; значения по умолчанию задаёт DefaultPatternConfig.
type PatternConfig struct {
	// Фигуры Джонса (распределение 10 планет по эклиптике).
	BundleSpan     float64 // занятая дуга <= порога → Bundle (Связка)
	BowlSpan       float64 // ... → Bowl (Чаша)
	LocomotiveSpan float64 // ... → Locomotive (Локомотив)
	SplashGap      float64 // все дуги < порога → Splash (Разброс)
	HandleMinGap   float64 // минимальная пустота по обе стороны ручки Ведра
	HandleMinSum   float64 // сумма двух пустот вокруг ручки
	HandleBaseSpan float64 // максимальная дуга базы (9 планет) под ручкой
	SeesawSpan     float64 // максимальная дуга группы Качелей
	SeesawSkew     float64 // допустимое отклонение центров групп от 180°
	AmbiguousShift float64 // сдвиг порогов для списка ambiguous

	// Аспектные конфигурации.
	StelliumMin       int            // минимум планет в одном знаке
	AspectOrbs        []AspectConfig // аспекты и орбы (включая Quincunx 150° для йода)
	MaxConfigurations int            // предел длины configurations; 0 — без предела
}

// DefaultPatternConfig возвращает пороги по умолчанию. Новый срез при каждом
// вызове, чтобы вызывающий мог менять конфиг без влияния на другие расчёты.
func DefaultPatternConfig() PatternConfig {
	return PatternConfig{
		BundleSpan:     120,
		BowlSpan:       180,
		LocomotiveSpan: 240,
		SplashGap:      60,
		HandleMinGap:   50,
		HandleMinSum:   150,
		HandleBaseSpan: 240,
		SeesawSpan:     120,
		SeesawSkew:     30,
		AmbiguousShift: 10,
		StelliumMin:    3,
		AspectOrbs: []AspectConfig{
			{Name: "Conjunction", Angle: 0, Orb: 6},
			{Name: "Sextile", Angle: 60, Orb: 4},
			{Name: "Square", Angle: 90, Orb: 5},
			{Name: "Trine", Angle: 120, Orb: 6},
			{Name: "Quincunx", Angle: 150, Orb: 3},
			{Name: "Opposition", Angle: 180, Orb: 4},
		},
		MaxConfigurations: 12,
	}
}

// PatternConfigWithOrbs — конфиг фигур с орбисами из карты angle→orb.
// Пустая карта — DefaultPatternConfig; иначе AspectOrbs строится из ключей
// карты (углы без записи не считаются, поэтому 150° можно отключить).
func PatternConfigWithOrbs(orbs map[float64]float64) PatternConfig {
	cfg := DefaultPatternConfig()
	if len(orbs) == 0 {
		return cfg
	}
	if cfgs := AspectConfigsForOrbs(orbs); len(cfgs) > 0 {
		cfg.AspectOrbs = cfgs
	}
	return cfg
}

// PatternSet — результат распознавания фигур натальной карты.
// Формат стабильный: вставляется в промпты как компактный JSON.
type PatternSet struct {
	Schema         int             `json:"schema"`
	Jones          JonesFigure     `json:"jones"`
	Configurations []Configuration `json:"configurations"`
	Truncated      bool            `json:"truncated,omitempty"`
}

// JonesFigure — тип распределения планет по эклиптике (одна фигура на карту).
// Для bucket заполняются Base, Handle и Gaps; при пограничных значениях
// Ambiguous перечисляет типы, в которые карта попадает при сдвиге порогов.
type JonesFigure struct {
	Type      string    `json:"type"`
	Base      string    `json:"base,omitempty"`
	Handle    string    `json:"handle,omitempty"`
	Span      float64   `json:"span"`
	Gap       float64   `json:"gap"`
	Gaps      []float64 `json:"gaps,omitempty"`
	Ambiguous []string  `json:"ambiguous"`
}

// Configuration — аспектная конфигурация (может быть несколько на карту).
type Configuration struct {
	Type     string   `json:"type"`
	Planets  []string `json:"planets"`
	Apex     string   `json:"apex,omitempty"`
	Sign     string   `json:"sign,omitempty"`
	Strength float64  `json:"strength"`
}

// Виды фигур Джонса.
const (
	JonesSplash     = "splash"
	JonesSplay      = "splay"
	JonesBundle     = "bundle"
	JonesBowl       = "bowl"
	JonesLocomotive = "locomotive"
	JonesBucket     = "bucket"
	JonesSeesaw     = "seesaw"
)

// Виды аспектных конфигураций.
const (
	ConfigStellium   = "stellium"
	ConfigTSquare    = "t_square"
	ConfigGrandTrine = "grand_trine"
	ConfigGrandCross = "grand_cross"
	ConfigKite       = "kite"
	ConfigYod        = "yod"
)

var jonesOrder = []string{
	JonesSplash, JonesSplay, JonesBundle, JonesBowl, JonesLocomotive, JonesBucket, JonesSeesaw,
}

// configurationOrder — приоритет типов при равной силе: составные фигуры
// раньше вложенных (крест раньше своих тау-квадратов, кайт — раньше трина).
var configurationOrder = []string{
	ConfigGrandCross, ConfigKite, ConfigGrandTrine, ConfigYod, ConfigTSquare, ConfigStellium,
}

var configurationRank = func() map[string]int {
	m := make(map[string]int, len(configurationOrder))
	for i, t := range configurationOrder {
		m[t] = i
	}
	return m
}()

// patternBody — планета 0–9 с нормализованной долготой.
type patternBody struct {
	id  int
	lon float64
}

// patternBodies оставляет только тела 0–9 (Солнце…Плутон): узлы, Лилит и
// прочие точки в фигуры не входят. Дубликаты id отбрасываются (берётся первый),
// результат отсортирован по id.
func patternBodies(planets []PlanetPoint) []patternBody {
	seen := make(map[int]bool, 10)
	out := make([]patternBody, 0, 10)
	for _, p := range planets {
		if p.ID < 0 || p.ID > 9 || seen[p.ID] {
			continue
		}
		lon := math.Mod(p.Longitude, 360)
		if lon < 0 {
			lon += 360
		}
		seen[p.ID] = true
		out = append(out, patternBody{id: p.ID, lon: lon})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].id < out[j].id })
	return out
}

// DetectPatterns — то же, что DetectPatternsWith с порогами по умолчанию.
func DetectPatterns(planets []PlanetPoint) PatternSet {
	return DetectPatternsWith(planets, DefaultPatternConfig())
}

// DetectPatternsWithOrbs — то же с орбисами фигур из профиля.
func DetectPatternsWithOrbs(planets []PlanetPoint, orbs map[float64]float64) PatternSet {
	return DetectPatternsWith(planets, PatternConfigWithOrbs(orbs))
}

// DetectPatternsWith распознаёт фигуру Джонса и аспектные конфигурации.
// Вход — планеты натальной карты (используются только id 0–9).
func DetectPatternsWith(planets []PlanetPoint, cfg PatternConfig) PatternSet {
	bodies := patternBodies(planets)
	set := PatternSet{
		Schema:         PatternsSchema,
		Jones:          JonesFigure{Ambiguous: []string{}},
		Configurations: make([]Configuration, 0),
	}
	if len(bodies) < 3 {
		return set
	}
	set.Jones = detectJones(bodies, cfg)
	set.Configurations = detectConfigurations(bodies, cfg)
	if cfg.MaxConfigurations > 0 && len(set.Configurations) > cfg.MaxConfigurations {
		set.Configurations = set.Configurations[:cfg.MaxConfigurations]
		set.Truncated = true
	}
	return set
}

// --- Фигуры Джонса ----------------------------------------------------------

// jonesCandidate — внутреннее представление классификации (id вместо имени).
type jonesCandidate struct {
	typ    string
	base   string
	handle int // -1, если ручки нет
	span   float64
	gap    float64
	gaps   []float64 // только bucket: две пустоты вокруг ручки [большая, меньшая]
}

// roundTo округляет до decimals знаков и убирает -0.
func roundTo(v float64, decimals int) float64 {
	p := math.Pow(10, float64(decimals))
	r := math.Round(v*p) / p
	if r == 0 {
		return 0
	}
	return r
}

// jonesGaps считает дуги между соседними планетами (сумма ровно 360°).
// Тела должны быть отсортированы по долготе.
func jonesGaps(bodies []patternBody) []float64 {
	n := len(bodies)
	gaps := make([]float64, n)
	for i := 0; i < n; i++ {
		next := bodies[(i+1)%n].lon
		if i == n-1 {
			next += 360
		}
		gaps[i] = next - bodies[i].lon
	}
	return gaps
}

// jonesMaxGap возвращает максимальную дугу между соседними телами.
func jonesMaxGap(bodies []patternBody) float64 {
	gaps := jonesGaps(bodies)
	maxGap := 0.0
	for _, g := range gaps {
		if g > maxGap {
			maxGap = g
		}
	}
	return maxGap
}

// groupArc — дуга и середина группы тел from..to включительно по кругу
// вперёд (индексы в отсортированном по долготе массиве).
func groupArc(bodies []patternBody, from, to int) (span, center float64, count int) {
	n := len(bodies)
	first := bodies[from].lon
	prev := first
	last := first
	count = 1
	i := from
	for i != to {
		i = (i + 1) % n
		lon := bodies[i].lon
		for lon < prev {
			lon += 360
		}
		prev = lon
		last = lon
		count++
	}
	span = last - first
	center = math.Mod((first+last)/2, 360)
	return span, center, count
}

// classifyJones — классификация без имён и округления.
func classifyJones(bodies []patternBody, cfg PatternConfig) jonesCandidate {
	n := len(bodies)
	sorted := make([]patternBody, n)
	copy(sorted, bodies)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].lon != sorted[j].lon {
			return sorted[i].lon < sorted[j].lon
		}
		return sorted[i].id < sorted[j].id
	})
	gaps := jonesGaps(sorted)
	maxGap := 0.0
	for _, g := range gaps {
		if g > maxGap {
			maxGap = g
		}
	}
	span := 360 - maxGap

	// Ведро проверяется раньше общих правил: 9 планет базы + одна ручка в пустоте.
	if handleIdx, base := findBucketHandle(sorted, gaps, cfg); handleIdx >= 0 {
		prevGap := gaps[(handleIdx-1+n)%n]
		nextGap := gaps[handleIdx]
		g1, g2 := prevGap, nextGap
		if g2 > g1 {
			g1, g2 = g2, g1
		}
		baseType := JonesLocomotive
		if base <= cfg.BowlSpan {
			baseType = JonesBowl
		}
		return jonesCandidate{
			typ:    JonesBucket,
			base:   baseType,
			handle: sorted[handleIdx].id,
			span:   base,
			gap:    g1,
			gaps:   []float64{g1, g2},
		}
	}

	bigGaps := make([]int, 0, n)
	for i, g := range gaps {
		if g >= cfg.SplashGap {
			bigGaps = append(bigGaps, i)
		}
	}
	// Нет больших пустот — равномерный разброс.
	if len(bigGaps) == 0 {
		return jonesCandidate{typ: JonesSplash, handle: -1, span: span, gap: maxGap}
	}
	// Одна большая пустота — компактная фигура по занятой дуге.
	if len(bigGaps) == 1 {
		typ := JonesSplay
		switch {
		case span <= cfg.BundleSpan:
			typ = JonesBundle
		case span <= cfg.BowlSpan:
			typ = JonesBowl
		case span <= cfg.LocomotiveSpan:
			typ = JonesLocomotive
		}
		return jonesCandidate{typ: typ, handle: -1, span: span, gap: maxGap}
	}
	// Две пустоты — Качели, если группы примерно напротив; иначе Пучок.
	if len(bigGaps) == 2 {
		i1, i2 := bigGaps[0], bigGaps[1]
		if i1 > i2 {
			i1, i2 = i2, i1
		}
		spanA, centerA, countA := groupArc(sorted, (i1+1)%n, i2)
		spanB, centerB, countB := groupArc(sorted, (i2+1)%n, i1)
		if countA > 0 && countB > 0 && spanA <= cfg.SeesawSpan && spanB <= cfg.SeesawSpan {
			d := math.Abs(centerA - centerB)
			if d > 180 {
				d = 360 - d
			}
			if math.Abs(d-180) <= cfg.SeesawSkew {
				return jonesCandidate{typ: JonesSeesaw, handle: -1, span: span, gap: maxGap}
			}
		}
	}
	return jonesCandidate{typ: JonesSplay, handle: -1, span: span, gap: maxGap}
}

// findBucketHandle ищет планету-ручку: обе соседние пустоты >= HandleMinGap,
// их сумма >= HandleMinSum, а оставшиеся 9 планет укладываются в HandleBaseSpan.
// Из нескольких кандидатов берётся максимальная сумма пустот, затем меньший id.
// Возвращает индекс в sorted (-1, если ручки нет) и дугу базы.
func findBucketHandle(sorted []patternBody, gaps []float64, cfg PatternConfig) (int, float64) {
	n := len(sorted)
	if n < 4 {
		return -1, 0
	}
	bestIdx, bestSum, bestBase := -1, -1.0, 0.0
	for i := 0; i < n; i++ {
		prevGap := gaps[(i-1+n)%n]
		nextGap := gaps[i]
		if prevGap < cfg.HandleMinGap || nextGap < cfg.HandleMinGap {
			continue
		}
		sum := prevGap + nextGap
		if sum < cfg.HandleMinSum {
			continue
		}
		base := make([]patternBody, 0, n-1)
		base = append(base, sorted[:i]...)
		base = append(base, sorted[i+1:]...)
		baseSpan := 360 - jonesMaxGap(base)
		if baseSpan > cfg.HandleBaseSpan {
			continue
		}
		if sum > bestSum || (sum == bestSum && (bestIdx < 0 || sorted[i].id < sorted[bestIdx].id)) {
			bestIdx, bestSum, bestBase = i, sum, baseSpan
		}
	}
	return bestIdx, bestBase
}

// detectJones заполняет JonesFigure с именами, округлением и ambiguous.
func detectJones(bodies []patternBody, cfg PatternConfig) JonesFigure {
	primary := classifyJones(bodies, cfg)
	fig := JonesFigure{
		Type:      primary.typ,
		Base:      primary.base,
		Span:      roundTo(primary.span, 1),
		Gap:       roundTo(primary.gap, 1),
		Ambiguous: []string{},
	}
	if primary.handle >= 0 {
		fig.Handle = planetName(primary.handle)
		fig.Gaps = []float64{roundTo(primary.gaps[0], 1), roundTo(primary.gaps[1], 1)}
	}

	// Пограничные случаи: по одному сдвигаем каждый порог на ±AmbiguousShift.
	shift := cfg.AmbiguousShift
	if shift <= 0 {
		return fig
	}
	found := map[string]bool{}
	perturb := func(mutate func(*PatternConfig, float64)) {
		for _, delta := range []float64{shift, -shift} {
			c := cfg
			mutate(&c, delta)
			alt := classifyJones(bodies, c)
			if alt.typ != "" && alt.typ != fig.Type {
				found[alt.typ] = true
			}
		}
	}
	fields := []func(*PatternConfig) *float64{
		func(c *PatternConfig) *float64 { return &c.BundleSpan },
		func(c *PatternConfig) *float64 { return &c.BowlSpan },
		func(c *PatternConfig) *float64 { return &c.LocomotiveSpan },
		func(c *PatternConfig) *float64 { return &c.SplashGap },
		func(c *PatternConfig) *float64 { return &c.HandleMinGap },
		func(c *PatternConfig) *float64 { return &c.HandleMinSum },
		func(c *PatternConfig) *float64 { return &c.HandleBaseSpan },
		func(c *PatternConfig) *float64 { return &c.SeesawSpan },
		func(c *PatternConfig) *float64 { return &c.SeesawSkew },
	}
	for _, field := range fields {
		field := field
		perturb(func(c *PatternConfig, delta float64) {
			*field(c) += delta
		})
	}
	for _, t := range jonesOrder {
		if found[t] {
			fig.Ambiguous = append(fig.Ambiguous, t)
		}
	}
	return fig
}

// --- Аспектные конфигурации -------------------------------------------------

type patternEdge struct {
	name     string
	strength float64
}

func planetName(id int) string {
	if name, ok := PlanetDict[strconv.Itoa(id)]; ok {
		return name
	}
	return strconv.Itoa(id)
}

func signName(sign int) string {
	if name, ok := SignDict[strconv.Itoa(sign)]; ok {
		return name
	}
	return strconv.Itoa(sign)
}

// matchPatternAspect — аспект пары долгот по конфигу (первое попадание в орб).
func matchPatternAspect(lon1, lon2 float64, cfgs []AspectConfig) (patternEdge, bool) {
	diff := math.Abs(lon1 - lon2)
	diff = math.Mod(diff, 360)
	if diff > 180 {
		diff = 360 - diff
	}
	for _, a := range cfgs {
		exact := math.Abs(diff - a.Angle)
		if exact <= a.Orb {
			str := 1.0
			if a.Orb > 0 {
				str = 1 - exact/a.Orb
			}
			return patternEdge{name: a.Name, strength: str}, true
		}
	}
	return patternEdge{}, false
}

// edgeKey нормализует пару id (меньший–больший) для карты аспектов.
func edgeKey(a, b int) [2]int {
	if a > b {
		a, b = b, a
	}
	return [2]int{a, b}
}

func aspectBetween(edges map[[2]int]patternEdge, a, b int) (patternEdge, bool) {
	e, ok := edges[edgeKey(a, b)]
	return e, ok
}

func minStrength(vals ...float64) float64 {
	m := 1.0
	for i, v := range vals {
		if i == 0 || v < m {
			m = v
		}
	}
	return m
}

func sortedIDs(ids ...int) []int {
	out := make([]int, len(ids))
	copy(out, ids)
	sort.Ints(out)
	return out
}

func idNames(ids []int) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = planetName(id)
	}
	return out
}

// detectConfigurations ищет стеллиумы, тау-квадраты, большие трины/кресты,
// кайты и йоды по планетам 0–9; результат отсортирован и дедуплицирован.
func detectConfigurations(bodies []patternBody, cfg PatternConfig) []Configuration {
	type acc struct {
		cfg   Configuration
		key   string
		score float64
	}
	seen := map[string]bool{}
	items := make([]acc, 0, 4)
	add := func(c Configuration) {
		key := c.Type + "|" + strings.Join(c.Planets, ",") + "|" + c.Apex + "|" + c.Sign
		if seen[key] {
			return
		}
		seen[key] = true
		c.Strength = roundTo(c.Strength, 2)
		items = append(items, acc{cfg: c, key: key, score: c.Strength})
	}

	n := len(bodies)
	ids := make([]int, n)
	for i, b := range bodies {
		ids[i] = b.id
	}

	// Стеллиум: >= StelliumMin планет в одном знаке (сила — компактность в знаке).
	bySign := make(map[int][]patternBody)
	for _, b := range bodies {
		sign := int(b.lon/30) % 12
		if sign < 0 {
			sign += 12
		}
		bySign[sign] = append(bySign[sign], b)
	}
	for sign := 0; sign < 12; sign++ {
		group := bySign[sign]
		if len(group) < cfg.StelliumMin {
			continue
		}
		lo, hi := group[0].lon, group[0].lon
		for _, b := range group[1:] {
			if b.lon < lo {
				lo = b.lon
			}
			if b.lon > hi {
				hi = b.lon
			}
		}
		span := hi - lo
		strength := 1 - span/30
		if strength < 0 {
			strength = 0
		}
		groupIDs := make([]int, 0, len(group))
		for _, b := range group {
			groupIDs = append(groupIDs, b.id)
		}
		sort.Ints(groupIDs)
		add(Configuration{
			Type:     ConfigStellium,
			Planets:  idNames(groupIDs),
			Sign:     signName(sign),
			Strength: strength,
		})
	}

	edges := make(map[[2]int]patternEdge, n*(n-1)/2)
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			a, b := bodies[i], bodies[j]
			if e, ok := matchPatternAspect(a.lon, b.lon, cfg.AspectOrbs); ok {
				edges[edgeKey(a.id, b.id)] = e
			}
		}
	}

	// Тау-квадрат: оппозиция A–B и планета C в квадрате к обеим.
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			a, b := ids[i], ids[j]
			opp, ok := aspectBetween(edges, a, b)
			if !ok || opp.name != "Opposition" {
				continue
			}
			for _, c := range ids {
				if c == a || c == b {
					continue
				}
				s1, ok1 := aspectBetween(edges, a, c)
				s2, ok2 := aspectBetween(edges, b, c)
				if !ok1 || !ok2 || s1.name != "Square" || s2.name != "Square" {
					continue
				}
				set := sortedIDs(a, b, c)
				add(Configuration{
					Type:     ConfigTSquare,
					Planets:  idNames(set),
					Apex:     planetName(c),
					Strength: minStrength(opp.strength, s1.strength, s2.strength),
				})
			}
		}
	}

	// Большие трины (пригодятся и для кайтов).
	type trine struct{ a, b, c int }
	trines := make([]trine, 0, 2)
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			e1, ok1 := aspectBetween(edges, ids[i], ids[j])
			if !ok1 || e1.name != "Trine" {
				continue
			}
			for k := j + 1; k < n; k++ {
				e2, ok2 := aspectBetween(edges, ids[i], ids[k])
				e3, ok3 := aspectBetween(edges, ids[j], ids[k])
				if !ok2 || !ok3 || e2.name != "Trine" || e3.name != "Trine" {
					continue
				}
				trines = append(trines, trine{ids[i], ids[j], ids[k]})
				set := sortedIDs(ids[i], ids[j], ids[k])
				add(Configuration{
					Type:     ConfigGrandTrine,
					Planets:  idNames(set),
					Strength: minStrength(e1.strength, e2.strength, e3.strength),
				})
			}
		}
	}

	// Большой крест: 4 планеты, две оппозиции + четыре квадрата.
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			for k := j + 1; k < n; k++ {
				for l := k + 1; l < n; l++ {
					quad := [4]int{ids[i], ids[j], ids[k], ids[l]}
					pairings := [3][2][2]int{
						{{0, 1}, {2, 3}},
						{{0, 2}, {1, 3}},
						{{0, 3}, {1, 2}},
					}
					matched := false
					strength := 1.0
					for _, p := range pairings {
						e1, ok1 := aspectBetween(edges, quad[p[0][0]], quad[p[0][1]])
						e2, ok2 := aspectBetween(edges, quad[p[1][0]], quad[p[1][1]])
						if !ok1 || !ok2 || e1.name != "Opposition" || e2.name != "Opposition" {
							continue
						}
						cross := [4][2]int{
							{quad[p[0][0]], quad[p[1][0]]},
							{quad[p[0][0]], quad[p[1][1]]},
							{quad[p[0][1]], quad[p[1][0]]},
							{quad[p[0][1]], quad[p[1][1]]},
						}
						allSq := true
						st := minStrength(e1.strength, e2.strength)
						for _, cp := range cross {
							es, ok := aspectBetween(edges, cp[0], cp[1])
							if !ok || es.name != "Square" {
								allSq = false
								break
							}
							st = minStrength(st, es.strength)
						}
						if allSq {
							matched = true
							strength = st
							break
						}
					}
					if !matched {
						continue
					}
					set := sortedIDs(quad[0], quad[1], quad[2], quad[3])
					add(Configuration{
						Type:     ConfigGrandCross,
						Planets:  idNames(set),
						Strength: strength,
					})
				}
			}
		}
	}

	// Кайт: большой трин + планета напротив одного из трёх и в секстиле к двум.
	for _, tr := range trines {
		tri := [3]int{tr.a, tr.b, tr.c}
		for _, d := range ids {
			if d == tr.a || d == tr.b || d == tr.c {
				continue
			}
			for idx := 0; idx < 3; idx++ {
				x, y, z := tri[idx], tri[(idx+1)%3], tri[(idx+2)%3]
				eOpp, okOpp := aspectBetween(edges, d, x)
				eS1, okS1 := aspectBetween(edges, d, y)
				eS2, okS2 := aspectBetween(edges, d, z)
				if !okOpp || eOpp.name != "Opposition" || !okS1 || eS1.name != "Sextile" || !okS2 || eS2.name != "Sextile" {
					continue
				}
				eT1, _ := aspectBetween(edges, tr.a, tr.b)
				eT2, _ := aspectBetween(edges, tr.a, tr.c)
				eT3, _ := aspectBetween(edges, tr.b, tr.c)
				set := sortedIDs(tr.a, tr.b, tr.c, d)
				add(Configuration{
					Type:     ConfigKite,
					Planets:  idNames(set),
					Apex:     planetName(d),
					Strength: minStrength(eOpp.strength, eS1.strength, eS2.strength, eT1.strength, eT2.strength, eT3.strength),
				})
				break
			}
		}
	}

	// Йод: две планеты в секстиле, обе в квинконсе (150°) к вершине.
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			for k := j + 1; k < n; k++ {
				tri := [3]int{ids[i], ids[j], ids[k]}
				for apexIdx := 0; apexIdx < 3; apexIdx++ {
					apex := tri[apexIdx]
					a, b := tri[(apexIdx+1)%3], tri[(apexIdx+2)%3]
					e1, ok1 := aspectBetween(edges, apex, a)
					e2, ok2 := aspectBetween(edges, apex, b)
					e3, ok3 := aspectBetween(edges, a, b)
					if !ok1 || !ok2 || !ok3 || e1.name != "Quincunx" || e2.name != "Quincunx" || e3.name != "Sextile" {
						continue
					}
					set := sortedIDs(tri[0], tri[1], tri[2])
					add(Configuration{
						Type:     ConfigYod,
						Planets:  idNames(set),
						Apex:     planetName(apex),
						Strength: minStrength(e1.strength, e2.strength, e3.strength),
					})
					break
				}
			}
		}
	}

	sort.SliceStable(items, func(i, j int) bool {
		if items[i].score != items[j].score {
			return items[i].score > items[j].score
		}
		ri, rj := configurationRank[items[i].cfg.Type], configurationRank[items[j].cfg.Type]
		if ri != rj {
			return ri < rj
		}
		ki := strings.Join(items[i].cfg.Planets, ",") + "|" + items[i].cfg.Apex + "|" + items[i].cfg.Sign
		kj := strings.Join(items[j].cfg.Planets, ",") + "|" + items[j].cfg.Apex + "|" + items[j].cfg.Sign
		return ki < kj
	})

	out := make([]Configuration, len(items))
	for i, it := range items {
		out[i] = it.cfg
	}
	return out
}
