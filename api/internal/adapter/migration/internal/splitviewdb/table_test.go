package splitviewdb_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture/splitfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/splitviewdb"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func projectsCopy() (
	c splitviewdb.Copy,
) {
	return splitviewdb.Copy{Source: "state/view.db", Table: "projects", Target: location.SpaceFile}
}

func legacyWithTargetProject(
	t *testing.T,
	name string,
) (
	h home.Home,
) {
	t.Helper()
	h = testutil.FixtureHome(t)
	seedLegacy(t, h)
	splitfix.WithDB(t, filepath.Join(h.Store(), location.SpaceFile), func(db *gormdb.DB) {
		require.NoError(t, db.AutoMigrate(&legacy.Project{}))
		require.NoError(t, db.Create(&legacy.Project{ID: "p1", Name: name}).Error)
	})
	return h
}

func TestCopyTable_KeepsAnIdenticalRowOnce(t *testing.T) {
	h := legacyWithTargetProject(t, "one")

	rows, err := splitviewdb.CopyTable(context.Background(), h, projectsCopy())

	require.NoError(t, err)
	assert.EqualValues(t, 2, rows)
}

func TestCopyTable_RefusesAConflictingRow(t *testing.T) {
	h := legacyWithTargetProject(t, "other")

	_, err := splitviewdb.CopyTable(context.Background(), h, projectsCopy())

	require.ErrorIs(t, err, splitviewdb.ErrRowsMissing)
}
