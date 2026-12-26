package astro

// Орбитальные элементы популярных малых тел (J2000, эпоха JD 2461200.5 ≈ 2026-03-??)
// получены из JPL Small-Body Database (ssd-api.jpl.nasa.gov/sbdb.api, full-prec=1).
// Нужны для расчёта астероидов, для которых нет файлов эфемерид Swiss Ephemeris:
// движение считается по кеплеровой орбите (без возмущений) — точность достаточна
// для условных астрологических построений, но не для навигации.

/*
#cgo CFLAGS: -I${SRCDIR}/../../../swisseph_build/include
#cgo LDFLAGS: -L${SRCDIR}/../../../swisseph_build/lib -lswe -lm
#include "swephexp.h"
*/
import "C"

import (
	"fmt"
	"math"
	"strings"
	"time"
	"unsafe"
)

// AsteroidElements — кеплеровы элементы астероида (J2000, эклиптика).
type AsteroidElements struct {
	Number int
	Name   string
	Epoch  float64 // JD эпохи элементов
	E      float64
	A      float64
	I      float64 // наклонение, градусы
	Om     float64 // долгота восходящего узла, градусы
	W      float64 // аргумент перигелия, градусы
	Ma     float64 // средняя аномалия на эпоху, градусы
	N      float64 // среднее движение, градусы/сутки
}

