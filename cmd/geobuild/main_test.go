package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadRussianNamesTxt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "alternateNamesV2.txt")
	data := strings.Join([]string{
		"1\t100\tru\tИсторическое\t1\t\t\t1", // isHistoric — пропускаем
		"2\t100\tru\tКороткое\t\t1\t\t",
		"3\t100\tru\tОсновное\t1\t\t\t",
		"4\t100\ten\tMain\t1\t\t\t",
		"5\t200\tru\tВторое\t\t\t\t",
		"6\t300\tru\tЛишнее\t\t\t\t",
	}, "\n") + "\n"
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := loadRussianNames(path, map[int32]bool{100: true, 200: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[100] != "Основное" || got[200] != "Второе" {
		t.Fatalf("русские имена: %#v", got)
	}
}

func TestLoadRussianNamesZipPrefersV2File(t *testing.T) {
	path := filepath.Join(t.TempDir(), "alternateNamesV2.zip")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	write := func(name, content string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	// Посторонний .txt и iso-languagecodes не должны перехватить выбор файла.
	write("other.txt", "1\t524901\tru\tЧужое\t1\t\t\t\n")
	write("iso-languagecodes.txt", "ISO 639-3\tISO 639-2\tISO 639-1\tLanguage Name\n")
	write("alternateNamesV2.txt", "7\t524901\tru\tМосква\t1\t\t\t\n")
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := loadRussianNames(path, map[int32]bool{524901: true})
	if err != nil {
		t.Fatal(err)
	}
	if got[524901] != "Москва" {
		t.Fatalf("из zip: %#v", got)
	}
	if _, err := loadRussianNames("", map[int32]bool{1: true}); err != nil {
		t.Fatal(err)
	}
}

func TestLoadAdmin1AndCountries(t *testing.T) {
	dir := t.TempDir()
	admPath := filepath.Join(dir, "admin1CodesASCII.txt")
	if err := os.WriteFile(admPath, []byte("RU.48\tMoscow\tMoscow\t524894\nUS.CA\tCalifornia\tCalifornia\t5332921\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	adm, err := loadAdmin1(admPath)
	if err != nil {
		t.Fatal(err)
	}
	if adm["RU.48"].Name != "Moscow" || adm["RU.48"].GeoNameID != 524894 || len(adm) != 2 {
		t.Fatalf("admin1: %#v", adm)
	}
	cPath := filepath.Join(dir, "countryInfo.txt")
	if err := os.WriteFile(cPath, []byte("#comment\nRU\tRUS\t643\tRS\tRussia\tMoscow\t1\t2\tEU\t.ru\tRUB\tRuble\t7\t######\t^\\d{6}$\tru\t2017370\tBY\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cs, err := loadCountries(cPath)
	if err != nil {
		t.Fatal(err)
	}
	if cs["RU"].Name != "Russia" || cs["RU"].GeoNameID != 2017370 || len(cs) != 1 {
		t.Fatalf("countries: %#v", cs)
	}
	if m, err := loadAdmin1(""); err != nil || len(m) != 0 {
		t.Fatalf("пустой admin1: %#v, %v", m, err)
	}
	if m, err := loadCountries(""); err != nil || len(m) != 0 {
		t.Fatalf("пустые страны: %#v, %v", m, err)
	}
}

func TestTidyRegion(t *testing.T) {
	cases := map[string]string{
		"Новосибирская Область": "Новосибирская область",
		"Москва": "Москва",
		"Чукотский Автономный Округ": "Чукотский автономный округ",
		"Краснодарский Край":         "Краснодарский край",
	}
	for in, want := range cases {
		if got := tidyRegion(in); got != want {
			t.Errorf("tidyRegion(%q)=%q, ожидалось %q", in, got, want)
		}
	}
}

func TestParseCitiesAdmin1(t *testing.T) {
	line := "524901\tMoscow\tMoscow\tMoskva,Москва\t55.75\t37.61\tP\tPPLC\tRU\t\t48\t\t\t\t10381222\t0\t150\tEurope/Moscow\t2026-01-01\n"
	rows, skipped, err := parseCities(strings.NewReader(line), 0)
	if err != nil || skipped != 0 || len(rows) != 1 {
		t.Fatalf("parseCities: rows=%d skipped=%d err=%v", len(rows), skipped, err)
	}
	r := rows[0]
	if r.ID != 524901 || r.Name != "Moscow" || r.Country != "RU" || r.admin1Code != "48" ||
		r.Timezone != "Europe/Moscow" || len(r.Names) == 0 {
		t.Fatalf("строка города: %+v", r)
	}
}
