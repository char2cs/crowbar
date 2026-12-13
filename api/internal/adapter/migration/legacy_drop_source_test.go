package migration

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func writeOperation(
	t *testing.T,
	path string,
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), storeDirMode))
	db, err := storesqlite.OpenDB(path)
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&domain.Operation{}))
	require.NoError(t, db.Create(&domain.Operation{ID: "op1", Label: "Merge", State: domain.OpFailed}).Error)
	require.NoError(t, closeDB(db))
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
			writeOperationAt(t, tt.path(homeFile{view: viewDBPath(h), operation: targetPath(h, operationFile)}))

			operations, err := NewLegacyDropSource().Operations(t.Context(), h)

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
	operations []domain.Operation,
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
	writeOperation(t, viewDBPath(h))
	source := NewLegacyDropSource()
	first, err := source.Operations(t.Context(), h)
	require.NoError(t, err)
	require.NoError(t, os.Remove(viewDBPath(h)))

	second, err := source.Operations(t.Context(), h)

	require.NoError(t, err)
	assert.Equal(t, operationIDs(first), operationIDs(second))
}
