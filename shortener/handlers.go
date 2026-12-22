package shortener

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/harvest7777/evil-url-shortener/observability"
	"github.com/jackc/pgx/v5"
)

type shortenRequest struct {
	URL string `json:"url"`
}

type shortenResponse struct {
	Code string `json:"code"`
}

func HandleShorten(shortener *Shortener, metrics *observability.Metrics) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req shortenRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			metrics.ShortenClientErrors.Add(1)
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		code, err := shortener.Shorten(r.Context(), req.URL)
		if err != nil {
			metrics.ShortenServerErrors.Add(1)
			log.Printf("shorten: %v", err)
			http.Error(w, "could not shorten URL", http.StatusInternalServerError)
			return
		}

		metrics.ShortenSuccesses.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(shortenResponse{Code: code})
	}
}

func HandleRedirect(shortener *Shortener, metrics *observability.Metrics) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		originalURL, err := shortener.OriginalURL(r.Context(), r.PathValue("code"))
		if errors.Is(err, pgx.ErrNoRows) {
			metrics.RedirectNotFound.Add(1)
			http.Error(w, "no such link", http.StatusNotFound)
			return
		}
		if err != nil {
			metrics.RedirectServerErrors.Add(1)
			log.Printf("redirect: %v", err)
			http.Error(w, "could not look up link", http.StatusInternalServerError)
			return
		}

		metrics.RedirectSuccesses.Add(1)
		http.Redirect(w, r, originalURL, http.StatusFound)
	}
}
