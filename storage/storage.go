package storage

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/BirMix13/book-catalog-analyzer/analyzer"
)

// Константи JSON-контракту та обмежень читання для Варіанта 27.
const (
	SchemaVersion   = 1
	VariantID       = 27
	UnitPages       = "pages"
	OriginGenerator = "generator"
	MaxInputBytes   = 1 << 20 // 1 МіБ = 1 048 576 байтів
)

// Dataset описує первинний набір даних для збереження у JSON і повторного аналізу.
// Похідна статистика (сума, середнє, категорії, повтори) сюди не додається.
type Dataset struct {
	SchemaVersion int    `json:"schemaVersion"`
	Variant       int    `json:"variant"`
	Subject       string `json:"subject"`
	Unit          string `json:"unit"`
	Pages         []int  `json:"pages"`
	Origin        string `json:"origin"`
	CollectedAt   string `json:"collectedAt"`
	Seed          *int64 `json:"seed,omitempty"`
}

// NewDataset створює перевірений набір даних із первинних значень і метаданих отримання.
// Правила Варіанта 27 повторно не дублюються — вони перевіряються через пакет analyzer.
func NewDataset(subject string, rawPages []int, collectedAt time.Time, seed *int64) (Dataset, error) {
	if collectedAt.IsZero() {
		return Dataset{}, errors.New("час отримання набору (collectedAt) не може бути нульовим")
	}

	cleanSubject, err := analyzer.ValidateSubject(subject)
	if err != nil {
		return Dataset{}, fmt.Errorf("перевірка subject: %w", err)
	}

	catalog, err := analyzer.NewBookCatalog(cleanSubject, rawPages)
	if err != nil {
		return Dataset{}, fmt.Errorf("перевірка даних набору: %w", err)
	}

	catalogPages := catalog.Pages()
	pages := make([]int, len(catalogPages))
	for i, p := range catalogPages {
		pages[i] = int(p)
	}

	var seedCopy *int64
	if seed != nil {
		val := *seed
		seedCopy = &val
	}

	return Dataset{
		SchemaVersion: SchemaVersion,
		Variant:       VariantID,
		Subject:       cleanSubject,
		Unit:          UnitPages,
		Pages:         pages,
		Origin:        OriginGenerator,
		CollectedAt:   collectedAt.Format(time.RFC3339),
		Seed:          seedCopy,
	}, nil
}

// rawDataset використовується лише всередині пакета під час декодування JSON.
// Вказівники дозволяють відрізнити пропущене поле або null від нульових значень Go.
type rawDataset struct {
	SchemaVersion *int    `json:"schemaVersion"`
	Variant       *int    `json:"variant"`
	Subject       *string `json:"subject"`
	Unit          *string `json:"unit"`
	Pages         []*int  `json:"pages"`
	Origin        *string `json:"origin"`
	CollectedAt   *string `json:"collectedAt"`
	Seed          *int64  `json:"seed"`
}

// validateDataset — єдина точка перевірки метаданих схеми та предметних правил для запису й читання.
func validateDataset(ds Dataset) (Dataset, error) {
	if ds.SchemaVersion != SchemaVersion {
		return Dataset{}, fmt.Errorf("непідтримувана версія схеми: %d (очікується %d)", ds.SchemaVersion, SchemaVersion)
	}
	if ds.Variant != VariantID {
		return Dataset{}, fmt.Errorf("невірний ідентифікатор варіанта: %d (очікується %d)", ds.Variant, VariantID)
	}
	if ds.Unit != UnitPages {
		return Dataset{}, fmt.Errorf("непідтримувана одиниця вимірювання: %q (очікується %q)", ds.Unit, UnitPages)
	}
	if ds.Origin != OriginGenerator {
		return Dataset{}, fmt.Errorf("непідтримуване походження набору: %q (очікується %q)", ds.Origin, OriginGenerator)
	}

	collectedAt, err := time.Parse(time.RFC3339, ds.CollectedAt)
	if err != nil {
		return Dataset{}, fmt.Errorf("час отримання (collectedAt) має відповідати RFC 3339 із часовим поясом: %w", err)
	}

	validated, err := NewDataset(ds.Subject, ds.Pages, collectedAt, ds.Seed)
	if err != nil {
		return Dataset{}, err
	}
	// Зберігаємо точний рядок часу, щоб не змінювати формат із вхідного JSON (наприклад, дробові секунди або зміщення).
	validated.CollectedAt = ds.CollectedAt
	return validated, nil
}

