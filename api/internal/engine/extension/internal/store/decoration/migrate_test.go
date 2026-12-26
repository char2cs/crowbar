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

func TestMigrateCountsTheEntriesAlreadyStored(t *testing.T) {
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&persisted.EntryRecord{}))
	record := persisted.EntryRecord{Owner: "git", Space: "s", TargetKind: "file", TargetID: "1", Surface: "row.badges"}
	require.NoError(t, db.Create(&record).Error)

	require.NoError(t, decoration.Migrate(db))
	require.NoError(t, decoration.Migrate(db))

	var counts []persisted.CountRecord
	require.NoError(t, db.Find(&counts).Error)
	require.Equal(t, []persisted.CountRecord{{Owner: "git", File: true, Value: 1}}, counts)
}
