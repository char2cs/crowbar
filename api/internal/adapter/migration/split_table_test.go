package migration

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func projectsCopy() (
	c splitCopy,
) {
	return splitCopy{source: "state/view.db", table: "projects", target: spaceFile}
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
	withDB(t, filepath.Join(h.Store(), spaceFile), func(db *gormdb.DB) {
		require.NoError(t, db.AutoMigrate(&domain.Project{}))
		require.NoError(t, db.Create(&domain.Project{ID: "p1", Name: name}).Error)
	})
	return h
}

func TestCopyTable_KeepsAnIdenticalRowOnce(t *testing.T) {
	h := legacyWithTargetProject(t, "one")

	rows, err := copyTable(context.Background(), h, projectsCopy())

	require.NoError(t, err)
	assert.EqualValues(t, 2, rows)
}

func TestCopyTable_RefusesAConflictingRow(t *testing.T) {
	h := legacyWithTargetProject(t, "other")

	_, err := copyTable(context.Background(), h, projectsCopy())

	require.ErrorIs(t, err, ErrRowsMissing)
}
