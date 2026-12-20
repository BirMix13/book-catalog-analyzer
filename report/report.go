package report

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"strings"
	"time"

	"github.com/BirMix13/book-catalog-analyzer/analyzer"
	"github.com/BirMix13/book-catalog-analyzer/storage"
)

// Константи назви звіту, варіанта та режимів поточного запуску.
const (
	ReportTitle = "Аналіз книжкового каталогу"
	VariantName = "Книжковий каталог"

	ModeOnline  = "online"
	ModeOffline = "offline"
)

// Вбудований шаблон зберігається окремим файлом report.tmpl.html і включається у бінарник під час збірки.
//
//go:embed report.tmpl.html
var defaultTemplate string

// CategoryRow — рядок таблиці розподілу книг за категоріями обсягу.
type CategoryRow struct {
	Category string
	Count    int
}

// BoundaryRow — рядок таблиці книг на межах категорій.
type BoundaryRow struct {
	BookNumber int
	Pages      int
}

// DuplicateRow — рядок таблиці повторюваних значень кількості сторінок.
type DuplicateRow struct {
	Pages int
	Count int
}

// BookItemRow — рядок повної таблиці вихідних значень каталогу.
type BookItemRow struct {
	BookNumber int
	Pages      int
	Category   string
	IsBoundary bool
}

// ViewModel — підготовлена модель представлення для HTML-шаблону.
// Усі обчислення й округлення для показу виконано в Go до передачі у шаблон.
type ViewModel struct {
	Title            string
	VariantID        int
	VariantName      string
	SchemaVersion    int
	Subject          string
	Unit             string
	Origin           string
	Mode             string
	ModeLabel        string
	SeedLabel        string
	CollectedAt      string
	GeneratedAt      string
	TotalBooks       int
	SumPages         int
	MinPages         int
	MaxPages         int
	AverageFormatted string
	Categories       []CategoryRow
	BoundaryHits     []BoundaryRow
	Duplicates       []DuplicateRow
	Books            []BookItemRow
}

// BuildViewModel будує модель HTML-звіту з метаданих набору й перевіреного каталогу.
// Статистика завжди обчислюється повторно через catalog.Analyze(), а час створення передається явно.
func BuildViewModel(ds storage.Dataset, catalog analyzer.BookCatalog, mode string, generatedAt time.Time) (ViewModel, error) {
	var modeLabel string
	switch mode {
	case ModeOnline:
		modeLabel = "online (генератор)"
	case ModeOffline:
		modeLabel = "offline (JSON-файл)"
	default:
		return ViewModel{}, fmt.Errorf("невідомий режим запуску %q (очікується %q або %q)", mode, ModeOnline, ModeOffline)
	}

	if generatedAt.IsZero() {
		return ViewModel{}, errors.New("час формування звіту (generatedAt) не може бути нульовим")
	}
	if ds.SchemaVersion <= 0 || ds.Variant <= 0 || strings.TrimSpace(ds.Unit) == "" {
		return ViewModel{}, errors.New("некоректні метадані набору (schemaVersion, variant або unit)")
	}
	if strings.TrimSpace(ds.Origin) == "" || strings.TrimSpace(ds.CollectedAt) == "" {
		return ViewModel{}, errors.New("некоректні метадані набору (origin або collectedAt)")
	}

	analysis, err := catalog.Analyze()
	if err != nil {
		return ViewModel{}, fmt.Errorf("аналіз каталогу для звіту: %w", err)
	}

	pages := catalog.Pages()
	books := make([]BookItemRow, len(pages))
	for i, p := range pages {
		books[i] = BookItemRow{
			BookNumber: i + 1,
			Pages:      int(p),
			Category:   string(p.Category()),
			IsBoundary: p.IsBoundary(),
		}
	}

	categories := make([]CategoryRow, len(analysis.Categories))
	for i, cat := range analysis.Categories {
		categories[i] = CategoryRow{
			Category: string(cat.Category),
			Count:    cat.Count,
		}
	}

	boundaries := make([]BoundaryRow, len(analysis.BoundaryHits))
	for i, hit := range analysis.BoundaryHits {
		boundaries[i] = BoundaryRow{
			BookNumber: hit.BookNumber,
			Pages:      int(hit.Pages),
		}
	}

	duplicates := make([]DuplicateRow, len(analysis.Duplicates))
	for i, dup := range analysis.Duplicates {
		duplicates[i] = DuplicateRow{
			Pages: int(dup.Pages),
			Count: dup.Count,
		}
	}

	seedLabel := "не задано"
	if ds.Seed != nil {
		seedLabel = fmt.Sprintf("%d", *ds.Seed)
	}

	return ViewModel{
		Title:            ReportTitle,
		VariantID:        ds.Variant,
		VariantName:      VariantName,
		SchemaVersion:    ds.SchemaVersion,
		Subject:          analysis.Subject,
		Unit:             ds.Unit,
		Origin:           ds.Origin,
		Mode:             mode,
		ModeLabel:        modeLabel,
		SeedLabel:        seedLabel,
		CollectedAt:      ds.CollectedAt,
		GeneratedAt:      generatedAt.Format(time.RFC3339),
		TotalBooks:       analysis.TotalBooks,
		SumPages:         int(analysis.SumPages),
		MinPages:         int(analysis.MinPages),
		MaxPages:         int(analysis.MaxPages),
		AverageFormatted: fmt.Sprintf("%.2f", analysis.AveragePages),
		Categories:       categories,
		BoundaryHits:     boundaries,
		Duplicates:       duplicates,
		Books:            books,
	}, nil
}

// RenderWithTemplate виконує довірений HTML-шаблон у пам'яті (bytes.Buffer) із суворим екрануванням.
func RenderWithTemplate(source string, vm ViewModel) ([]byte, error) {
	if strings.TrimSpace(source) == "" {
		return nil, errors.New("вміст HTML-шаблону не може бути порожнім")
	}

	tmpl, err := template.New("report").Option("missingkey=error").Parse(source)
	if err != nil {
		return nil, fmt.Errorf("розбір HTML-шаблону: %w", err)
	}

	var output bytes.Buffer
	if err := tmpl.Execute(&output, vm); err != nil {
		return nil, fmt.Errorf("виконання HTML-шаблону: %w", err)
	}
	return output.Bytes(), nil
}

// Render формує HTML-звіт за вбудованим шаблоном report.tmpl.html.
func Render(vm ViewModel) ([]byte, error) {
	return RenderWithTemplate(defaultTemplate, vm)
}