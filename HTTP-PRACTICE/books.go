package kayvee

import (
	"fmt"
	"net/http"
	"github.com/gorilla/mux"
)

func getBooks(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)

	title := vars["title"]
	page := vars["pageNumber"]

	fmt.Fprintf(w, "Book: %s, Page: %s\n", title, page)

}

func BooksNUm() {

	r := mux.NewRouter()

	r.HandleFunc("/books/{title}", getBooks).Methods("Get")

	r.HandleFunc("/books/{title}/page/{pageNumber:[0-9]+}", getBooks).Methods("Get")

	fmt.Println("server running on http://localhost:8080")
	http.ListenAndServe(":8080", r)
}