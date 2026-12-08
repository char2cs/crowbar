package spawn_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func TestSetEnv_AppendsAnExpandedEntry(t *testing.T) {
	plan := &model.SpawnPlan{Env: []string{"A=1"}}
	step := spawn.Step{Verb: "set_env", Args: map[string]any{"name": "SEG", "value": "{segid}"}}

	err := spawn.Inject(probe(t, ""), model.TemplateCtx{Segid: "s-1"}, plan, []spawn.Step{step})

	require.NoError(t, err)
	assert.Equal(t, []string{"A=1", "SEG=s-1"}, plan.Env)
}
