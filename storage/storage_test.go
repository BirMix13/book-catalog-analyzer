package storage

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/BirMix13/book-catalog-analyzer/analyzer"
)

func sampleValidJSON() string {
	return `{
  "schemaVersion": 1,
  "variant": 27,
  "subject": "history",
  "unit": "pages",
  "pages": [300, 150, 300, 400, 801],
  "origin": "generator",
  "collectedAt": "2026-12-20T12:00:00Z"
}`
}

func mustReplace(t *testing.T, src, oldStr, newStr string) string {
	t.Helper()
	if !strings.Contains(src, oldStr) {
		t.Fatalf("не знайдено фрагмент %q у тестовому JSON", oldStr)
	}
	return strings.Replace(src, oldStr, newStr, 1)
}

func makePages(n, value int) []int {
	pages := make([]int, n)
	for i := range pages {
		pages[i] = value
	}
	return pages
}

func TestRoundTripAndAnalysis(t *testing.T) {
	eet := time.FixedZone("EET", 2*3600)
	collectedAt := time.Date(2026, 12, 20, 14, 30, 0, 0, eet)
	rawPages := []int{300, 150, 300, 400, 801}
	seed := int64(0)

	ds, err := NewDataset("  history  ", rawPages, collectedAt, &seed)
	if err != nil {
		t.Fatalf("NewDataset повернув несподівану помилку: %v", err)
	}

	// Змінюємо вхідні дані після створення Dataset, щоб перевірити ізоляцію копій.
	rawPages[0] = 9999
	seed = 77

	encoded, err := EncodeDataset(ds)
	if err != nil {
		t.Fatalf("EncodeDataset повернув несподівану помилку: %v", err)
	}

	path := filepath.Join(t.TempDir(), "dataset.json")
	if err := WriteNew(path, encoded); err != nil {
		t.Fatalf("WriteNew повернув несподівану помилку: %v", err)
	}

	loaded, err := LoadDatasetFile(path)
	if err != nil {
		t.Fatalf("LoadDatasetFile повернув несподівану помилку: %v", err)
	}

	if !reflect.DeepEqual(loaded, ds) {
		t.Fatalf("після збереження й читання набір змінився:\n  очікувалося: %+v\n  отримано:    %+v", ds, loaded)
	}
	if loaded.CollectedAt != "2026-12-20T14:30:00+02:00" {
		t.Errorf("CollectedAt змінився: очікувалося %q, отримано %q", "2026-12-20T14:30:00+02:00", loaded.CollectedAt)
	}
	if loaded.Seed == nil || *loaded.Seed != 0 {
		t.Errorf("Seed мав залишитися вказівником на 0, отримано: %v", loaded.Seed)
	}

	catOriginal, err := analyzer.NewBookCatalog(ds.Subject, ds.Pages)
	if err != nil {
		t.Fatalf("NewBookCatalog (оригінал): %v", err)
	}
	catLoaded, err := analyzer.NewBookCatalog(loaded.Subject, loaded.Pages)
	if err != nil {
		t.Fatalf("NewBookCatalog (завантажений): %v", err)
	}

	reportOriginal, err := catOriginal.Analyze()
	if err != nil {
		t.Fatalf("Analyze (оригінал): %v", err)
	}
	reportLoaded, err := catLoaded.Analyze()
	if err != nil {
		t.Fatalf("Analyze (завантажений): %v", err)
	}

	if !reflect.DeepEqual(reportLoaded, reportOriginal) {
		t.Errorf("результат повторного аналізу відрізняється:\n  очікувалося: %+v\n  отримано:    %+v", reportOriginal, reportLoaded)
	}
}

