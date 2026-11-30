package main

import "net/http"

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", home)
	mux.HandleFunc("GET /", notFound)

	mux.HandleFunc("GET /teachers", listTeachers)
	mux.HandleFunc("GET /teachers/{id}", viewTeacher)

	mux.HandleFunc("GET /recital/signup", viewRecitalForm)
	mux.HandleFunc("POST /recital/signup", submitRecitalForm)

	mux.HandleFunc("GET /recital/participants", listRecitalParticipants)

	return mux
}
