package main

import (
	"log"
	"net/http"

	"shortener/internal/app"
	"shortener/internal/storage"
)

func main() {
	store := storage.New()
	application := app.New(store, "http://localhost:8080")

	mux := http.NewServeMux()
	mux.HandleFunc("/api/shorten", application.HandleShorten)
	mux.HandleFunc("/api/user/urls", application.HandleUserURLs)
	mux.HandleFunc("/", application.HandleRedirect)

	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
