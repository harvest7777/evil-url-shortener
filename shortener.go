package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Shortener struct {
	db *pgxpool.Pool
}

func (s *Shortener) Shorten(ctx context.Context, originalURL string) (string, error) {
	code := newCode()
	_, err := s.db.Exec(ctx, "INSERT INTO links (hash, original_url) VALUES ($1, $2)", code, originalURL)
	return code, err
}
