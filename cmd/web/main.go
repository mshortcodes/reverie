package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3"
	"github.com/mshortcodes/reverie/internal/models"
	_ "github.com/tursodatabase/libsql-client-go/libsql"
)

type application struct {
	templateCache map[string]*template.Template
	teachers      *models.TeacherModel
	performers    *models.PerformerModel
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Print(err)
	}

	db, err := openDB()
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

func openDB() (*sql.DB, error) {
	dbURL := os.Getenv("TURSO_DB_URL")
	authToken := os.Getenv("TURSO_DB_TOKEN")

	if dbURL == "" {
		log.Println("Using local database.")
		return sql.Open("sqlite3", "database.db")
	}

	log.Println("Using remote database.")

	dbConn := fmt.Sprintf("%s?authToken=%s", dbURL, authToken)
	db, err := sql.Open("libsql", dbConn)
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
