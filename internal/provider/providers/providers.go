// Package providers is the table of every provider trouvere can search. It is
// its own package because each adapter imports internal/provider, which so
// cannot import them back.
package providers

import (
	"context"

	"go.escarcelle.dev/trouvere/internal/provider"
	"go.escarcelle.dev/trouvere/internal/provider/animemap"
	"go.escarcelle.dev/trouvere/internal/provider/animetosho"
	"go.escarcelle.dev/trouvere/internal/provider/assrt"
	"go.escarcelle.dev/trouvere/internal/provider/betaseries"
	"go.escarcelle.dev/trouvere/internal/provider/gestdown"
	"go.escarcelle.dev/trouvere/internal/provider/hdbits"
	"go.escarcelle.dev/trouvere/internal/provider/jimaku"
	"go.escarcelle.dev/trouvere/internal/provider/moviesubtitles"
	"go.escarcelle.dev/trouvere/internal/provider/opensubtitles"
	"go.escarcelle.dev/trouvere/internal/provider/subdl"
	"go.escarcelle.dev/trouvere/internal/provider/subsource"
	"go.escarcelle.dev/trouvere/internal/provider/subsro"
	"go.escarcelle.dev/trouvere/internal/provider/subx"
	"go.escarcelle.dev/trouvere/internal/provider/tsukihime"
	"go.escarcelle.dev/trouvere/internal/provider/tvsubtitles"
	"go.escarcelle.dev/trouvere/internal/provider/yifysubtitles"
)

// Table is the provider table: every provider's row, in id order, the anime
// adapters sharing one anime map. A process builds one, so an engine swap
// keeps the map and its refresh clock, and closes it at its end.
type Table struct {
	m       *animemap.Map
	Entries []provider.Entry
}

// New builds a Table.
func New() *Table {
	m := animemap.New()
	return &Table{m: m, Entries: []provider.Entry{
		animetosho.NewEntry(m),
		assrt.NewEntry(),
		betaseries.NewEntry(),
		gestdown.NewEntry(),
		hdbits.NewEntry(),
		jimaku.NewEntry(),
		moviesubtitles.NewEntry(),
		opensubtitles.NewEntry(),
		subdl.NewEntry(),
		subsource.NewEntry(),
		subsro.NewEntry(),
		subx.NewEntry(),
		tsukihime.NewEntry(m),
		tvsubtitles.NewEntry(),
		yifysubtitles.NewEntry(),
	}}
}

// Close ends the anime map's refresh in flight and waits for it, or for
// ctx's end, whose error it returns. The engines built over t's entries are
// ended first.
func (t *Table) Close(ctx context.Context) error { return t.m.Close(ctx) }