// EncodeDataset перевіряє набір і формує відформатований JSON у пам'яті до запису на диск.
func EncodeDataset(ds Dataset) ([]byte, error) {
	validated, err := validateDataset(ds)
	if err != nil {
		return nil, err
	}

	data, err := json.MarshalIndent(validated, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("кодування JSON: %w", err)
	}
	return append(data, '\n'), nil
}

// DecodeDataset читає JSON із потоку з лімітом 1 МіБ, забороняє невідомі поля
// та другий документ, а потім застосовує всі перевірки схеми й Варіанта 27.
func DecodeDataset(r io.Reader) (Dataset, error) {
	if r == nil {
		return Dataset{}, errors.New("вхідний потік порожній (nil)")
	}

	// Читаємо на 1 байт більше за ліміт: якщо отримано MaxInputBytes+1, файл гарантовано завеликий.
	rawBytes, err := io.ReadAll(io.LimitReader(r, MaxInputBytes+1))
	if err != nil {
		return Dataset{}, fmt.Errorf("читання JSON-даних: %w", err)
	}
	if len(rawBytes) > MaxInputBytes {
		return Dataset{}, fmt.Errorf("файл перевищує обмеження %d байтів (1 МіБ)", MaxInputBytes)
	}

	decoder := json.NewDecoder(bytes.NewReader(rawBytes))
	decoder.DisallowUnknownFields()

	var raw rawDataset
	if err := decoder.Decode(&raw); err != nil {
		return Dataset{}, fmt.Errorf("декодування JSON: %w", err)
	}

	// Повторне Decode має завершитися io.EOF: пробіли після об'єкта дозволено, другий документ чи текст — ні.
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return Dataset{}, errors.New("після JSON-об'єкта дозволено лише пробіли, не другий документ чи сторонній текст")
	}

	switch {
	case raw.SchemaVersion == nil:
		return Dataset{}, errors.New("відсутнє або null обов'язкове поле \"schemaVersion\"")
	case raw.Variant == nil:
		return Dataset{}, errors.New("відсутнє або null обов'язкове поле \"variant\"")
	case raw.Subject == nil:
		return Dataset{}, errors.New("відсутнє або null обов'язкове поле \"subject\"")
	case raw.Unit == nil:
		return Dataset{}, errors.New("відсутнє або null обов'язкове поле \"unit\"")
	case raw.Pages == nil:
		return Dataset{}, errors.New("відсутнє або null обов'язкове поле \"pages\"")
	case raw.Origin == nil:
		return Dataset{}, errors.New("відсутнє або null обов'язкове поле \"origin\"")
	case raw.CollectedAt == nil:
		return Dataset{}, errors.New("відсутнє або null обов'язкове поле \"collectedAt\"")
	}

	pages := make([]int, len(raw.Pages))
	for i, p := range raw.Pages {
		if p == nil {
			return Dataset{}, fmt.Errorf("елемент pages[%d] не може бути null", i)
		}
		pages[i] = *p
	}

	ds := Dataset{
		SchemaVersion: *raw.SchemaVersion,
		Variant:       *raw.Variant,
		Subject:       *raw.Subject,
		Unit:          *raw.Unit,
		Pages:         pages,
		Origin:        *raw.Origin,
		CollectedAt:   *raw.CollectedAt,
		Seed:          raw.Seed,
	}
	return validateDataset(ds)
}