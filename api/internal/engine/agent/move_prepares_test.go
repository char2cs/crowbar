package agent_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestMovePrepares_PrepareOfIsTheMovesPrepareCommand(t *testing.T) {
	prepares := agent.NewMovePrepares()

	assert.Equal(t, "git stash", prepares.PrepareOf(runner.Move{Prepare: "git stash"}))
	assert.Empty(t, prepares.PrepareOf(runner.Move{}))
}