// BuiltinAsteroids — таблица доступных астероидов по номеру.
var BuiltinAsteroidList = []AsteroidElements{
	{16, "Psyche", 2461200.5, 0.1349324738201893, 2.925720466462538, 3.098749116151128, 149.9753859305033, 230.0326782748359, 79.76939505329617, 0.1969494758105845},
	{30, "Urania", 2461200.5, 0.1266409983482966, 2.365359113065851, 2.093694210980174, 307.3953466216514, 87.22809491859155, 13.67314014299938, 0.2709308413910027},
	{55, "Pandora", 2461200.5, 0.1449759889673404, 2.758053951177517, 7.176120975711278, 10.28337587925268, 4.890787361175018, 200.6285326343068, 0.2151790262909468},
	{78, "Diana", 2461200.5, 0.2035329971843806, 2.62254755849618, 8.679488626390867, 333.2839444269683, 153.3191429720882, 201.4250721485529, 0.2320700067806932},
	{80, "Sappho", 2461200.5, 0.199965657857881, 2.296889990218229, 8.673919174292493, 218.5950689232368, 139.8098058156412, 113.7840224380319, 0.2831351452653926},
	{433, "Eros", 2461200.5, 0.2228779627700761, 1.458243716760167, 10.82854410314273, 304.2679713350896, 178.9181319135911, 62.51145501986792, 0.5597046347038453},
	{1181, "Lilith", 2461200.5, 0.1932594693436852, 2.664329683955941, 5.592148573497838, 260.5598407152684, 156.6598979328811, 357.2425263883717, 0.2266324683061821},
	{1221, "Amor", 2461200.5, 0.4347308670682633, 1.919716404464349, 11.87012985263682, 171.2356175438618, 26.75303780543283, 133.9760950671647, 0.3705514011666671},
	{136199, "Eris", 2461200.5, 0.4382385347971672, 67.93394687853566, 43.9258279471791, 36.00477044417249, 150.7949235840312, 211.774434275007, 0.001760247770619088},
	{50000, "Quaoar", 2461200.5, 0.03520019261837198, 43.15617622670811, 7.991575800732639, 188.9191248092036, 163.209046106457, 292.8487574842713, 0.003476479214379914},
	{90377, "Sedna", 2461200.5, 0.8598824585187618, 543.7195289104732, 11.92527582847476, 144.5061662673739, 311.0987725939751, 358.5956944005428, 7.773948799642578e-05},
	{90482, "Orcus", 2461200.5, 0.2205240628250881, 39.37686537914865, 20.55681019612, 268.4053519455824, 73.56848606705262, 189.0972913554275, 0.003988800931399829},
	{136108, "Haumea", 2461200.5, 0.1944430148898797, 43.06029023650952, 28.20847393040364, 121.7860561329425, 240.6905472508661, 223.2104118812299, 0.003488097731816818},
	{136472, "Makemake", 2461200.5, 0.1588889953992523, 45.57093317300052, 29.02785603743067, 79.2948338209406, 297.0922733397207, 169.9379962048232, 0.003203850120050116},
	{10199, "Chariklo", 2461200.5, 0.1708195854003942, 15.73437332078415, 23.43190431353433, 300.4768909592962, 241.2066068296425, 130.0890828375457, 0.01579173685605144},
	{225088, "Gonggong", 2461200.5, 0.5042510000302973, 66.86666567773766, 30.89906721170288, 336.8383156185827, 206.6232839773693, 111.664541568459, 0.001802559348482343},
	{99942, "Apophis", 2461200.5, 0.1911492279663492, 0.9223592206975018, 3.340996879880978, 203.8936514240762, 126.6795706895841, 175.3304026592739, 1.112638115271892},
	{10, "Hygiea", 2461200.5, 0.1067092741240963, 3.150974033963701, 3.829529946447122, 283.1198927508594, 312.4242387344704, 252.0344242359649, 0.1762125505792448},
	{15, "Eunomia", 2461200.5, 0.1877707677912555, 2.641958730730434, 11.76139314431215, 292.8807830122993, 98.46131825798194, 159.6891049210672, 0.2295170904959873},
	{29, "Amphitrite", 2461200.5, 0.07316346279504909, 2.554570044340927, 6.077066609833928, 356.2500336382998, 61.93055289284428, 193.3739951667499, 0.2413944890542846},
	{52, "Europa", 2461200.5, 0.1124826698655506, 3.094135859941014, 7.481504555174181, 128.5733918853921, 342.8039959999205, 348.9227964095758, 0.1810902236809954},
	{65, "Cybele", 2461200.5, 0.1278729312517013, 3.407149089657219, 3.565275404821638, 155.0999502979274, 104.2270765148171, 303.9032104989881, 0.1567174538633418},
	{88, "Thisbe", 2461200.5, 0.1656267272388542, 2.766223698434656, 5.226223194914249, 276.3195892695747, 36.96678065466964, 244.3610441212708, 0.2142264679518156},
	{129, "Antigone", 2461200.5, 0.2131575114926357, 2.867788583022361, 12.27021816917761, 135.6552244426148, 110.4777359984817, 108.2656594705436, 0.2029473462039822},
	{375, "Ursula", 2461200.5, 0.1022269344434386, 3.126752932220439, 15.9415746468154, 336.3825414933956, 341.3446508374436, 40.50013344396248, 0.1782640319906867},
	{719, "Albert", 2461200.5, 0.54659281141853, 2.636949566436567, 11.57235893021322, 183.8602907856791, 156.1759693786955, 286.6772166822684, 0.2301713889201717},
	{887, "Alinda", 2461200.5, 0.5710841391815443, 2.473998953398223, 9.399997659652634, 110.4059976344421, 350.5493927253791, 132.1789097744492, 0.2532822797485018},
	{944, "Hidalgo", 2461200.5, 0.6620702856477546, 5.72873612999975, 42.52432195058086, 21.33336118609254, 56.62737400180298, 199.6832142843304, 0.07188128723129092},
	{15810, "Arawn", 2461200.5, 0.1145087038010572, 39.20093083893136, 3.807130971400202, 144.7331452338563, 100.9133408165723, 45.4877383666665, 0.004015683762055358},
	{28978, "Ixion", 2461200.5, 0.2435609285514542, 39.34646480522989, 19.66251532313573, 71.0808264000478, 300.6223377684572, 294.9676352498359, 0.003993424672999863},
	{38083, "Rhadamanthus", 2461200.5, 0.1562592683602395, 38.96086246763095, 12.74724640282864, 9.980861403518684, 80.31203681718475, 114.2566528332284, 0.004052856534687422},
	{47171, "Lempo", 2461200.5, 0.2285304287303842, 39.65642454418079, 8.404037172604895, 97.1624650655848, 295.8317561632739, 15.44324079682706, 0.003946696594748191},
	{55636, "(2002 TX300)", 2461200.5, 0.1210783627763523, 43.41282467473518, 25.85951069834817, 324.7005350314181, 341.9602394216564, 84.03250333848776, 0.003445696386226796},
	{120347, "Salacia", 2461200.5, 0.1046039838127425, 42.05521225409177, 23.92719899399624, 280.254342318715, 308.9773054038262, 134.6779349662037, 0.00361388501348273},
}

var builtinAsteroidsByNumber = func() map[int]AsteroidElements {
	m := make(map[int]AsteroidElements, len(BuiltinAsteroidList))
	for _, a := range BuiltinAsteroidList {
		m[a.Number] = a
	}
	return m
}()

// BuiltinAsteroid — найти элементы астероида по номеру.
func BuiltinAsteroid(number int) (AsteroidElements, bool) {
	a, ok := builtinAsteroidsByNumber[number]
	return a, ok
}

