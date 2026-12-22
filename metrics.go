package main

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

type Metrics struct {
	shortenSuccesses    atomic.Int64
	shortenClientErrors atomic.Int64
	shortenServerErrors atomic.Int64

	redirectSuccesses    atomic.Int64
	redirectNotFound     atomic.Int64
	redirectServerErrors atomic.Int64

	shortenDuration  Histogram
	redirectDuration Histogram
}

func handleMetrics(metrics *Metrics) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		writeCounter(w, "shorten_successes_total", metrics.shortenSuccesses.Load())
		writeCounter(w, "shorten_client_errors_total", metrics.shortenClientErrors.Load())
		writeCounter(w, "shorten_server_errors_total", metrics.shortenServerErrors.Load())
		writeCounter(w, "redirect_successes_total", metrics.redirectSuccesses.Load())
		writeCounter(w, "redirect_not_found_total", metrics.redirectNotFound.Load())
		writeCounter(w, "redirect_server_errors_total", metrics.redirectServerErrors.Load())
		writeHistogram(w, "shorten_duration_seconds", &metrics.shortenDuration)
		writeHistogram(w, "redirect_duration_seconds", &metrics.redirectDuration)
	}
}

func writeCounter(w http.ResponseWriter, name string, value int64) {
	fmt.Fprintf(w, "# TYPE %s counter\n%s %d\n", name, name, value)
}
