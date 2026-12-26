package setting_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/setting"
)

func TestNewOpensReaderAndWriter(t *testing.T) {
	t.Parallel()

	settings, extension, _ := newRepos(t)

	assert.NotNil(t, settings)
	assert.NotNil(t, extension)
}

func TestNewFailsOnClosedDatabase(t *testing.T) {
	t.Parallel()

	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())

	settings, extension, err := setting.New(context.Background(), db)

	require.Error(t, err)
	assert.Nil(t, settings)
	assert.Nil(t, extension)
}
