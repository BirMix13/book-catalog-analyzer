package analyzer

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestAnalyzeCatalog(t *testing.T) {
	const floatTol = 1e-9

	tests := []struct {
		name     string
		subject  string
		rawPages []int
		want     CatalogReport
	}{
		{
			name:     "коректний набір без повторів та меж",
			subject:  "  science fiction  ",
			rawPages: []int{100, 200, 500, 900, 300},
			want: CatalogReport{
				Subject:      "science fiction",
				TotalBooks:   5,
				SumPages:     2000,
				MinPages:     100,
				MaxPages:     900,
				AveragePages: 400.0,
				Categories: []CategoryStat{
					{Category: CategoryShort, Count: 1},
					{Category: CategoryMedium, Count: 2},
					{Category: CategoryLarge, Count: 1},
					{Category: CategoryVeryLarge, Count: 1},
				},
				BoundaryHits: nil,
				Duplicates:   nil,
			},
		},
		{
			name:     "граничні значення всіх категорій",
			subject:  "history",
			rawPages: []int{150, 151, 400, 401, 800, 801},
			want: CatalogReport{
				Subject:      "history",
				TotalBooks:   6,
				SumPages:     2703,
				MinPages:     150,
				MaxPages:     801,
				AveragePages: 450.5,
				Categories: []CategoryStat{
					{Category: CategoryShort, Count: 1},
					{Category: CategoryMedium, Count: 2},
					{Category: CategoryLarge, Count: 2},
					{Category: CategoryVeryLarge, Count: 1},
				},
				BoundaryHits: []BoundaryHit{
					{BookNumber: 1, Pages: 150},
					{BookNumber: 2, Pages: 151},
					{BookNumber: 3, Pages: 400},
					{BookNumber: 4, Pages: 401},
					{BookNumber: 5, Pages: 800},
					{BookNumber: 6, Pages: 801},
				},
				Duplicates: nil,
			},
		},
		{
			name:     "набір із кількома повторами та порядком першої появи",
			subject:  "Вінниця",
			rawPages: []int{300, 120, 300, 120, 120, 450, 950},
			want: CatalogReport{
				Subject:      "Вінниця",
				TotalBooks:   7,
				SumPages:     2360,
				MinPages:     120,
				MaxPages:     950,
				AveragePages: 2360.0 / 7.0, // ≈ 337.1428571429
				Categories: []CategoryStat{
					{Category: CategoryShort, Count: 3},
					{Category: CategoryMedium, Count: 2},
					{Category: CategoryLarge, Count: 1},
					{Category: CategoryVeryLarge, Count: 1},
				},
				BoundaryHits: nil,
				Duplicates: []DuplicateStat{
					{Pages: 300, Count: 2},
					{Pages: 120, Count: 3},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			catalog, err := NewBookCatalog(tc.subject, tc.rawPages)
			if err != nil {
				t.Fatalf("NewBookCatalog повернув несподівану помилку: %v", err)
			}

			got, err := catalog.Analyze()
			if err != nil {
				t.Fatalf("Analyze повернув несподівану помилку: %v", err)
			}

			if got.Subject != tc.want.Subject {
				t.Errorf("Subject: очікувалося %q, отримано %q", tc.want.Subject, got.Subject)
			}
			if got.TotalBooks != tc.want.TotalBooks {
				t.Errorf("TotalBooks: очікувалося %d, отримано %d", tc.want.TotalBooks, got.TotalBooks)
			}
			if got.SumPages != tc.want.SumPages {
				t.Errorf("SumPages: очікувалося %d, отримано %d", tc.want.SumPages, got.SumPages)
			}
			if got.MinPages != tc.want.MinPages {
				t.Errorf("MinPages: очікувалося %d, отримано %d", tc.want.MinPages, got.MinPages)
			}
			if got.MaxPages != tc.want.MaxPages {
				t.Errorf("MaxPages: очікувалося %d, отримано %d", tc.want.MaxPages, got.MaxPages)
			}
			if math.Abs(got.AveragePages-tc.want.AveragePages) > floatTol {
				t.Errorf("AveragePages: очікувалося %.10f, отримано %.10f", tc.want.AveragePages, got.AveragePages)
			}
			if !reflect.DeepEqual(got.Categories, tc.want.Categories) {
				t.Errorf("Categories:\n  очікувалося: %+v\n  отримано:    %+v", tc.want.Categories, got.Categories)
			}
			if !reflect.DeepEqual(got.BoundaryHits, tc.want.BoundaryHits) {
				t.Errorf("BoundaryHits:\n  очікувалося: %+v\n  отримано:    %+v", tc.want.BoundaryHits, got.BoundaryHits)
			}
			if !reflect.DeepEqual(got.Duplicates, tc.want.Duplicates) {
				t.Errorf("Duplicates:\n  очікувалося: %+v\n  отримано:    %+v", tc.want.Duplicates, got.Duplicates)
			}
		})
	}
}

func TestNewBookCatalogErrors(t *testing.T) {
	tooManyBooks := make([]int, MaxBooks+1)
	for i := range tooManyBooks {
		tooManyBooks[i] = 100
	}

	tests := []struct {
		name     string
		subject  string
		rawPages []int
	}{
		{
			name:     "порожній набір даних",
			subject:  "history",
			rawPages: []int{},
		},
		{
			name:     "nil замість зрізу",
			subject:  "history",
			rawPages: nil,
		},
		{
			name:     "недостатня кількість книг (4)",
			subject:  "history",
			rawPages: []int{100, 200, 300, 400},
		},
		{
			name:     "занадто багато книг (101)",
			subject:  "history",
			rawPages: tooManyBooks,
		},
		{
			name:     "значення нижче мінімального порогу (19)",
			subject:  "history",
			rawPages: []int{19, 100, 200, 300, 400},
		},
		{
			name:     "значення вище максимального порогу (2001)",
			subject:  "history",
			rawPages: []int{100, 200, 300, 400, 2001},
		},
		{
			name:     "порожній subject",
			subject:  "",
			rawPages: []int{100, 200, 300, 400, 500},
		},
		{
			name:     "subject лише з пробілів",
			subject:  "   \t  ",
			rawPages: []int{100, 200, 300, 400, 500},
		},
		{
			name:     "subject перевищує 100 кириличних символів",
			subject:  strings.Repeat("к", MaxSubjectRunes+1),
			rawPages: []int{100, 200, 300, 400, 500},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NewBookCatalog(tc.subject, tc.rawPages)
			if err == nil {
				t.Fatalf("очікувалася помилка для випадку %q, але отримано каталог: %+v", tc.name, got)
			}
		})
	}
}

