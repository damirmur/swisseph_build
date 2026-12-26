package astro

// Производные (условные) методики: профекции, прогрессии, дирекции, композит,
// карта Дэвисона, средние точки. Это арифметика поверх реального натального
// расчёта; в интерфейсе они всегда подписываются как условный метод.

import (
	"context"
	"fmt"
	"math"
	"sort"
	"time"
)

// TropicalYearDays — тропический год (дней) для перевода возраста в
// прогрессивное время (1 день = 1 год).
const TropicalYearDays = 365.2421904022

// TraditionalRuler — традиционный управитель знака (индекс 0 Овен … 11 Рыбы).
// Возвращает id планеты: 0 Солнце, 1 Луна, 2 Меркурий, 3 Венера, 4 Марс,
// 5 Юпитер, 6 Сатурн.
func TraditionalRuler(sign int) int {
	rulers := [12]int{4, 3, 2, 1, 0, 2, 3, 4, 5, 6, 6, 5}
	if sign < 0 || sign > 11 {
		return 0
	}
	return rulers[sign]
}

// SignOfLon — номер знака (0..11) для долготы.
func SignOfLon(lon float64) int {
	return int(Norm360(lon)/30) % 12
}

// ageTropicalYears — возраст в тропических годах между birth и target.
func ageTropicalYears(birth, target time.Time) float64 {
	return target.Sub(birth).Hours() / 24 / TropicalYearDays
}

// progressedMoment — момент эфемериды для вторичных прогрессий (1 день = 1 год).
func progressedMoment(birth, target time.Time) time.Time {
	age := ageTropicalYears(birth, target)
	// Дробные сутки прогрессивного времени сохраняем до миллисекунд.
	return birth.Add(time.Duration(math.Round(age * 24 * float64(time.Hour))))
}

// ============================================================================
// Профекции (традиционные управители, полнознаковые дома, год от соляра)
// ============================================================================

// ProfectionPeriod — один год или месяц профекции.
type ProfectionPeriod struct {
	Age   int       `json:"age,omitempty"`   // завершённых лет (для года)
	Index int       `json:"index,omitempty"` // номер месяца 1..12 (для месяца)
	House int       `json:"house"`           // номер дома 1..12
	Sign  int       `json:"sign"`            // знак дома 0..11
	Lord  int       `json:"lord_id"`         // традиционный управитель (код планеты)
	From  time.Time `json:"from"`
	To    time.Time `json:"to"`
}

// ProfectionsResult — результат расчёта профекций на дату target.
type ProfectionsResult struct {
	Age      int                `json:"age"`
	House    int                `json:"house"`
	Sign     int                `json:"sign"`
	Lord     int                `json:"lord_id"`
	YearFrom time.Time          `json:"year_from"`
	YearTo   time.Time          `json:"year_to"`
	Months   []ProfectionPeriod `json:"months"`
	Years    []ProfectionPeriod `json:"years"` // 12 лет, начиная с текущего года
	Cycle    []ProfectionPeriod `json:"cycle"` // 12-летний цикл: ages 0..11
	AscSign  int                `json:"asc_sign"`
	Sect     string             `json:"sect"`
}

