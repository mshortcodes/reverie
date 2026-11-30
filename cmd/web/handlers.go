package main

import "net/http"

func notFound(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("not found"))
}

func home(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("home page..."))
}

func listTeachers(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("list teachers here.."))
}

func viewTeacher(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("view teacher details..."))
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
