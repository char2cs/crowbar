package migrate_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/migrate/setting"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestBegin_HoldsTheHomeUntilTheSessionCloses(t *testing.T) {
	h := testutil.FixtureHome(t)
	cat, err := migrate.NewCatalog()
	require.NoError(t, err)

	first, err := migrate.Begin(context.Background(), h, cat, setting.Options{})
	require.NoError(t, err)
	assert.Nil(t, first.Halt())

	_, err = migrate.Begin(context.Background(), h, cat, setting.Options{})
	require.ErrorIs(t, err, migrate.ErrHomeLocked)

	require.NoError(t, first.Close())
	second, err := migrate.Begin(context.Background(), h, cat, setting.Options{})
	require.NoError(t, err)
	require.NoError(t, second.Close())
}
