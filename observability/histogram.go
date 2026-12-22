package observability

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"time"
)

var bucketLimitsSeconds = [...]float64{
	0.0005, 0.001, 0.0025, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10,
}

type Histogram struct {
	bucketCounts     [len(bucketLimitsSeconds)]atomic.Int64
	overLimitCount   atomic.Int64
	totalNanoseconds atomic.Int64
}

func (h *Histogram) Observe(duration time.Duration) {
	h.totalNanoseconds.Add(duration.Nanoseconds())
	for i, limit := range bucketLimitsSeconds {
		if duration.Seconds() <= limit {
			h.bucketCounts[i].Add(1)
			return
		}
	}
	h.overLimitCount.Add(1)
}

func Timed(histogram *Histogram, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next(w, r)
		histogram.Observe(time.Since(start))
	}
}

func writeHistogram(w http.ResponseWriter, name string, histogram *Histogram) {
	fmt.Fprintf(w, "# TYPE %s histogram\n", name)

	var cumulative int64
	for i, limit := range bucketLimitsSeconds {
		cumulative += histogram.bucketCounts[i].Load()
		fmt.Fprintf(w, "%s_bucket{le=\"%g\"} %d\n", name, limit, cumulative)
	}
	cumulative += histogram.overLimitCount.Load()
	fmt.Fprintf(w, "%s_bucket{le=\"+Inf\"} %d\n", name, cumulative)

	totalSeconds := time.Duration(histogram.totalNanoseconds.Load()).Seconds()
	fmt.Fprintf(w, "%s_sum %g\n", name, totalSeconds)
	fmt.Fprintf(w, "%s_count %d\n", name, cumulative)
}
