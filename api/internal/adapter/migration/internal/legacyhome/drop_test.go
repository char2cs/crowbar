package legacyhome

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/operation"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func writeOperation(
	t *testing.T,
	path string,
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), location.StoreDirMode))
	db, err := storesqlite.OpenDB(path)
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&operation.Operation{}))
	require.NoError(t, db.Create(&operation.Operation{ID: "op1", Label: "Merge", State: operation.Failed}).Error)
	require.NoError(t, location.Close(db))
}

func writeOperationAt(
	t *testing.T,
	path string,
) {
	t.Helper()
	if path != "" {
		writeOperation(t, path)
	}
}

func TestLegacyDropSource_Operations(t *testing.T) {
	tests := []struct {
		name string
		path func(h homeFile) string
		want []string
	}{
		{"no store holds nothing", func(homeFile) string { return "" }, nil},
		{"the legacy view store", func(h homeFile) string { return h.view }, []string{"op1"}},
		{"the split operation store once the legacy one is gone", func(h homeFile) string { return h.operation }, []string{"op1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			writeOperationAt(t, tt.path(homeFile{view: location.ViewPath(h), operation: location.Target(h, location.OperationFile)}))

			operations, err := NewDrop().Operations(t.Context(), h)

			require.NoError(t, err)
			assert.Equal(t, tt.want, operationIDs(operations))
		})
	}
}

type homeFile struct {
	view      string
	operation string
}

func operationIDs(
	operations []operation.Operation,
) (
	ids []string,
) {
	for _, op := range operations {
		ids = append(ids, op.ID)
	}
	return ids
}

func TestLegacyDropSource_KeepsWhatItReadAfterTheStoreIsGone(t *testing.T) {
	h := testutil.FixtureHome(t)
	writeOperation(t, location.ViewPath(h))
	source := NewDrop()
	first, err := source.Operations(t.Context(), h)
	require.NoError(t, err)
	require.NoError(t, os.Remove(location.ViewPath(h)))

	second, err := source.Operations(t.Context(), h)

	require.NoError(t, err)
	assert.Equal(t, operationIDs(first), operationIDs(second))
}
