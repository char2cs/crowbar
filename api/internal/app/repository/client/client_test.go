package client_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/client"
)

func TestNewOpensReaderAndWriter(t *testing.T) {
	t.Parallel()

	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)

	reader, writer, err := client.New(db)
	require.NoError(t, err)
	assert.NotNil(t, reader)
	assert.NotNil(t, writer)
}

func TestNewFailsOnClosedDatabase(t *testing.T) {
	t.Parallel()

	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())

	reader, writer, err := client.New(db)
	require.Error(t, err)
	assert.Nil(t, reader)
	assert.Nil(t, writer)
}
