package stepverb_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/runstep"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/spawnplan"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetEnv_AppendsAnExpandedEntry(t *testing.T) {
	plan := &spawn.Plan{Env: []string{"A=1"}}
	step := runstep.Step{Verb: "set_env", Args: map[string]any{"name": "SEG", "value": "{segid}"}}

	err := spawnplan.Inject(probe(t, ""), template.Values{Segid: "s-1"}, plan, []runstep.Step{step})

	require.NoError(t, err)
	assert.Equal(t, []string{"A=1", "SEG=s-1"}, plan.Env)
}
