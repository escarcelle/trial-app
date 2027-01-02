package obs_test

import (
	"strings"
	"testing"

	"go.escarcelle.dev/trouvere/internal/obs"
)

// TestFailures: what was logged before a page of metrics, and on the one before it, is on
// the next one too.
func TestFailures(t *testing.T) {
	f := &obs.Failures{}
	f.Count("store.file.open_failed")
	first, second := obs.New(), obs.New()
	if err := first.Register(f.Metric()); err != nil {
		t.Fatal(err)
	}
	f.Count("store.file.open_failed")
	if err := second.Register(f.Metric()); err != nil {
		t.Fatal(err)
	}
	f.Count("search.run.failed")
	page := scrape(t, second)
	for _, want := range []string{`trouvere_errors_logged_total{event="store.file.open_failed"} 2`, `trouvere_errors_logged_total{event="search.run.failed"} 1`, `trouvere_errors_logged_total{event="other"} 0`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
}
