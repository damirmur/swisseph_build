package astro

import "sort"

// Аспекты к началам домов.
//
// Куспиды домов не являются планетами, но в аспектах и событиях периода им
// нужен стабильный идентификатор: псевдо-ID 101..112 (база 100, дом = id−100).
// Та же конвенция используется на фронтенде (js/charts/aspects.js,
// js/components/chart-info.js), поэтому id куспида нельзя менять без
// синхронной правки клиента.
const HousePointBase = 100

// housePointNames — подписи начал домов, совпадают с $ad.HouseName на клиенте:
// Asc, II, III, IC, V, VI, Ds, VIII, IX, Mc, XI, XII (индекс — номер дома − 1).
var housePointNames = [...]string{
	"Asc", "II", "III", "IC", "V", "VI",
	"Ds", "VIII", "IX", "Mc", "XI", "XII",
}

// HousePointID возвращает псевдо-ID начала дома (1..12) для аспектов.
func HousePointID(house int) int {
	return HousePointBase + house
}

// HousePointName возвращает подпись начала дома: Asc, II, …, Mc, XII.
func HousePointName(house int) string {
	if house < 1 || house > len(housePointNames) {
		return ""
	}
	return housePointNames[house-1]
}

// IsHousePointID проверяет псевдо-ID куспида и возвращает номер дома.
func IsHousePointID(id int) (int, bool) {
	house := id - HousePointBase
	if house < 1 || house > 12 {
		return 0, false
	}
	return house, true
}

// BuildHousePoints превращает выбранные номера домов (1..12) в точки-куспиды
// для расчёта аспектов. Дубли и мусор отбрасываются, порядок — по номеру дома.
func BuildHousePoints(houses []House, numbers []int) []Position {
	if len(houses) == 0 || len(numbers) == 0 {
		return nil
	}
	byNumber := make(map[int]float64, len(houses))
	for _, h := range houses {
		byNumber[h.Number] = h.Longitude
	}
	seen := make(map[int]bool, len(numbers))
	out := make([]Position, 0, len(numbers))
	for _, n := range numbers {
		if n < 1 || n > 12 || seen[n] {
			continue
		}
		lon, ok := byNumber[n]
		if !ok {
			continue
		}
		seen[n] = true
		out = append(out, Position{
			ID:        HousePointID(n),
			Name:      HousePointName(n),
			Longitude: lon,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ID < out[j].ID
	})
	return out
}

// BuildAspectsToHousePoints находит аспекты планет к куспидам. Орбы и углы —
// те же, что и для планетных пар (MajorAspects); ограничения max_orb и aspects
// применяются позже в AstroResult.ApplyFilter.
func BuildAspectsToHousePoints(planets, cusps []Position) []Aspect {
	return BuildAspectsToHousePointsWithConfigs(planets, cusps, MajorAspects)
}

// BuildAspectsToHousePointsWithConfigs — то же с явными конфигурациями
// аспектов (включая минорные и пользовательские орбисы).
func BuildAspectsToHousePointsWithConfigs(planets, cusps []Position, cfgs []AspectConfig) []Aspect {
	if len(planets) == 0 || len(cusps) == 0 {
		return nil
	}
	if len(cfgs) == 0 {
		cfgs = MajorAspects
	}
	out := make([]Aspect, 0, len(planets)*len(cusps))
	for _, p := range planets {
		for _, c := range cusps {
			if name, _, exactDiff, isAspect := CalculateAspectWith(p.Longitude, c.Longitude, cfgs); isAspect {
				out = append(out, Aspect{
					Planet1ID: p.ID,
					Planet2ID: c.ID,
					Planet1:   p.Name,
					Planet2:   c.Name,
					Type:      name,
					Degree:    exactDiff,
					Orb:       exactDiff,
				})
			}
		}
	}
	return out
}
