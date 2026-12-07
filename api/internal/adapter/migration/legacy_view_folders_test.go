package migration_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

func openView(
	t *testing.T,
) (
	db *gormdb.DB,
) {
	t.Helper()
	db, err := storesqlite.OpenDB(filepath.Join(t.TempDir(), "view.db"))
	require.NoError(t, err)
	t.Cleanup(func() {
		sqlDB, err := db.DB()
		require.NoError(t, err)
		require.NoError(t, sqlDB.Close())
	})
	return db
}

func TestLegacyViewFolders_ReadsEveryFolderRow(t *testing.T) {
	tests := []struct {
		name string
		ddl  string
		want []tree.Folder
	}{
		{
			"with the home column",
			"CREATE TABLE folders (id TEXT, name TEXT, repo_id TEXT, home_id TEXT);" +
				"INSERT INTO folders VALUES ('b','Beta','r1',''),('a','Alpha','','h1')",
			[]tree.Folder{{ID: "a", Name: "Alpha", HomeID: "h1"}, {ID: "b", Name: "Beta", RepoID: "r1"}},
		},
		{
			"before the home column",
			"CREATE TABLE folders (id TEXT, name TEXT, repo_id TEXT);INSERT INTO folders VALUES ('a','Alpha','r1')",
			[]tree.Folder{{ID: "a", Name: "Alpha", RepoID: "r1"}},
		},
		{"without the table", "CREATE TABLE other (id TEXT)", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := openView(t)
			require.NoError(t, db.Exec(tt.ddl).Error)

			got, err := migration.NewLegacyViewFolders(db).Folders(context.Background())

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestLegacyViewFolders_AnUnreadableStoreFails(t *testing.T) {
	db := openView(t)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())

	_, err = migration.NewLegacyViewFolders(db).Folders(context.Background())

	assert.Error(t, err)
}
