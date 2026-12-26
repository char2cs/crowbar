package chatledger_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func TestSettled_NothingRecordedIsNotSettled(t *testing.T) {
	assert.False(t, chatledger.Settled(migratetally.Marks{}, nil))
}

func TestImpl_IsComplete(t *testing.T) {
	impl := chatledger.Impl()

	assert.NotNil(t, impl.Apply)
}
