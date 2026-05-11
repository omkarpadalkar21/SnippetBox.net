package main

import (
	"log"
	"net/http"
)

func home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Write([]byte("Hello from SnippetBox!"))
}

func snippetView(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Display a specific snippet..."))
}

func snippetCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		// Adds an 'Allow: POST' header to the response
		w.Header().Set("Allow", http.MethodPost)                         // .Set(headerName, headerValue)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed) // lightweight helper method, calls WriteHeader and Write method behind the scenes for us
		// w.WriteHeader(405)
		// w.Write([]byte("Method not allowed"))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"message": "Create a new snippet..."}`))
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", home)
	mux.HandleFunc("/snippet/view", snippetView)
	mux.HandleFunc("/snippet/create", snippetCreate)

	log.Print("Server running on port 4000")
	err := http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}
