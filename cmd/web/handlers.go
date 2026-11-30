package main

import (
	"net/http"
	"strconv"
)

func (app *application) notFound(w http.ResponseWriter, r *http.Request) {
	app.render(w, r, http.StatusNotFound, "not_found.tmpl", templateData{})
}

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	app.render(w, r, http.StatusOK, "home.tmpl", templateData{})
}

func (app *application) listTeachers(w http.ResponseWriter, r *http.Request) {
	app.render(w, r, http.StatusOK, "teachers.tmpl", templateData{})
}

func (app *application) viewTeacher(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		app.notFound(w, r)
		return
	}

	app.render(w, r, http.StatusOK, "teacher.tmpl", templateData{})
}

func (app *application) viewRecitalForm(w http.ResponseWriter, r *http.Request) {
	app.render(w, r, http.StatusOK, "recital.tmpl", templateData{})
}

func (app *application) submitRecitalForm(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("submit recital form..."))
}

func (app *application) listRecitalParticipants(w http.ResponseWriter, r *http.Request) {
	app.render(w, r, http.StatusOK, "participants.tmpl", templateData{})
}
