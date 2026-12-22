package main

import (
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestMetricsCountsConcurrentFailures(t *testing.T) {
	metrics := &Metrics{}
	shorten := handleShorten(&Shortener{}, metrics)

	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(func() {
			badRequest := httptest.NewRequest("POST", "/shorten", strings.NewReader("not json"))
			shorten(httptest.NewRecorder(), badRequest)
		})
	}
	wg.Wait()

	response := httptest.NewRecorder()
	handleMetrics(metrics)(response, httptest.NewRequest("GET", "/metrics", nil))

	for _, want := range []string{"shorten_successes_total 0\n", "shorten_failures_total 1000\n"} {
		if !strings.Contains(response.Body.String(), want) {
			t.Errorf("missing %q in:\n%s", want, response.Body)
		}
	}
}