// ComputeProfections — годовая и месячная профекция от Асцендента.
// Год считается от момента соляра (возврата Солнца) до следующего соляра;
// месяцы — 12 равных частей этого интервала. Дома полнознаковые: 1-й дом —
// знак Асцендента. Управители традиционные. target — дата, на которую
// показывается год (обычно сегодня); years — сколько лет таблицы вернуть.
func (c *Calculator) ComputeProfections(ctx context.Context, birth time.Time, lat, lon float64, hsys string, target time.Time, years int) (*ProfectionsResult, error) {
	if years <= 0 || years > 60 {
		years = 12
	}
	natal, err := c.ComputeNatal(ctx, birth, lat, lon, hsys)
	if err != nil {
		return nil, fmt.Errorf("натальная карта: %w", err)
	}
	if len(natal.Houses) != 12 {
		return nil, fmt.Errorf("для профекций нужна карта с домами (время и место рождения)")
	}
	ascSign := SignOfLon(natal.Houses[0].Longitude)
	sunLon := 0.0
	for _, p := range natal.Planets {
		if p.ID == 0 {
			sunLon = p.Longitude
			break
		}
	}

	// Текущие границы профекционного года: предыдущий/следующий соляр.
	pair, err := returnPair(sunLon, target, 400, true)
	if err != nil {
		return nil, fmt.Errorf("соляр для профекции: %w", err)
	}
	// Возраст = число завершённых соляров от рождения до target.
	age := 0
	cur := birth
	for age < 130 {
		nxt, nerr := nextCrossing(sunLon, cur.Add(time.Minute), true)
		if nerr != nil {
			break
		}
		if nxt.After(target) {
			break
		}
		age++
		cur = nxt
	}
	// Если target раньше первого соляра — год начинается с рождения.
	yearFrom, yearTo := pair.Prev, pair.Next
	if age == 0 && target.Before(pair.Prev) {
		yearFrom = birth
	}
	if age == 0 && pair.Prev.Before(birth.Add(-time.Minute)) {
		yearFrom = birth
		first, ferr := nextCrossing(sunLon, birth.Add(time.Minute), true)
		if ferr == nil {
			yearTo = first
		}
	}
	if !yearTo.After(yearFrom) {
		return nil, fmt.Errorf("не удалось определить границы профекционного года")
	}
	yearHouse := age%12 + 1
	yearSign := (ascSign + yearHouse - 1) % 12
	res := &ProfectionsResult{
		Age:      age,
		House:    yearHouse,
		Sign:     yearSign,
		Lord:     TraditionalRuler(yearSign),
		YearFrom: yearFrom,
		YearTo:   yearTo,
		AscSign:  ascSign,
		Sect:     "night",
	}
	// Секта: по высоте Солнца (тот же расчёт, что в псевдоточках).
	eps := eclipticObliquity(birth)
	armc := localSiderealDeg(birth, lon)
	if sunAltitude(lat, eps, armc, sunLon) > 0 {
		res.Sect = "day"
	}
	// Месяцы текущего года: 12 равных частей между солярами.
	span := yearTo.Sub(yearFrom)
	for m := 0; m < 12; m++ {
		from := yearFrom.Add(time.Duration(int64(span) * int64(m) / 12))
		to := yearFrom.Add(time.Duration(int64(span) * int64(m+1) / 12))
		h := (yearHouse-1+m)%12 + 1
		sg := (ascSign + h - 1) % 12
		res.Months = append(res.Months, ProfectionPeriod{
			Index: m + 1, House: h, Sign: sg, Lord: TraditionalRuler(sg), From: from, To: to,
		})
	}
	// Цикл (возраст 0..11).
	for a := 0; a < 12; a++ {
		h := a%12 + 1
		sg := (ascSign + h - 1) % 12
		res.Cycle = append(res.Cycle, ProfectionPeriod{Age: a, House: h, Sign: sg, Lord: TraditionalRuler(sg)})
	}
	// Таблица на years лет вперёд от текущего года.
	yFrom := yearFrom
	for i := 0; i < years; i++ {
		nxt, nerr := nextCrossing(sunLon, yFrom.Add(time.Minute), true)
		if nerr != nil {
			break
		}
		a := age + i
		h := a%12 + 1
		sg := (ascSign + h - 1) % 12
		res.Years = append(res.Years, ProfectionPeriod{
			Age: a, House: h, Sign: sg, Lord: TraditionalRuler(sg), From: yFrom, To: nxt,
		})
		yFrom = nxt
	}
	return res, nil
}

// eclipticObliquity — наклон эклиптики на момент t (градусы) через std-формулу.
// Точность достаточна для проверки секты и таблиц; в расчёте карт используется SE.
func eclipticObliquity(t time.Time) float64 {
	// Средняя долгота Солнца/стандартная формула IAU 1980: 23°26'21.448"
	// на J2000 с линейным членом −46.815" за век.
	jd := 2451545.0 + t.Sub(time.Date(2000, 1, 1, 12, 0, 0, 0, time.UTC)).Hours()/24
	T := (jd - 2451545.0) / 36525.0
	eps := 23.4392911 - 0.0130042*T
	return eps
}

// localSiderealDeg — приближённое звёздное время (градусы) в месте lon на момент t.
// Нужно только для определения высоты Солнца в служебных расчётах; для
// точного расчёта карты используется SE.
func localSiderealDeg(t time.Time, lon float64) float64 {
	u := t.UTC()
	jd := 2451545.0 + u.Sub(time.Date(2000, 1, 1, 12, 0, 0, 0, time.UTC)).Hours()/24
	T := (jd - 2451545.0) / 36525.0
	gmst := 280.46061837 + 360.98564736629*(jd-2451545.0) + 0.000387933*T*T - T*T*T/38710000.0
	return Norm360(gmst + lon)
}

// ============================================================================
// Вторичные прогрессии (1 день = 1 год)
// ============================================================================

// CrossAspect — аспект прогрессивной/дирекционной точки к натальной планете.
type CrossAspect struct {
	Planet1ID int     `json:"planet_1_id"` // прогрессивная/дирекционная (внешняя)
	Planet2ID int     `json:"planet_2_id"` // натальная (внутренняя)
	Planet1   string  `json:"planet_1"`
	Planet2   string  `json:"planet_2"`
	Type      string  `json:"type"`
	Angle     float64 `json:"angle"`
	Degree    float64 `json:"degree"` // фактическое угловое расстояние (для справки)
	Orb       float64 `json:"orb"`
	Applying  bool    `json:"applying,omitempty"`
}

