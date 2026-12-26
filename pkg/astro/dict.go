// pkg/astro/dict.go
package astro

// Canonical dictionaries — единственный источник истины для кодов API.
// Используются всеми эндпоинтами (natal/calendar/period) и фронтендом
// через поле meta ответа, устраняя дублирование справочников в клиенте.

// PlanetDict — код планеты -> английское имя.
var PlanetDict = map[string]string{
	"0":  "Sun",
	"1":  "Moon",
	"2":  "Mercury",
	"3":  "Venus",
	"4":  "Mars",
	"5":  "Jupiter",
	"6":  "Saturn",
	"7":  "Uranus",
	"8":  "Neptune",
	"9":  "Pluto",
	"10": "Mean Node",
	"11": "North Node",
	"12": "Lilith",
	"13": "Osc. Apogee",
	"15": "Chiron",
	"16": "Pholus",
	"17": "Ceres",
	"18": "Pallas",
	"19": "Juno",
	"20": "Vesta",
	"21": "Vertex",
	"22": "Antivertex",
	"30": "Part of Fortune",
	"31": "Lot of Spirit",
	"32": "Lot of Eros",
	"33": "Lot of Necessity",
	"34": "Lot of Courage",
	"35": "Lot of Victory",
	"36": "Lot of Nemesis",
}

// SignDict — код знака Зодиака -> английское имя.
var SignDict = map[string]string{
	"0":  "Aries",
	"1":  "Taurus",
	"2":  "Gemini",
	"3":  "Cancer",
	"4":  "Leo",
	"5":  "Virgo",
	"6":  "Libra",
	"7":  "Scorpio",
	"8":  "Sagittarius",
	"9":  "Capricorn",
	"10": "Aquarius",
	"11": "Pisces",
}

// AspectDict — угол аспекта (градусы) -> английское имя.
var AspectDict = map[string]string{
	"0":   "Conjunction",
	"30":  "Semi-sextile",
	"45":  "Semisquare",
	"60":  "Sextile",
	"72":  "Quintile",
	"90":  "Square",
	"120": "Trine",
	"135": "Sesquiquadrate",
	"150": "Quincunx",
	"180": "Opposition",
}

// EventTypeDict — тип события календаря -> описание.
var EventTypeDict = map[string]string{
	"exA":  "Exact aspect between planets",
	"lunD": "Lunar day (Moon enters a new lunar day)",
	"chS":  "Planet changes zodiac sign (ingress)",
	"noC":  "Moon void of course",
	"r":    "Direction change (direct <-> retrograde)",
	"eclS": "Solar eclipse (kind in aspect: total, annular, hybrid, partial)",
	"eclL": "Lunar eclipse (kind in aspect: total, partial, penumbral)",
}

// HouseDict — код системы домов -> английское имя.
// Полный набор кодов swe_houses(); E — алиас A (в UI не показывается, но
// остаётся для совместимости). Держать в синхроне с клиентским
// ASTRO_META.houses (astro3d.ru/html/js/lib/sweph/astro.js) и
// html/js/i18n/{ru,en}.json → houses.
var HouseDict = map[string]string{
	"A": "Equal (from Asc)",
	"B": "Alcabitius",
	"C": "Campanus",
	"D": "Equal (from MC)",
	"E": "Equal",
	"F": "Carter poli-equatorial",
	"G": "Gauquelin sectors",
	"H": "Horizon/azimuth",
	"I": "Sunshine (Treindl)",
	"i": "Sunshine (Makransky)",
	"J": "Savard-A",
	"K": "Koch",
	"L": "Pullen SD (sinusoidal delta)",
	"M": "Morinus",
	"N": "Equal (1st = 0° Aries)",
	"O": "Porphyry",
	"P": "Placidus",
	"Q": "Pullen SR (sinusoidal ratio)",
	"R": "Regiomontanus",
	"S": "Sripati",
	"T": "Polich/Page (topocentric)",
	"U": "Krusinski-Pisa-Goelzer",
	"V": "Equal (Vehlow)",
	"W": "Equal (whole sign)",
	"X": "Axial rotation",
	"Y": "APC houses",
}

// RetroDict — значение поля r для событий типа "r".
var RetroDict = map[string]string{
	"0": "Direct",
	"1": "Retrograde",
}

// MetaField описывает одно поле события календаря (самоописание структуры).
type MetaField struct {
	Type        string            `json:"type"`
	Format      string            `json:"format,omitempty"`
	Title       string            `json:"title"`
	Description string            `json:"description,omitempty"`
	Ref         string            `json:"ref,omitempty"`  // ссылка на словарь в meta для расшифровки кодов
	Enum        map[string]string `json:"enum,omitempty"` // прямая расшифровка значений
	Optional    bool              `json:"optional,omitempty"`
	Example     string            `json:"example,omitempty"`
}

