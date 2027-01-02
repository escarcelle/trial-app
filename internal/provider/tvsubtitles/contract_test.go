package tvsubtitles_test

import (
	"testing"

	"go.escarcelle.dev/trouvere/internal/provider/providertest"
	"go.escarcelle.dev/trouvere/internal/provider/tvsubtitles"
)

func TestContract(t *testing.T) {
	providertest.Contract(t, providertest.Harness{
		Entry:    tvsubtitles.NewEntry(),
		Query:    breakingBad("en"),
		Recorded: recorded(),
	})
}
