package astro

// Метаданные (самоописание) новых расчётных ручек: точки/малые тела,
// профекции, прогрессии, дирекции, композит/Дэвисон, средние точки.

const (
	PointsSchema       = "astro3d.points/v1"
	ProfectionsSchema  = "astro3d.profections/v1"
	ProgressionsSchema = "astro3d.progressions/v1"
	DirectionsSchema   = "astro3d.directions/v1"
	CompositeSchema    = "astro3d.composite/v1"
	MidpointsSchema    = "astro3d.midpoints/v1"
)

// NewPointsMeta — meta /api/v1/points (натал + доп. тела/точки).
func NewPointsMeta() Meta {
	m := NewNatalMeta()
	m.Planets = PointPlanetDict()
	m.Fields["points"] = MetaField{
		Type:        "array",
		Title:       "Дополнительные тела и точки",
		Description: "Массив {id, code, name, category, longitude, speed, house, formula}: канонический id (15 Хирон, 16 Фол, 17 Церера, 18 Паллада, 19 Юнона, 20 Веста, 21 Вертекс, 22 Антивертекс, 30–36 жребии), долгота, дом и применённая формула жребия",
		Ref:         "planets",
	}
	m.Fields["sect"] = MetaField{Type: "string", Title: "Секта карты", Description: "day — Солнце над горизонтом, night — под горизонтом"}
	m.Fields["asc"] = MetaField{Type: "number", Title: "Асцендент", Description: "Эклиптическая долгота Асцендента, градусы 0–360"}
	m.Fields["mc"] = MetaField{Type: "number", Title: "MC", Description: "Эклиптическая долгота середины неба, градусы 0–360"}
	m.Fields["vertex"] = MetaField{Type: "number", Title: "Вертекс", Description: "Эклиптическая долгота Вертекса (swe_houses ascmc[3]), градусы 0–360"}
	m.Params["bodies"] = "Дополнительные тела/точки через запятую: default (Хирон, Церера, Паллада, Юнона, Веста), all, asteroids, lots, points, коды (chiron, pholus, ceres, pallas, juno, vesta, vertex, antivertex, fortune, spirit, eros, necessity, courage, victory, nemesis)"
	return m
}

// NewProfectionsMeta — meta /api/v1/profections.
func NewProfectionsMeta() Meta {
	return NewAstroMeta(map[string]MetaField{
		"planets":     {Type: "array", Title: "Натальные планеты", Description: "Массив [id, [longitude, speed]] натальной карты", Ref: "planets"},
		"cusps":       {Type: "array", Title: "Куспиды натальной карты", Description: "12 долгот куспидов домов", Ref: "houses"},
		"age":         {Type: "integer", Title: "Возраст", Description: "Число завершённых соляров (полных лет) на целевую дату"},
		"house":       {Type: "integer", Title: "Дом года", Description: "Номер профекционного дома (1–12): age mod 12 + 1"},
		"sign":        {Type: "integer", Title: "Знак года", Description: "Знак профекционного дома (полнознаковые дома от Асцендента), 0–11", Ref: "signs"},
		"lord_id":     {Type: "integer", Title: "Владыка года", Description: "Традиционный управитель знака года (код планеты)", Ref: "planets"},
		"months":      {Type: "array", Title: "Месячные профекции", Description: "12 равных частей профекционного года: {index 1–12, house, sign, lord_id, from, to}"},
		"years":       {Type: "array", Title: "Таблица 12 лет", Description: "Годы вперёд от текущего: {age, house, sign, lord_id, from, to}"},
		"cycle":       {Type: "array", Title: "12-летний цикл", Description: "Возраст 0–11: {age, house, sign, lord_id}"},
		"target_date": {Type: "string", Title: "Целевая дата", Description: "Дата, на которую показана профекция (YYYY-MM-DD)"},
		"year_from":   {Type: "string", Title: "Начало года", Description: "Момент предыдущего соляра (ISO-8601 UTC)"},
		"year_to":     {Type: "string", Title: "Конец года", Description: "Момент следующего соляра (ISO-8601 UTC)"},
		"asc_sign":    {Type: "integer", Title: "Знак Асцендента", Description: "0–11 (Овен…Рыбы)"},
		"sect":        {Type: "string", Title: "Секта", Description: "day — Солнце над горизонтом, night — под горизонтом"},
	}, map[string]string{
		"city": "Город рождения", "lat": "Широта рождения", "lon": "Долгота рождения",
		"date": "Дата рождения (YYYY-MM-DD)", "time": "Время рождения (HH:MM, обязательно: нужен Асцендент)",
		"hsys": "Система домов (для профекций важны полнознаковые дома)", "utc_offset": "Ручное смещение UTC",
		"target_date": "Дата, на которую смотрим профекцию (YYYY-MM-DD, по умолчанию сегодня)",
		"years":       "Сколько лет таблицы вернуть (1–60, по умолчанию 12)",
	})
}

