package relocate

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
)

func TestMovePrepares_PrepareOfIsTheMovesPrepareCommand(t *testing.T) {
	prepares := movePrepares(movePrepare)

	assert.Equal(t, "git stash", prepares.PrepareOf(runner.Move{Prepare: "git stash"}))
	assert.Empty(t, prepares.PrepareOf(runner.Move{}))
}
