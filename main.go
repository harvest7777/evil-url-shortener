package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/harvest7777/evil-url-shortener/observability"
	"github.com/harvest7777/evil-url-shortener/shortener"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	port := requireEnv("PORT")
	databaseURL := requireEnv("DATABASE_URL")

	db, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		log.Fatal(err)
	}

	links := shortener.New(db)
	metrics := &observability.Metrics{}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "hello world")
	})
	mux.HandleFunc("POST /shorten", observability.Timed(&metrics.ShortenDuration, shortener.HandleShorten(links, metrics)))
	mux.HandleFunc("GET /{code}", observability.Timed(&metrics.RedirectDuration, shortener.HandleRedirect(links, metrics)))
	mux.HandleFunc("GET /metrics", observability.HandleMetrics(metrics))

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
