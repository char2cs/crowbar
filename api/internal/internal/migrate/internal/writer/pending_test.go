package writer

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/importer"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func carriedFailure(
	id string,
) operation.Operation {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	return operation.Operation{
		ID:        id,
		Kind:      operation.ThreadCreate,
		Label:     "Importing",
		Space:     "imported-space",
		State:     operation.Failed,
		Items:     []operation.Item{{ID: "a", Label: "A", State: operation.Failed}},
		Error:     &problem.Problem{Code: problem.Internal, Message: "boom"},
		Attempt:   1,
		CreatedAt: at,
		UpdatedAt: at,
	}
}

func TestPending_PutOperation(t *testing.T) {
	built := openLayers(t)
	operations, err := importer.New(t.Context(), built.Adapters.Store(adapter.Operation))
	require.NoError(t, err)
	session, err := Pending{Folders: foldersOf(built), Operations: operations}.Open(t.Context(), built.Adapters.Home())
	require.NoError(t, err)

	require.NoError(t, session.PutOperation(t.Context(), carriedFailure("0b6c1a52-8d1f-4c3e-9a77-1f2d3c4b5a61")))

	got, err := built.Repos.OperationReader.Get(t.Context(), "0b6c1a52-8d1f-4c3e-9a77-1f2d3c4b5a61")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, operation.Failed, got.State)
	assert.NoError(t, session.Close())
}
