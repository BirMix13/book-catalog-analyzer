package report

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/BirMix13/book-catalog-analyzer/analyzer"
	"github.com/BirMix13/book-catalog-analyzer/storage"
)

func buildTestViewModel(t *testing.T, subject string, pages []int, collectedAt, generatedAt time.Time, seed *int64, mode string) ViewModel {
	t.Helper()

	ds, err := storage.NewDataset(subject, pages, collectedAt, seed)
	if err != nil {
		t.Fatalf("storage.NewDataset повернув несподівану помилку: %v", err)
	}
	catalog, err := analyzer.NewBookCatalog(ds.Subject, ds.Pages)
	if err != nil {
		t.Fatalf("analyzer.NewBookCatalog повернув несподівану помилку: %v", err)
	}
	vm, err := BuildViewModel(ds, catalog, mode, generatedAt)
	if err != nil {
		t.Fatalf("BuildViewModel повернув несподівану помилку: %v", err)
	}
	return vm
}

func TestRenderFullReportAndSeedZero(t *testing.T) {
	collectedAt := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	generatedAt := time.Date(2026, 12, 20, 12, 5, 0, 0, time.UTC)
	seed := int64(0)
	pages := []int{300, 150, 300, 400, 801}

	vm := buildTestViewModel(t, "history", pages, collectedAt, generatedAt, &seed, ModeOnline)

	if vm.SeedLabel != "0" {
		t.Errorf("SeedLabel для явного 0: очікувалося %q, отримано %q", "0", vm.SeedLabel)
	}
	if vm.Origin != storage.OriginGenerator {
		t.Errorf("Origin: очікувалося %q, отримано %q", storage.OriginGenerator, vm.Origin)
	}
	if vm.Mode != ModeOnline {
		t.Errorf("Mode: очікувалося %q, отримано %q", ModeOnline, vm.Mode)
	}
	if vm.AverageFormatted != "390.20" {
		t.Errorf("AverageFormatted: очікувалося %q, отримано %q", "390.20", vm.AverageFormatted)
	}
	if vm.CollectedAt != "2026-12-20T12:00:00Z" {
		t.Errorf("CollectedAt: очікувалося %q, отримано %q", "2026-12-20T12:00:00Z", vm.CollectedAt)
	}
	if vm.GeneratedAt != "2026-12-20T12:05:00Z" {
		t.Errorf("GeneratedAt: очікувалося %q, отримано %q", "2026-12-20T12:05:00Z", vm.GeneratedAt)
	}

	html, err := Render(vm)
	if err != nil {
		t.Fatalf("Render повернув несподівану помилку: %v", err)
	}

	expected := []string{
		`<html lang="uk">`,
		`Варіант 27 · Книжковий каталог`,
		`online (генератор)`,
		`<span class="badge">generator</span>`,
		`<dd>0</dd>`,
		`2026-12-20T12:00:00Z`,
		`2026-12-20T12:05:00Z`,
		`1951`,
		`390.20`,
		`300 стор.`,
		`<td class="num">#2</td>`,
		`<td class="num">#4</td>`,
		`<td class="num">#5</td>`,
		`<span class="boundary-tag">Межа</span>`,
		`Велика (401-800 стор.)`,
	}

	for _, fragment := range expected {
		if !bytes.Contains(html, []byte(fragment)) {
			t.Errorf("у згенерованому HTML відсутній очікуваний фрагмент %q", fragment)
		}
	}
}

func TestRenderEdgeCasesOffline(t *testing.T) {
	collectedAt := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	generatedAt := time.Date(2026, 12, 20, 13, 0, 0, 0, time.UTC)
	longSubject := strings.Repeat("к", analyzer.MaxSubjectRunes)
	pages := []int{100, 121, 200, 250, 300, 350} // сума 1321, середнє 1321/6 ≈ 220.1667 -> 220.17

	vm := buildTestViewModel(t, longSubject, pages, collectedAt, generatedAt, nil, ModeOffline)

	if vm.Origin != storage.OriginGenerator {
		t.Errorf("в режимі offline origin має лишатися %q, отримано %q", storage.OriginGenerator, vm.Origin)
	}
	if vm.SeedLabel != "не задано" {
		t.Errorf("SeedLabel для nil: очікувалося %q, отримано %q", "не задано", vm.SeedLabel)
	}
	if vm.AverageFormatted != "220.17" {
		t.Errorf("AverageFormatted: очікувалося %q, отримано %q", "220.17", vm.AverageFormatted)
	}

	html, err := Render(vm)
	if err != nil {
		t.Fatalf("Render повернув несподівану помилку: %v", err)
	}

	expected := []string{
		longSubject,
		`offline (JSON-файл)`,
		`<span class="badge">generator</span>`,
		`<dd>не задано</dd>`,
		`2026-12-20T12:00:00Z`,
		`2026-12-20T13:00:00Z`,
		`1321`,
		`220.17`,
		`Велика (401-800 стор.)`,
		`Дуже велика (понад 800 стор.)`,
		`<td class="num">0</td>`,
		`Повторів у цьому наборі немає.`,
		`Значень безпосередньо на межах категорій (150, 151, 400, 401, 800, 801) у цьому наборі немає.`,
	}

	for _, fragment := range expected {
		if !bytes.Contains(html, []byte(fragment)) {
			t.Errorf("у HTML для граничних випадків відсутній фрагмент %q", fragment)
		}
	}
}

