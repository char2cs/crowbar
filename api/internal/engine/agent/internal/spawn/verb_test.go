package spawn_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func TestApplyStep_RefusesAnUnknownVerb(t *testing.T) {
	ctx := scratch(t)

	_, err := spawn.Plan(probe(t, "config_injection:\n  - telepathy: {}\n"), ctx, nil, nil, nil)

	require.ErrorIs(t, err, spawn.ErrUnknownVerb)
	assert.NoDirExists(t, ctx.Tmp, "a refused plan must not leave its spawn dir behind")
}