// Meta — универсальный блок самоописания ответа любого эндпоинта.
// Единственный источник истины для кодов планет/знаков/аспектов/домов/типов
// и описания полей структуры данных (fields) и query-параметров (params).
type Meta struct {
	Planets map[string]string    `json:"planets"`
	Signs   map[string]string    `json:"signs"`
	Aspects map[string]string    `json:"aspects"`
	Houses  map[string]string    `json:"houses"`
	Types   map[string]string    `json:"types,omitempty"`
	Fields  map[string]MetaField `json:"fields"`
	Params  map[string]string    `json:"params,omitempty"` // описание query-параметров API
}

// NewAstroMeta — базовый конструктор meta с общими словарями.
func NewAstroMeta(fields map[string]MetaField, params map[string]string) Meta {
	return Meta{
		Planets: PlanetDict,
		Signs:   SignDict,
		Aspects: AspectDict,
		Houses:  HouseDict,
		Fields:  fields,
		Params:  params,
	}
}

// NewCalendarMeta возвращает заполненный блок meta для ответа календаря.
func NewCalendarMeta() Meta {
	return NewAstroMeta(map[string]MetaField{
		"d": {
			Type:    "string",
			Format:  "date-time",
			Title:   "Дата/время события (ISO-8601, UTC)",
			Example: "2026-01-01T13:33:00Z",
		},
		"t": {
			Type:  "string",
			Title: "Тип события",
			Ref:   "types",
		},
		"p": {
			Type:        "array",
			Title:       "Планеты (коды)",
			Description: "Массив кодов планет; null/отсутствует, если событие не привязано к планетам",
			Ref:         "planets",
			Optional:    true,
		},
		"a": {
			Type:     "string",
			Title:    "Угол аспекта (градусы)",
			Ref:      "aspects",
			Optional: true,
		},
		"de": {
			Type:        "array",
			Title:       "Долготы участников (градусы)",
			Description: "Долготы планет/куспидов, участвующих в событии",
			Optional:    true,
		},
		"s": {
			Type:     "integer",
			Title:    "Знак Зодиака",
			Ref:      "signs",
			Optional: true,
		},
		"chS": {
			Type:     "string",
			Format:   "date-time",
			Title:    "Время смены знака (для типа noC)",
			Optional: true,
		},
		"end": {
			Type:     "string",
			Format:   "date-time",
			Title:    "Окончание Луны без курса — первый аспект в новом знаке (для типа noC)",
			Optional: true,
		},
		"r": {
			Type:     "integer",
			Title:    "Направление движения (для типа r): 0 = прямое, 1 = ретроградное",
			Enum:     RetroDict,
			Optional: true,
		},
		"h": {
			Type:        "array",
			Title:       "Полнознаковые дома (номера 1-12), совмещены по порядку с полем p",
			Description: "Заполняется только если в запросе задан параметр sign (знак Асцендента).",
			Optional:    true,
		},
	}, map[string]string{
		"year":        "Год (используется, если не заданы start/end)",
		"month":       "Месяц 1-12 (0 или пусто — весь год)",
		"start":       "Начало произвольного периода (ISO-8601), интерпретируется в часовом поясе city",
		"end":         "Конец произвольного периода (ISO-8601)",
		"sign":        "Знак Асцендента 0-11 (Aries..Pisces) — добавляет полнознаковые дома в поле h",
		"city":        "Город для определения часового пояса (по умолчанию UTC)",
		"event_types": "Фильтр типов событий: exA,lunD,chS,noC,r",
		"planets":     "Фильтр планет (коды через запятую)",
		"aspects":     "Фильтр аспектов (углы через запятую)",
	})
}

// NewNatalMeta — meta самоописываемого ответа /api/v1/natal.
func NewNatalMeta() Meta {
	return NewAstroMeta(map[string]MetaField{
		"planets": {
			Type:        "array",
			Title:       "Положения планет",
			Description: "Массив [id, [longitude, speed]], где id — код планеты, longitude — эклиптическая долгота (0-360°), speed — суточная скорость (отрицательная = ретроградное)",
			Ref:         "planets",
		},
		"cusps": {
			Type:        "array",
			Title:       "Куспиды домов",
			Description: "Массив из 12 долгот куспидов домов (по порядку 1-12)",
			Ref:         "houses",
		},
		"balance": {
			Type:        "object",
			Title:       "Баланс стихий и крестов",
			Description: "Объект {planets:[id], elements:{fire,earth,air,water}, crosses:{cardinal,fixed,mutable}, grid:{element:{cross:[id]}}}. Учитываются планеты 0–9 (Солнце–Плутон)",
		},
		"aspects": {
			Type:        "array",
			Title:       "Аспекты",
			Description: "Массив {planet_1_id, planet_2_id, planet_1, planet_2, type, degree, orb}. С house_points сюда же входят аспекты планет к началам домов: planet_2_id = 100+номер дома (101–112), planet_2 — Asc, II, …, Mc, XII",
			Ref:         "aspects",
		},
	}, map[string]string{
		"city":         "Город для геокодирования (альтернатива lat/lon)",
		"lat":          "Широта (десятичные градусы)",
		"lon":          "Долгота (десятичные градусы)",
		"date":         "Дата/время события (ISO-8601 или Y-M-D H:M:S)",
		"hsys":         "Система домов: P,K,O,W,R,C,E,V,X,H,T,B,G,M (по умолчанию P)",
		"tz":           "Часовой пояс IANA (необязательно, определяется по city)",
		"planets":      "Фильтр планет (коды через запятую)",
		"aspects":      "Фильтр аспектов (углы через запятую; поддерживаются минорные 30,45,72,135,150)",
		"orbs":         "Орбисы аспектов angle:orb через запятую (например 0:6,60:4,90:5); если задан — орбисы берутся из него, а не из фиксированных MajorAspects",
		"pattern_orbs": "Орбисы фигур/конфигураций аспектов angle:orb через запятую (например 0:6,90:5,150:3)",
		"house_orbs":   "Орбисы аспектов планет к куспидам (angle:orb); по умолчанию как orbs",
		"max_orb":      "Максимальный орбис аспекта (градусы) — фильтр поверх найденных аспектов",
		"house_points": "Начала домов (1–12 через запятую), к куспидам которых считать аспекты; псевдо-ID в aspects — 100+номер",
	})
}

