package extension_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

func TestMigrateDecorations(t *testing.T) {
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)

	require.NoError(t, extension.MigrateDecorations(db))
	require.NoError(t, extension.MigrateDecorations(db))

	require.True(t, db.Migrator().HasTable(&extension.RevisionRecord{}))
	require.True(t, db.Migrator().HasTable("extension_decorations"))
}
