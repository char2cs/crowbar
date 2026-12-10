package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestSpawnTokens_MintRunnerAndRelayTokensAreDistinctAndNonEmpty(t *testing.T) {
	w := newWorld(t)
	tokens := agent.NewSpawnTokens(w.agent)

	runner := tokens.MintRunner("r1")
	relay := tokens.MintRelay("r1")

	assert.NotEmpty(t, runner)
	assert.NotEmpty(t, relay)
	assert.NotEqual(t, runner, relay)
}
