package opener_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	repo "github.com/char2cs/crowbar/api/internal/app/repository/space"
	opener "github.com/char2cs/crowbar/api/internal/app/repository/space/opener"
)

func TestOpener_OpenListsSpaceIDs(t *testing.T) {
	tests := []struct {
		name    string
		created []string
	}{
		{"no spaces", nil},
		{"several spaces", []string{"a", "b", "c"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			found := openerWith(t, tc.created)

			ids, err := found.Open(ctx)

			require.NoError(t, err)
			assert.ElementsMatch(t, tc.created, ids)
		})
	}
}

func openerWith(
	t *testing.T,
	ids []string,
) opener.Opener {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.OpenDB(filepath.Join(t.TempDir(), "space.db"))
	require.NoError(t, err)
	_, creator, _, _, _, err := repo.New(db)
	require.NoError(t, err)
	found, err := opener.New(db)
	require.NoError(t, err)
	for _, id := range ids {
		_, err := creator.Create(ctx, id, id, "/"+id)
		require.NoError(t, err)
	}
	return found
}