// LookupBuiltinAsteroidByName — поиск по имени (латинскому, без учёта регистра
// и пробелов/дефисов): "eros", "psyche", "sappho", "lilith", "eris"…
func LookupBuiltinAsteroidByName(name string) (AsteroidElements, bool) {
	norm := func(s string) string {
		s = strings.ToLower(strings.TrimSpace(s))
		s = strings.ReplaceAll(s, " ", "")
		s = strings.ReplaceAll(s, "-", "")
		s = strings.ReplaceAll(s, "_", "")
		return s
	}
	want := norm(name)
	for _, a := range BuiltinAsteroidList {
		if norm(a.Name) == want {
			return a, true
		}
	}
	return AsteroidElements{}, false
}

const (
	auKm     = 149597870.7
	auPerDay = 173.144632674 // скорость света, а.е./сутки
	j2000Eps = 23.4392911    // наклонность эклиптики J2000, градусы
	j2000JD  = 2451545.0
)

// keplerSolve — решение уравнения Кеплера E - e sin E = M (радианы).
func keplerSolve(M, e float64) float64 {
	M = math.Mod(M, 2*math.Pi)
	if M > math.Pi {
		M -= 2 * math.Pi
	}
	E := M + e*math.Sin(M)
	for i := 0; i < 12; i++ {
		d := (E - e*math.Sin(E) - M) / (1 - e*math.Cos(E))
		E -= d
		if math.Abs(d) < 1e-12 {
			break
		}
	}
	return E
}

// heliocentricJ2000 — гелиоцентрический вектор астероида (J2000, эклиптика), а.е.
func heliocentricJ2000(a AsteroidElements, jd float64) (x, y, z float64) {
	Mdeg := a.Ma + a.N*(jd-a.Epoch)
	M := Mdeg * math.Pi / 180
	E := keplerSolve(M, a.E)
	xp := a.A * (math.Cos(E) - a.E)
	yp := a.A * math.Sqrt(1-a.E*a.E) * math.Sin(E)
	// поворот орбиты: W (w), I (i), Om (om)
	rad := math.Pi / 180
	om := a.Om * rad
	i := a.I * rad
	w := a.W * rad
	cO, sO := math.Cos(om), math.Sin(om)
	ci, si := math.Cos(i), math.Sin(i)
	cw, sw := math.Cos(w), math.Sin(w)
	x = xp*(cO*cw-sO*sw*ci) - yp*(cO*sw+sO*cw*ci)
	y = xp*(sO*cw+cO*sw*ci) - yp*(sO*sw-cO*cw*ci)
	z = xp*(sw*si) + yp*(cw*si)
	return
}

// earthHeliocentricJ2000 — положение Земли относительно Солнца (J2000,
// эклиптика) через геоцентрическое Солнце Swiss Ephemeris с флагом J2000.
func earthHeliocentricJ2000(jd float64) (x, y, z float64, ok bool) {
	var xx [6]C.double
	var serr [256]C.char
	ret := C.swe_calc_ut(C.double(jd), C.SE_SUN, C.SEFLG_SWIEPH|C.SEFLG_SPEED|C.SEFLG_J2000, &xx[0], &serr[0])
	if ret < 0 {
		return 0, 0, 0, false
	}
	lon := float64(xx[0]) * math.Pi / 180
	lat := float64(xx[1]) * math.Pi / 180
	r := float64(xx[2])
	// геоцентрическое Солнце → Земля = -вектор Солнца
	return -r * math.Cos(lat) * math.Cos(lon), -r * math.Cos(lat) * math.Sin(lon), -r * math.Sin(lat), true
}