// ProgressionsResult — прогрессивная карта (вторичные прогрессии) на дату target.
type ProgressionsResult struct {
	AgeYears       float64       `json:"age_years"`
	ProgressedTime time.Time     `json:"progressed_time"`
	Planets        []Position    `json:"planets"`
	Houses         []House       `json:"houses"`
	Aspects        []CrossAspect `json:"aspects"` // прогрессивные → натальные в орбе
	NatalSunLon    float64       `json:"natal_sun_lon"`
	ProgressedSun  float64       `json:"progressed_sun_lon"`
	ProgressedMoon float64       `json:"progressed_moon_lon"`
	SolarArc       float64       `json:"solar_arc"`
	MoonPhaseAngle float64       `json:"progressed_moon_phase_angle"`
	MoonPhase      string        `json:"progressed_moon_phase"`
}

// secondariesChart — прогрессивные положения на момент прогрессии.
func (c *Calculator) secondariesChart(ctx context.Context, birth, target time.Time, lat, lon float64, hsys string) (*AstroResult, time.Time, float64, error) {
	age := ageTropicalYears(birth, target)
	pt := progressedMoment(birth, target)
	res, err := c.ComputeNatal(ctx, pt, lat, lon, hsys)
	if err != nil {
		return nil, pt, age, err
	}
	return res, pt, age, nil
}

// ProgressedMoonPhaseName — название фазы прогрессивной Луны по углу.
func ProgressedMoonPhaseName(angle float64) string {
	a := Norm360(angle)
	switch {
	case a < 45:
		return "New Moon"
	case a < 90:
		return "Crescent"
	case a < 135:
		return "First Quarter"
	case a < 180:
		return "Gibbous"
	case a < 225:
		return "Full Moon"
	case a < 270:
		return "Disseminating"
	case a < 315:
		return "Last Quarter"
	default:
		return "Balsamic"
	}
}

// ComputeProgressions — вторичные прогрессии на дату target с аспектами
// прогрессивных планет к натальным. cfgs — аспекты и орбисы (обычно 1°).
func (c *Calculator) ComputeProgressions(ctx context.Context, birth, target time.Time, lat, lon float64, hsys string, cfgs []AspectConfig) (*ProgressionsResult, error) {
	natal, err := c.ComputeNatal(ctx, birth, lat, lon, hsys)
	if err != nil {
		return nil, fmt.Errorf("натальная карта: %w", err)
	}
	prog, pt, age, err := c.secondariesChart(ctx, birth, target, lat, lon, hsys)
	if err != nil {
		return nil, fmt.Errorf("прогрессивная карта: %w", err)
	}
	natalLon := map[int]float64{}
	for _, p := range natal.Planets {
		natalLon[p.ID] = p.Longitude
	}
	progLon := map[int]float64{}
	for _, p := range prog.Planets {
		progLon[p.ID] = p.Longitude
	}
	res := &ProgressionsResult{
		AgeYears:       age,
		ProgressedTime: pt,
		Planets:        prog.Planets,
		Houses:         prog.Houses,
		NatalSunLon:    natalLon[0],
		ProgressedSun:  progLon[0],
		ProgressedMoon: progLon[1],
		SolarArc:       Norm360(progLon[0] - natalLon[0]),
		MoonPhaseAngle: Norm360(progLon[1] - progLon[0]),
	}
	res.MoonPhase = ProgressedMoonPhaseName(res.MoonPhaseAngle)
	res.Aspects = aspectsOuterToInner(prog.Planets, natal.Planets, cfgs, true)
	return res, nil
}

