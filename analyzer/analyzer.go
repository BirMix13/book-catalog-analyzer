package analyzer

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

// Предметні обмеження Варіанта 27 та вимоги CLI.
const (
	MinBooks        = 5
	MaxBooks        = 100
	MinPages        = 20
	MaxPages        = 2000
	MaxSubjectRunes = 100

	ShortMaxPages  = 150
	MediumMaxPages = 400
	LargeMaxPages  = 800
)

// SizeCategory — предметний тип назви категорії книги за обсягом.
type SizeCategory string

const (
	CategoryShort     SizeCategory = "Коротка (до 150 стор.)"
	CategoryMedium    SizeCategory = "Середня (151-400 стор.)"
	CategoryLarge     SizeCategory = "Велика (401-800 стор.)"
	CategoryVeryLarge SizeCategory = "Дуже велика (понад 800 стор.)"
)

// PageCount — предметний тип кількості сторінок книги (базовий тип int).
type PageCount int

// BookCatalog зберігає перевірені вхідні дані каталогу.
// Поля неекспортовані (з малої літери), щоб ніхто ззовні не зламав інваріанти.
type BookCatalog struct {
	subject string
	pages   []PageCount
}

// CategoryStat описує кількість книг в одній категорії.
type CategoryStat struct {
	Category SizeCategory
	Count    int
}

// BoundaryHit фіксує книгу зі значенням точно на межі категорій.
type BoundaryHit struct {
	BookNumber int
	Pages      PageCount
}

// DuplicateStat зберігає повторюване значення сторінок та його частоту.
type DuplicateStat struct {
	Pages PageCount
	Count int
}

// CatalogReport — підсумковий результат аналізу каталогу.
type CatalogReport struct {
	Subject      string
	TotalBooks   int
	SumPages     PageCount
	MinPages     PageCount
	MaxPages     PageCount
	AveragePages float64
	Categories   []CategoryStat
	BoundaryHits []BoundaryHit
	Duplicates   []DuplicateStat
}

// ValidateCount перевіряє, чи входить кількість книг у допустимий діапазон (5..100).
func ValidateCount(count int) error {
	if count < MinBooks || count > MaxBooks {
		return fmt.Errorf("кількість книг має бути від %d до %d (отримано %d)", MinBooks, MaxBooks, count)
	}
	return nil
}

// ValidateSubject очищає назву категорії від пробілів і перевіряє її довжину в символах.
func ValidateSubject(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", errors.New("параметр subject не може бути порожнім")
	}
	if utf8.RuneCountInString(trimmed) > MaxSubjectRunes {
		return "", fmt.Errorf("параметр subject не може перевищувати %d символів", MaxSubjectRunes)
	}
	return trimmed, nil
}

// Category визначає категорію книги за кількістю сторінок (value receiver).
func (p PageCount) Category() SizeCategory {
	switch {
	case p <= ShortMaxPages:
		return CategoryShort
	case p <= MediumMaxPages:
		return CategoryMedium
	case p <= LargeMaxPages:
		return CategoryLarge
	default:
		return CategoryVeryLarge
	}
}

// IsBoundary перевіряє, чи лежить кількість сторінок безпосередньо на межі категорій.
func (p PageCount) IsBoundary() bool {
	return p == ShortMaxPages || p == ShortMaxPages+1 ||
		p == MediumMaxPages || p == MediumMaxPages+1 ||
		p == LargeMaxPages || p == LargeMaxPages+1
}

// NewBookCatalog створює перевірений набір даних каталогу.
// Вхідний зріз копіюється в нову пам'ять, щоб зовнішні зміни не порушили інваріанти.
func NewBookCatalog(subject string, rawPages []int) (BookCatalog, error) {
	cleanSubject, err := ValidateSubject(subject)
	if err != nil {
		return BookCatalog{}, err
	}
	if err := ValidateCount(len(rawPages)); err != nil {
		return BookCatalog{}, err
	}

	pages := make([]PageCount, len(rawPages))
	for i, raw := range rawPages {
		if raw < MinPages || raw > MaxPages {
			return BookCatalog{}, fmt.Errorf("книга #%d має %d стор. (допустимо %d-%d)", i+1, raw, MinPages, MaxPages)
		}
		pages[i] = PageCount(raw)
	}

	return BookCatalog{
		subject: cleanSubject,
		pages:   pages,
	}, nil
}

// CategoryOrder повертає фіксований порядок категорій обсягу книг.
// Функція (а не глобальна змінна) захищає список від випадкової зміни ззовні.
func CategoryOrder() []SizeCategory {
	return []SizeCategory{
		CategoryShort,
		CategoryMedium,
		CategoryLarge,
		CategoryVeryLarge,
	}
}