func TestRenderHTMLEscaping(t *testing.T) {
	collectedAt := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	generatedAt := time.Date(2026, 12, 20, 12, 5, 0, 0, time.UTC)
	pages := []int{100, 200, 300, 400, 500}

	cases := []struct {
		name        string
		rawSubject  string
		wantEscaped string
	}{
		{
			name:        "HTML-теги та лапки",
			rawSubject:  `<b>Тест</b> & "дані"`,
			wantEscaped: `&lt;b&gt;Тест&lt;/b&gt; &amp; &#34;дані&#34;`,
		},
		{
			name:        "спроба вбудувати script",
			rawSubject:  `<script>document.title='НЕБЕЗПЕЧНО'</script>`,
			wantEscaped: `&lt;script&gt;document.title=&#39;НЕБЕЗПЕЧНО&#39;&lt;/script&gt;`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			vm := buildTestViewModel(t, tc.rawSubject, pages, collectedAt, generatedAt, nil, ModeOnline)

			html, err := Render(vm)
			if err != nil {
				t.Fatalf("Render повернув несподівану помилку: %v", err)
			}
			if !bytes.Contains(html, []byte(tc.wantEscaped)) {
				t.Errorf("очікувалося екрановане значення %q у HTML", tc.wantEscaped)
			}
			if bytes.Contains(html, []byte(tc.rawSubject)) {
				t.Fatalf("недовірений рядок %q потрапив у HTML без екранування", tc.rawSubject)
			}
			// У довіреному шаблоні є рівно один власний тег <script> для кнопки друку.
			if scriptCount := bytes.Count(html, []byte("<script")); scriptCount != 1 {
				t.Errorf("очікувався рівно 1 довірений тег <script>, знайдено %d", scriptCount)
			}
		})
	}
}

func TestRenderWithTemplateErrors(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	vm := buildTestViewModel(t, "history", []int{100, 200, 300, 400, 500}, now, now, nil, ModeOnline)

	cases := []struct {
		name   string
		source string
	}{
		{name: "порожній шаблон", source: ""},
		{name: "шаблон із пробілів", source: "   \n\t  "},
		{name: "синтаксична помилка шаблону", source: "{{"},
		{name: "невідоме поле моделі", source: "{{.UnknownField}}"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := RenderWithTemplate(tc.source, vm)
			if err == nil {
				t.Fatalf("очікувалася помилка для шаблону %q, але err == nil", tc.name)
			}
			if out != nil {
				t.Errorf("при помилці шаблону має повертатися nil замість часткового HTML (отримано %d байтів)", len(out))
			}
		})
	}
}

func TestBuildViewModelErrors(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	ds, err := storage.NewDataset("history", []int{100, 200, 300, 400, 500}, now, nil)
	if err != nil {
		t.Fatalf("storage.NewDataset: %v", err)
	}
	catalog, err := analyzer.NewBookCatalog(ds.Subject, ds.Pages)
	if err != nil {
		t.Fatalf("analyzer.NewBookCatalog: %v", err)
	}

	badOrigin := ds
	badOrigin.Origin = "   "

	badVariant := ds
	badVariant.Variant = 0

	badUnit := ds
	badUnit.Unit = ""

	badCollectedAt := ds
	badCollectedAt.CollectedAt = ""

	cases := []struct {
		name        string
		ds          storage.Dataset
		catalog     analyzer.BookCatalog
		mode        string
		generatedAt time.Time
	}{
		{name: "невідомий режим", ds: ds, catalog: catalog, mode: "http", generatedAt: now},
		{name: "нульовий generatedAt", ds: ds, catalog: catalog, mode: ModeOnline, generatedAt: time.Time{}},
		{name: "порожній origin", ds: badOrigin, catalog: catalog, mode: ModeOnline, generatedAt: now},
		{name: "нульовий variant", ds: badVariant, catalog: catalog, mode: ModeOnline, generatedAt: now},
		{name: "порожній unit", ds: badUnit, catalog: catalog, mode: ModeOnline, generatedAt: now},
		{name: "порожній collectedAt", ds: badCollectedAt, catalog: catalog, mode: ModeOnline, generatedAt: now},
		{name: "нульовий BookCatalog", ds: ds, catalog: analyzer.BookCatalog{}, mode: ModeOnline, generatedAt: now},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := BuildViewModel(tc.ds, tc.catalog, tc.mode, tc.generatedAt); err == nil {
				t.Fatalf("очікувалася помилка для випадку %q", tc.name)
			}
		})
	}
}