package observability

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHistogramBucketsAreCumulative(t *testing.T) {
	histogram := &Histogram{}
	histogram.Observe(200 * time.Microsecond)
	histogram.Observe(1 * time.Millisecond)
	histogram.Observe(7 * time.Millisecond)
	histogram.Observe(20 * time.Second)

	response := httptest.NewRecorder()
	writeHistogram(response, "test_duration_seconds", histogram)

	for _, want := range []string{
		"test_duration_seconds_bucket{le=\"0.0005\"} 1\n",
		"test_duration_seconds_bucket{le=\"0.001\"} 2\n",
		"test_duration_seconds_bucket{le=\"0.005\"} 2\n",
		"test_duration_seconds_bucket{le=\"0.01\"} 3\n",
		"test_duration_seconds_bucket{le=\"10\"} 3\n",
		"test_duration_seconds_bucket{le=\"+Inf\"} 4\n",
		"test_duration_seconds_sum 20.0082\n",
		"test_duration_seconds_count 4\n",
	} {
		if !strings.Contains(response.Body.String(), want) {
			t.Errorf("missing %q in:\n%s", want, response.Body)
		}
	}
}