// aspectsOuterToInner — аспекты внешней карты (прогрессии/дирекции) к
// натальной. Исключает пары одинаковых планет (себя с собой).
func aspectsOuterToInner(outer, inner []Position, cfgs []AspectConfig, skipSame bool) []CrossAspect {
	if len(cfgs) == 0 {
		return nil
	}
	innerByID := map[int]Position{}
	for _, p := range inner {
		if p.ID >= 0 && p.ID <= 9 {
			innerByID[p.ID] = p
		}
	}
	out := make([]CrossAspect, 0)
	for _, op := range outer {
		if op.ID < 0 || op.ID > 9 {
			continue
		}
		for id, ip := range innerByID {
			if skipSame && id == op.ID {
				continue
			}
			diff := getShortestDiff(op.Longitude, ip.Longitude)
			for _, cfg := range cfgs {
				orb := math.Abs(diff - cfg.Angle)
				if orb > cfg.Orb {
					continue
				}
				// Применяется/расходится: производная разности долгот до
				// ближайшей стороны аспекта (+angle или −angle; для 0/180
				// стороны совпадают). Натал неподвижен в прогрессиях/дирекциях.
				sd := normalizeAngle(Norm360(op.Longitude) - Norm360(ip.Longitude))
				delta := normalizeAngle(sd - cfg.Angle)
				if cfg.Angle != 0 && cfg.Angle != 180 {
					if alt := normalizeAngle(sd + cfg.Angle); math.Abs(alt) < math.Abs(delta) {
						delta = alt
					}
				}
				relSpeed := op.Speed
				applying := delta*relSpeed < 0
				out = append(out, CrossAspect{
					Planet1ID: op.ID,
					Planet2ID: id,
					Planet1:   GetPlanetName(op.ID),
					Planet2:   GetPlanetName(id),
					Type:      cfg.Name,
					Angle:     cfg.Angle,
					Degree:    diff,
					Orb:       round2(orb),
					Applying:  applying,
				})
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Orb != out[j].Orb {
			return out[i].Orb < out[j].Orb
		}
		if out[i].Planet1ID != out[j].Planet1ID {
			return out[i].Planet1ID < out[j].Planet1ID
		}
		return out[i].Planet2ID < out[j].Planet2ID
	})
	return out
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
func round4(v float64) float64 { return math.Round(v*10000) / 10000 }

// CrossEvent — точный аспект (прогрессия/дирекция) с датой.
type CrossEvent struct {
	Planet1ID int       `json:"planet_1_id"`
	Planet2ID int       `json:"planet_2_id"`
	Planet1   string    `json:"planet_1"`
	Planet2   string    `json:"planet_2"`
	Type      string    `json:"type"`
	Angle     float64   `json:"angle"`
	Date      time.Time `json:"date"`
}

// ComputeProgressedEvents — точные аспекты прогрессивных планет к натальным
// в окне [start, end]. Перебор с шагом и уточнение делением отрезка.
func (c *Calculator) ComputeProgressedEvents(ctx context.Context, birth, start, end time.Time, lat, lon float64, hsys string,
	natalIDs, progIDs []int, cfgs []AspectConfig) ([]CrossEvent, error) {
	if end.Before(start) {
		return nil, fmt.Errorf("конец периода раньше начала")
	}
	if end.Sub(start) > 40*365*24*time.Hour {
		return nil, fmt.Errorf("период прогрессий больше 40 лет — сократи окно")
	}
	if len(progIDs) == 0 {
		progIDs = []int{0, 1, 2, 3, 4, 5, 6}
	}
	if len(natalIDs) == 0 {
		natalIDs = []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	}
	if len(cfgs) == 0 {
		return nil, nil
	}
	if ctx != nil {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
	}
	natal, err := c.ComputeNatal(ctx, birth, lat, lon, hsys)
	if err != nil {
		return nil, err
	}
	natalLon := map[int]float64{}
	for _, p := range natal.Planets {
		natalLon[p.ID] = p.Longitude
	}
	step := 10 * 24 * time.Hour
	if d := end.Sub(start); d < 180*24*time.Hour {
		step = 2 * 24 * time.Hour
	}
	// Сетка моментов и прогрессивных долгот (один расчёт на момент, а не на
	// каждую пару планет): иначе длинное окно считалось бы десятки секунд.
	type sample struct {
		t   time.Time
		lon map[int]float64
	}
	var samples []sample
	for t := start; !t.After(end); t = t.Add(step) {
		pt := progressedMoment(birth, t)
		pp := c.PlanetPositions(pt, progIDs)
		m := make(map[int]float64, len(pp))
		for _, p := range pp {
			m[p.ID] = p.Longitude
		}
		samples = append(samples, sample{t: t, lon: m})
	}
	if len(samples) == 0 || !samples[len(samples)-1].t.Equal(end) {
		pt := progressedMoment(birth, end)
		pp := c.PlanetPositions(pt, progIDs)
		m := make(map[int]float64, len(pp))
		for _, p := range pp {
			m[p.ID] = p.Longitude
		}
		samples = append(samples, sample{t: end, lon: m})
	}
	lonAt := func(t time.Time, id int) float64 {
		pt := progressedMoment(birth, t)
		pp := c.PlanetPositions(pt, []int{id})
		if len(pp) == 0 {
			return math.NaN()
		}
		return pp[0].Longitude
	}
	var events []CrossEvent
	for _, pid := range progIDs {
		if ctx != nil {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			default:
			}
		}
		for _, nid := range natalIDs {
			if pid == nid {
				continue
			}
			nlon, ok := natalLon[nid]
			if !ok {
				continue
			}
			for _, cfg := range cfgs {
				angles := []float64{cfg.Angle}
				if cfg.Angle != 0 && cfg.Angle != 180 {
					angles = append(angles, -cfg.Angle)
				}
				for _, ang := range angles {
					fAt := func(lonVal float64) float64 {
						return normalizeAngle(Norm360(lonVal) - Norm360(nlon) - ang)
					}
					prev := math.NaN()
					for i, sm := range samples {
						lv, ok := sm.lon[pid]
						if !ok {
							prev = math.NaN()
							continue
						}
						cur := fAt(lv)
						if math.Abs(cur) < 1e-4 {
							events = append(events, makeCrossEvent(pid, nid, cfg, ang, sm.t))
						} else if !math.IsNaN(prev) && prev*cur < 0 && math.Abs(prev-cur) < 90 {
							lo := samples[i-1].t
							hi := sm.t
							flo := prev
							for k := 0; k < 24; k++ {
								mid := lo.Add(hi.Sub(lo) / 2)
								mLon := lonAt(mid, pid)
								if math.IsNaN(mLon) {
									break
								}
								fMid := fAt(mLon)
								if flo*fMid <= 0 {
									hi = mid
								} else {
									lo = mid
									flo = fMid
								}
							}
							events = append(events, makeCrossEvent(pid, nid, cfg, ang, lo.Add(hi.Sub(lo)/2)))
						}
						prev = cur
					}
				}
			}
		}
	}
	sort.SliceStable(events, func(i, j int) bool { return events[i].Date.Before(events[j].Date) })
	out := events[:0]
	for _, e := range events {
		dup := false
		for _, p := range out {
			if p.Planet1ID == e.Planet1ID && p.Planet2ID == e.Planet2ID && p.Type == e.Type && math.Abs(p.Date.Sub(e.Date).Hours()) < 24 {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, e)
		}
	}
	return out, nil
}

func makeCrossEvent(pid, nid int, cfg AspectConfig, ang float64, t time.Time) CrossEvent {
	return CrossEvent{
		Planet1ID: pid, Planet2ID: nid,
		Planet1: GetPlanetName(pid), Planet2: GetPlanetName(nid),
		Type: cfg.Name, Angle: cfg.Angle, Date: t,
	}
}

// ============================================================================
// Дирекции: солнечные дуги и символические (1° = год / ключ Найбода)
// ============================================================================

// DirectionsResult — дирекционная карта на дату target.
type DirectionsResult struct {
	Key            string        `json:"key"` // solar_arc | ptolemy | naibod
	AgeYears       float64       `json:"age_years"`
	Arc            float64       `json:"arc"`     // градусы дуги
	Planets        []Position    `json:"planets"` // дирекционные положения (те же id)
	Cusps          []float64     `json:"cusps"`
	Aspects        []CrossAspect `json:"aspects"` // дирекционные → натальные в орбе
	Events         []CrossEvent  `json:"events,omitempty"`
	RateDegPerYear float64       `json:"rate_deg_per_year,omitempty"`
}

// DirectionKeys — поддерживаемые ключи символических дирекций.
var DirectionKeys = map[string]float64{
	"ptolemy": 1.0,
	"naibod":  0.98564736, // средняя суточная скорость Солнца по долготе
}

// directionArc — дуга дирекции на дату target для выбранного ключа.
func (c *Calculator) directionArc(birth, target time.Time, key string) (float64, float64, float64, error) {
	age := ageTropicalYears(birth, target)
	switch key {
	case "ptolemy":
		return age, age, DirectionKeys["ptolemy"], nil
	case "naibod", "symbolic":
		return age * DirectionKeys["naibod"], age, DirectionKeys["naibod"], nil
	case "solar_arc", "":
		// Прогрессивное Солнце на дату = реальное Солнце в момент birth+age дней.
		pt := progressedMoment(birth, target)
		natalSun := c.PlanetPositions(birth, []int{0})
		progSun := c.PlanetPositions(pt, []int{0})
		if len(natalSun) == 0 || len(progSun) == 0 {
			return 0, age, 0, fmt.Errorf("не удалось рассчитать Солнце для солнечной дуги")
		}
		arc := normalizeAngle(Norm360(progSun[0].Longitude) - Norm360(natalSun[0].Longitude))
		if age < 0 {
			arc = -math.Abs(arc)
		}
		return arc, age, 0, nil
	}
	return 0, age, 0, fmt.Errorf("неизвестный ключ дирекций %q (доступно: solar_arc, ptolemy, naibod)", key)
}

// ComputeDirections — дирекции (по умолчанию солнечные дуги) на дату target.
func (c *Calculator) ComputeDirections(ctx context.Context, birth, target time.Time, lat, lon float64, hsys, key string, cfgs []AspectConfig) (*DirectionsResult, error) {
	if key == "" {
		key = "solar_arc"
	}
	arc, age, rate, err := c.directionArc(birth, target, key)
	if err != nil {
		return nil, err
	}
	natal, err := c.ComputeNatal(ctx, birth, lat, lon, hsys)
	if err != nil {
		return nil, err
	}
	// Дирекционные планеты и куспиды.
	dirPlanets := make([]Position, 0, len(natal.Planets))
	for _, p := range natal.Planets {
		q := p
		q.Longitude = Norm360(p.Longitude + arc)
		// Дирекционная точка всегда движется вперёд по знакам — скорость
		// положительная (натальная ретроградность на знак applying не влияет).
		if sp := math.Abs(p.Speed); sp > 0 {
			q.Speed = sp
		} else {
			q.Speed = 1
		}
		dirPlanets = append(dirPlanets, q)
	}
	dirCusps := make([]float64, 0, len(natal.Houses))
	for _, h := range natal.Houses {
		dirCusps = append(dirCusps, Norm360(h.Longitude+arc))
	}
	res := &DirectionsResult{
		Key:            key,
		AgeYears:       age,
		Arc:            arc,
		Planets:        dirPlanets,
		Cusps:          dirCusps,
		RateDegPerYear: rate,
	}
	res.Aspects = aspectsOuterToInner(dirPlanets, natal.Planets, cfgs, true)
	return res, nil
}

// ComputeDirectionEvents — точные даты дирекционных аспектов в окне [start, end].
func (c *Calculator) ComputeDirectionEvents(ctx context.Context, birth, start, end time.Time, lat, lon float64, hsys, key string,
	natalIDs, dirIDs []int, cfgs []AspectConfig) ([]CrossEvent, error) {
	if key == "" {
		key = "solar_arc"
	}
	if end.Before(start) {
		return nil, fmt.Errorf("конец периода раньше начала")
	}
	if end.Sub(start) > 100*365*24*time.Hour {
		return nil, fmt.Errorf("период дирекций больше 100 лет — сократи окно")
	}
	if ctx != nil {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
	}
	if len(dirIDs) == 0 {
		dirIDs = []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	}
	if len(natalIDs) == 0 {
		natalIDs = []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	}
	natal, err := c.ComputeNatal(ctx, birth, lat, lon, hsys)
	if err != nil {
		return nil, err
	}
	natalLon := map[int]float64{}
	for _, p := range natal.Planets {
		natalLon[p.ID] = p.Longitude
	}
	arcStart, _, _, err := c.directionArc(birth, start, key)
	if err != nil {
		return nil, err
	}
	arcEnd, _, _, err := c.directionArc(birth, end, key)
	if err != nil {
		return nil, err
	}
	// Дуга монотонно растёт со временем (для всех поддерживаемых ключей).
	dateForArc := func(targetArc float64) (time.Time, bool) {
		// Бисекция по дате: arc(t) = targetArc.
		lo, hi := start, end
		for k := 0; k < 40; k++ {
			mid := lo.Add(hi.Sub(lo) / 2)
			a, _, _, aerr := c.directionArc(birth, mid, key)
			if aerr != nil {
				return time.Time{}, false
			}
			if a < targetArc {
				lo = mid
			} else {
				hi = mid
			}
		}
		return lo.Add(hi.Sub(lo) / 2), true
	}
	// Нормализуем дуги в диапазон [arcStart, arcStart+360).
	var angleSet []float64
	for _, cfg := range cfgs {
		angleSet = append(angleSet, cfg.Angle)
	}
	var events []CrossEvent
	for _, pid := range dirIDs {
		if ctx != nil {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			default:
			}
		}
		nP, ok := natalLon[pid]
		if !ok {
			continue
		}
		for _, nid := range natalIDs {
			if pid == nid {
				continue
			}
			nQ, ok := natalLon[nid]
			if !ok {
				continue
			}
			for _, cfg := range cfgs {
				for _, sgn := range []float64{1, -1} {
					if sgn < 0 && (cfg.Angle == 0 || cfg.Angle == 180) {
						continue
					}
					// Нужная дуга: dirP = natalQ + sgn*angle (mod 360)
					need := Norm360(nQ + sgn*cfg.Angle - nP)
					// Подбираем целое число оборотов, попадающее в [arcStart, arcEnd].
					for k := -2; k <= 2; k++ {
						cand := need + float64(k)*360
						if cand < arcStart || cand > arcEnd {
							continue
						}
						t, ok := dateForArc(cand)
						if !ok || t.Before(start) || t.After(end) {
							continue
						}
						events = append(events, CrossEvent{
							Planet1ID: pid, Planet2ID: nid,
							Planet1: GetPlanetName(pid), Planet2: GetPlanetName(nid),
							Type: cfg.Name, Angle: cfg.Angle, Date: t,
						})
					}
				}
			}
		}
	}
	_ = angleSet
	sort.SliceStable(events, func(i, j int) bool { return events[i].Date.Before(events[j].Date) })
	out := events[:0]
	for _, e := range events {
		dup := false
		for _, p := range out {
			if p.Planet1ID == e.Planet1ID && p.Planet2ID == e.Planet2ID && p.Type == e.Type && math.Abs(p.Date.Sub(e.Date).Hours()) < 24 {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, e)
		}
	}
	return out, nil
}

