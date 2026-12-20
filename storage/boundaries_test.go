package storage

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestEncodeBoundaryExport(t *testing.T) {
	t.Run("зберігає порядок і початкові номери включно з дублями", func(t *testing.T) {
		in := BoundaryExport{
			Subject: "history",
			Unit:    "pages",
			Books: []BoundaryBook{
				{Index: 1, Pages: 400},
				{Index: 3, Pages: 401},
				{Index: 4, Pages: 400},
			},
		}

		data, err := EncodeBoundaryExport(in)
		if err != nil {
			t.Fatalf("несподівана помилка: %v", err)
		}

		var got BoundaryExport
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatalf("json.Unmarshal: %v", err)
		}
		if got.Subject != in.Subject || got.Unit != in.Unit {
			t.Fatalf("очікувалися (%q, %q), отримано (%q, %q)", in.Subject, in.Unit, got.Subject, got.Unit)
		}
		if len(got.Books) != len(in.Books) {
			t.Fatalf("очікувалося %d книг, отримано %d", len(in.Books), len(got.Books))
		}
		for i := range in.Books {
			if got.Books[i] != in.Books[i] {
				t.Errorf("books[%d]: очікувалося %+v, отримано %+v", i, in.Books[i], got.Books[i])
			}
		}
	})

	t.Run("nil і порожній зріз серіалізуються як [] а не null", func(t *testing.T) {
		for _, books := range [][]BoundaryBook{nil, {}} {
			data, err := EncodeBoundaryExport(BoundaryExport{
				Subject: "history",
				Unit:    "pages",
				Books:   books,
			})
			if err != nil {
				t.Fatalf("несподівана помилка: %v", err)
			}
			if strings.Contains(string(data), "null") {
				t.Fatalf("JSON не повинен містити null:\n%s", string(data))
			}

			var got BoundaryExport
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatalf("json.Unmarshal: %v", err)
			}
			if got.Books == nil || len(got.Books) != 0 {
				t.Fatalf("очікувався непорожній вказівник на порожній зріз [], отримано %#v", got.Books)
			}
		}
	})

	t.Run("не екранує символи HTML у subject", func(t *testing.T) {
		data, err := EncodeBoundaryExport(BoundaryExport{
			Subject: "C++ & Go",
			Unit:    "pages",
			Books:   []BoundaryBook{},
		})
		if err != nil {
			t.Fatalf("несподівана помилка: %v", err)
		}
		if !strings.Contains(string(data), `"C++ & Go"`) {
			t.Fatalf("символ & не мав екрануватися:\n%s", string(data))
		}
	})

	t.Run("помилки валідації", func(t *testing.T) {
		cases := []BoundaryExport{
			{Subject: "   ", Unit: "pages", Books: []BoundaryBook{}},
			{Subject: "history", Unit: "", Books: []BoundaryBook{}},
			{Subject: "history", Unit: "pages", Books: []BoundaryBook{{Index: 0, Pages: 400}}},
			{Subject: "history", Unit: "pages", Books: []BoundaryBook{{Index: 1, Pages: 0}}},
		}
		for i, tc := range cases {
			if _, err := EncodeBoundaryExport(tc); err == nil {
				t.Errorf("кейс %d (%+v): очікувалася помилка валідації", i, tc)
			}
		}
	})
}