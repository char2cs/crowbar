package scopetest

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed/keyedtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
)

func Epoch() time.Time {
	return time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
}

type FixedClock struct{ At time.Time }

func (c FixedClock) Now() time.Time { return c.At }

func MustOrigin(
	t *testing.T,
	kind string,
	name string,
) domain.Origin {
	t.Helper()
	origin, err := domain.NewOrigin(kind, name)
	require.NoError(t, err)
	return origin
}

func NewContract() *contract.Contract {
	return contract.New(FixedClock{At: Epoch()}, keyedtest.NewMemoryLedger())
}

func SampleCall() scope.Call {
	return scope.Call{
		Scope: scope.Scope{
			HostID:      "host",
			SpaceID:     "space-1",
			SpaceRoot:   "/work",
			FolderID:    "folder-1",
			FolderKey:   "repo:/a",
			ThreadID:    "thread-1",
			OwnedFolder: "repo:/",
			Cwd:         "/work/a",
			TraceID:     "trace-1",
		},
		IdempotencyKey: "key-1",
	}
}
