package astro

import (
	"fmt"
	"math"
	"sort"
	"strconv"
)

// AspectConfig задает параметры для поиска аспекта
type AspectConfig struct {
	Name  string
	Angle float64
	Orb   float64
}

var MajorAspects = []AspectConfig{
	{Name: "Conjunction", Angle: 0, Orb: 6.0},
	{Name: "Sextile", Angle: 60, Orb: 4.0},
	{Name: "Square", Angle: 90, Orb: 5.0},
	{Name: "Trine", Angle: 120, Orb: 6.0},
	{Name: "Opposition", Angle: 180, Orb: 4.0},
}

// CalculateAspect проверяет наличие аспекта между двумя долготами (0-360)
func CalculateAspect(lon1, lon2 float64) (string, float64, float64, bool) {
	diff := getShortestDiff(lon1, lon2)

	for _, asp := range MajorAspects {
		exactDiff := math.Abs(diff - asp.Angle)
		if exactDiff <= asp.Orb {
			return asp.Name, asp.Angle, exactDiff, true
		}
	}
	return "", 0, 0, false
}

// aspectAngle возвращает угол аспекта по его имени (Conjunction, Sextile, ...).
// Сначала ищем в MajorAspects, затем в AspectDict — так точные расчёты
// работают и для минорных аспектов (30/45/72/135/150).
func aspectAngle(name string) float64 {
	for _, a := range MajorAspects {
		if a.Name == name {
			return a.Angle
		}
	}
	for raw, n := range AspectDict {
		if n == name {
			if a, err := strconv.ParseFloat(raw, 64); err == nil {
				return a
			}
		}
	}
	return 0
}

// AspectNameForAngle возвращает английское имя аспекта по углу.
func AspectNameForAngle(angle float64) string {
	if name := AspectDict[strconv.FormatFloat(angle, 'f', -1, 64)]; name != "" {
		return name
	}
	return fmt.Sprintf("%.0f", angle)
}

// AspectConfigsWithOrbs строит конфигурации для выбранных углов с орбами из
// карты orbs; для угла без записи используется fallback. Нулевой/отрицательный
// орб допустим только как «точное попадание» (0).
func AspectConfigsWithOrbs(angles []float64, orbs map[float64]float64, fallback float64) []AspectConfig {
	seen := make(map[float64]bool, len(angles))
	cfgs := make([]AspectConfig, 0, len(angles))
	for _, a := range angles {
		if seen[a] || a < 0 || a > 180 {
			continue
		}
		seen[a] = true
		orb := fallback
		if v, ok := orbs[a]; ok {
			orb = v
		}
		if orb < 0 {
			orb = 0
		}
		cfgs = append(cfgs, AspectConfig{Name: AspectNameForAngle(a), Angle: a, Orb: orb})
	}
	return cfgs
}

// AspectConfigsForOrbs строит конфигурации по всем ключам карты орбисов
// (углы без выбранного аспекта просто отсутствуют в карте).
func AspectConfigsForOrbs(orbs map[float64]float64) []AspectConfig {
	if len(orbs) == 0 {
		return nil
	}
	angles := make([]float64, 0, len(orbs))
	for a := range orbs {
		if a >= 0 && a <= 180 {
			angles = append(angles, a)
		}
	}
	sort.Float64s(angles)
	cfgs := make([]AspectConfig, 0, len(angles))
	for _, a := range angles {
		orb := orbs[a]
		if orb < 0 {
			orb = 0
		}
		cfgs = append(cfgs, AspectConfig{Name: AspectNameForAngle(a), Angle: a, Orb: orb})
	}
	return cfgs
}

// MajorAspectAngles — углы мажорных аспектов (используются по умолчанию в natal-period).
var MajorAspectAngles = []float64{0, 60, 90, 120, 180}

// AspectConfigs строит список конфигураций аспектов для заданных углов с единым орбом.
func AspectConfigs(angles []float64, orb float64) []AspectConfig {
	cfgs := make([]AspectConfig, 0, len(angles))
	for _, a := range angles {
		name := AspectDict[strconv.FormatFloat(a, 'f', -1, 64)]
		if name == "" {
			name = fmt.Sprintf("%.0f", a)
		}
		cfgs = append(cfgs, AspectConfig{Name: name, Angle: a, Orb: orb})
	}
	return cfgs
}

// CalculateAspectWith проверяет наличие аспекта между двумя долготами по заданному набору конфигураций.
func CalculateAspectWith(lon1, lon2 float64, configs []AspectConfig) (string, float64, float64, bool) {
	diff := getShortestDiff(lon1, lon2)
	for _, asp := range configs {
		exactDiff := math.Abs(diff - asp.Angle)
		if exactDiff <= asp.Orb {
			return asp.Name, asp.Angle, exactDiff, true
		}
	}
	return "", 0, 0, false
}