// NewPeriodMeta — meta самоописываемого ответа /api/v1/period.
func NewPeriodMeta() Meta {
	return NewAstroMeta(map[string]MetaField{
		"date": {
			Type:        "array",
			Title:       "Метки времени срезов",
			Description: "Массив строк ISO-8601, по одной на каждый срез периода (в часовом поясе city)",
			Format:      "date-time",
		},
		"planets": {
			Type:        "object",
			Title:       "Долготы планет по срезам",
			Description: "Объект {id: [longitude, ...]}, где ключ — код планеты, значение — массив долгот по срезам date",
			Ref:         "planets",
		},
		"speed": {
			Type:        "object",
			Title:       "Скорости планет по срезам",
			Description: "Объект {id: [speed, ...]}, где ключ — код планеты, значение — массив суточных скоростей по срезам date",
			Ref:         "planets",
		},
	}, map[string]string{
		"city":    "Город для геокодирования и часового пояса",
		"lat":     "Широта (десятичные градусы)",
		"lon":     "Долгота (десятичные градусы)",
		"date":    "Дата/время начала периода (ISO-8601 или Y-M-D H:M:S)",
		"end":     "Дата/время конца периода (ISO-8601)",
		"step":    "Шаг между срезами в часах (по умолчанию 24)",
		"flag":    "Система координат: 260 — топоцентрическая, 268 — гелиоцентрическая (Солнце, узлы и Лилит не рассчитываются)",
		"hsys":    "Система домов (по умолчанию P)",
		"tz":      "Часовой пояс IANA (необязательно)",
		"planets": "Фильтр планет (коды через запятую)",
		"aspects": "Фильтр аспектов (углы через запятую)",
		"max_orb": "Максимальный орбис аспекта (градусы)",
	})
}

// NewSynastryMeta — meta самоописываемого ответа /api/v1/synastry.
func NewSynastryMeta() Meta {
	return NewAstroMeta(map[string]MetaField{
		"chart1": {
			Type:        "object",
			Title:       "Натальная карта первого объекта",
			Description: "Объект {planets:[[id,[lon,speed]]], cusps:[12], balance:{...}}",
		},
		"chart2": {
			Type:        "object",
			Title:       "Натальная карта второго объекта",
			Description: "Объект {planets:[[id,[lon,speed]]], cusps:[12], balance:{...}}",
		},
		"aspects": {
			Type:        "array",
			Title:       "Межкартные аспекты",
			Description: "Массив аспектов между планетами chart2 (planet_1) и chart1 (planet_2)",
			Ref:         "aspects",
		},
	}, map[string]string{
		"city":         "Город первого объекта (или общий, если не задан city2)",
		"city2":        "Город второго объекта",
		"lat":          "Широта первого объекта",
		"lon":          "Долгота первого объекта",
		"lat2":         "Широта второго объекта",
		"lon2":         "Долгота второго объекта",
		"date":         "Дата/время первого объекта (ISO-8601 или Y-M-D H:M:S)",
		"date2":        "Дата/время второго объекта",
		"hsys":         "Система домов (по умолчанию P)",
		"planets":      "Фильтр планет (коды через запятую)",
		"aspects":      "Фильтр аспектов (углы через запятую; поддерживаются минорные 30,45,72,135,150)",
		"orbs":         "Орбисы межкартных аспектов angle:orb через запятую",
		"pattern_orbs": "Орбисы фигур/конфигураций в обеих картах angle:orb через запятую",
		"house_orbs":   "Орбисы аспектов к куспидам карты 1 (angle:orb); по умолчанию как orbs",
		"max_orb":      "Максимальный орбис аспекта (градусы) — фильтр поверх найденных аспектов",
		"house_points": "Начала домов карты 1 (1–12 через запятую): планеты карты 2 к куспидам карты 1; псевдо-ID 100+номер",
	})
}
