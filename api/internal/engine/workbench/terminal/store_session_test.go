package terminal_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func TestStoreSession_TableName(t *testing.T) {
	assert.Equal(t, "terminal_sessions", terminal.StoreSession{}.TableName())
}
