package shortener

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Shortener struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Shortener {
	return &Shortener{db: db}
}

func (s *Shortener) Shorten(ctx context.Context, originalURL string) (string, error) {
	code := newCode()
	_, err := s.db.Exec(ctx, "INSERT INTO links (hash, original_url) VALUES ($1, $2)", code, originalURL)
	return code, err
}

func (s *Shortener) OriginalURL(ctx context.Context, code string) (string, error) {
	var originalURL string
	err := s.db.QueryRow(ctx, "SELECT original_url FROM links WHERE hash = $1", code).Scan(&originalURL)
	return originalURL, err
}
