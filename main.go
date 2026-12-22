package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	port := requireEnv("PORT")
	databaseURL := requireEnv("DATABASE_URL")

	db, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		log.Fatal(err)
	}

	shortener := &Shortener{db: db}
	metrics := &Metrics{}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "hello world")
	})
	mux.HandleFunc("POST /shorten", timed(&metrics.shortenDuration, handleShorten(shortener, metrics)))
	mux.HandleFunc("GET /{code}", timed(&metrics.redirectDuration, handleRedirect(shortener, metrics)))
	mux.HandleFunc("GET /metrics", handleMetrics(metrics))

	addr := ":" + port
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func requireEnv(name string) string {
	value := os.Getenv(name)
	if value == "" {
		log.Fatalf("%s is not set", name)
	}
	return value
}
