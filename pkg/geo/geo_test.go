package geo

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func samplePlaces() []SourcePlace {
	return []SourcePlace{
		{
			ID: 524901, Name: "Moscow", DisplayName: "Москва",
			Region: "Москва", CountryName: "Россия",
			Lat: 55.7522, Lon: 37.6156, Pop: 10381222,
			Timezone: "Europe/Moscow", Country: "RU",
			Names: []string{"Moscow", "Moskva", "Москва", "Москов", "Moskau"},
		},
		{
			// Тёзка: Moscow, Idaho — не должен выигрывать у российской.
			ID: 5601538, Name: "Moscow", DisplayName: "Москва",
			Region: "Айдахо", CountryName: "США",
			Lat: 46.7324, Lon: -117.0002, Pop: 25060,
			Timezone: "America/Los_Angeles", Country: "US",
			Names: []string{"Moscow", "Hog Heaven"},
		},
		{
			ID: 498677, Name: "Novosibirsk", DisplayName: "Новосибирск",
			Region: "Новосибирская область", CountryName: "Россия",
			Lat: 55.0415, Lon: 82.9346, Pop: 1612833,
			Timezone: "Asia/Novosibirsk", Country: "RU",
			Names: []string{"Novosibirsk", "Новосибирск"},
		},
		{
			ID: 498817, Name: "Korolyov", Lat: 55.9142, Lon: 37.8256, Pop: 183402,
			Timezone: "Europe/Moscow", Country: "RU",
			Names: []string{"Korolyov", "Королёв", "Королев"},
		},
		{
			ID: 3448439, Name: "São Paulo", Lat: -23.5475, Lon: -46.6361, Pop: 10021295,
			Timezone: "America/Sao_Paulo", Country: "BR",
			Names: []string{"São Paulo", "Sao Paulo", "Сан-Паулу"},
		},
	}
}

func buildTestIndex(t *testing.T) *Index {
	t.Helper()
	path := filepath.Join(t.TempDir(), "cities.idx")
	if err := Build(samplePlaces(), path); err != nil {
		t.Fatalf("сборка индекса: %v", err)
	}
	ix, err := Open(path)
	if err != nil {
		t.Fatalf("открытие индекса: %v", err)
	}
	return ix
}

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"Москва":        "москва",
		"  МОСКВА  ":    "москва",
		"Королёв":       "королев",
		"São Paulo":     "sao paulo",
		"New   York":    "new york",
		"Saint-Étienne": "saint-etienne",
		"":              "",
		"   ":           "",
	}
	for in, want := range cases {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q)=%q, ожидалось %q", in, got, want)
		}
	}
}

func TestLookupRanksByPopulation(t *testing.T) {
	ix := buildTestIndex(t)

	for _, q := range []string{"Москва", "москва", "Moscow", "Moskva"} {
		res, ok := ix.Lookup(q)
		if !ok {
			t.Fatalf("Lookup(%q): не найдено", q)
		}
		if res.Place.ID != 524901 {
			t.Errorf("Lookup(%q) → %s (%s), ожидалась Москва (RU)", q, res.Place.Name, res.Place.Country)
		}
		if res.Place.Timezone != "Europe/Moscow" {
			t.Errorf("Lookup(%q): timezone=%q", q, res.Place.Timezone)
		}
		// Оба города (РФ и США, Айдахо) имеют «Moscow» и русское «Москва»;
		// «Moskva» есть только у российской.
		wantMatches := 2
		if Normalize(q) == "moskva" {
			wantMatches = 1
		}
		if res.Matches != wantMatches {
			t.Errorf("Lookup(%q): совпадений %d, ожидалось %d", q, res.Matches, wantMatches)
		}
	}
}

func TestLookupAlternateNames(t *testing.T) {
	ix := buildTestIndex(t)
	cases := []struct {
		q       string
		id      int32
		tz      string
		country string
	}{
		{"Новосибирск", 498677, "Asia/Novosibirsk", "RU"},
		{"Королёв", 498817, "Europe/Moscow", "RU"},
		{"Королев", 498817, "Europe/Moscow", "RU"},
		{"São Paulo", 3448439, "America/Sao_Paulo", "BR"},
		{"Sao Paulo", 3448439, "America/Sao_Paulo", "BR"},
		{"Сан-Паулу", 3448439, "America/Sao_Paulo", "BR"},
	}
	for _, c := range cases {
		res, ok := ix.Lookup(c.q)
		if !ok {
			t.Errorf("Lookup(%q): не найдено", c.q)
			continue
		}
		if res.Place.ID != c.id || res.Place.Timezone != c.tz || res.Place.Country != c.country {
			t.Errorf("Lookup(%q) → %d %s %s, ожидалось %d %s %s",
				c.q, res.Place.ID, res.Place.Timezone, res.Place.Country, c.id, c.tz, c.country)
		}
	}
}