// NewProgressionsMeta — meta /api/v1/progressions.
func NewProgressionsMeta() Meta {
	return NewAstroMeta(map[string]MetaField{
		"natal":               {Type: "object", Title: "Натальная карта", Description: "{planets, cusps} — база для прогрессий"},
		"planets":             {Type: "array", Title: "Прогрессивные планеты", Description: "Массив [id, [longitude, speed]] на прогрессивный момент"},
		"cusps":               {Type: "array", Title: "Прогрессивные куспиды", Description: "12 долгот куспидов прогрессивной карты"},
		"age_years":           {Type: "number", Title: "Возраст", Description: "Возраст в тропических годах на целевую дату"},
		"progressed_time":     {Type: "string", Title: "Момент прогрессии", Description: "Эфемеридный момент рождения + возраст дней (1 день = 1 год), ISO-8601 UTC"},
		"progressed_sun_lon":  {Type: "number", Title: "Прогрессивное Солнце", Description: "Долгота прогрессивного Солнца, 0–360"},
		"progressed_moon_lon": {Type: "number", Title: "Прогрессивная Луна", Description: "Долгота прогрессивной Луны, 0–360"},
		"target_date":         {Type: "string", Title: "Целевая дата", Description: "Дата, на которую построена прогрессивная карта (YYYY-MM-DD)"},
		"solar_arc":           {Type: "number", Title: "Солнечная дуга", Description: "Прогрессивное Солнце − натальное Солнце, градусы"},
		"moon_phase":          {Type: "string", Title: "Фаза прогрессивной Луны", Description: "New Moon, Crescent, First Quarter, … Balsamic"},
		"moon_phase_angle":    {Type: "number", Title: "Угол фазы", Description: "Прогрессивная Луна − прогрессивное Солнце, 0–360°"},
		"aspects":             {Type: "array", Title: "Аспекты прогрессий к наталу", Description: "Массив {planet_1_id (прогрессивная), planet_2_id (натальная), planet_1, planet_2, type, angle, degree, orb, applying}"},
		"events":              {Type: "array", Title: "Точные события", Description: "Точные аспекты прогрессивных планет к натальным в окне start/end: {date, planet_1_id, planet_2_id, planet_1, planet_2, type, angle}"},
	}, map[string]string{
		"city": "Город рождения", "lat": "Широта рождения", "lon": "Долгота рождения",
		"date": "Дата рождения (YYYY-MM-DD)", "time": "Время рождения (HH:MM)", "hsys": "Система домов",
		"utc_offset":  "Ручное смещение UTC",
		"target_date": "Дата, на которую строим прогрессивную карту (YYYY-MM-DD, по умолчанию сегодня)",
		"start":       "Начало окна для точных событий (YYYY-MM-DD, необязательно)",
		"end":         "Конец окна для точных событий (YYYY-MM-DD, необязательно, максимум 40 лет)",
		"planets":     "Коды прогрессивных планет для точных событий через запятую",
		"aspects":     "Углы аспектов через запятую", "max_orb": "Орбис аспектов прогрессий к наталу (по умолчанию 1°)", "orbs": "Орбисы angle:orb",
	})
}

// NewDirectionsMeta — meta /api/v1/directions.
func NewDirectionsMeta() Meta {
	return NewAstroMeta(map[string]MetaField{
		"natal":       {Type: "object", Title: "Натальная карта", Description: "{planets, cusps} — база для дирекций"},
		"planets":     {Type: "array", Title: "Дирекционные планеты", Description: "Массив [id, [longitude, speed]]: натальная долгота + дуга"},
		"cusps":       {Type: "array", Title: "Дирекционные куспиды", Description: "12 долгот куспидов, сдвинутых на дугу"},
		"key":         {Type: "string", Title: "Ключ дирекций", Description: "solar_arc — фактическая солнечная дуга прогрессивного Солнца; ptolemy — 1°/год; naibod — 0°59′08″/год"},
		"arc":         {Type: "number", Title: "Дуга", Description: "Применённая дуга, градусы"},
		"age_years":   {Type: "number", Title: "Возраст", Description: "Возраст в тропических годах на целевую дату"},
		"aspects":     {Type: "array", Title: "Аспекты дирекций к наталу", Description: "Массив {planet_1_id (дирекционная), planet_2_id (натальная), planet_1, planet_2, type, angle, degree, orb, applying}"},
		"events":      {Type: "array", Title: "Точные события", Description: "Точные даты дирекционных аспектов в окне start/end"},
		"target_date": {Type: "string", Title: "Целевая дата", Description: "Дата, на которую построены дирекции (YYYY-MM-DD)"},
	}, map[string]string{
		"city": "Город рождения", "lat": "Широта рождения", "lon": "Долгота рождения",
		"date": "Дата рождения (YYYY-MM-DD)", "time": "Время рождения (HH:MM)", "hsys": "Система домов",
		"utc_offset":  "Ручное смещение UTC",
		"target_date": "Дата, на которую строим дирекции (YYYY-MM-DD, по умолчанию сегодня)",
		"key":         "Ключ: solar_arc (по умолчанию), ptolemy, naibod",
		"start":       "Начало окна для точных событий (YYYY-MM-DD, необязательно)",
		"end":         "Конец окна для точных событий (YYYY-MM-DD, необязательно)",
		"planets":     "Коды дирекционных планет для точных событий через запятую",
		"aspects":     "Углы аспектов через запятую", "max_orb": "Орбис аспектов к наталу (по умолчанию 1°)", "orbs": "Орбисы angle:orb",
	})
}

