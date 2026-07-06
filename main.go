package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func index(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Index Action")
}

func photos(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Photos Action")
}

func deleteHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Delete Action")
}

func postHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Post Action")
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", index)
	mux.HandleFunc("GET /photos", photos)
	mux.HandleFunc("DELETE /delete", deleteHandler)
	mux.HandleFunc("POST /post", postHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Listening on port %s...", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}
