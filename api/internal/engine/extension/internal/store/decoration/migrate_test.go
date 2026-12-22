package decoration_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persisted"
)

func TestMigrateCreatesTablesAndIsRepeatable(t *testing.T) {
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)

	require.NoError(t, decoration.Migrate(db))
	require.NoError(t, decoration.Migrate(db))

	require.True(t, db.Migrator().HasTable(&persisted.EntryRecord{}))
	require.True(t, db.Migrator().HasTable(&persisted.RevisionRecord{}))
}
