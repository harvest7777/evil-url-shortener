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
}

func handleMetrics(metrics *Metrics) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		writeCounter(w, "shorten_successes_total", metrics.shortenSuccesses.Load())
		writeCounter(w, "shorten_client_errors_total", metrics.shortenClientErrors.Load())
		writeCounter(w, "shorten_server_errors_total", metrics.shortenServerErrors.Load())
	}
}

func writeCounter(w http.ResponseWriter, name string, value int64) {
	fmt.Fprintf(w, "# TYPE %s counter\n%s %d\n", name, name, value)
}