// ============================================================================
// Композит и карта Дэвисона
// ============================================================================

// ChartInput — данные одной карты для производных построений.
type ChartInput struct {
	Time time.Time
	Lat  float64
	Lon  float64
}

// CompositeResult — композитная карта или карта Дэвисона.
type CompositeResult struct {
	Method  string     `json:"method"` // composite | davison
	Planets []Position `json:"planets"`
	Houses  []House    `json:"houses"`
	Aspects []Aspect   `json:"aspects"`
	Moment  time.Time  `json:"moment,omitempty"` // для Дэвисона
	Lat     float64    `json:"lat,omitempty"`
	Lon     float64    `json:"lon,omitempty"`
}

// MidpointChart — композит: середины долгот планет и куспидов двух карт.
// Дома композита — середины соответствующих куспидов (по короткой дуге).
func (c *Calculator) ComputeComposite(ctx context.Context, a, b ChartInput, hsys string, cfgs []AspectConfig) (*CompositeResult, error) {
	ca, err := c.ComputeNatal(ctx, a.Time, a.Lat, a.Lon, hsys)
	if err != nil {
		return nil, fmt.Errorf("карта 1: %w", err)
	}
	cb, err := c.ComputeNatal(ctx, b.Time, b.Lat, b.Lon, hsys)
	if err != nil {
		return nil, fmt.Errorf("карта 2: %w", err)
	}
	bLon := map[int]Position{}
	for _, p := range cb.Planets {
		bLon[p.ID] = p
	}
	planets := make([]Position, 0, len(ca.Planets))
	for _, p := range ca.Planets {
		q, ok := bLon[p.ID]
		if !ok {
			continue
		}
		planets = append(planets, Position{
			ID:        p.ID,
			Name:      p.Name,
			Longitude: MidpointLon(p.Longitude, q.Longitude),
			Speed:     (p.Speed + q.Speed) / 2,
		})
	}
	houses := make([]House, 0, 12)
	if len(ca.Houses) == 12 && len(cb.Houses) == 12 {
		for i := 0; i < 12; i++ {
			houses = append(houses, House{
				Number:    i + 1,
				Longitude: MidpointLon(ca.Houses[i].Longitude, cb.Houses[i].Longitude),
			})
		}
	}
	aspects := buildAspectsWithConfigs(planets, cfgs)
	return &CompositeResult{Method: "composite", Planets: planets, Houses: houses, Aspects: aspects}, nil
}

