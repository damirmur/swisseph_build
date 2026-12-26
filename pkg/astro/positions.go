package astro

/*
#cgo CFLAGS: -I${SRCDIR}/../../../swisseph_build/include
#cgo LDFLAGS: -L${SRCDIR}/../../../swisseph_build/lib -lswe -lm
#include "swephexp.h"
*/
import "C"

import (
	"time"
)

// PlanetPositions — геоцентрические долготы и скорости планет на момент t (UT).
// Порядок результата совпадает с ids; планеты, которые не удалось посчитать,
// пропускаются. Нужен слою прогноза для снимков конфигураций и резонанса.
func (c *Calculator) PlanetPositions(t time.Time, ids []int) []PlanetPoint {
	jd := dateToJulian(t)
	out := make([]PlanetPoint, 0, len(ids))
	var xx [6]C.double
	var serr [256]C.char
	for _, id := range ids {
		if C.swe_calc_ut(jd, C.int(id), C.SEFLG_SWIEPH|C.SEFLG_SPEED, &xx[0], &serr[0]) < 0 {
			continue
		}
		out = append(out, PlanetPoint{
			ID:        id,
			Longitude: float64(xx[0]),
			Speed:     float64(xx[3]),
		})
	}
	return out
}
