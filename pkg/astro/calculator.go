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
	"runtime"
	"sort"
	"time"
	"unsafe"
)

type Calculator struct {
	ephePath string
	cPath    *C.char
	locked   bool
}

func NewCalculator(ephePath string) *Calculator {
	// Привязываем горутину к текущему OS-потоку на всё время жизни калькулятора.
	// Swiss Ephemeris (предсобранная libswe.a) хранит путь к эфемеридам и файловые
	// дескрипторы в состоянии, не переживающем миграцию горутины между потоками:
	// Go переносит горутину на другой поток прямо посреди расчёта (видно в strace
	// по смене TID), после чего вызовы swe идут по путям по умолчанию и молча
	// падают в менее точную встроенную теорию Moshier — отсюда плавающие ±1 мин
	// (изредка больше) в событиях на границе минуты от прогона к прогону тем же
	// бинарником. Close снимает привязку, вызывать его обязательно (везде defer).
	runtime.LockOSThread()
	cPath := C.CString(ephePath)
	C.swe_set_ephe_path(cPath)
	return &Calculator{
		ephePath: ephePath,
		cPath:    cPath,
		locked:   true,
	}
}

func (c *Calculator) Close() {
	if c.cPath != nil {
		C.free(unsafe.Pointer(c.cPath))
		c.cPath = nil
	}
	C.swe_close()
	if c.locked {
		c.locked = false
		runtime.UnlockOSThread()
	}
}

func GetPlanetName(id int) string {
	names := map[int]string{
		0: "Sun", 1: "Moon", 2: "Mercury", 3: "Venus", 4: "Mars",
		5: "Jupiter", 6: "Saturn", 7: "Uranus", 8: "Neptune", 9: "Pluto",
		10: "Mean Node", 11: "True Node", 12: "Lilith",
		15: "Chiron", 16: "Pholus", 17: "Ceres", 18: "Pallas", 19: "Juno", 20: "Vesta",
	}
	if name, ok := names[id]; ok {
		return name
	}
	if info, ok := pointByID[id]; ok {
		return info.Name
	}
	return fmt.Sprintf("Point %d", id)
}

// Флаги Swiss Ephemeris, используемые в расчёте периода. Значения совпадают
// с include/swephexp.h (SEFLG_SWIEPH и т.д.); продублированы здесь, чтобы
// вызывающий код (astro-core) мог проверять маску битов без cgo.
const (
	FlagSwissEph     = 2
	FlagMoshier      = 4
	FlagHeliocentric = 8
	FlagSpeed        = 256
)

// GetPlanetIDs возвращает список ID планет для расчетов
func GetPlanetIDs() []int {
	return []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12}
}

// GetHeliocentricPlanetIDs — тела, для которых гелиоцентрическая долгота имеет
// смысл. Солнце (0), узлы (10/11) и Лилит (12) в гелиоцентрической системе
// всегда 0° и в выдачу/аспекты не попадают. Луна остаётся: SE считает её
// гелиоцентрическое положение на основе Земли.
func GetHeliocentricPlanetIDs() []int {
	return []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
}

// calcPlanetWithFlags рассчитывает положение планеты с заданными флагами SE.
func calcPlanetWithFlags(id int, tjdUt C.double, flags int, xx *[6]C.double, serr *[256]C.char) (Position, bool) {
	if C.swe_calc_ut(tjdUt, C.int(id), C.int(flags), (*C.double)(unsafe.Pointer(xx)), (*C.char)(unsafe.Pointer(serr))) < 0 {
		return Position{}, false
	}
	return Position{
		ID:        id,
		Name:      GetPlanetName(id),
		Longitude: float64(xx[0]),
		Latitude:  float64(xx[1]),
		Speed:     float64(xx[3]),
	}, true
}

// calcPlanet рассчитывает положение планеты (без дома) на заданный юлианский момент.
func calcPlanet(id int, tjdUt C.double, xx *[6]C.double, serr *[256]C.char) (Position, bool) {
	return calcPlanetWithFlags(id, tjdUt, FlagSwissEph|FlagSpeed, xx, serr)
}

