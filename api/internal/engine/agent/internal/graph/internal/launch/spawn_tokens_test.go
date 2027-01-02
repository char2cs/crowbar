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

func TestSpawnTokens_MintRunnerTokenIsNonEmpty(t *testing.T) {
	tokens := launch.NewSpawnTokens(mcpinject.Injector{Minter: prefixedTokens{}})

	runner := tokens.MintRunner("r1")

	assert.NotEmpty(t, runner)
}
