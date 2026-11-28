package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"rumintrack-pages/internal/web" // use o module name do seu go.mod
)

func main() {
	h, err := web.New()
	if err != nil {
		log.Fatal(err)
	}
	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8080"
	}
	srv := &http.Server{
		Addr:              ":" + porta,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Println("RuminTrack em http://localhost:" + porta)
	log.Fatal(srv.ListenAndServe())
}
