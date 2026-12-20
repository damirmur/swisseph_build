// Команда geobuild собирает локальный индекс геокодера из дампа GeoNames.
//
// Загрузка и сборка (раз в месяц достаточно):
//
//	curl -O https://download.geonames.org/export/dump/cities1000.zip
//	curl -O https://download.geonames.org/export/dump/admin1CodesASCII.txt
//	curl -O https://download.geonames.org/export/dump/countryInfo.txt
//	curl -O https://download.geonames.org/export/dump/alternateNamesV2.zip
//	go run ./cmd/geobuild -zip cities1000.zip \
//	  -admin1 admin1CodesASCII.txt -countries countryInfo.txt \
//	  -alt alternateNamesV2.zip -out geo/cities.idx
//
// Формат входа — cities1000.txt из архива: tab-separated, 19 колонок
// (geonameid, name, asciiname, alternatenames, lat, lon, fclass, fcode,
//
//	country, cc2, admin1..4, population, elevation, dem, timezone, modified).
//
// Лицензия данных GeoNames — CC BY 4.0: на сайте нужна ссылка-атрибуция.
package main

import (
	"archive/zip"
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/damirmur/swisseph_build/pkg/geo"
)

type admin1Rec struct {
	Name      string
	GeoNameID int32
}

type countryRec struct {
	Name      string
	GeoNameID int32
}

type cityRow struct {
	geo.SourcePlace
	admin1Code string
}

func main() {
	in := flag.String("in", "", "cities1000.txt из дампа GeoNames")
	zipPath := flag.String("zip", "", "cities1000.zip (вместо -in)")
	out := flag.String("out", "geo/cities.idx", "куда писать индекс")
	limit := flag.Int("limit", 0, "ограничить число записей (для отладки)")
	admin1Path := flag.String("admin1", "", "admin1CodesASCII.txt (регионы)")
	countriesPath := flag.String("countries", "", "countryInfo.txt (страны)")
	altPath := flag.String("alt", "", "alternateNamesV2.zip/.txt (русские названия городов, регионов и стран)")
	flag.Parse()

	if *in == "" && *zipPath == "" {
		log.Fatal("укажите -in cities1000.txt или -zip cities1000.zip")
	}

	admin1, err := loadAdmin1(*admin1Path)
	if err != nil {
		log.Fatalf("регионы admin1: %v", err)
	}
	countries, err := loadCountries(*countriesPath)
	if err != nil {
		log.Fatalf("страны: %v", err)
	}

	rc, err := openSource(*in, *zipPath)
	if err != nil {
		log.Fatalf("чтение дампа: %v", err)
	}
	rows, skipped, err := parseCities(rc, *limit)
	_ = rc.Close()
	if err != nil {
		log.Fatalf("разбор дампа: %v", err)
	}
	if len(rows) == 0 {
		log.Fatal("в дампе не нашлось ни одного населённого пункта")
	}

	wanted := make(map[int32]bool, len(rows)+len(admin1)+len(countries))
	for _, r := range rows {
		wanted[r.ID] = true
	}
	for _, rec := range admin1 {
		if rec.GeoNameID > 0 {
			wanted[rec.GeoNameID] = true
		}
	}
	for _, rec := range countries {
		if rec.GeoNameID > 0 {
			wanted[rec.GeoNameID] = true
		}
	}

	ruNames, err := loadRussianNames(*altPath, wanted)
	if err != nil {
		log.Fatalf("русские названия: %v", err)
	}

	places := make([]geo.SourcePlace, 0, len(rows))
	ruCities := 0
	for _, r := range rows {
		p := r.SourcePlace
		if ru := ruNames[p.ID]; ru != "" {
			p.DisplayName = ru
			ruCities++
		}
		if rec, ok := admin1[p.Country+"."+r.admin1Code]; ok {
			p.Region = tidyRegion(ruNames[rec.GeoNameID])
			if p.Region == "" {
				p.Region = rec.Name
			}
		}
		if rec, ok := countries[p.Country]; ok {
			p.CountryName = ruNames[rec.GeoNameID]
			if p.CountryName == "" {
				p.CountryName = rec.Name
			}
		}
		places = append(places, p)
	}

	if err := geo.Build(places, *out); err != nil {
		log.Fatalf("запись индекса: %v", err)
	}
	st, err := os.Stat(*out)
	if err != nil {
		log.Fatalf("проверка индекса: %v", err)
	}
	fmt.Printf("готово: %s — %d мест, русских имён %d, регионов %d, стран %d, пропущено %d строк, %.1f МБ\n",
		*out, len(places), ruCities, len(admin1), len(countries), skipped, float64(st.Size())/(1<<20))

	// Самопроверка: индекс должен открываться и находить Москву.
	ix, err := geo.Open(*out)
	if err != nil {
		log.Fatalf("индекс не открывается: %v", err)
	}
	for _, probe := range []string{"Москва", "Moscow", "Новосибирск"} {
		if res, ok := ix.Lookup(probe); ok {
			fmt.Printf("  %s → %s / %s (%s, %.4f, %.4f, %.0f чел.)\n",
				probe, res.Place.DisplayName, res.Place.Region, res.Place.Timezone,
				res.Place.Lat, res.Place.Lon, float64(res.Place.Population))
		} else {
			fmt.Printf("  %s → не найдено\n", probe)
		}
	}
	// Если alt передан, русские подписи обязательны: иначе update-geo.sh
	// молча положит индекс без имён и регионов (как было бы при сбое парсинга).
	if *altPath != "" && *limit == 0 {
		if ruCities == 0 {
			log.Fatal("самопроверка: из alternateNamesV2 не загрузилось ни одного русского имени")
		}
		res, ok := ix.Lookup("Москва")
		if !ok || res.Place.DisplayName != "Москва" || res.Place.Region == "" || res.Place.CountryName == "" {
			log.Fatalf("самопроверка русских подписей не прошла: %+v ok=%v", res.Place, ok)
		}
	}
}

