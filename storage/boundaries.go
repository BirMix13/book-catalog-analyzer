package storage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// BoundaryBook описує одну книгу, кількість сторінок якої потрапила на межу категорії.
type BoundaryBook struct {
	Index int `json:"index"`
	Pages int `json:"pages"`
}

// BoundaryExport — JSON-контракт експорту граничних книг для підкоманди export-boundaries.
type BoundaryExport struct {
	Subject string         `json:"subject"`
	Unit    string         `json:"unit"`
	Books   []BoundaryBook `json:"books"`
}

// EncodeBoundaryExport перевіряє базові інваріанти й серіалізує граничні книги у відформатований UTF-8 JSON.
func EncodeBoundaryExport(export BoundaryExport) ([]byte, error) {
	if strings.TrimSpace(export.Subject) == "" {
		return nil, fmt.Errorf("поле subject не може бути порожнім")
	}
	if strings.TrimSpace(export.Unit) == "" {
		return nil, fmt.Errorf("поле unit не може бути порожнім")
	}
	// Якщо граничних книг немає, гарантуємо JSON-масив [], а не null.
	if export.Books == nil {
		export.Books = []BoundaryBook{}
	}
	for i, b := range export.Books {
		if b.Index < 1 {
			return nil, fmt.Errorf("books[%d].index має бути >= 1, отримано %d", i, b.Index)
		}
		if b.Pages <= 0 {
			return nil, fmt.Errorf("books[%d].pages має бути > 0, отримано %d", i, b.Pages)
		}
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(export); err != nil {
		return nil, fmt.Errorf("кодування JSON меж: %w", err)
	}
	return buf.Bytes(), nil
}