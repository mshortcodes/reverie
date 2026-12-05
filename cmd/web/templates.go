package main

import (
	"html/template"
	"path/filepath"

	"github.com/mshortcodes/reverie/internal/models"
)

type templateData struct {
	Performers []models.Performer
	Teachers   []models.Teacher
	Teacher    models.Teacher
	Flash      string
}

func newTemplateCache() (map[string]*template.Template, error) {
	cache := map[string]*template.Template{}

	pages, err := filepath.Glob("./ui/html/pages/*.tmpl")
	if err != nil {
		return nil, err
	}

	for _, page := range pages {
		name := filepath.Base(page)

		files := []string{
			"./ui/html/base.tmpl",
			"./ui/html/partials/header.tmpl",
			"./ui/html/partials/footer.tmpl",
			page,
		}

		ts, err := template.ParseFiles(files...)
		if err != nil {
			return nil, err
		}

		cache[name] = ts
	}

	return cache, nil
}