// basicStats обчислює суму, мінімум, максимум і неокруглене середнє.
// Викликається лише з Analyze після перевірки, що каталог не порожній.
func (c BookCatalog) basicStats() (sum, minPages, maxPages PageCount, avg float64) {
	sum = 0
	minPages = c.pages[0]
	maxPages = c.pages[0]

	for _, p := range c.pages {
		sum += p
		if p < minPages {
			minPages = p
		}
		if p > maxPages {
			maxPages = p
		}
	}

	// Ділення виконуємо у float64 без передчасного округлення; округлення буде лише під час виводу.
	avg = float64(sum) / float64(len(c.pages))
	return sum, minPages, maxPages, avg
}

// categoryStats підраховує кількість книг у кожній категорії та зберігає фіксований порядок.
func (c BookCatalog) categoryStats() []CategoryStat {
	order := CategoryOrder()
	counts := make(map[SizeCategory]int, len(order))

	for _, p := range c.pages {
		counts[p.Category()]++
	}

	stats := make([]CategoryStat, 0, len(order))
	for _, cat := range order {
		stats = append(stats, CategoryStat{
			Category: cat,
			Count:    counts[cat],
		})
	}
	return stats
}

// boundaryHits шукає книги зі значеннями безпосередньо на межах категорій (150, 151, 400, 401, 800, 801).
func (c BookCatalog) boundaryHits() []BoundaryHit {
	var hits []BoundaryHit
	for i, p := range c.pages {
		if p.IsBoundary() {
			hits = append(hits, BoundaryHit{
				BookNumber: i + 1,
				Pages:      p,
			})
		}
	}
	return hits
}

// duplicateStats знаходить повторювані значення за O(n) зі збереженням порядку першої появи.
func (c BookCatalog) duplicateStats() []DuplicateStat {
	freq := make(map[PageCount]int)
	for _, p := range c.pages {
		freq[p]++
	}

	var duplicates []DuplicateStat
	printed := make(map[PageCount]bool)

	// Обходимо саме c.pages, а не freq, бо порядок ітерації по map у Go випадковий.
	for _, p := range c.pages {
		if freq[p] > 1 && !printed[p] {
			duplicates = append(duplicates, DuplicateStat{
				Pages: p,
				Count: freq[p],
			})
			printed[p] = true
		}
	}
	return duplicates
}

// Analyze виконує повний аналіз каталогу та повертає звіт без зміни стану BookCatalog.
func (c BookCatalog) Analyze() (CatalogReport, error) {
	if len(c.pages) == 0 {
		return CatalogReport{}, errors.New("каталог порожній: створіть його через NewBookCatalog")
	}

	sum, minPages, maxPages, avg := c.basicStats()

	return CatalogReport{
		Subject:      c.subject,
		TotalBooks:   len(c.pages),
		SumPages:     sum,
		MinPages:     minPages,
		MaxPages:     maxPages,
		AveragePages: avg,
		Categories:   c.categoryStats(),
		BoundaryHits: c.boundaryHits(),
		Duplicates:   c.duplicateStats(),
	}, nil
}

type SortOrder string

const (
	OrderOriginal  SortOrder = "original"
	OrderPagesAsc  SortOrder = "pages-asc"
	OrderPagesDesc SortOrder = "pages-desc"
)

type BookRow struct {
	BookNumber int
	Pages      PageCount
	Category   SizeCategory
}

func ValidateOrder(raw string) (SortOrder, error) {
	switch SortOrder(raw) {
	case OrderOriginal, OrderPagesAsc, OrderPagesDesc:
		return SortOrder(raw), nil
	default:
		return "", fmt.Errorf("невідомий порядок %q: очікується original, pages-asc або pages-desc", raw)
	}
}

func (c BookCatalog) BookRows(order SortOrder) ([]BookRow, error) {
	if len(c.pages) == 0 {
		return nil, errors.New("каталог порожній: створіть його через NewBookCatalog")
	}
	if _, err := ValidateOrder(string(order)); err != nil {
		return nil, err
	}

	rows := make([]BookRow, len(c.pages))
	for i, p := range c.pages {
		rows[i] = BookRow{
			BookNumber: i + 1,
			Pages:      p,
			Category:   p.Category(),
		}
	}

	switch order {
	case OrderPagesAsc:
		sort.SliceStable(rows, func(i, j int) bool {
			return rows[i].Pages < rows[j].Pages
		})
	case OrderPagesDesc:
		sort.SliceStable(rows, func(i, j int) bool {
			return rows[i].Pages > rows[j].Pages
		})
	case OrderOriginal:
	}

	return rows, nil
}
