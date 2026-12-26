# AGENTS.md

Go CLI that wraps the Swiss Ephemeris C library via cgo to compute astrological data (natal charts, synastry, planet periods, event calendars). Code and docs are in Russian; keep user-facing strings in Russian.

## Per-aspect orbs (18.12.2026)

`AspectConfigsForOrbs` / `AspectConfigsWithOrbs` строят конфигурации аспектов из
карты `angle→orb`; `ComputeNatalWithOpts`, `ComputeSynastryWithOpts`,
`ComputeNatalPeriodWithOrbs`, `ComputeCalendarWithOrbs` принимают их. `AspectDict`
дополнен 45° (`Semisquare`) и 150° (`Quincunx`), `aspectAngle` ищет имена в
`MajorAspects` и `AspectDict`. `PatternConfigWithOrbs`/`DetectPatternsWithOrbs` задают орбисы фигур из профиля. Старые методы без opts сохраняют прежние орбисы.

## Условные методы и дополнительные тела (27.12.2026)

- `pkg/astro/points.go` — `ParseBodies` (default: Хирон + Церера/Паллада/Юнона/Веста; коды, `all`, `asteroids`, `lots`, `points`, `asteroid:<номер|имя>`), `ComputeNatalWithBodies`: малые тела Swiss Ephemeris (15–20), Вертекс (`swe_houses ascmc[3]`), жребии Павла (7 герметических жребиев, день/ночь), секта по высоте Солнца. Псевдо-ID: 21/22 Вертекс/Антивертекс, 30–36 жребии, `100000+номер` дополнительный астероид.
- `pkg/astro/asteroid_elements.go` — встроенная таблица орбитальных элементов популярных астероидов (JPL SBDB), кеплеров расчёт с прецессией J2000→дата; для остальных номеров astro-core тянет элементы из JPL SBDB и кэширует.
- `pkg/astro/derived.go` — `ComputeProfections` (полнознаковые дома, традиционные управители, год от соляра), `ComputeProgressions` (1 день = 1 год) и `ComputeProgressedEvents`, `ComputeDirections` (`solar_arc`, `ptolemy`, `naibod`) и `ComputeDirectionEvents`, `ComputeComposite`, `ComputeDavison`, `ComputeMidpoints` (90°-диск Эбертина).
- Тесты — `tests/derived_test.go` (пропускаются без `../ephe` или `SE_EPHE_PATH`); примеры и ручки — `docs/api/astro.md`.

## Build & run

- There is exactly one entrypoint: `cmd/astro/main.go`. Build the whole app with:
  `go build -o astro ./cmd/astro/main.go`
- `run_calendar.sh` auto-rebuilds if any `.go` file is newer than `./astro`, then runs the `calendar` command.
- Requires cgo. `CGO_ENABLED=1`; before the first build run `./scripts/build-libswe.sh` — it produces `lib/libswe.a` from the vendored sources in `third_party/swisseph` (see cgo quirk below).
- No lint/typecheck/CI config. Fastest verification is `go build -o /tmp/astro ./cmd/astro/main.go` plus `go vet ./...`.
- Tests: `go test ./tests/ -v`. The `tests/` package holds golden tests with the reference data embedded directly in the files:
  - `calendar_test.go` regenerates the July-2026 event calendar (UTC+0) and compares count + event list against the embedded reference `output_data/calendar_1785807837.text`, printing detailed discrepancies on mismatch.
  - `natal_test.go` regenerates the natal chart for 1971-11-19 19:43 UTC (51.77N, 55.10E, Placidus) and compares the text render against the embedded reference `output_data/natal_1785812687.text`.
  - `natal_period_test.go` проверяет, что `exact`-события `/api/v1/natal-period` уточнены по эфемеридам (орб в момент события ≈ 0), а не привязаны к шагу периода.
  - `returns_test.go` проверяет соляры/лунары: `prev < ref < next`, периоды обращения (Солнце ~365 дн., Луна ~27.3 дн.) и что в момент возврата планета стоит ровно на натальной долготе (допуск 5e-4° — `dateToJulian` округляет до секунды, Луна идёт ~0.00015°/с); отдельный случай — `ref` ровно в момент возврата.
  - Both golden tests need the local `ephe/` data — they skip if absent. `pkg/astro` has unit tests for response/balance and period flags (`calculator_test.go`); `pkg/output` has no tests.

## Calendar hot path — don't "optimize" blindly

