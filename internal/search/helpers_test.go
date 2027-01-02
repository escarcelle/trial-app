package search_test

import (
	"context"
	"testing"

	"github.com/cplieger/go/health/v2"
	"go.escarcelle.dev/trouvere/internal/embedded"
	"go.escarcelle.dev/trouvere/internal/language"
	"go.escarcelle.dev/trouvere/internal/language/languagetest"
	"go.escarcelle.dev/trouvere/internal/media"
	"go.escarcelle.dev/trouvere/internal/mediasource"
	"go.escarcelle.dev/trouvere/internal/mediawrite"
	"go.escarcelle.dev/trouvere/internal/provider"
	"go.escarcelle.dev/trouvere/internal/providercalls"
	"go.escarcelle.dev/trouvere/internal/search"
	"go.escarcelle.dev/trouvere/internal/search/searchtest"
	"go.escarcelle.dev/trouvere/internal/statedb/statedbtest"
	"go.escarcelle.dev/trouvere/internal/status"
	"go.escarcelle.dev/trouvere/internal/status/statustest"
	"go.escarcelle.dev/trouvere/internal/timing"
)

// plainHasher fingerprints a credential as itself.
type plainHasher struct{}

func (plainHasher) Hash(_ context.Context, c string) (string, error) { return c, nil }
func (plainHasher) Verify(_ context.Context, fp, c string) (bool, error) {
	return fp == c, nil
}

// noEvidence holds no series reading.
type noEvidence struct{}

func (noEvidence) Evidence(context.Context, media.SourceID, mediasource.NativeRef) (mediasource.SeriesEvidence, bool, error) {
	return mediasource.SeriesEvidence{}, false, nil
}

// noRoots lists no media root.
type noRoots struct{}

func (noRoots) MediaRoots(context.Context) ([]string, bool) { return nil, true }

func (noRoots) RootOrigins(string) []string { return nil }

// newDeps is every collaborator New requires, over a fresh store.
func newDeps(t *testing.T) search.Deps {
	t.Helper()
	db := statedbtest.Open(t)
	st, err := status.New(t.Context(), statustest.NewMemPersister())
	if err != nil {
		t.Fatal(err)
	}
	return search.Deps{
		Store:    db,
		Funnel:   providercalls.NewFunnel(db, plainHasher{}, st, nil),
		Writer:   mediawrite.New(mediawrite.Deps{Store: db, Roots: noRoots{}, Alerts: st, Policy: db.Policy}),
		Prober:   embedded.New(db),
		Aligner:  searchtest.NewAligner(),
		Evidence: noEvidence{},
		Status:   st,
	}
}

// policy targets en and pt-BR.
func policy(t *testing.T) language.Policy {
	t.Helper()
	return languagetest.Policy(t, "en", "pt-BR")
}

// defaults is the search section at its defaults.
func defaults(t *testing.T) search.Config {
	t.Helper()
	return search.NewSection().Default()
}

// idle is an adapter that is never asked.
type idle struct{}

func (idle) Search(context.Context, provider.Query) ([]provider.Candidate, error) { return nil, nil }

func (idle) Fetch(context.Context, provider.Ref) ([]byte, error) {
	return nil, nil
}

// testEntry is a provider with no settings and an idle adapter.
func testEntry(id provider.ProviderID) provider.Entry {
	return provider.Entry{
		ID:      id,
		Summary: "A provider the test builds.",
		Hosts:   []string{"api.example.test"},
		New:     func(provider.Client, provider.Account) provider.Adapter { return idle{} },
	}
}

func enabled(id provider.ProviderID) provider.Config {
	return provider.Config{ID: id, Enabled: true}
}

// newEngine is New's error over the defaults and policy.
func newEngine(t *testing.T, deps search.Deps, entries []provider.Entry, cfgs []provider.Config) error {
	t.Helper()
	_, err := search.New(deps, entries, cfgs, policy(t), defaults(t), timing.Config{})
	return err
}

// providerData is the site_data condition of id in st, and whether it
// is raised.
func providerData(st *status.Store, id string) (health.Condition, bool) {
	snap, _ := st.Snapshot()
	for _, c := range snap.Conditions {
		if c.Code == string(status.CodeProviderData) && c.ID == id {
			return c, true
		}
	}
	return health.Condition{}, false
}
