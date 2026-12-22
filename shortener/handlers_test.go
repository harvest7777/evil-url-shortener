package shortener

import (
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/harvest7777/evil-url-shortener/observability"
)

func TestMetricsCountsConcurrentClientErrors(t *testing.T) {
	metrics := &observability.Metrics{}
	shorten := HandleShorten(&Shortener{}, metrics)

	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(func() {
			badRequest := httptest.NewRequest("POST", "/shorten", strings.NewReader("not json"))
			shorten(httptest.NewRecorder(), badRequest)
		})
	}
	wg.Wait()

	response := httptest.NewRecorder()
	observability.HandleMetrics(metrics)(response, httptest.NewRequest("GET", "/metrics", nil))

	for _, want := range []string{"shorten_successes_total 0\n", "shorten_client_errors_total 1000\n", "shorten_server_errors_total 0\n"} {
		if !strings.Contains(response.Body.String(), want) {
			t.Errorf("missing %q in:\n%s", want, response.Body)
		}
	}
}
