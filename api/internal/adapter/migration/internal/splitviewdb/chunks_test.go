package splitviewdb_test

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/splitviewdb"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestCopyTable_CountsTheRowsOfALargeTableAsItCopiesThem(t *testing.T) {
	for name, options := range map[string]string{"by primary key": " WITHOUT ROWID", "by rowid": ""} {
		t.Run(name, func(t *testing.T) { requireCountedCopy(t, options) })
	}
}

func requireCountedCopy(
	t *testing.T,
	options string,
) {
	t.Helper()
	h := testutil.FixtureHome(t)
	require.NoError(t, os.MkdirAll(h.Store(), 0o700))
	c := splitviewdb.Copy{Source: "state/view.db", Table: "entries", Target: location.SpaceFile}
	WithDB(t, location.Source(h, c.Source), func(db *gormdb.DB) {
		require.NoError(t, db.Exec("CREATE TABLE entries (chat TEXT, seq INTEGER, PRIMARY KEY (chat, seq))"+options).Error)
		require.NoError(t, db.Exec(`WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM n WHERE i < 45000)
			INSERT INTO entries SELECT 'c' || (i % 7), i FROM n`).Error)
	})
	told := []string{}

	rows, err := splitviewdb.CopyTable(context.Background(), h, c, func(detail string) { told = append(told, detail) })

	require.NoError(t, err)
	assert.EqualValues(t, 45000, rows)
	assert.Equal(t, []string{
		"copied 20000 of 45000 rows", "copied 40000 of 45000 rows", "copied 45000 of 45000 rows",
		"checking 45000 rows", "saving 45000 rows",
	}, told)
}