func TestSearchPrefix(t *testing.T) {
	ix := buildTestIndex(t)
	got := ix.Search("моск", 5)
	if len(got) == 0 || got[0].ID != 524901 {
		t.Fatalf("Search(моск): %+v, ожидалась Москва", got)
	}
	// Префикс «Mosc» находит оба Moscow, крупнейшая — первая.
	got = ix.Search("Mosc", 5)
	if len(got) != 2 || got[0].ID != 524901 || got[1].ID != 5601538 {
		t.Fatalf("Search(Mosc): %+v", got)
	}
	if got[0].DisplayName != "Москва" || got[0].Region != "Москва" || got[0].CountryName != "Россия" {
		t.Fatalf("русские подписи не прочитались: %+v", got[0])
	}
	if got[1].Region != "Айдахо" || got[1].CountryName != "США" {
		t.Fatalf("подписи тёзки: %+v", got[1])
	}
	if got := ix.Search("Ново", 5); len(got) == 0 || got[0].ID != 498677 {
		t.Fatalf("Search(Ново): %+v", got)
	}
	if got := ix.Search("", 5); got != nil {
		t.Fatalf("пустой префикс: %+v", got)
	}
	if got := ix.Search("Зззз", 5); len(got) != 0 {
		t.Fatalf("мусорный префикс: %+v", got)
	}
	// Лимит соблюдается.
	if got := ix.Search("Моск", 1); len(got) != 1 {
		t.Fatalf("limit=1: получено %d", len(got))
	}
}

func TestLookupUnknown(t *testing.T) {
	ix := buildTestIndex(t)
	for _, q := range []string{"Ззззъъъ", "qwertyuiopasdf", "", "   "} {
		if res, ok := ix.Lookup(q); ok {
			t.Errorf("Lookup(%q) неожиданно нашёл %s (%s)", q, res.Place.Name, res.Place.Country)
		}
	}
}

func TestBuildStats(t *testing.T) {
	ix := buildTestIndex(t)
	if got := ix.Places(); got != len(samplePlaces()) {
		t.Errorf("мест в индексе %d, ожидалось %d", got, len(samplePlaces()))
	}
	// ключи: уникальные нормализованные имена (Королёв/Королев — один ключ)
	if ix.Keys() < 10 || ix.Keys() > 20 {
		t.Errorf("ключей %d — похоже на ошибку сборки", ix.Keys())
	}
}

func TestOpenBrokenFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "broken.idx")
	if err := os.WriteFile(path, []byte("не индекс"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(path); err == nil {
		t.Fatal("битый файл открылся без ошибки")
	}
	if _, err := Open(filepath.Join(t.TempDir(), "nope.idx")); err == nil {
		t.Fatal("отсутствующий файл открылся без ошибки")
	}
}

// TestRealIndex — проверка на настоящем дампе, если он собран (geo/cities.idx).
// Пропускается, когда индекса нет: тест не должен требовать докачки данных.
func TestRealIndex(t *testing.T) {
	path := os.Getenv("GEO_INDEX_PATH")
	if path == "" {
		path = filepath.Join("..", "..", "geo", "cities.idx")
	}
	if _, err := os.Stat(path); err != nil {
		t.Skipf("нет собранного индекса (%s) — пропуск", path)
	}
	ix, err := Open(path)
	if err != nil {
		t.Fatalf("открытие %s: %v", path, err)
	}
	if ix.Places() < 100000 {
		t.Fatalf("в индексе %d мест — похоже, собран из неполного дампа", ix.Places())
	}
	cases := []struct {
		q, tz, country string
	}{
		{"Москва", "Europe/Moscow", "RU"},
		{"Санкт-Петербург", "Europe/Moscow", "RU"},
		{"Новосибирск", "Asia/Novosibirsk", "RU"},
		{"Владивосток", "Asia/Vladivostok", "RU"},
		{"Лондон", "Europe/London", "GB"},
		{"London", "Europe/London", "GB"},
		{"Нью-Йорк", "America/New_York", "US"},
	}
	for _, c := range cases {
		res, ok := ix.Lookup(c.q)
		if !ok {
			t.Errorf("Lookup(%q): не найдено в реальном дампе", c.q)
			continue
		}
		if res.Place.Timezone != c.tz {
			t.Errorf("Lookup(%q) → %s (tz %s), ожидался %s", c.q, res.Place.Name, res.Place.Timezone, c.tz)
		}
		if c.country != "" && res.Place.Country != c.country {
			t.Errorf("Lookup(%q) → страна %s, ожидалась %s", c.q, res.Place.Country, c.country)
		}
	}
	if ix.version >= 2 {
		res, ok := ix.Lookup("Москва")
		if !ok || res.Place.DisplayName != "Москва" || res.Place.Region != "Москва" || res.Place.CountryName != "Россия" {
			t.Errorf("v2 подписи Москвы: %+v ok=%v", res.Place, ok)
		}
	}
	// Мусор не должен находиться: раньше Nominatim отдавал для «Ззззъъъ» Японию.
	for _, junk := range []string{"Ззззъъъ", "qwertyuiopasdf"} {
		if res, ok := ix.Lookup(junk); ok {
			t.Errorf("Lookup(%q) нашёл %s (%s) — так быть не должно", junk, res.Place.Name, res.Place.Country)
		}
	}
}

// TestOpenV1Compatible — новый бинарник должен читать старый индекс v1,
// пока на проде он ещё не заменён на v2.
func TestOpenV1Compatible(t *testing.T) {
	norm := []byte("moscow")
	strs := []byte("Moscow" + "Europe/Moscow")
	place := make([]byte, 0, placeSizeV1)
	place = appendU32(place, 524901)
	place = appendU64(place, math.Float64bits(55.75))
	place = appendU64(place, math.Float64bits(37.61))
	place = appendU64(place, 1000)
	place = appendU32(place, 0) // nameOff
	place = appendU16(place, uint16(len("Moscow")))
	place = appendU32(place, uint32(len("Moscow"))) // tzOff
	place = appendU16(place, uint16(len("Europe/Moscow")))
	place = append(place, 'R', 'U')
	key := make([]byte, 0, keySize)
	key = appendU32(key, 0)
	key = appendU16(key, uint16(len(norm)))
	key = appendU32(key, 0)

	buf := make([]byte, 0)
	buf = append(buf, magicV1...)
	buf = appendU32(buf, 1) // keyCount
	buf = appendU32(buf, 1) // placeCount
	buf = appendU32(buf, placeSizeV1)
	buf = appendU32(buf, keySize)
	buf = append(buf, place...)
	buf = append(buf, key...)
	buf = appendU32(buf, uint32(len(norm)))
	buf = append(buf, norm...)
	buf = appendU32(buf, uint32(len(strs)))
	buf = append(buf, strs...)

	path := filepath.Join(t.TempDir(), "v1.idx")
	if err := os.WriteFile(path, buf, 0o644); err != nil {
		t.Fatal(err)
	}
	ix, err := Open(path)
	if err != nil {
		t.Fatalf("v1 не открылся: %v", err)
	}
	res, ok := ix.Lookup("Moscow")
	if !ok || res.Place.Name != "Moscow" || res.Place.Timezone != "Europe/Moscow" {
		t.Fatalf("Lookup v1: %+v ok=%v", res, ok)
	}
	if res.Place.DisplayName != "Moscow" || res.Place.Region != "" || res.Place.CountryName != "" {
		t.Fatalf("поля v1: %+v", res.Place)
	}
}

func TestDisplayNameIsSearchable(t *testing.T) {
	places := []SourcePlace{{
		ID: 42, Name: "Somewhere", DisplayName: "Где-то",
		Region: "Регион", CountryName: "Страна",
		Lat: 1, Lon: 2, Pop: 100, Timezone: "UTC", Country: "XX",
		Names: []string{"Somewhere"},
	}}
	path := filepath.Join(t.TempDir(), "cities.idx")
	if err := Build(places, path); err != nil {
		t.Fatal(err)
	}
	ix, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if ix.Version() != 2 {
		t.Fatalf("версия индекса %d, ожидалась 2", ix.Version())
	}
	res, ok := ix.Lookup("Где-то")
	if !ok || res.Place.ID != 42 || res.Place.DisplayName != "Где-то" {
		t.Fatalf("Lookup по DisplayName: %+v ok=%v", res.Place, ok)
	}
	if got := ix.Search("Где", 5); len(got) != 1 || got[0].ID != 42 {
		t.Fatalf("Search по DisplayName: %+v", got)
	}
}