func TestSeedPresenceAndZero(t *testing.T) {
	collectedAt := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	pages := []int{100, 200, 300, 400, 500}

	dsWithoutSeed, err := NewDataset("history", pages, collectedAt, nil)
	if err != nil {
		t.Fatalf("NewDataset (без seed): %v", err)
	}
	rawWithoutSeed, err := EncodeDataset(dsWithoutSeed)
	if err != nil {
		t.Fatalf("EncodeDataset (без seed): %v", err)
	}
	if strings.Contains(string(rawWithoutSeed), `"seed"`) {
		t.Errorf("ключ \"seed\" не повинен записуватися, якщо seed == nil:\n%s", rawWithoutSeed)
	}
	decodedWithoutSeed, err := DecodeDataset(strings.NewReader(string(rawWithoutSeed)))
	if err != nil {
		t.Fatalf("DecodeDataset (без seed): %v", err)
	}
	if decodedWithoutSeed.Seed != nil {
		t.Errorf("очікувався nil seed, отримано %d", *decodedWithoutSeed.Seed)
	}

	zero := int64(0)
	dsZeroSeed, err := NewDataset("history", pages, collectedAt, &zero)
	if err != nil {
		t.Fatalf("NewDataset (seed=0): %v", err)
	}
	rawZeroSeed, err := EncodeDataset(dsZeroSeed)
	if err != nil {
		t.Fatalf("EncodeDataset (seed=0): %v", err)
	}
	if !strings.Contains(string(rawZeroSeed), `"seed": 0`) {
		t.Errorf("очікувався ключ \"seed\": 0 у JSON:\n%s", rawZeroSeed)
	}
	decodedZeroSeed, err := DecodeDataset(strings.NewReader(string(rawZeroSeed)))
	if err != nil {
		t.Fatalf("DecodeDataset (seed=0): %v", err)
	}
	if decodedZeroSeed.Seed == nil || *decodedZeroSeed.Seed != 0 {
		t.Errorf("очікувався вказівник на 0, отримано %v", decodedZeroSeed.Seed)
	}
}

func TestDatasetBoundaries5And100(t *testing.T) {
	collectedAt := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

	for _, count := range []int{analyzer.MinBooks, analyzer.MaxBooks} {
		ds, err := NewDataset("history", makePages(count, 250), collectedAt, nil)
		if err != nil {
			t.Fatalf("NewDataset відхилив допустиму кількість %d: %v", count, err)
		}
		raw, err := EncodeDataset(ds)
		if err != nil {
			t.Fatalf("EncodeDataset (%d): %v", count, err)
		}
		got, err := DecodeDataset(strings.NewReader(string(raw)))
		if err != nil {
			t.Fatalf("DecodeDataset (%d): %v", count, err)
		}
		if len(got.Pages) != count {
			t.Errorf("очікувалося %d значень, отримано %d", count, len(got.Pages))
		}
	}

	for _, count := range []int{analyzer.MinBooks - 1, analyzer.MaxBooks + 1} {
		if _, err := NewDataset("history", makePages(count, 250), collectedAt, nil); err == nil {
			t.Errorf("NewDataset мав відхилити кількість %d", count)
		}
	}
}

func TestDecodeDatasetExactMaxSize(t *testing.T) {
	valid := sampleValidJSON()
	padded := valid + strings.Repeat(" ", MaxInputBytes-len(valid))
	if len(padded) != MaxInputBytes {
		t.Fatalf("невірна довжина тестового JSON: %d (очікувалося %d)", len(padded), MaxInputBytes)
	}

	got, err := DecodeDataset(strings.NewReader(padded))
	if err != nil {
		t.Fatalf("набір рівно на 1 МіБ із пробілами має прийматися, але отримано помилку: %v", err)
	}
	if len(got.Pages) != 5 {
		t.Errorf("очікувалося 5 значень, отримано %d", len(got.Pages))
	}
}