// NewCompositeMeta — meta /api/v1/composite (композит и карта Дэвисона).
func NewCompositeMeta() Meta {
	return NewAstroMeta(map[string]MetaField{
		"method":    {Type: "string", Title: "Метод", Description: "composite — середины долгот планет и куспидов; davison — реальная карта на середину времени и места"},
		"planets":   {Type: "array", Title: "Планеты", Description: "Массив [id, [longitude, speed]]"},
		"cusps":     {Type: "array", Title: "Куспиды", Description: "12 долгот куспидов"},
		"aspects":   {Type: "array", Title: "Аспекты", Description: "Аспекты между планетами производной карты"},
		"balance":   {Type: "object", Title: "Баланс стихий", Description: "Как в натальной карте"},
		"patterns":  {Type: "object", Title: "Фигуры", Description: "Как в натальной карте"},
		"moment":    {Type: "string", Title: "Момент Дэвисона", Description: "Середина времени между рождениями (ISO-8601 UTC), только для method=davison"},
		"latitude":  {Type: "number", Title: "Широта Дэвисона", Description: "Середина дуги большого круга между местами рождения"},
		"longitude": {Type: "number", Title: "Долгота Дэвисона", Description: "Середина дуги большого круга между местами рождения"},
	}, map[string]string{
		"city1": "Город первого человека", "date1": "Дата рождения первого (YYYY-MM-DD)", "time1": "Время рождения первого (HH:MM)",
		"city2": "Город второго человека", "date2": "Дата рождения второго (YYYY-MM-DD)", "time2": "Время рождения второго (HH:MM)",
		"lat": "Широта первой карты (вместо city1)", "lon": "Долгота первой карты", "lat2": "Широта второй карты", "lon2": "Долгота второй карты",
		"method": "composite (по умолчанию) или davison", "hsys": "Система домов", "utc_offset": "Ручное смещение UTC первой карты", "utc_offset2": "Ручное смещение UTC второй карты",
		"max_orb": "Максимальный орбис", "orbs": "Орбисы angle:orb", "aspects": "Углы аспектов через запятую",
	})
}

// NewMidpointsMeta — meta /api/v1/midpoints.
func NewMidpointsMeta() Meta {
	return NewAstroMeta(map[string]MetaField{
		"focus_id": {Type: "integer", Title: "Код фокусной точки", Description: "Планета 0–9, 101 Asc, 110 MC"},
		"focus":    {Type: "string", Title: "Фокусная точка", Description: "Имя фокусной точки"},
		"orb":      {Type: "number", Title: "Орбис", Description: "Орбис контакта на 90°-диске, градусы"},
		"count":    {Type: "integer", Title: "Число средних точек", Description: "Сколько пар точек участвует (планеты 0–9 + Asc/MC)"},
		"tree":     {Type: "array", Title: "Дерево средней точки", Description: "Пары B/C, ближайшие к фокусной точке A: {formula, a_id, b_id, c_id, a, b, c, lon, orb, aspect, angle}"},
		"pictures": {Type: "array", Title: "Планетарные картины", Description: "Формулы A = B/C в орбе: {formula, a_id, b_id, c_id, a, b, c, lon, orb, aspect, angle}"},
		"points":   {Type: "array", Title: "Все средние точки", Description: "При full=1: {a_id, b_id, a, b, lon, opposite}"},
	}, map[string]string{
		"city": "Город рождения", "lat": "Широта рождения", "lon": "Долгота рождения",
		"date": "Дата рождения (YYYY-MM-DD)", "time": "Время рождения (HH:MM)", "hsys": "Система домов",
		"utc_offset": "Ручное смещение UTC",
		"focus":      "Фокусная точка для дерева: код планеты 0–9, имя (sun, moon…), asc или mc (по умолчанию sun)",
		"orb":        "Орбис контакта на 90°-диске, 0.1–10 (по умолчанию 1.5°)",
		"full":       "1 — вернуть полный список всех средних точек",
	})
}