func TestDefensiveCopy(t *testing.T) {
	input := []int{100, 200, 300, 400, 500}
	catalog, err := NewBookCatalog("fantasy", input)
	if err != nil {
		t.Fatalf("NewBookCatalog повернув несподівану помилку: %v", err)
	}

	// Змінюємо вхідний зріз ПІСЛЯ створення каталогу.
	input[0] = 9999

	report, err := catalog.Analyze()
	if err != nil {
		t.Fatalf("Analyze повернув несподівану помилку: %v", err)
	}

	const wantSum PageCount = 1500
	if report.SumPages != wantSum {
		t.Errorf("SumPages після зміни вхідного зрізу: очікувалося %d, отримано %d", wantSum, report.SumPages)
	}
	const wantMin PageCount = 100
	if report.MinPages != wantMin {
		t.Errorf("MinPages після зміни вхідного зрізу: очікувалося %d, отримано %d", wantMin, report.MinPages)
	}
}

func TestZeroBookCatalogAnalyze(t *testing.T) {
	var empty BookCatalog
	if _, err := empty.Analyze(); err == nil {
		t.Fatal("очікувалася помилка при аналізі нульового BookCatalog, але err == nil")
	}
}

func TestValidateOrder(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    SortOrder
		wantErr bool
	}{
		{name: "original", raw: "original", want: OrderOriginal},
		{name: "pages-asc", raw: "pages-asc", want: OrderPagesAsc},
		{name: "pages-desc", raw: "pages-desc", want: OrderPagesDesc},
		{name: "порожній рядок", raw: "", wantErr: true},
		{name: "невідоме значення", raw: "asc", wantErr: true},
		{name: "неправильний регістр", raw: "PAGES-ASC", wantErr: true},
		{name: "зайвий пробіл", raw: " original", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ValidateOrder(tc.raw)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("очікувалася помилка для %q, але отримано %q", tc.raw, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("несподівана помилка для %q: %v", tc.raw, err)
			}
			if got != tc.want {
				t.Errorf("очікувалося %q, отримано %q", tc.want, got)
			}
		})
	}
}

