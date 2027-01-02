package statustest

import (
	"testing"

	"go.escarcelle.dev/trouvere/internal/status"
)

func TestMemPersisterContract(t *testing.T) {
	PersisterContract(t, func(*testing.T) status.Persister { return NewMemPersister() }, status.JobLimits{PerOwner: 20, Total: 110})
}
