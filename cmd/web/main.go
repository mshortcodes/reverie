package main

import (
	"html/template"
	"log"
	"net/http"
)

type application struct {
	templateCache map[string]*template.Template
}

func main() {
	templateCache, err := newTemplateCache()
	if err != nil {
		log.Fatal(err)
	}

	app := &application{
		templateCache: templateCache,
	}

	mux := app.routes()

	log.Print("starting server on :4000")
	err = http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}
