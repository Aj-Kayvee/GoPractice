package main

import (
	"html/template"
	"net/http"
)
type Contact struct {
	Name string
	Email string
}
var contacts []Contact

var templates = template.Must(template.ParseGlob("templates/*.html"))

func main() {
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/add", addHandler)

	http.ListenAndServe(":8080", nil)
}

FUNC indexHandler(w http.ResponseWriter, r *http.Request) {
	templates.ExecuteTemplate(w, "index.html", contacts)
}