func TestBookRows(t *testing.T) {
	rawPages := []int{400, 150, 401, 400, 150, 801}
	catalog, err := NewBookCatalog("history", rawPages)
	if err != nil {
		t.Fatalf("NewBookCatalog повернув несподівану помилку: %v", err)
	}

	tests := []struct {
		name  string
		order SortOrder
		want  []BookRow
	}{
		{
			name:  "original зберігає вихідний порядок",
			order: OrderOriginal,
			want: []BookRow{
				{BookNumber: 1, Pages: 400, Category: CategoryMedium},
				{BookNumber: 2, Pages: 150, Category: CategoryShort},
				{BookNumber: 3, Pages: 401, Category: CategoryLarge},
				{BookNumber: 4, Pages: 400, Category: CategoryMedium},
				{BookNumber: 5, Pages: 150, Category: CategoryShort},
				{BookNumber: 6, Pages: 801, Category: CategoryVeryLarge},
			},
		},
		{
			name:  "pages-asc сортує стабільно",
			order: OrderPagesAsc,
			want: []BookRow{
				{BookNumber: 2, Pages: 150, Category: CategoryShort},
				{BookNumber: 5, Pages: 150, Category: CategoryShort},
				{BookNumber: 1, Pages: 400, Category: CategoryMedium},
				{BookNumber: 4, Pages: 400, Category: CategoryMedium},
				{BookNumber: 3, Pages: 401, Category: CategoryLarge},
				{BookNumber: 6, Pages: 801, Category: CategoryVeryLarge},
			},
		},
		{
			name:  "pages-desc сортує стабільно",
			order: OrderPagesDesc,
			want: []BookRow{
				{BookNumber: 6, Pages: 801, Category: CategoryVeryLarge},
				{BookNumber: 3, Pages: 401, Category: CategoryLarge},
				{BookNumber: 1, Pages: 400, Category: CategoryMedium},
				{BookNumber: 4, Pages: 400, Category: CategoryMedium},
				{BookNumber: 2, Pages: 150, Category: CategoryShort},
				{BookNumber: 5, Pages: 150, Category: CategoryShort},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := catalog.BookRows(tc.order)
			if err != nil {
				t.Fatalf("BookRows(%q) повернув несподівану помилку: %v", tc.order, err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("BookRows(%q):\n  очікувалося: %+v\n  отримано:    %+v", tc.order, tc.want, got)
			}
		})
	}
}

func TestBookRowsPreservesCatalogOrder(t *testing.T) {
	rawPages := []int{400, 150, 401, 400, 150, 801}
	catalog, err := NewBookCatalog("history", rawPages)
	if err != nil {
		t.Fatalf("NewBookCatalog повернув несподівану помилку: %v", err)
	}

	asc, err := catalog.BookRows(OrderPagesAsc)
	if err != nil {
		t.Fatalf("BookRows(OrderPagesAsc) повернув помилку: %v", err)
	}
	if _, err := catalog.BookRows(OrderPagesDesc); err != nil {
		t.Fatalf("BookRows(OrderPagesDesc) повернув помилку: %v", err)
	}

	asc[0].Pages = 9999

	orig, err := catalog.BookRows(OrderOriginal)
	if err != nil {
		t.Fatalf("BookRows(OrderOriginal) повернув помилку: %v", err)
	}
	wantOrig := []BookRow{
		{BookNumber: 1, Pages: 400, Category: CategoryMedium},
		{BookNumber: 2, Pages: 150, Category: CategoryShort},
		{BookNumber: 3, Pages: 401, Category: CategoryLarge},
		{BookNumber: 4, Pages: 400, Category: CategoryMedium},
		{BookNumber: 5, Pages: 150, Category: CategoryShort},
		{BookNumber: 6, Pages: 801, Category: CategoryVeryLarge},
	}
	if !reflect.DeepEqual(orig, wantOrig) {
		t.Errorf("порядок BookCatalog змінився:\n  очікувалося: %+v\n  отримано:    %+v", wantOrig, orig)
	}

	report, err := catalog.Analyze()
	if err != nil {
		t.Fatalf("Analyze повернув помилку: %v", err)
	}
	wantBoundary := []BoundaryHit{
		{BookNumber: 1, Pages: 400},
		{BookNumber: 2, Pages: 150},
		{BookNumber: 3, Pages: 401},
		{BookNumber: 4, Pages: 400},
		{BookNumber: 5, Pages: 150},
		{BookNumber: 6, Pages: 801},
	}
	if !reflect.DeepEqual(report.BoundaryHits, wantBoundary) {
		t.Errorf("BoundaryHits після сортування змінилися:\n  очікувалося: %+v\n  отримано:    %+v", wantBoundary, report.BoundaryHits)
	}
}

func TestBookRowsErrors(t *testing.T) {
	catalog, err := NewBookCatalog("history", []int{100, 200, 300, 400, 500})
	if err != nil {
		t.Fatalf("NewBookCatalog повернув несподівану помилку: %v", err)
	}

	if _, err := catalog.BookRows(SortOrder("invalid")); err == nil {
		t.Error("очікувалася помилка для невалідного порядку сортування")
	}
	if _, err := catalog.BookRows(SortOrder("")); err == nil {
		t.Error("очікувалася помилка для порожнього порядку сортування")
	}

	var empty BookCatalog
	if _, err := empty.BookRows(OrderOriginal); err == nil {
		t.Error("очікувалася помилка при виклику BookRows на нульовому BookCatalog")
	}
}
