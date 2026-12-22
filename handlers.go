package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type shortenRequest struct {
	URL string `json:"url"`
}

type shortenResponse struct {
	Code string `json:"code"`
}

func handleShorten(shortener *Shortener, metrics *Metrics) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req shortenRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			metrics.shortenClientErrors.Add(1)
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		code, err := shortener.Shorten(r.Context(), req.URL)
		if err != nil {
			metrics.shortenServerErrors.Add(1)
			log.Printf("shorten: %v", err)
			http.Error(w, "could not shorten URL", http.StatusInternalServerError)
			return
		}

		metrics.shortenSuccesses.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(shortenResponse{Code: code})
	}
}
