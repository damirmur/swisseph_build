package astro

/*
#cgo CFLAGS: -I${SRCDIR}/../../../swisseph_build/include
#cgo LDFLAGS: -L${SRCDIR}/../../../swisseph_build/lib -lswe -lm
#include "swephexp.h"
*/
import "C"

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"
	"unsafe"
)

// Дополнительные точки и малые тела вне стандартного набора планет.
//
// Коды 0–12 — стандартный набор сайта. Для малых тел используются те же
// номера, что в Swiss Ephemeris: Хирон 15, Фол 16, Церера 17, Паллада 18,
// Юнона 19, Веста 20. Фиктивные точки (Вертекс, жребии) получают собственные
// номера 21+ — они не участвуют в балансе стихий и фигурах Джонса.
const (
	BodyChiron    = 15
	BodyPholus    = 16
	BodyCeres     = 17
	BodyPallas    = 18
	BodyJuno      = 19
	BodyVesta     = 20
	PointVertexID = 21
	PointAntiVert = 22
	PointFortune  = 30
	PointSpirit   = 31
	PointEros     = 32
	PointNecess   = 33
	PointCourage  = 34
	PointVictory  = 35
	PointNemesis  = 36
)

// PointInfo — описание дополнительного тела/точки.
type PointInfo struct {
	ID       int    `json:"id"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	Category string `json:"category"` // asteroid | extra_asteroid | pseudo | lot
	Formula  string `json:"formula,omitempty"`
	// Number — номер астероида для extra_asteroid (433 → 433 Eros).
	Number int `json:"-"`
	// Elements — орбитальные элементы для extra_asteroid (если известны).
	Elements *AsteroidElements `json:"-"`
	// Override — точные геоцентрические долгота/скорость (например, из JPL Horizons);
	// если заданы, кеплеров расчёт не используется.
	OverrideLon   *float64 `json:"-"`
	OverrideSpeed *float64 `json:"-"`
}

// PointPosition — рассчитанное положение дополнительного тела/точки.
type PointPosition struct {
	ID        int     `json:"id"`
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Category  string  `json:"category"`
	Longitude float64 `json:"longitude"`
	Speed     float64 `json:"speed"`
	House     int     `json:"house,omitempty"`
	Formula   string  `json:"formula,omitempty"`
}

// PointCatalog — канонический каталог дополнительных тел и точек.
var PointCatalog = []PointInfo{
	{ID: BodyChiron, Code: "chiron", Name: "Chiron", Category: "asteroid"},
	{ID: BodyPholus, Code: "pholus", Name: "Pholus", Category: "asteroid"},
	{ID: BodyCeres, Code: "ceres", Name: "Ceres", Category: "asteroid"},
	{ID: BodyPallas, Code: "pallas", Name: "Pallas", Category: "asteroid"},
	{ID: BodyJuno, Code: "juno", Name: "Juno", Category: "asteroid"},
	{ID: BodyVesta, Code: "vesta", Name: "Vesta", Category: "asteroid"},
	{ID: PointVertexID, Code: "vertex", Name: "Vertex", Category: "pseudo", Formula: "swe_houses ascmc[3]"},
	{ID: PointAntiVert, Code: "antivertex", Name: "Antivertex", Category: "pseudo", Formula: "Vertex + 180°"},
	{ID: PointFortune, Code: "fortune", Name: "Part of Fortune", Category: "lot", Formula: "day: Asc + Moon − Sun; night: Asc + Sun − Moon"},
	{ID: PointSpirit, Code: "spirit", Name: "Lot of Spirit", Category: "lot", Formula: "day: Asc + Sun − Moon; night: Asc + Moon − Sun"},
	{ID: PointEros, Code: "eros", Name: "Lot of Eros", Category: "lot", Formula: "day: Asc + Venus − Spirit; night: Asc + Spirit − Venus"},
	{ID: PointNecess, Code: "necessity", Name: "Lot of Necessity", Category: "lot", Formula: "day: Asc + Fortune − Mercury; night: Asc + Mercury − Fortune"},
	{ID: PointCourage, Code: "courage", Name: "Lot of Courage", Category: "lot", Formula: "day: Asc + Fortune − Mars; night: Asc + Mars − Fortune"},
	{ID: PointVictory, Code: "victory", Name: "Lot of Victory", Category: "lot", Formula: "day: Asc + Jupiter − Spirit; night: Asc + Spirit − Jupiter"},
	{ID: PointNemesis, Code: "nemesis", Name: "Lot of Nemesis", Category: "lot", Formula: "day: Asc + Fortune − Saturn; night: Asc + Saturn − Fortune"},
}

// DefaultAsteroids — набор малых тел по умолчанию: Хирон и четыре главных
// астероида (Церера, Паллада, Юнона, Веста).
var DefaultAsteroids = []string{"chiron", "ceres", "pallas", "juno", "vesta"}

var pointByCode = func() map[string]PointInfo {
	m := make(map[string]PointInfo, len(PointCatalog))
	for _, p := range PointCatalog {
		m[p.Code] = p
	}
	return m
}()

var pointByID = func() map[int]PointInfo {
	m := make(map[int]PointInfo, len(PointCatalog))
	for _, p := range PointCatalog {
		m[p.ID] = p
	}
	return m
}()

// pointAliases — русские и короткие названия для разбора параметра bodies.
var pointAliases = map[string]string{
	"хирон": "chiron", "фол": "pholus", "фолус": "pholus",
	"церера": "ceres", "паллада": "pallas", "юнона": "juno", "веста": "vesta",
	"вертекс": "vertex", "антивертекс": "antivertex",
	"фортуна": "fortune", "парсфортуны": "fortune", "парсфортуна": "fortune",
	"partoffortune": "fortune", "pof": "fortune",
	"дух": "spirit", "жребийдуха": "spirit", "жребий": "spirit",
	"эрос": "eros", "необходимость": "necessity", "смелость": "courage",
	"победа": "victory", "немезида": "nemesis",
	"астероид": "asteroids",
}

// PointNameRu — русское имя дополнительного тела/точки для промптов/фактов.
func PointNameRu(code string) string {
	switch code {
	case "chiron":
		return "Хирон"
	case "pholus":
		return "Фол"
	case "ceres":
		return "Церера"
	case "pallas":
		return "Паллада"
	case "juno":
		return "Юнона"
	case "vesta":
		return "Веста"
	case "vertex":
		return "Вертекс"
	case "antivertex":
		return "Антивертекс"
	case "fortune":
		return "Жребий Фортуны"
	case "spirit":
		return "Жребий Духа"
	case "eros":
		return "Жребий Эроса"
	case "necessity":
		return "Жребий Необходимости"
	case "courage":
		return "Жребий Смелости"
	case "victory":
		return "Жребий Победы"
	case "nemesis":
		return "Жребий Немезиды"
	}
	return code
}

// ParseBodies разбирает параметр bodies (через запятую/пробел) в список точек.
// Пусто — набор по умолчанию (Хирон + Церера/Паллада/Юнона/Веста).
// Поддерживаются коды, русские имена и числовые id, а также "all" (все малые
// тела), "asteroids", "lots" (все жребии), "points" (вертекс + жребии).
func ParseBodies(spec string) ([]PointInfo, error) {
	spec = strings.ToLower(strings.TrimSpace(spec))
	spec = strings.ReplaceAll(spec, "ё", "е")
	if spec == "" || spec == "default" {
		return selectCodes(DefaultAsteroids), nil
	}
	seen := map[string]bool{}
	var out []PointInfo
	add := func(p PointInfo) {
		if p.Code == "" || seen[p.Code] {
			return
		}
		seen[p.Code] = true
		out = append(out, p)
	}
outer:
	for _, raw := range strings.FieldsFunc(spec, func(r rune) bool {
		return r == ',' || r == ' ' || r == ';' || r == '|'
	}) {
		tok := strings.TrimSpace(raw)
		if tok == "" {
			continue
		}
		// Явный префикс астероида: asteroid:eros, asteroid:433, астероид:эрос.
		lowTok := tok
		for _, pref := range []string{"asteroid:", "ast:", "астероид:"} {
			if strings.HasPrefix(lowTok, pref) {
				rest := strings.TrimSpace(strings.TrimPrefix(lowTok, pref))
				rest = strings.ReplaceAll(rest, "ё", "е")
				if n, err := parseIntStrict(rest); err == nil {
					if a, ok := BuiltinAsteroid(n); ok {
						ac := a
						add(PointInfo{ID: ExtraAsteroidID(a.Number), Code: fmt.Sprintf("asteroid_%d", a.Number), Name: a.Name, Category: "extra_asteroid", Number: a.Number, Elements: &ac})
					} else {
						add(PointInfo{ID: ExtraAsteroidID(n), Code: fmt.Sprintf("asteroid_%d", n), Name: fmt.Sprintf("Asteroid %d", n), Category: "extra_asteroid", Number: n})
					}
					continue outer
				}
				if a, ok := LookupBuiltinAsteroidByName(rest); ok {
					ac := a
					add(PointInfo{ID: ExtraAsteroidID(a.Number), Code: fmt.Sprintf("asteroid_%d", a.Number), Name: a.Name, Category: "extra_asteroid", Number: a.Number, Elements: &ac})
					continue outer
				}
				// русские имена популярных астероидов
				ruNames := map[string]string{"эрос": "eros", "психея": "psyche", "сапфо": "sappho", "лилит": "lilith", "эрида": "eris", "амур": "amor", "диана": "diana", "урания": "urania", "пандора": "pandora"}
				if nm, ok := ruNames[rest]; ok {
					if a, ok := LookupBuiltinAsteroidByName(nm); ok {
						ac := a
						add(PointInfo{ID: ExtraAsteroidID(a.Number), Code: fmt.Sprintf("asteroid_%d", a.Number), Name: a.Name, Category: "extra_asteroid", Number: a.Number, Elements: &ac})
						continue outer
					}
				}
				return nil, fmt.Errorf("неизвестный астероид %q; укажи номер (asteroid:433) или имя (asteroid:eros, psyche, sappho, eris…)", rest)
			}
		}
		switch tok {
		case "default":
			for _, c := range DefaultAsteroids {
				if p, ok := pointByCode[c]; ok {
					add(p)
				}
			}
			continue
		case "all":
			for _, p := range PointCatalog {
				add(p)
			}
			continue
		case "asteroids", "asteroid":
			for _, p := range PointCatalog {
				if p.Category == "asteroid" {
					add(p)
				}
			}
			continue
		case "lots", "lot":
			for _, p := range PointCatalog {
				if p.Category == "lot" {
					add(p)
				}
			}
			continue
		case "points", "pseudo":
			for _, p := range PointCatalog {
				if p.Category == "pseudo" {
					add(p)
				}
			}
			continue
		}
		if p, ok := pointByCode[tok]; ok {
			add(p)
			continue
		}
		// Дополнительные астероиды по имени (eros, psyche, sappho, eris…)
		if a, ok := LookupBuiltinAsteroidByName(tok); ok {
			ac := a
			add(PointInfo{
				ID: ExtraAsteroidID(a.Number), Code: fmt.Sprintf("asteroid_%d", a.Number),
				Name: a.Name, Category: "extra_asteroid", Number: a.Number, Elements: &ac,
			})
			continue
		}
		if alias, ok := pointAliases[tok]; ok {
			if alias == "asteroids" {
				for _, p := range PointCatalog {
					if p.Category == "asteroid" {
						add(p)
					}
				}
				continue
			}
			if p, ok := pointByCode[alias]; ok {
				add(p)
				continue
			}
		}
		// Числовой id: канонический (15..36), номер астероида или "asteroid:433".
		tokNum := tok
		if strings.HasPrefix(tokNum, "asteroid:") {
			tokNum = strings.TrimPrefix(tokNum, "asteroid:")
		} else if strings.HasPrefix(tokNum, "ast:") {
			tokNum = strings.TrimPrefix(tokNum, "ast:")
		}
		if n, err := parseIntStrict(tokNum); err == nil {
			if p, ok := pointByID[n]; ok {
				add(p)
				continue
			}
			num := n
			if num >= 10000 {
				num -= 10000
			}
			if num >= 1000 && num < 10000 {
				// «1000+433» / код выдачи — номер астероида.
				num -= 1000
			}
			if a, ok := BuiltinAsteroid(num); ok {
				ac := a
				add(PointInfo{
					ID: ExtraAsteroidID(a.Number), Code: fmt.Sprintf("asteroid_%d", a.Number),
					Name: a.Name, Category: "extra_asteroid", Number: a.Number, Elements: &ac,
				})
				continue
			}
			add(PointInfo{
				ID:       ExtraAsteroidID(num),
				Code:     fmt.Sprintf("asteroid_%d", num),
				Name:     fmt.Sprintf("Asteroid %d", num),
				Category: "extra_asteroid",
				Number:   num,
			})
			continue
		}
		return nil, fmt.Errorf("неизвестное тело/точка %q; доступно: %s", raw, bodiesHelp())
	}
	if len(out) == 0 {
		return selectCodes(DefaultAsteroids), nil
	}
	return out, nil
}

func selectCodes(codes []string) []PointInfo {
	out := make([]PointInfo, 0, len(codes))
	for _, c := range codes {
		if p, ok := pointByCode[c]; ok {
			out = append(out, p)
		}
	}
	return out
}

func bodiesHelp() string {
	codes := make([]string, 0, len(PointCatalog))
	for _, p := range PointCatalog {
		codes = append(codes, p.Code)
	}
	return strings.Join(codes, ", ") + ", all, asteroids, lots; дополнительные астероиды — по номеру (433) или имени (eros, psyche, sappho, eris…); нужные эфемериды/элементы подгружаются отдельно"
}

func parseIntStrict(s string) (int, error) {
	if s == "" {
		return 0, fmt.Errorf("пусто")
	}
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("не число")
		}
		n = n*10 + int(r-'0')
		if n > 1<<30 {
			return 0, fmt.Errorf("слишком большое число")
		}
	}
	return n, nil
}

// Norm360 приводит долготу к диапазону [0, 360).
func Norm360(a float64) float64 {
	a = math.Mod(a, 360)
	if a < 0 {
		a += 360
	}
	return a
}

// MidpointLon — середина более короткой дуги между двумя долготами.
func MidpointLon(a, b float64) float64 {
	d := Norm360(b - a)
	if d > 180 {
		d -= 360
	}
	return Norm360(a + d/2)
}

// MidpointArc — длина короткой дуги между долготами (0..180).
func MidpointArc(a, b float64) float64 {
	d := math.Abs(Norm360(b - a))
	if d > 180 {
		d = 360 - d
	}
	return d
}

// NatalWithBodies — натальный расчёт с дополнительными телами/точками.
type NatalWithBodies struct {
	Result     *AstroResult
	Asc        float64
	MC         float64
	Vertex     float64
	ARMC       float64
	Obliquity  float64
	SunAbove   bool
	Sect       string // day | night
	Points     []PointPosition
	BodyList   []PointInfo
	ExtraInfo  map[string]string
	HousesNone bool
}

var pointPlanetDict = func() map[string]string {
	m := map[string]string{}
	for k, v := range PlanetDict {
		m[k] = v
	}
	for _, p := range PointCatalog {
		m[fmt.Sprintf("%d", p.ID)] = p.Name
	}
	return m
}()

// PointPlanetDict — словарь кодов для meta (основные планеты + доп. точки).
func PointPlanetDict() map[string]string {
	return pointPlanetDict
}

// sunAltitude — высота Солнца над горизонтом (градусы) по долготе, ARMC и широте.
func sunAltitude(lat, eps, armc, sunLon float64) float64 {
	lam := sunLon * math.Pi / 180
	obl := eps * math.Pi / 180
	ra := math.Atan2(math.Sin(lam)*math.Cos(obl), math.Cos(lam))
	dec := math.Asin(math.Sin(lam) * math.Sin(obl))
	h := (armc - ra*180/math.Pi) * math.Pi / 180
	phi := lat * math.Pi / 180
	sinAlt := math.Sin(phi)*math.Sin(dec) + math.Cos(phi)*math.Cos(dec)*math.Cos(h)
	return math.Asin(math.Max(-1, math.Min(1, sinAlt))) * 180 / math.Pi
}

// ComputeNatalWithBodies считает натальную карту и дополнительные тела/точки.
// В Result.Planets сначала идут стандартные планеты (0..10,12), затем
// запрошенные тела с их id; аспекты считаются по всем вошедшим в Result.
// housesNone=true — космограмма: без куспидов, Вертекс и жребии не считаются
// (для жребиев нужен Асцендент), остаются только тела.
func (c *Calculator) ComputeNatalWithBodies(ctx context.Context, t time.Time, lat, lon float64, hsys string, bodies []PointInfo,
	housePoints []int, opts AspectOptions, housesNone bool) (*NatalWithBodies, error) {
	if ctx != nil {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
	}
	tjdUt := dateToJulian(t)
	var houses [13]C.double
	var ascmc [10]C.double
	var serr [256]C.char
	cHsys := C.int(hsys[0])
	if !housesNone {
		C.swe_houses(tjdUt, C.double(lat), C.double(lon), cHsys, (*C.double)(unsafe.Pointer(&houses)), (*C.double)(unsafe.Pointer(&ascmc)))
	} else {
		// Для космограммы всё равно нужны Asc/MC? Нет: без времени рождения
		// (cosmogram) времени в запросе не подразумевается — but caller passes
		// date/time anyway; houses=none means no houses. Оставляем Asc для
		// внутренних нужд (логика сайта: космограмма без куспидов).
		C.swe_houses(tjdUt, C.double(lat), C.double(lon), cHsys, (*C.double)(unsafe.Pointer(&houses)), (*C.double)(unsafe.Pointer(&ascmc)))
	}

	housesList := make([]House, 0, 12)
	if !housesNone {
		for i := 1; i <= 12; i++ {
			housesList = append(housesList, House{Number: i, Longitude: float64(houses[i])})
		}
	}
	armc := float64(ascmc[2])
	var epsA [6]C.double
	if C.swe_calc_ut(tjdUt, C.SE_ECL_NUT, C.SEFLG_SWIEPH, (*C.double)(unsafe.Pointer(&epsA[0])), &serr[0]) < 0 {
		return nil, fmt.Errorf("не удалось рассчитать наклон эклиптики")
	}
	eps := float64(epsA[0])

	planets := make([]Position, 0, 13+len(bodies))
	var xx [6]C.double
	for _, id := range GetPlanetIDs() {
		if p, ok := calcPlanetWithHouse(id, tjdUt, C.double(lat), C.double(armc), epsA[0], cHsys, &xx, &serr); ok {
			if housesNone {
				p.House = 0
			}
			planets = append(planets, p)
		}
	}
	// карта id -> долгота для формул жребиев
	lonByID := map[int]float64{}
	for _, p := range planets {
		lonByID[p.ID] = p.Longitude
	}
	sunLon, hasSun := lonByID[0]
	asc := float64(ascmc[0])
	mc := float64(ascmc[1])
	vertex := float64(ascmc[3])
	sunAbove := false
	sect := "night"
	if hasSun {
		sunAbove = sunAltitude(lat, eps, armc, sunLon) > 0
		if sunAbove {
			sect = "day"
		}
	}

	extras := make([]PointPosition, 0, len(bodies))
	for _, b := range bodies {
		switch b.Category {
		case "asteroid", "extra_asteroid":
			var p Position
			var ok bool
			if b.Category == "extra_asteroid" && b.OverrideLon != nil {
				p.Longitude = Norm360(*b.OverrideLon)
				if b.OverrideSpeed != nil {
					p.Speed = *b.OverrideSpeed
				}
				if !housesNone {
					hl := make([]House, 0, 12)
					for i := 1; i <= 12; i++ {
						hl = append(hl, House{Number: i, Longitude: float64(houses[i])})
					}
					p.House = houseOfLon(p.Longitude, hl)
				}
				p.ID = b.ID
				p.Name = b.Name
				ok = true
			} else if b.Category == "extra_asteroid" && b.Elements != nil {
				p.Longitude, _, p.Speed, ok = c.AsteroidPosition(t, *b.Elements)
				if ok {
					if !housesNone {
						// дом по эклиптической долготе и куспидам
						hl := make([]House, 0, 12)
						for i := 1; i <= 12; i++ {
							hl = append(hl, House{Number: i, Longitude: float64(houses[i])})
						}
						p.House = houseOfLon(p.Longitude, hl)
					}
					p.ID = b.ID
					p.Name = b.Name
				} else {
					ok = false
				}
			} else {
				seid := b.ID
				if b.Category == "extra_asteroid" {
					seid = 10000 + b.Number
				}
				p, ok = calcPlanetWithHouse(seid, tjdUt, C.double(lat), C.double(armc), epsA[0], cHsys, &xx, &serr)
				if ok && housesNone {
					p.House = 0
				}
			}
			if !ok {
				return nil, fmt.Errorf("не удалось рассчитать %s: нет эфемерид или тело недоступно", b.Name)
			}
			idOut := b.ID
			planets = append(planets, Position{ID: idOut, Name: b.Name, Longitude: p.Longitude, Speed: p.Speed, House: p.House})
			extras = append(extras, PointPosition{
				ID: idOut, Code: b.Code, Name: b.Name, Category: b.Category,
				Longitude: p.Longitude, Speed: p.Speed, House: p.House,
			})
		case "pseudo", "lot":
			// Точки, требующие Асцендента, в космограмме не считаются.
			if housesNone {
				continue
			}
			lon, formula := computePseudoPoint(b.Code, asc, vertex, sect, lonByID)
			house := 0
			if len(housesList) == 12 {
				house = houseOfLon(lon, housesList)
			}
			planets = append(planets, Position{ID: b.ID, Name: b.Name, Longitude: lon, Speed: 0, House: house})
			extras = append(extras, PointPosition{
				ID: b.ID, Code: b.Code, Name: b.Name, Category: b.Category,
				Longitude: lon, Speed: 0, House: house, Formula: formula,
			})
		default:
			return nil, fmt.Errorf("неизвестная категория тела %q", b.Category)
		}
	}

	aspects := buildAspectsWithConfigs(planets, opts.planetConfigs())
	if len(housePoints) > 0 && len(housesList) == 12 {
		aspects = append(aspects, BuildAspectsToHousePointsWithConfigs(planets, BuildHousePoints(housesList, housePoints), opts.houseConfigs())...)
		sortAspects(aspects)
	}

	return &NatalWithBodies{
		Result: &AstroResult{
			Type:      "natal",
			Timestamp: t,
			Planets:   planets,
			Houses:    housesList,
			Aspects:   aspects,
		},
		Asc:        asc,
		MC:         mc,
		Vertex:     vertex,
		ARMC:       armc,
		Obliquity:  eps,
		SunAbove:   sunAbove,
		Sect:       sect,
		Points:     extras,
		BodyList:   bodies,
		HousesNone: housesNone,
	}, nil
}

// houseOfLon — номер дома (1..12) по долготе и 12 куспидам.
func houseOfLon(lon float64, cusps []House) int {
	if len(cusps) != 12 {
		return 0
	}
	l := Norm360(lon)
	for i := 0; i < 12; i++ {
		a := Norm360(cusps[i].Longitude)
		b := Norm360(cusps[(i+1)%12].Longitude)
		if b > a {
			if l >= a && l < b {
				return i + 1
			}
		} else {
			if l >= a || l < b {
				return i + 1
			}
		}
	}
	// Последний сектор (для вырожденных куспидов)
	return 1
}

func computePseudoPoint(code string, asc, vertex float64, sect string, lon map[int]float64) (float64, string) {
	day := sect == "day"
	moon := lon[1]
	sun := lon[0]
	venus := lon[3]
	mercury := lon[2]
	mars := lon[4]
	jupiter := lon[5]
	saturn := lon[6]
	fortune := 0.0
	if day {
		fortune = Norm360(asc + moon - sun)
	} else {
		fortune = Norm360(asc + sun - moon)
	}
	spirit := 0.0
	if day {
		spirit = Norm360(asc + sun - moon)
	} else {
		spirit = Norm360(asc + moon - sun)
	}
	switch code {
	case "vertex":
		return Norm360(vertex), "swe_houses ascmc[3]"
	case "antivertex":
		return Norm360(vertex + 180), "Vertex + 180°"
	case "fortune":
		if day {
			return fortune, "Asc + Moon − Sun (day)"
		}
		return fortune, "Asc + Sun − Moon (night)"
	case "spirit":
		if day {
			return spirit, "Asc + Sun − Moon (day)"
		}
		return spirit, "Asc + Moon − Sun (night)"
	case "eros":
		if day {
			return Norm360(asc + venus - spirit), "Asc + Venus − Spirit (day)"
		}
		return Norm360(asc + spirit - venus), "Asc + Spirit − Venus (night)"
	case "necessity":
		if day {
			return Norm360(asc + fortune - mercury), "Asc + Fortune − Mercury (day)"
		}
		return Norm360(asc + mercury - fortune), "Asc + Mercury − Fortune (night)"
	case "courage":
		if day {
			return Norm360(asc + fortune - mars), "Asc + Fortune − Mars (day)"
		}
		return Norm360(asc + mars - fortune), "Asc + Mars − Fortune (night)"
	case "victory":
		if day {
			return Norm360(asc + jupiter - spirit), "Asc + Jupiter − Spirit (day)"
		}
		return Norm360(asc + spirit - jupiter), "Asc + Spirit − Jupiter (night)"
	case "nemesis":
		if day {
			return Norm360(asc + fortune - saturn), "Asc + Fortune − Saturn (day)"
		}
		return Norm360(asc + saturn - fortune), "Asc + Saturn − Fortune (night)"
	}
	return Norm360(asc), ""
}

func norm360Safe(a float64) float64 { return Norm360(a) }
