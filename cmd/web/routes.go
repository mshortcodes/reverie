package main

import "net/http"

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./ui/static/"))
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("GET /{$}", app.home)
	mux.HandleFunc("GET /", app.notFound)

	mux.HandleFunc("GET /teachers", app.listTeachers)
	mux.HandleFunc("GET /teachers/{id}", app.viewTeacher)

	mux.HandleFunc("GET /recital/signup", app.viewRecitalForm)
	mux.HandleFunc("POST /recital/signup", app.submitRecitalForm)

	mux.HandleFunc("GET /recital/performers", app.listRecitalPerformers)
	mux.HandleFunc("POST /recital/performers/{id}", app.deleteRecitalPerformer)

	return mux
}
