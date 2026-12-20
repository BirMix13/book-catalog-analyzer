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


func TestBookCatalogPagesDefensiveCopy(t *testing.T) {
	raw := []int{300, 100, 300, 450, 900}
	catalog, err := NewBookCatalog("history", raw)
	if err != nil {
		t.Fatalf("NewBookCatalog повернув несподівану помилку: %v", err)
	}

	want := []PageCount{300, 100, 300, 450, 900}
	got := catalog.Pages()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Pages(): очікувалося %v, отримано %v", want, got)
	}

	// Змінюємо повернутий зріз і перевіряємо, що внутрішній стан каталогу не постраждав.
	got[0] = 9999

	gotAfter := catalog.Pages()
	if !reflect.DeepEqual(gotAfter, want) {
		t.Errorf("Pages() після зовнішньої зміни: очікувалося %v, отримано %v", want, gotAfter)
	}

	report, err := catalog.Analyze()
	if err != nil {
		t.Fatalf("Analyze повернув несподівану помилку: %v", err)
	}
	const wantSum PageCount = 2050
	if report.SumPages != wantSum {
		t.Errorf("SumPages після зовнішньої зміни повернутого зрізу: очікувалося %d, отримано %d", wantSum, report.SumPages)
	}

	var empty BookCatalog
	if gotEmpty := empty.Pages(); gotEmpty != nil {
		t.Errorf("Pages() для нульового BookCatalog: очікувалося nil, отримано %v", gotEmpty)
	}
}
