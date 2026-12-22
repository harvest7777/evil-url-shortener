package main

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

type Metrics struct {
	shortenSuccesses atomic.Int64
	shortenFailures  atomic.Int64
}

func handleMetrics(metrics *Metrics) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		writeCounter(w, "shorten_successes_total", metrics.shortenSuccesses.Load())
		writeCounter(w, "shorten_failures_total", metrics.shortenFailures.Load())
	}
}

func writeCounter(w http.ResponseWriter, name string, value int64) {
	fmt.Fprintf(w, "# TYPE %s counter\n%s %d\n", name, name, value)
}