// calcPlanetWithHouse рассчитывает положение планеты с номером её дома.
func calcPlanetWithHouse(id int, tjdUt, lat, armc, eps C.double, hsys C.int, xx *[6]C.double, serr *[256]C.char) (Position, bool) {
	p, ok := calcPlanet(id, tjdUt, xx, serr)
	if !ok {
		return Position{}, false
	}
	p.House = int(C.swe_house_pos(armc, lat, eps, hsys, (*C.double)(unsafe.Pointer(xx)), (*C.char)(unsafe.Pointer(serr))))
	return p, true
}

// AspectOptions — настройки орбисов расчёта. Orbs задаёт орбисы аспектов
// планет между собой, HouseOrbs — аспектов планет к началам домов (nil —
// используются Orbs). nil/пустая карта — прежние мажорные орбисы MajorAspects.
type AspectOptions struct {
	Orbs      map[float64]float64
	HouseOrbs map[float64]float64
}

func (o AspectOptions) planetConfigs() []AspectConfig {
	if len(o.Orbs) == 0 {
		return MajorAspects
	}
	return AspectConfigsForOrbs(o.Orbs)
}

func (o AspectOptions) houseConfigs() []AspectConfig {
	if len(o.HouseOrbs) > 0 {
		return AspectConfigsForOrbs(o.HouseOrbs)
	}
	if len(o.Orbs) > 0 {
		return AspectConfigsForOrbs(o.Orbs)
	}
	return MajorAspects
}

// buildAspectsWithConfigs находит аспекты внутри списка планет по заданным
// конфигурациям и сортирует их. Пустой список конфигураций — MajorAspects.
func buildAspectsWithConfigs(planets []Position, cfgs []AspectConfig) []Aspect {
	var aspectsList []Aspect
	if len(cfgs) == 0 {
		cfgs = MajorAspects
	}
	for i := 0; i < len(planets); i++ {
		for j := i + 1; j < len(planets); j++ {
			p1 := planets[i]
			p2 := planets[j]

			if name, _, exactDiff, isAspect := CalculateAspectWith(p1.Longitude, p2.Longitude, cfgs); isAspect {
				aspectsList = append(aspectsList, Aspect{
					Planet1ID: p1.ID,
					Planet2ID: p2.ID,
					Planet1:   p1.Name,
					Planet2:   p2.Name,
					Type:      name,
					Degree:    exactDiff,
					Orb:       exactDiff,
				})
			}
		}
	}

	sortAspects(aspectsList)
	return aspectsList
}

// buildAspects находит все пары мажорных аспектов внутри списка планет и сортирует их.
func buildAspects(planets []Position) []Aspect {
	return buildAspectsWithConfigs(planets, MajorAspects)
}

// sortAspects упорядочивает аспекты по паре id: сначала первая планета, затем
// вторая. Куспиды (id ≥ 101) оказываются после планет с тем же первым id.
func sortAspects(aspectsList []Aspect) {
	sort.Slice(aspectsList, func(i, j int) bool {
		if aspectsList[i].Planet1ID == aspectsList[j].Planet1ID {
			return aspectsList[i].Planet2ID < aspectsList[j].Planet2ID
		}
		return aspectsList[i].Planet1ID < aspectsList[j].Planet1ID
	})
}

// ComputeNatal выполняет натальный расчет.
// housePoints — номера домов (1..12), к куспидам которых нужно посчитать
// аспекты планет; пусто — прежнее поведение без аспектов к домам.
func (c *Calculator) ComputeNatal(ctx context.Context, t time.Time, lat, lon float64, hsys string, housePoints ...int) (*AstroResult, error) {
	return c.ComputeNatalWithOpts(ctx, t, lat, lon, hsys, housePoints, AspectOptions{})
}

