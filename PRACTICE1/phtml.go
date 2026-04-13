package kayvee

import (
	"fmt"
	"net/http"
)

func KeeepHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method == http.MethodPost {
		fmt.Fprintf(w, "You sent a POST Request")
		return
	}

	fmt.Fprintf(w, "Hello Kayvee!")
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/", KeeepHandler)
	mux.HandleFunc("/about", AboutHandler)

	fmt.Println("server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)

}

func AboutHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "This is my first Go web server project demonstrating routing and HTTP handling")
}
