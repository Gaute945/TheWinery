package main

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func TestFormToWineDecodesNullableFieldsDeterministically(t *testing.T) {
	values := url.Values{
		"title":       {"Test wine"},
		"grape":       {"Pinot Noir"},
		"origin":      {"Willamette Valley"},
		"producer":    {"Example Cellars"},
		"vintage":     {"2019"},
		"taste":       {"Cherry"},
		"color":       {"Ruby"},
		"aroma":       {"Rose"},
		"acidity":     {"6.5"},
		"sweetness":   {"3.99"},
		"price":       {"22.50"},
		"isWineScale": {"8"},
	}

	err, first := FormToWine(formRequest(values))
	if err != nil {
		t.Fatal(err)
	}
	err, second := FormToWine(formRequest(values))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("same form produced different wines: %#v != %#v", first, second)
	}
	if !first.Grape.Valid || first.Grape.String != "Pinot Noir" ||
		!first.Vintage.Valid || first.Vintage.Int64 != 2019 ||
		!first.Acidity.Valid || first.Acidity.Float64 != 6.5 ||
		!first.Sweetness.Valid || first.Sweetness.Float64 != 3.99 {
		t.Fatalf("nullable fields were not decoded: %#v", first)
	}

	for _, field := range []string{"grape", "origin", "producer", "vintage", "taste", "color", "aroma", "acidity", "sweetness", "price"} {
		values.Set(field, "")
	}
	err, cleared := FormToWine(formRequest(values))
	if err != nil {
		t.Fatal(err)
	}
	if cleared.Grape.Valid || cleared.Vintage.Valid || cleared.Acidity.Valid || cleared.Sweetness.Valid || cleared.Price.Valid {
		t.Fatalf("blank fields should become SQL NULL values: %#v", cleared)
	}
}

func TestValidateWineRanges(t *testing.T) {
	tests := []struct {
		name  string
		wine  Wine
		valid bool
	}{
		{"minimum rating", Wine{Title: "Wine", ISWineScale: 1}, true},
		{"maximum rating", Wine{Title: "Wine", ISWineScale: 10}, true},
		{"fractional rating", Wine{Title: "Wine", ISWineScale: 8.5}, false},
		{"zero rating", Wine{Title: "Wine", ISWineScale: 0}, false},
		{"excess rating", Wine{Title: "Wine", ISWineScale: 11}, false},
		{"valid numeric edges", Wine{Title: "Wine", ISWineScale: 10, Vintage: validInt(2026), Acidity: validFloat(20), Sweetness: validFloat(300)}, true},
		{"old vintage", Wine{Title: "Wine", ISWineScale: 8, Vintage: validInt(1899)}, false},
		{"future vintage", Wine{Title: "Wine", ISWineScale: 8, Vintage: validInt(2027)}, false},
		{"negative acidity", Wine{Title: "Wine", ISWineScale: 8, Acidity: validFloat(-0.01)}, false},
		{"high acidity", Wine{Title: "Wine", ISWineScale: 8, Acidity: validFloat(20.01)}, false},
		{"negative sweetness", Wine{Title: "Wine", ISWineScale: 8, Sweetness: validFloat(-0.01)}, false},
		{"high sweetness", Wine{Title: "Wine", ISWineScale: 8, Sweetness: validFloat(300.01)}, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateWine(test.wine)
			if (err == nil) != test.valid {
				t.Fatalf("validateWine() error = %v, want valid=%t", err, test.valid)
			}
		})
	}
}

func formRequest(values url.Values) *http.Request {
	request := httptest.NewRequest("POST", "/add", strings.NewReader(values.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return request
}

func validInt(value int64) sql.NullInt64 {
	return sql.NullInt64{Int64: value, Valid: true}
}

func validFloat(value float64) sql.NullFloat64 {
	return sql.NullFloat64{Float64: value, Valid: true}
}
