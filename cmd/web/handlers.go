package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

func notFound(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	w.Write([]byte("not found"))
}

func home(w http.ResponseWriter, r *http.Request) {
	files := []string{
		"./ui/html/base.tmpl",
		"./ui/html/partials/header.tmpl",
		"./ui/html/partials/footer.tmpl",
		"./ui/html/pages/home.tmpl",
	}

	ts, err := template.ParseFiles(files...)
	if err != nil {
		log.Print(err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	err = ts.ExecuteTemplate(w, "base", nil)
	if err != nil {
		log.Print(err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
	}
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
