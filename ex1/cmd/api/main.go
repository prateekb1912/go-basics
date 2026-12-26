package main

import (
	"log"
	"net/http"
	"time"

	"github.com/prateekb1912/go-basics/ex1/internal/notes"
)

func main() {
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           notes.NewHandler(notes.NewStore()),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("listening on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
