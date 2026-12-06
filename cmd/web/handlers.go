package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/mshortcodes/reverie/internal/models"
)

func (app *application) notFound(w http.ResponseWriter, r *http.Request) {
	app.render(w, r, http.StatusNotFound, "not_found.tmpl", templateData{})
}

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	app.render(w, r, http.StatusOK, "home.tmpl", templateData{})
}

func (app *application) listTeachers(w http.ResponseWriter, r *http.Request) {
	teachers, err := app.teachers.List()
	if err != nil {
		log.Print(err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	data := templateData{
		Teachers: teachers,
	}

	app.render(w, r, http.StatusOK, "teachers.tmpl", data)
}

func (app *application) viewTeacher(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		app.notFound(w, r)
		return
	}

	teacher, err := app.teachers.Get(id)
	if err != nil {
		app.notFound(w, r)
		return
	}

	data := templateData{
		Teacher: teacher,
	}

	app.render(w, r, http.StatusOK, "teacher.tmpl", data)
}

func (app *application) viewRecitalForm(w http.ResponseWriter, r *http.Request) {
	app.render(w, r, http.StatusOK, "recital.tmpl", templateData{})
}

func (app *application) submitRecitalForm(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		log.Print(err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	age, err := strconv.Atoi(r.PostForm.Get("age"))
	if err != nil {
		log.Print(err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	performer := models.Performer{
		Name:       r.PostForm.Get("name"),
		Age:        age,
		Email:      r.PostForm.Get("email"),
		Instrument: r.PostForm.Get("instrument"),
		Song:       r.PostForm.Get("song"),
		Composer:   r.PostForm.Get("composer"),
	}

	_, err = app.performers.Create(performer)
	if err != nil {
		log.Print(err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/recital/performers", http.StatusSeeOther)
}

func (app *application) listRecitalPerformers(w http.ResponseWriter, r *http.Request) {
	performers, err := app.performers.List()
	if err != nil {
		log.Print(err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	data := templateData{
		Performers: performers,
		Flash:      getFlash(w, r, "flash"),
	}

	w.Header().Set("Cache-Control", "no-store")

	app.render(w, r, http.StatusOK, "performers.tmpl", data)
}

func (app *application) deleteRecitalPerformer(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		log.Print(err)
		return
	}

	performer, err := app.performers.Get(id)
	if err != nil {
		log.Print(err)
		return
	}

	err = app.performers.Delete(id)
	if err != nil {
		log.Print(err)
		return
	}

	setFlash(w, "flash", fmt.Sprintf("Successfully removed %s from the program.", performer.Name))
	http.Redirect(w, r, "/recital/performers", http.StatusSeeOther)
}
