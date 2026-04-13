package kayvee

import (
	"fmt"
	"net/http"
)

func MethodType(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		name := r.URL.Query().Get("name")

		if name == "" {
			name = "Ajayi"
		}
		fmt.Fprintf(w, "Hello %s! You are reading data", name)
		return
	}
	if r.Method == http.MethodPost {
		fmt.Fprintf(w, "You are submitting data")
		return
	}
	http.Error(w, "Method Not Allowed", http.StatusNotAcceptable)

	apiKey := r.Header.Get("X-API-Key")

	if apiKey == "" {
		http.Error(w, "Unauthorized Status", http.StatusUnauthorized)
	}
	w.Write([]byte("Access Granted"))
}

func Kay() {
	http.HandleFunc("/", MethodType)

	fmt.Println("Server Running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
