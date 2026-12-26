package astro

/*
#cgo CFLAGS: -I${SRCDIR}/../../../swisseph_build/include
#cgo LDFLAGS: -L${SRCDIR}/../../../swisseph_build/lib -lswe -lm
#include "swephexp.h"
*/
import "C"

import (
	"sort"
	"time"
	"unsafe"
)

// Коды типов затмений в поле Aspect события календаря.
const (
	EclipseTotal     = "total"
	EclipseAnnular   = "annular"
	EclipseHybrid    = "hybrid"
	EclipsePartial   = "partial"
	EclipsePenumbral = "penumbral"
)

// Типы событий календаря для затмений.
const (
	EventEclipseSolar = "eclS"
	EventEclipseLunar = "eclL"
)

// eclipseSolarKind переводит биты возврата swe_sol_eclipse_when_glob в вид затмения.
func eclipseSolarKind(flags int32) string {
	switch {
	case flags&C.SE_ECL_TOTAL != 0:
		return EclipseTotal
	case flags&C.SE_ECL_ANNULAR_TOTAL != 0:
		return EclipseHybrid
	case flags&C.SE_ECL_ANNULAR != 0:
		return EclipseAnnular
	case flags&C.SE_ECL_PARTIAL != 0:
		return EclipsePartial
	default:
		return EclipsePartial
	}
}

// eclipseLunarKind переводит биты возврата swe_lun_eclipse_when в вид затмения.
func eclipseLunarKind(flags int32) string {
	switch {
	case flags&C.SE_ECL_TOTAL != 0:
		return EclipseTotal
	case flags&C.SE_ECL_PARTIAL != 0:
		return EclipsePartial
	default:
		return EclipsePenumbral
	}
}

// eclipseLongitudes — долготы Солнца и Луны на момент максимума затмения.
func eclipseLongitudes(jd float64) (sun, moon float64, ok bool) {
	var xxSun, xxMoon [6]C.double
	var serr [256]C.char
	if C.swe_calc_ut(C.double(jd), C.int(0), C.SEFLG_SWIEPH, (*C.double)(unsafe.Pointer(&xxSun)), (*C.char)(unsafe.Pointer(&serr))) < 0 {
		return 0, 0, false
	}
	if C.swe_calc_ut(C.double(jd), C.int(1), C.SEFLG_SWIEPH, (*C.double)(unsafe.Pointer(&xxMoon)), (*C.char)(unsafe.Pointer(&serr))) < 0 {
		return 0, 0, false
	}
	return float64(xxSun[0]), float64(xxMoon[0]), true
}

// computeEclipses ищет солнечные и лунные затмения в интервале [start, end].
// Даты событий — в поясе loc, тип — eclS/eclL, Aspect — вид затмения,
// Planets — Солнце и Луна, Degrees — их долготы на момент максимума.
func computeEclipses(start, end time.Time, loc *time.Location) []CalendarEvent {
	if loc == nil {
		loc = time.UTC
	}
	var events []CalendarEvent

	// Солнечные затмения.
	jd := float64(dateToJulian(start))
	endJD := float64(dateToJulian(end))
	var tret [10]C.double
	var serr [256]C.char
	for i := 0; i < 64; i++ { // предохранитель от зацикливания
		flags := C.swe_sol_eclipse_when_glob(C.double(jd), C.SEFLG_SWIEPH, 0, &tret[0], 0, (*C.char)(unsafe.Pointer(&serr)))
		if flags < 0 {
			break
		}
		maxJD := float64(tret[0])
		if maxJD > endJD {
			break
		}
		if maxJD >= jd-1e-9 {
			sun, moon, ok := eclipseLongitudes(maxJD)
			if ok {
				events = append(events, CalendarEvent{
					Date:    jdToUTC(maxJD).In(loc).Format("2006-01-02T15:04"),
					Type:    EventEclipseSolar,
					Planets: []string{"0", "1"},
					Aspect:  eclipseSolarKind(int32(flags)),
					Degrees: []int{int(sun), int(moon)},
				})
			}
		}
		// Следующий поиск — с момента максимума + 1 сутки.
		next := maxJD + 1
		if next <= jd {
			break
		}
		jd = next
	}

	// Лунные затмения.
	jd = float64(dateToJulian(start))
	for i := 0; i < 64; i++ {
		flags := C.swe_lun_eclipse_when(C.double(jd), C.SEFLG_SWIEPH, 0, &tret[0], 0, (*C.char)(unsafe.Pointer(&serr)))
		if flags < 0 {
			break
		}
		maxJD := float64(tret[0])
		if maxJD > endJD {
			break
		}
		if maxJD >= jd-1e-9 {
			sun, moon, ok := eclipseLongitudes(maxJD)
			if ok {
				events = append(events, CalendarEvent{
					Date:    jdToUTC(maxJD).In(loc).Format("2006-01-02T15:04"),
					Type:    EventEclipseLunar,
					Planets: []string{"0", "1"},
					Aspect:  eclipseLunarKind(int32(flags)),
					Degrees: []int{int(sun), int(moon)},
				})
			}
		}
		next := maxJD + 1
		if next <= jd {
			break
		}
		jd = next
	}

	sort.SliceStable(events, func(i, j int) bool { return events[i].Date < events[j].Date })
	return events
}
