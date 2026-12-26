package shell_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/shell"
)

func TestShell_LiveUntilItHasAStatus(t *testing.T) {
	assert.True(t, shell.Shell{}.Live())
	assert.True(t, shell.Shell{Stopping: true}.Live())
	assert.False(t, shell.Shell{Status: shell.Finished}.Live())
}
