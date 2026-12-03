package main

import (
	"database/sql"
	"html/template"
	"log"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
	"github.com/mshortcodes/reverie/internal/models"
)

type application struct {
	templateCache map[string]*template.Template
	teachers      *models.TeacherModel
	performers    *models.PerformerModel
}

func main() {
	db, err := openDB("database.db")
	if err != nil {
		log.Fatal(err)
	}

	templateCache, err := newTemplateCache()
	if err != nil {
		log.Fatal(err)
	}

	app := &application{
		templateCache: templateCache,
		teachers:      &models.TeacherModel{DB: db},
		performers:    &models.PerformerModel{DB: db},
	}

	mux := app.routes()

	log.Print("starting server on :4000")
	err = http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}

func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
