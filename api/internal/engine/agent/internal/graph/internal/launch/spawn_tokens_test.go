package launch_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
)

type prefixedTokens struct{}

func (prefixedTokens) MintRunnerToken(
	id string,
) (
	string,
	error,
) {
	return "runner-" + id, nil
}

func (prefixedTokens) MintRelayToken(
	id string,
	_ string,
) (
	string,
	error,
) {
	return "relay-" + id, nil
}

func TestSpawnTokens_MintRunnerAndRelayTokensAreDistinctAndNonEmpty(t *testing.T) {
	tokens := launch.NewSpawnTokens(mcpinject.Injector{Minter: prefixedTokens{}})

	runner := tokens.MintRunner("r1")
	relay := tokens.MintRelay("r1", "run")

	assert.NotEmpty(t, runner)
	assert.NotEmpty(t, relay)
	assert.NotEqual(t, runner, relay)
}