// ComputeDavison — карта Дэвисона: реальная карта на середину времени между
// рождениями и середину географического расстояния (по дуге большого круга).
func (c *Calculator) ComputeDavison(ctx context.Context, a, b ChartInput, hsys string, cfgs []AspectConfig) (*CompositeResult, error) {
	moment := a.Time.UTC().Add(b.Time.UTC().Sub(a.Time.UTC()) / 2)
	lat, lon := sphericalMidpoint(a.Lat, a.Lon, b.Lat, b.Lon)
	res, err := c.ComputeNatal(ctx, moment, lat, lon, hsys)
	if err != nil {
		return nil, fmt.Errorf("карта Дэвисона: %w", err)
	}
	if len(cfgs) > 0 {
		res.Aspects = buildAspectsWithConfigs(res.Planets, cfgs)
	}
	return &CompositeResult{Method: "davison", Planets: res.Planets, Houses: res.Houses, Aspects: res.Aspects,
		Moment: moment, Lat: lat, Lon: lon}, nil
}

// sphericalMidpoint — середина дуги большого круга между двумя точками.
func sphericalMidpoint(lat1, lon1, lat2, lon2 float64) (float64, float64) {
	rad := math.Pi / 180
	p1, l1 := lat1*rad, lon1*rad
	p2, l2 := lat2*rad, lon2*rad
	x := math.Cos(p1)*math.Cos(l1) + math.Cos(p2)*math.Cos(l2)
	y := math.Cos(p1)*math.Sin(l1) + math.Cos(p2)*math.Sin(l2)
	z := math.Sin(p1) + math.Sin(p2)
	if x == 0 && y == 0 && z == 0 {
		return 0, 0
	}
	n := math.Sqrt(x*x + y*y + z*z)
	return math.Asin(z/n) / rad, math.Atan2(y, x) / rad
}