// ComputeNatalWithOpts — натальный расчёт с настройками орбисов (включая
// минорные аспекты, если они есть в opts.Orbs).
func (c *Calculator) ComputeNatalWithOpts(ctx context.Context, t time.Time, lat, lon float64, hsys string, housePoints []int, opts AspectOptions) (*AstroResult, error) {
	var dret [2]C.double
	C.swe_utc_to_jd(
		C.int(t.Year()), C.int(int(t.Month())), C.int(t.Day()),
		C.int(t.Hour()), C.int(t.Minute()), C.double(t.Second()),
		C.SE_GREG_CAL,
		&dret[0],
		nil,
	)
	tjdUt := dret[1]

	var houses [13]C.double
	var ascmc [10]C.double
	var serr [256]C.char

	cHsys := C.int(hsys[0])
	C.swe_houses(tjdUt, C.double(lat), C.double(lon), cHsys, (*C.double)(unsafe.Pointer(&houses)), (*C.double)(unsafe.Pointer(&ascmc)))

	var housesList []House
	for i := 1; i <= 12; i++ {
		housesList = append(housesList, House{
			Number:    i,
			Longitude: float64(houses[i]),
		})
	}

	armc := ascmc[2]
	var eps [6]C.double

	C.swe_calc_ut(tjdUt, C.SE_ECL_NUT, C.SEFLG_SWIEPH, (*C.double)(unsafe.Pointer(&eps)), (*C.char)(unsafe.Pointer(&serr)))

	var planetsList []Position
	var xx [6]C.double

	for _, id := range GetPlanetIDs() {
		if p, ok := calcPlanetWithHouse(id, tjdUt, C.double(lat), armc, eps[0], cHsys, &xx, &serr); ok {
			planetsList = append(planetsList, p)
		}
	}

	var aspectsList []Aspect
	aspectsList = buildAspectsWithConfigs(planetsList, opts.planetConfigs())
	if len(housePoints) > 0 {
		aspectsList = append(aspectsList, BuildAspectsToHousePointsWithConfigs(planetsList, BuildHousePoints(housesList, housePoints), opts.houseConfigs())...)
		sortAspects(aspectsList)
	}

	return &AstroResult{
		Type:      "natal",
		Timestamp: t,
		Planets:   planetsList,
		Houses:    housesList,
		Aspects:   aspectsList,
	}, nil
}

// ComputeSynastry выполняет расчет совместимости.
// housePoints — номера домов карты A (1..12): считаются аспекты планет B
// к куспидам A; пусто — прежнее поведение.
func (c *Calculator) ComputeSynastry(ctx context.Context, t1, t2 time.Time, lat1, lon1 float64, hsys string, housePoints ...int) (*AstroResult, error) {
	return c.ComputeSynastryWithOpts(ctx, t1, t2, lat1, lon1, hsys, housePoints, AspectOptions{})
}