- ~96% of `ComputeCalendar` runtime is inside `swe_calc_ut` (C library); Go-side allocations are negligible (verified with `go test -bench=CalendarYear -cpuprofile` in `tests/benchmark_test.go`).
- The golden reference pins exact minute values produced by the **current** algorithm. Some events sit within ~1–9 s of a minute boundary, so changing the golden-section iteration count (20) or the moon-loop step (1 h) flips their displayed minute and fails `TestCalendarEventsMatchReference`. Verified empirically: 17/19 iterations and 2 h step both break the test.
- To genuinely speed up the year-long calendar (~8 s), you'd need a coarse-to-fine detection rewrite that provably preserves event times — high risk, no tests beyond the golden ones.

## cgo / Swiss Ephemeris wiring

- `pkg/astro/calculator.go` declares cgo imports using a **hard-coded, relative** path:
  `#cgo CFLAGS: -I${SRCDIR}/../../../swisseph_build/include` and `LDFLAGS: -L${SRCDIR}/../../../swisseph_build/lib -lswe -lm`.
  This assumes `pkg/astro` sits under a repo named `swisseph_build` in `$GOPATH`/module dir at that depth. If the repo is moved or renamed, the build breaks — update both flags together.
- `lib/libswe.a` (Linux static lib) **в git не хранится** — он собирается из вендоренных исходников: `./scripts/build-libswe.sh` (компилирует 9 файлов из `third_party/swisseph` с `-O2 -Wall -fPIC` и `-Iinclude`, как upstream-`SWEOBJ`). Upstream-zip-ов в репозитории больше нет: AGPL требует Corresponding Source, а не готовый бинарник. Заголовки — только в `include/`, они побайтово совпадают с тегом `v2.10.3final`; копий в `lib/` нет. Windows-сборка не поддерживается (весь стек Linux, cgo `-lswe`), `libswe_win64.zip` удалён.
- Ephemeris data files live in `ephe/` (gitignored; present locally). В этой раскладке `ephe/` — симлинк на `/home/dmyr/app/data/ephe` (единый каталог для astro-core и CLI). The calculator sets `swe_set_ephe_path` to the `ephe` dir next to the running binary (`GetExecutableDir()`), so a freshly built `./astro` must run from the repo root or with `ephe/` alongside it — otherwise Swiss Ephemeris silently falls back / fails to load files.
- Thread affinity: libswe.a keeps the ephe path in state that does not survive Go goroutine migration between OS threads (cgo calls trigger migration; afterwards swe silently falls back to Moshier, flipping minute-boundary events run to run). Hence `NewCalculator` does `runtime.LockOSThread()` and `Close()` unlocks — every swe call must happen between them on the same goroutine; never call swe directly outside `Calculator`.

## Output format gotcha

- `--format`/`-f` accepts `json`, `console`, `text`, `svg`, `png` (see `pkg/output/factory.go`). The README's `image` value is **not** accepted by the renderer factory.
- Image is only meaningful for `natal`/`synastry`. PNG rendering shells out to an external `resvg` binary (must be on PATH); it falls back to `./resvg` in `executeAstroJob`.

## Packages

- `cmd/astro` — cobra CLI, all subcommands (`natal`, `synastry`, `period`, `calendar`), output routing, storage cleanup wiring.
- `pkg/astro` — cgo calculator + types, aspect math (`aspects.go`), calendar event detection (`calendar*.go`), filtering (`ApplyFilter` in `types.go`).
- `pkg/interactive` — interactive CLI flows; `GetGeoData` calls **live network services** (Nominatim OSM for coords, timeapi.io for timezone). Interactive runs fail offline.
- `pkg/output` — renderers (console/text/json/svg/png).
- `pkg/storage` — background goroutine auto-deletes output files older than 7 days (`New(saveDir, 7)`, cleanup every 12h).

## Notes

- default output dir `output_data/` (gitignored), created relative to executable dir; storage cleanup runs on it.
- `do_push.sh` just pushes to `origin/main`.
- `astro` is gitignored, not tracked: a local rebuild only changes an untracked file.

## Лицензия

- Репозиторий — **AGPL-3.0** (`LICENSE`). Swiss Ephemeris — AGPL-3.0 или Professional, выбран AGPL-3.0; копирайты, версия upstream и Corresponding Source — в `NOTICE`, условия — в `third_party/swisseph/LICENSE`.
- Любой бинарник, который мы распространяем (в том числе будущий wasm), должен сопровождаться исходниками: не возвращать в git готовые `libswe*.zip` и не собирать библиотеку из чего-то, кроме `third_party/swisseph`.
- Версия SE фиксируется тегом `v2.10.3final` (commit `af9823f`); при обновлении менять одновременно `third_party/swisseph`, `include/*.h`, `NOTICE` и прогонять `tests/` — минуты событий на границе зависят от версии библиотеки.