// ============================================================================
// Средние точки (космобиология Эбертина)
// ============================================================================

// Midpoint — средняя точка пары точек (планеты/углы).
type Midpoint struct {
	AID      int     `json:"a_id"`
	BID      int     `json:"b_id"`
	A        string  `json:"a"`
	B        string  `json:"b"`
	Lon      float64 `json:"lon"`
	Opposite float64 `json:"opposite"`
}

// MidpointHit — средняя точка в контакте с фокусной точкой (90°-диск).
type MidpointHit struct {
	Formula string  `json:"formula"` // A = B/C
	AID     int     `json:"a_id"`
	BID     int     `json:"b_id"`
	CID     int     `json:"c_id"`
	A       string  `json:"a"`
	B       string  `json:"b"`
	C       string  `json:"c"`
	Lon     float64 `json:"lon"`
	Orb     float64 `json:"orb"`    // по 90°-диску, градусы
	Aspect  string  `json:"aspect"` // фактический аспект A к средней точке
	Angle   float64 `json:"angle"`  // 0, 45, 90, 135, 180
}

// MidpointsResult — средние точки карты.
type MidpointsResult struct {
	Points   []Midpoint    `json:"points,omitempty"` // полный список (full=true)
	Count    int           `json:"count"`
	FocusID  int           `json:"focus_id,omitempty"`
	Focus    string        `json:"focus,omitempty"`
	Tree     []MidpointHit `json:"tree,omitempty"`     // фокусная планета = пары
	Pictures []MidpointHit `json:"pictures,omitempty"` // все формулы A = B/C
	Orb      float64       `json:"orb"`
}

// midPointDef — точка для средних: планета 0..9, Asc (101), MC (110).
type midPointDef struct {
	ID   int
	Name func() string
	Lon  float64
}

