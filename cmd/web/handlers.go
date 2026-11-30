package main

import (
	"fmt"
	"net/http"
	"strconv"
)

func notFound(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	w.Write([]byte("not found"))
}

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	app.render(w, r, http.StatusOK, "home.tmpl", templateData{})
}

func listTeachers(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("list teachers here.."))
}

func viewTeacher(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		notFound(w, r)
		return
	}
	fmt.Fprintf(w, "viewing teacher with id %d", id)
}

func viewRecitalForm(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("view recital form..."))
}

func submitRecitalForm(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("submit recital form..."))
}

func listRecitalParticipants(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("list recital participants here..."))
}