// tidyRegion приводит регистр типовых слов региона к обычному:
// в GeoNames встречается «Новосибирская Область».
func tidyRegion(name string) string {
	name = strings.TrimSpace(name)
	for _, pair := range [][2]string{
		{" Область", " область"},
		{" Автономная область", " автономная область"},
		{" Автономный Округ", " автономный округ"},
		{" Округ", " округ"},
		{" Край", " край"},
	} {
		name = strings.ReplaceAll(name, pair[0], pair[1])
	}
	return name
}

// openSource открывает либо zip, либо распакованный txt.
func openSource(txt, zipPath string) (io.ReadCloser, error) {
	if zipPath != "" {
		return openZipText(zipPath, "")
	}
	return os.Open(txt)
}

// openZipText открывает нужный .txt из zip (или первый не-языковой).
func openZipText(path, want string) (io.ReadCloser, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	var pick *zip.File
	for _, f := range zr.File {
		name := strings.ToLower(f.Name)
		if !strings.HasSuffix(name, ".txt") {
			continue
		}
		if want != "" && name == strings.ToLower(want) {
			pick = f
			break
		}
		if pick == nil && !strings.Contains(name, "iso-language") {
			pick = f
		}
	}
	if pick == nil {
		_ = zr.Close()
		return nil, fmt.Errorf("в архиве %s нет .txt", path)
	}
	rc, err := pick.Open()
	if err != nil {
		_ = zr.Close()
		return nil, err
	}
	return &zipEntry{rc: rc, zr: zr}, nil
}

type zipEntry struct {
	rc io.ReadCloser
	zr *zip.ReadCloser
}

func (z *zipEntry) Read(p []byte) (int, error) { return z.rc.Read(p) }
func (z *zipEntry) Close() error {
	err := z.rc.Close()
	if e := z.zr.Close(); err == nil {
		err = e
	}
	return err
}

// loadAdmin1 читает admin1CodesASCII.txt: код «RU.48» → {имя, geonameid}.
func loadAdmin1(path string) (map[string]admin1Rec, error) {
	out := map[string]admin1Rec{}
	if strings.TrimSpace(path) == "" {
		return out, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fs := strings.Split(line, "\t")
		if len(fs) < 4 {
			continue
		}
		id, _ := strconv.ParseInt(strings.TrimSpace(fs[3]), 10, 32)
		out[strings.TrimSpace(fs[0])] = admin1Rec{Name: strings.TrimSpace(fs[1]), GeoNameID: int32(id)}
	}
	return out, sc.Err()
}