// ComputeMidpoints — все средние точки планет (0..9) + Asc/MC, дерево
// фокусной точки и планетарные картины A = B/C на 90°-диске с орбом orb.
// focusID < 0 — без фокусной точки/дерева. full — вернуть полный список.
func (c *Calculator) ComputeMidpoints(ctx context.Context, t time.Time, lat, lon float64, hsys string, focusID int, orb float64, full bool) (*MidpointsResult, error) {
	natal, err := c.ComputeNatal(ctx, t, lat, lon, hsys)
	if err != nil {
		return nil, err
	}
	if orb <= 0 {
		orb = 1.5
	}
	if orb > 10 {
		orb = 10
	}
	pts := []midPointDef{}
	for _, p := range natal.Planets {
		if p.ID >= 0 && p.ID <= 9 {
			id := p.ID
			pts = append(pts, midPointDef{ID: id, Name: func() string { return GetPlanetName(id) }, Lon: p.Longitude})
		}
	}
	if len(natal.Houses) == 12 {
		pts = append(pts, midPointDef{ID: 101, Name: func() string { return "Asc" }, Lon: natal.Houses[0].Longitude})
		pts = append(pts, midPointDef{ID: 110, Name: func() string { return "MC" }, Lon: natal.Houses[9].Longitude})
	}
	pairKey := func(a, b int) string { return fmt.Sprintf("%d:%d", a, b) }
	// Все средние точки.
	mid := map[string]Midpoint{}
	var all []Midpoint
	for i := 0; i < len(pts); i++ {
		for j := i + 1; j < len(pts); j++ {
			a, b := pts[i], pts[j]
			ml := MidpointLon(a.Lon, b.Lon)
			m := Midpoint{AID: a.ID, BID: b.ID, A: a.Name(), B: b.Name(), Lon: ml, Opposite: Norm360(ml + 180)}
			mid[pairKey(a.ID, b.ID)] = m
			all = append(all, m)
		}
	}
	res := &MidpointsResult{Count: len(all), Orb: orb}
	if full {
		res.Points = all
	}
	// Контакт точки A с средней точкой B/C: расстояние по 90°-диску.
	contact := func(aLon, midLon float64) (float64, float64, string) {
		// Фактический аспект A к M (0/45/90/135/180) и уклонение от него.
		diff := math.Abs(normalizeAngle(Norm360(aLon) - Norm360(midLon)))
		bestOrb, bestAng := 999.0, 0.0
		for _, ang := range []float64{0, 45, 90, 135, 180} {
			o := math.Abs(diff - ang)
			if o < bestOrb {
				bestOrb, bestAng = o, ang
			}
		}
		// Эквивалент по 90°-диску равен bestOrb для всех этих углов.
		names := map[float64]string{0: "Conjunction", 45: "Semisquare", 90: "Square", 135: "Sesquiquadrate", 180: "Opposition"}
		return bestOrb, bestAng, names[bestAng]
	}
	// Фокусная точка и её дерево.
	focusIdx := -1
	if focusID >= 0 {
		for i, p := range pts {
			if p.ID == focusID {
				focusIdx = i
				break
			}
		}
	}
	if focusIdx >= 0 {
		f := pts[focusIdx]
		res.FocusID = f.ID
		res.Focus = f.Name()
		for _, m := range all {
			if m.AID == f.ID || m.BID == f.ID {
				continue
			}
			o, ang, an := contact(f.Lon, m.Lon)
			if o > orb {
				continue
			}
			res.Tree = append(res.Tree, MidpointHit{
				Formula: f.Name() + " = " + m.A + "/" + m.B,
				AID:     f.ID, BID: m.AID, CID: m.BID, A: f.Name(), B: m.A, C: m.B,
				Lon: m.Lon, Orb: round2(o), Aspect: an, Angle: ang,
			})
		}
		sort.SliceStable(res.Tree, func(i, j int) bool { return res.Tree[i].Orb < res.Tree[j].Orb })
	}
	// Планетарные картины: A = B/C для всех точек A (0..9 + Asc/MC).
	for _, a := range pts {
		for _, m := range all {
			if m.AID == a.ID || m.BID == a.ID {
				continue
			}
			o, ang, an := contact(a.Lon, m.Lon)
			if o > orb {
				continue
			}
			res.Pictures = append(res.Pictures, MidpointHit{
				Formula: a.Name() + " = " + m.A + "/" + m.B,
				AID:     a.ID, BID: m.AID, CID: m.BID, A: a.Name(), B: m.A, C: m.B,
				Lon: m.Lon, Orb: round2(o), Aspect: an, Angle: ang,
			})
		}
	}
	sort.SliceStable(res.Pictures, func(i, j int) bool {
		if res.Pictures[i].Orb != res.Pictures[j].Orb {
			return res.Pictures[i].Orb < res.Pictures[j].Orb
		}
		if res.Pictures[i].AID != res.Pictures[j].AID {
			return res.Pictures[i].AID < res.Pictures[j].AID
		}
		if res.Pictures[i].BID != res.Pictures[j].BID {
			return res.Pictures[i].BID < res.Pictures[j].BID
		}
		return res.Pictures[i].CID < res.Pictures[j].CID
	})
	if len(res.Pictures) > 120 {
		res.Pictures = res.Pictures[:120]
	}
	return res, nil
}
