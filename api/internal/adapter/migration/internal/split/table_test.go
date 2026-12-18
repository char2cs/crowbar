package split_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/splitfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/place"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/split"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func projectsCopy() (
	c split.Copy,
) {
	return split.Copy{Source: "state/view.db", Table: "projects", Target: place.SpaceFile}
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
	splitfix.WithDB(t, filepath.Join(h.Store(), place.SpaceFile), func(db *gormdb.DB) {
		require.NoError(t, db.AutoMigrate(&workspace.Project{}))
		require.NoError(t, db.Create(&workspace.Project{ID: "p1", Name: name}).Error)
	})
	return h
}

func TestCopyTable_KeepsAnIdenticalRowOnce(t *testing.T) {
	h := legacyWithTargetProject(t, "one")

	rows, err := split.CopyTable(context.Background(), h, projectsCopy())

	require.NoError(t, err)
	assert.EqualValues(t, 2, rows)
}

func TestCopyTable_RefusesAConflictingRow(t *testing.T) {
	h := legacyWithTargetProject(t, "other")

	_, err := split.CopyTable(context.Background(), h, projectsCopy())

	require.ErrorIs(t, err, split.ErrRowsMissing)
}
