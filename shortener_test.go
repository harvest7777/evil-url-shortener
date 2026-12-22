package main

import (
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func BenchmarkShorten(b *testing.B) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		b.Fatal("DATABASE_URL is not set")
	}

	db, err := pgxpool.New(b.Context(), databaseURL)
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()

	shortener := &Shortener{db: db}

	for b.Loop() {
		if _, err := shortener.Shorten(b.Context(), "https://example.com"); err != nil {
			b.Fatal(err)
		}
	}

	b.ReportMetric(float64(b.N)/b.Elapsed().Seconds(), "inserts/s")
}