// loadCountries читает countryInfo.txt: ISO-код → {название, geonameid}.
func loadCountries(path string) (map[string]countryRec, error) {
	out := map[string]countryRec{}
	if strings.TrimSpace(path) == "" {
		return out, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fs := strings.Split(line, "\t")
		if len(fs) < 17 {
			continue
		}
		id, _ := strconv.ParseInt(strings.TrimSpace(fs[16]), 10, 32)
		out[strings.ToUpper(strings.TrimSpace(fs[0]))] = countryRec{Name: strings.TrimSpace(fs[4]), GeoNameID: int32(id)}
	}
	return out, sc.Err()
}

// loadRussianNames читает alternateNamesV2 (zip или txt) и возвращает
// русские названия только для нужных geonameid. Предпочитает isPreferredName,
// затем isShortName; исторические и пустые не берём.
func loadRussianNames(path string, wanted map[int32]bool) (map[int32]string, error) {
	if strings.TrimSpace(path) == "" {
		return map[int32]string{}, nil
	}
	var rc io.ReadCloser
	var err error
	if strings.HasSuffix(strings.ToLower(path), ".zip") {
		rc, err = openZipText(path, "alternateNamesV2.txt")
	} else {
		rc, err = os.Open(path)
	}
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	out := make(map[int32]string)
	score := make(map[int32]int)
	sc := bufio.NewScanner(rc)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		fs := strings.Split(sc.Text(), "\t")
		if len(fs) < 5 || fs[2] != "ru" {
			continue
		}
		id, err := strconv.ParseInt(strings.TrimSpace(fs[1]), 10, 32)
		if err != nil || !wanted[int32(id)] {
			continue
		}
		if len(fs) > 7 && fs[7] == "1" { // isHistoric
			continue
		}
		name := strings.TrimSpace(fs[3])
		if name == "" {
			continue
		}
		s := 1
		if len(fs) > 5 && fs[5] == "1" { // isShortName
			s = 2
		}
		if fs[4] == "1" { // isPreferredName
			s = 3
		}
		if s > score[int32(id)] {
			out[int32(id)] = name
			score[int32(id)] = s
		}
	}
	return out, sc.Err()
}

// parseCities разбирает cities1000 в набор мест вместе с кодом admin1.
func parseCities(r io.Reader, limit int) ([]cityRow, int, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<20)

	var out []cityRow
	skipped := 0
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) < 19 {
			skipped++
			continue
		}
		tz := strings.TrimSpace(f[17])
		if tz == "" {
			skipped++ // без часового пояса место бесполезно: карта будет неверной
			continue
		}
		id, err := strconv.ParseInt(f[0], 10, 32)
		if err != nil || id <= 0 {
			skipped++
			continue
		}
		lat, err1 := strconv.ParseFloat(f[4], 64)
		lon, err2 := strconv.ParseFloat(f[5], 64)
		if err1 != nil || err2 != nil {
			skipped++
			continue
		}
		pop, _ := strconv.ParseInt(strings.TrimSpace(f[14]), 10, 64)

		names := make([]string, 0, 8)
		names = append(names, f[1])
		if f[2] != "" && f[2] != f[1] {
			names = append(names, f[2])
		}
		if f[3] != "" {
			for _, alt := range strings.Split(f[3], ",") {
				alt = strings.TrimSpace(alt)
				if alt != "" {
					names = append(names, alt)
				}
			}
		}

		out = append(out, cityRow{
			SourcePlace: geo.SourcePlace{
				ID:       int32(id),
				Name:     f[1],
				Lat:      lat,
				Lon:      lon,
				Pop:      pop,
				Timezone: tz,
				Country:  strings.ToUpper(strings.TrimSpace(f[8])),
				Names:    names,
			},
			admin1Code: strings.TrimSpace(f[10]),
		})
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out, skipped, sc.Err()
}
