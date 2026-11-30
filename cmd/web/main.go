package main

import (
	"log"
	"net/http"
)

type application struct{}

func main() {
	app := &application{}

	mux := app.routes()

	log.Print("starting server on :4000")
	err := http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}