// precessEclipticJ2000ToDate — перевести вектор из эклиптики J2000 в
// эклиптику даты (упрощённая прецессия IAU 1976, достаточная для астероидов).
func precessEclipticJ2000ToDate(x, y, z, jd float64) (x2, y2, z2 float64) {
	// в экваториальные J2000
	eps0 := j2000Eps * math.Pi / 180
	xe := x
	ye := y*math.Cos(eps0) - z*math.Sin(eps0)
	ze := y*math.Sin(eps0) + z*math.Cos(eps0)
	T := (jd - j2000JD) / 36525.0
	// углы прецессии в градусах
	const asToDeg = 1.0 / 3600.0
	zeta := (2306.2181*T + 0.30188*T*T + 0.017998*T*T*T) * asToDeg
	zz := (2306.2181*T + 1.09468*T*T + 0.018203*T*T*T) * asToDeg
	theta := (2004.3109*T - 0.42665*T*T - 0.041833*T*T*T) * asToDeg
	// RA/dec J2000
	ra := math.Atan2(ye, xe)
	dec := math.Asin(ze / math.Sqrt(xe*xe+ye*ye+ze*ze))
	raD := ra + zeta*math.Pi/180
	A := math.Cos(dec) * math.Sin(raD)
	B := math.Cos(theta*math.Pi/180)*math.Cos(dec)*math.Cos(raD) - math.Sin(theta*math.Pi/180)*math.Sin(dec)
	Cc := math.Sin(theta*math.Pi/180)*math.Cos(dec)*math.Cos(raD) + math.Cos(theta*math.Pi/180)*math.Sin(dec)
	ra2 := math.Atan2(A, B) + zz*math.Pi/180
	dec2 := math.Asin(math.Max(-1, math.Min(1, Cc)))
	// в экваториальные даты → обратно в эклиптику даты
	epsD := (j2000Eps - 0.0130042*T) * math.Pi / 180
	xe2 := math.Cos(dec2) * math.Cos(ra2)
	ye2 := math.Cos(dec2) * math.Sin(ra2)
	ze2 := math.Sin(dec2)
	x2 = xe2
	y2 = ye2*math.Cos(epsD) + ze2*math.Sin(epsD)
	z2 = -ye2*math.Sin(epsD) + ze2*math.Cos(epsD)
	return
}

// AsteroidPosition — геоцентрическая эклиптическая долгота и скорость
// астероида (эклиптика даты) по кеплеровым элементам. Геоцентрическое
// расстояние учитывает запаздывание света (одна итерация).
func (c *Calculator) AsteroidPosition(t time.Time, a AsteroidElements) (lon, lat, speed float64, ok bool) {
	jd := float64(dateToJulian(t))
	ex, ey, ez, ok := earthHeliocentricJ2000(jd)
	if !ok {
		return 0, 0, 0, false
	}
	pos := func(jd float64) (lon, lat float64, d float64, ok bool) {
		ax, ay, az := heliocentricJ2000(a, jd)
		dx, dy, dz := ax-ex, ay-ey, az-ez
		// запаздывание света
		lt := math.Sqrt(dx*dx+dy*dy+dz*dz) * 0.0057755183 // суток
		if lt > 0 && lt < 2 {
			ax2, ay2, az2 := heliocentricJ2000(a, jd-lt)
			dx, dy, dz = ax2-ex, ay2-ey, az2-ez
		}
		// прецессия J2000 → дата
		dx, dy, dz = precessEclipticJ2000ToDate(dx, dy, dz, jd)
		d = math.Sqrt(dx*dx + dy*dy + dz*dz)
		lon = Norm360(math.Atan2(dy, dx) * 180 / math.Pi)
		lat = math.Asin(math.Max(-1, math.Min(1, dz/d))) * 180 / math.Pi
		return lon, lat, d, true
	}
	lon, lat, _, ok = pos(jd)
	if !ok {
		return 0, 0, 0, false
	}
	const dt = 0.5
	l1, _, _, ok1 := pos(jd - dt)
	l2, _, _, ok2 := pos(jd + dt)
	if ok1 && ok2 {
		speed = normalizeAngle(l2-l1) / (2 * dt)
	} else {
		speed = a.N
	}
	return lon, lat, speed, true
}

// ExtraAsteroidID — код, под которым дополнительный астероид попадает в
// planets/points: 100000 + номер астероида (не пересекается с планетами 0–36
// и с номерами реальных астероидов вроде 1181 или 136199).
func ExtraAsteroidID(number int) int { return 100000 + number }

// ExtraAsteroidNumber — обратное преобразование кода.
func ExtraAsteroidNumber(id int) (int, bool) {
	if id >= 100000 {
		return id - 100000, true
	}
	return 0, false
}

// ParseAsteroidToken — номер астероида из токена "asteroid:433", "433", "100000+433".
func ParseAsteroidToken(tok string) (int, bool) {
	s := strings.ToLower(strings.TrimSpace(tok))
	s = strings.TrimPrefix(s, "asteroid:")
	s = strings.TrimPrefix(s, "ast:")
	s = strings.ReplaceAll(s, " ", "")
	if s == "" {
		return 0, false
	}
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, false
		}
		n = n*10 + int(r-'0')
		if n > 10000000 {
			return 0, false
		}
	}
	return n, true
}

// DescribeAsteroid — строка для ошибок/логов.
func DescribeAsteroid(a AsteroidElements) string {
	return fmt.Sprintf("%d %s", a.Number, a.Name)
}

// Проверка компиляции импорта unsafe (используется в swe_calc_ut через C-указатели).
var _ = unsafe.Pointer(nil)