func TestDecodeDatasetErrors(t *testing.T) {
	if _, err := DecodeDataset(nil); err == nil {
		t.Error("очікувалася помилка для nil io.Reader")
	}

	valid := sampleValidJSON()
	cases := []struct {
		name string
		raw  string
	}{
		{name: "порожній вхід", raw: ""},
		{name: "лише пробіли", raw: "   \n\t  "},
		{name: "зламаний JSON", raw: "{"},
		{name: "null замість об'єкта", raw: "null"},
		{name: "другий JSON-документ", raw: valid + "{}"},
		{name: "сторонній текст після JSON", raw: valid + " extra"},
		{name: "невідоме поле", raw: mustReplace(t, valid, `"subject": "history"`, `"extra": 1, "subject": "history"`)},
		{name: "відсутнє поле schemaVersion", raw: mustReplace(t, valid, `"schemaVersion": 1,`, "")},
		{name: "null у полі variant", raw: mustReplace(t, valid, `"variant": 27`, `"variant": null`)},
		{name: "невірна версія схеми", raw: mustReplace(t, valid, `"schemaVersion": 1`, `"schemaVersion": 2`)},
		{name: "чужий варіант", raw: mustReplace(t, valid, `"variant": 27`, `"variant": 26`)},
		{name: "невірна одиниця вимірювання", raw: mustReplace(t, valid, `"unit": "pages"`, `"unit": "words"`)},
		{name: "невірне походження", raw: mustReplace(t, valid, `"origin": "generator"`, `"origin": "offline"`)},
		{name: "час без часового поясу", raw: mustReplace(t, valid, `"2026-12-20T12:00:00Z"`, `"2026-12-20"`)},
		{name: "порожній subject", raw: mustReplace(t, valid, `"history"`, `"   "`)},
		{name: "неправильний тип pages", raw: mustReplace(t, valid, `[300, 150, 300, 400, 801]`, `"300"`)},
		{name: "дробове значення у pages", raw: mustReplace(t, valid, `300`, `300.5`)},
		{name: "null усередині pages", raw: mustReplace(t, valid, `150`, `null`)},
		{name: "значення нижче мінімуму (19)", raw: mustReplace(t, valid, `150`, `19`)},
		{name: "значення вище максимуму (2001)", raw: mustReplace(t, valid, `801`, `2001`)},
		{name: "замало книг (4)", raw: mustReplace(t, valid, `[300, 150, 300, 400, 801]`, `[`+strings.Repeat("100,", 3)+`100]`)},
		{name: "забагато книг (101)", raw: mustReplace(t, valid, `[300, 150, 300, 400, 801]`, `[`+strings.Repeat("100,", 100)+`100]`)},
		{name: "неправильний тип seed", raw: mustReplace(t, valid, `"origin": "generator"`, `"seed": "42", "origin": "generator"`)},
		{name: "перевищення ліміту 1 МіБ", raw: valid + strings.Repeat(" ", MaxInputBytes+1-len(valid))},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := DecodeDataset(strings.NewReader(tc.raw)); err == nil {
				t.Fatalf("некоректні дані прийнято для випадку %q", tc.name)
			}
		})
	}
}

func TestFileOperations(t *testing.T) {
	dir := t.TempDir()

	if _, err := LoadDatasetFile(filepath.Join(dir, "missing.json")); err == nil {
		t.Error("очікувалася помилка для відсутнього файла")
	}

	subDir := filepath.Join(dir, "folder")
	if err := os.Mkdir(subDir, 0o700); err != nil {
		t.Fatalf("не вдалося створити тестовий каталог: %v", err)
	}
	if _, err := LoadDatasetFile(subDir); err == nil {
		t.Error("очікувалася помилка при передачі каталогу замість файла")
	}

	if _, err := LoadDatasetFile("   "); err == nil {
		t.Error("очікувалася помилка для порожнього шляху читання")
	}
	if err := WriteNew("   ", []byte("data")); err == nil {
		t.Error("очікувалася помилка для порожнього шляху запису")
	}

	existing := filepath.Join(dir, "existing.json")
	if err := WriteNew(existing, []byte("попередній вміст")); err != nil {
		t.Fatalf("первинний запис не вдався: %v", err)
	}
	if err := WriteNew(existing, []byte("новий вміст")); err == nil {
		t.Fatal("WriteNew дозволив перезаписати наявний файл")
	}
	raw, err := os.ReadFile(existing)
	if err != nil || string(raw) != "попередній вміст" {
		t.Fatalf("наявний файл пошкоджено: %q, err=%v", raw, err)
	}

	missingParent := filepath.Join(dir, "absent-dir", "out.json")
	if err := WriteNew(missingParent, []byte("{}")); err == nil {
		t.Error("очікувалася помилка при відсутньому батьківському каталозі")
	}
}

func TestSamePath(t *testing.T) {
	dir := t.TempDir()

	if _, err := SamePath("", filepath.Join(dir, "a.json")); err == nil {
		t.Error("очікувалася помилка для порожнього шляху")
	}

	p1 := filepath.Join(dir, "report.html")
	p2 := filepath.Join(dir, "sub", "..", "report.html")
	same, err := SamePath(p1, p2)
	if err != nil {
		t.Fatalf("SamePath повернув помилку: %v", err)
	}
	if !same {
		t.Errorf("очікувалося, що %q і %q вказують на один файл", p1, p2)
	}

	other := filepath.Join(dir, "other.html")
	sameOther, err := SamePath(p1, other)
	if err != nil {
		t.Fatalf("SamePath (різні файли) повернув помилку: %v", err)
	}
	if sameOther {
		t.Errorf("очікувалося, що %q і %q є різними файлами", p1, other)
	}

	if runtime.GOOS == "windows" {
		upper := filepath.Join(dir, "REPORT.HTML")
		sameCase, err := SamePath(p1, upper)
		if err != nil {
			t.Fatalf("SamePath (регістр Windows) повернув помилку: %v", err)
		}
		if !sameCase {
			t.Errorf("на Windows очікувався збіг %q і %q без урахування регістру", p1, upper)
		}
	}
}