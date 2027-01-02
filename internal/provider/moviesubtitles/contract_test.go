package moviesubtitles_test

import (
	"testing"

	"go.escarcelle.dev/trouvere/internal/provider/moviesubtitles"
	"go.escarcelle.dev/trouvere/internal/provider/providertest"
)

func TestContract(t *testing.T) {
	providertest.Contract(t, providertest.Harness{
		Entry:    moviesubtitles.NewEntry(),
		Query:    inception("en"),
		Recorded: recorded(),
	})
}