// ComputeSynastryWithOpts — синастрия с настройками орбисов.
func (c *Calculator) ComputeSynastryWithOpts(ctx context.Context, t1, t2 time.Time, lat1, lon1 float64, hsys string, housePoints []int, opts AspectOptions) (*AstroResult, error) {
	var dret1, dret2 [2]C.double
	C.swe_utc_to_jd(C.int(t1.Year()), C.int(int(t1.Month())), C.int(t1.Day()), C.int(t1.Hour()), C.int(t1.Minute()), C.double(t1.Second()), C.SE_GREG_CAL, &dret1[0], nil)
	C.swe_utc_to_jd(C.int(t2.Year()), C.int(int(t2.Month())), C.int(t2.Day()), C.int(t2.Hour()), C.int(t2.Minute()), C.double(t2.Second()), C.SE_GREG_CAL, &dret2[0], nil)
	tjdUt1 := dret1[1]
	tjdUt2 := dret2[1]

	var houses [13]C.double
	var ascmc [10]C.double
	var serr [256]C.char
	cHsys := C.int(hsys[0])
	C.swe_houses(tjdUt1, C.double(lat1), C.double(lon1), cHsys, (*C.double)(unsafe.Pointer(&houses)), (*C.double)(unsafe.Pointer(&ascmc)))

	var housesList []House
	for i := 1; i <= 12; i++ {
		housesList = append(housesList, House{Number: i, Longitude: float64(houses[i])})
	}

	armc1 := ascmc[2]
	var eps1 [6]C.double
	C.swe_calc_ut(tjdUt1, C.SE_ECL_NUT, C.SEFLG_SWIEPH, (*C.double)(unsafe.Pointer(&eps1)), (*C.char)(unsafe.Pointer(&serr)))

	var planetsA []Position
	var xx [6]C.double

	for _, id := range GetPlanetIDs() {
		if p, ok := calcPlanetWithHouse(id, tjdUt1, C.double(lat1), armc1, eps1[0], cHsys, &xx, &serr); ok {
			planetsA = append(planetsA, p)
		}
	}

	var planetsB []Position
	for _, id := range GetPlanetIDs() {
		if p, ok := calcPlanetWithHouse(id, tjdUt2, C.double(lat1), armc1, eps1[0], cHsys, &xx, &serr); ok {
			planetsB = append(planetsB, p)
		}
	}

	var aspectsList []Aspect
	planetCfgs := opts.planetConfigs()
	houseCfgs := opts.houseConfigs()
	for _, pB := range planetsB {
		for _, pA := range planetsA {
			if name, _, exactDiff, isAspect := CalculateAspectWith(pB.Longitude, pA.Longitude, planetCfgs); isAspect {
				aspectsList = append(aspectsList, Aspect{
					Planet1ID: pB.ID,
					Planet2ID: pA.ID,
					Planet1:   pB.Name + " (Transit)",
					Planet2:   pA.Name + " (Natal)",
					Type:      name,
					Degree:    exactDiff,
					Orb:       exactDiff,
				})
			}
		}
	}

	// Планеты B → куспиды A: псевдо-ID начала дома 100+номер.
	if len(housePoints) > 0 {
		cuspsA := BuildHousePoints(housesList, housePoints)
		for _, pB := range planetsB {
			for _, cusp := range cuspsA {
				if name, _, exactDiff, isAspect := CalculateAspectWith(pB.Longitude, cusp.Longitude, houseCfgs); isAspect {
					aspectsList = append(aspectsList, Aspect{
						Planet1ID: pB.ID,
						Planet2ID: cusp.ID,
						Planet1:   pB.Name + " (Transit)",
						Planet2:   cusp.Name + " (Natal)",
						Type:      name,
						Degree:    exactDiff,
						Orb:       exactDiff,
					})
				}
			}
		}
	}

	sortAspects(aspectsList)

	return &AstroResult{
		Type:      "synastry",
		Timestamp: t2,
		Planets:   planetsA,
		Houses:    housesList,
		PlanetsB:  planetsB,
		HousesB:   housesList,
		Aspects:   aspectsList,
	}, nil
}

// ComputePeriod выполняет расчет движения за период.
// flags — флаги Swiss Ephemeris; 0 означает SWIEPH|SPEED (топоцентрический
// режим по умолчанию, как было до появления параметра flag в API).
func (c *Calculator) ComputePeriod(ctx context.Context, start, end time.Time, stepHours, flags int) (*AstroResult, error) {
	if stepHours <= 0 {
		stepHours = 24
	}
	if flags == 0 {
		flags = FlagSwissEph | FlagSpeed
	}
	ids := GetPlanetIDs()
	if flags&FlagHeliocentric != 0 {
		ids = GetHeliocentricPlanetIDs()
	}

	var slices []TimeSlice

	for currentTime := start; !currentTime.After(end); currentTime = currentTime.Add(time.Duration(stepHours) * time.Hour) {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		var dret [2]C.double
		C.swe_utc_to_jd(C.int(currentTime.Year()), C.int(int(currentTime.Month())), C.int(currentTime.Day()), C.int(currentTime.Hour()), C.int(currentTime.Minute()), C.double(currentTime.Second()), C.SE_GREG_CAL, &dret[0], nil)
		tjdUt := dret[1]

		var planets []Position
		var xx [6]C.double
		var serr [256]C.char

		for _, id := range ids {
			if p, ok := calcPlanetWithFlags(id, tjdUt, flags, &xx, &serr); ok {
				planets = append(planets, p)
			}
		}

		var aspects []Aspect
		aspects = buildAspects(planets)

		slices = append(slices, TimeSlice{
			Timestamp: currentTime,
			Planets:   planets,
			Aspects:   aspects,
		})
	}

	return &AstroResult{
		Type:      "period",
		Timestamp: start,
		Slices:    slices,
	}, nil
}

func dateToJulian(t time.Time) C.double {
	var dret [2]C.double
	C.swe_utc_to_jd(
		C.int(t.Year()), C.int(int(t.Month())), C.int(t.Day()),
		C.int(t.Hour()), C.int(t.Minute()), C.double(t.Second()),
		C.SE_GREG_CAL,
		&dret[0],
		nil,
	)
	return dret[1] // dret[0] is ET, dret[1] is UT
}
