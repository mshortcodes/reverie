package main

import (
	"html/template"
	"log"
	"net/http"

	"github.com/mshortcodes/reverie/internal/models"
)

type application struct {
	templateCache map[string]*template.Template
	teachers      *models.TeacherModel
	participants  *models.ParticipantModel
}

func main() {
	templateCache, err := newTemplateCache()
	if err != nil {
		log.Fatal(err)
	}

	app := &application{
		templateCache: templateCache,
		teachers:      &models.TeacherModel{},     // TODO: pass db here
		participants:  &models.ParticipantModel{}, // TODO: pass db here
	}

	mux := app.routes()

	log.Print("starting server on :4000")
	err = http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}
