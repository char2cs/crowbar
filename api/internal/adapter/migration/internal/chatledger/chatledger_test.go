package chatledger_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func TestOpenLegacy_AbsentDatabaseIsNotAnError(t *testing.T) {
	db, found, err := chatledger.OpenLegacy(filepath.Join(t.TempDir(), "absent.db"))

	require.NoError(t, err)
	assert.False(t, found)
	assert.Nil(t, db)
}

func TestSettled_NothingRecordedIsNotSettled(t *testing.T) {
	assert.False(t, chatledger.Settled(migratetally.Marks{}, nil))
}

func TestImpl_IsComplete(t *testing.T) {
	impl := chatledger.Impl()

	assert.NotNil(t, impl.Apply)
}
