package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-playground/form/v4"
	"github.com/gorilla/mux"
)

// only http errors here

var Decoder = newFormDecoder()

var rootTemplateFuncs = template.FuncMap{"hasText": hasText}

func hasText(value sql.NullString) bool {
	return value.Valid && strings.TrimSpace(value.String) != ""
}

func newFormDecoder() *form.Decoder {
	decoder := form.NewDecoder()
	decoder.RegisterCustomTypeFunc(func(values []string) (interface{}, error) {
		if len(values) == 0 || strings.TrimSpace(values[0]) == "" {
			return sql.NullString{}, nil
		}
		return sql.NullString{String: values[0], Valid: true}, nil
	}, sql.NullString{})
	decoder.RegisterCustomTypeFunc(func(values []string) (interface{}, error) {
		if len(values) == 0 || strings.TrimSpace(values[0]) == "" {
			return sql.NullInt64{}, nil
		}
		value, err := strconv.ParseInt(strings.TrimSpace(values[0]), 10, 64)
		return sql.NullInt64{Int64: value, Valid: err == nil}, err
	}, sql.NullInt64{})
	decoder.RegisterCustomTypeFunc(func(values []string) (interface{}, error) {
		if len(values) == 0 || strings.TrimSpace(values[0]) == "" {
			return sql.NullFloat64{}, nil
		}
		value, err := strconv.ParseFloat(strings.TrimSpace(values[0]), 64)
		return sql.NullFloat64{Float64: value, Valid: err == nil}, err
	}, sql.NullFloat64{})
	return decoder
}

func FormToWine(r *http.Request) (err error, wine Wine) {
	err = r.ParseForm()
	if err != nil {
		return err, wine
	}

	err = Decoder.Decode(&wine, r.PostForm)
	if err != nil {
		return err, wine
	}

	if err = validateWine(wine); err != nil {
		return err, wine
	}
	return nil, wine
}

func validateWine(wine Wine) error {
	if strings.TrimSpace(wine.Title) == "" {
		return fmt.Errorf("wine name is required")
	}
	if math.IsNaN(wine.ISWineScale) || math.IsInf(wine.ISWineScale, 0) ||
		wine.ISWineScale < 1 || wine.ISWineScale > 10 || math.Trunc(wine.ISWineScale) != wine.ISWineScale {
		return fmt.Errorf("rating must be a whole number from 1 to 10")
	}
	if wine.Vintage.Valid && (wine.Vintage.Int64 < 1900 || wine.Vintage.Int64 > 2026) {
		return fmt.Errorf("vintage must be between 1900 and 2026")
	}
	if wine.Acidity.Valid && !validNonnegativeRange(wine.Acidity.Float64, 20) {
		return fmt.Errorf("acidity must be between 0 and 20 g/L")
	}
	if wine.Sweetness.Valid && !validNonnegativeRange(wine.Sweetness.Float64, 300) {
		return fmt.Errorf("sweetness must be between 0 and 300 g/L")
	}
	return nil
}

func validNonnegativeRange(value, max float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && value >= 0 && value <= max
}

func Roothandler(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.New("root.html").Funcs(rootTemplateFuncs).ParseFiles("Templates/root.html"))

	err, wines := ReadAll()
	if err != nil {
		log.Fatal(err)
	}

	data := struct {
		PageTitle string
		Wines     []Wine
	}{
		PageTitle: "Wineyard",
		Wines:     wines,
	}

	if err := tmpl.Execute(w, data); err != nil {
		log.Fatal(err)
	}
}

func Addhandler(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("Templates/add.html"))
	if r.Method != http.MethodPost {
		tmpl.Execute(w, nil)
		return
	}

	err, wine := FormToWine(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err, success := Create(wine)
	if err != nil || !success {
		log.Fatal(err)
	}

	tmpl.Execute(w, struct{ Success bool }{true})
}

// no edit = exit:1 nil
func Edithandler(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("Templates/edit.html"))
	Id, err := strconv.ParseInt(mux.Vars(r)["Id"], 10, 64)

	if err != nil {
		log.Fatal(err)
	}

	if r.Method != http.MethodPost {
		err, wines := ReadOne(Id)
		if err != nil {
			log.Fatal(err)
		}

		data := struct {
			PageTitle string
			Wines     Wine
			Success   bool
		}{
			PageTitle: "Edit the winyard",
			Wines:     wines,
			Success:   false,
		}

		tmpl.Execute(w, data)
		return
	}

	err, wine := FormToWine(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err, success := Update(wine, Id)
	if err != nil || !success {
		log.Fatal(err)
	}

	tmpl.Execute(w, struct{ Success bool }{true})
}

func Deletehandler(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("Templates/delete.html"))
	Id, err := strconv.ParseInt(mux.Vars(r)["Id"], 10, 64)

	if err != nil {
		log.Fatal(err)
	}

	err, success := Delete(Id)
	if err != nil || !success {
		log.Fatal(err)
	}

	data := struct {
		PageTitle string
		Success   bool
	}{
		PageTitle: "Remove from the winyard",
		Success:   success,
	}

	tmpl.Execute(w, data)
}
