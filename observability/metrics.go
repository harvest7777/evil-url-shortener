package observability

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

type Metrics struct {
	ShortenSuccesses    atomic.Int64
	ShortenClientErrors atomic.Int64
	ShortenServerErrors atomic.Int64

	RedirectSuccesses    atomic.Int64
	RedirectNotFound     atomic.Int64
	RedirectServerErrors atomic.Int64

	ShortenDuration  Histogram
	RedirectDuration Histogram
}

func HandleMetrics(metrics *Metrics) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		writeCounter(w, "shorten_successes_total", metrics.ShortenSuccesses.Load())
		writeCounter(w, "shorten_client_errors_total", metrics.ShortenClientErrors.Load())
		writeCounter(w, "shorten_server_errors_total", metrics.ShortenServerErrors.Load())
		writeCounter(w, "redirect_successes_total", metrics.RedirectSuccesses.Load())
		writeCounter(w, "redirect_not_found_total", metrics.RedirectNotFound.Load())
		writeCounter(w, "redirect_server_errors_total", metrics.RedirectServerErrors.Load())
		writeHistogram(w, "shorten_duration_seconds", &metrics.ShortenDuration)
		writeHistogram(w, "redirect_duration_seconds", &metrics.RedirectDuration)
	}
}

func writeCounter(w http.ResponseWriter, name string, value int64) {
	fmt.Fprintf(w, "# TYPE %s counter\n%s %d\n", name, name, value)
}
