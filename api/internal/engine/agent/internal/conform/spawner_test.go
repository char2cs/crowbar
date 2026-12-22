package conform_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/conform"
)

func TestSpawner_PlansTheDescriptorSpawn(t *testing.T) {
	runtime, err := conform.NewRuntimeFactory().Runtime(t.Context(), shippedDescriptor(t, claude))
	require.NoError(t, err)
	templates := template.Values{Cwd: t.TempDir(), Tmp: t.TempDir(), ID: "abc"}
	extra := []descriptor.InjectStep{{Verb: "pass_arg", Args: map[string]any{"positional": "--probe-flag"}}}

	plan, err := runtime.Spawner.SpawnPlan(templates, []string{"A=1"}, extra)

	require.NoError(t, err)
	assert.Contains(t, plan.Executable, "claude")
	assert.Contains(t, plan.Argv, "--probe-flag")
	assert.Equal(t, templates.Cwd, plan.Cwd)
}

func TestSpawner_RefusesAnUnknownVerb(t *testing.T) {
	runtime, err := conform.NewRuntimeFactory().Runtime(t.Context(), shippedDescriptor(t, claude))
	require.NoError(t, err)
	extra := []descriptor.InjectStep{{Verb: "no_such_verb"}}

	_, err = runtime.Spawner.SpawnPlan(template.Values{Tmp: t.TempDir()}, nil, extra)

	require.Error(t, err)
}
