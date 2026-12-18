package spawn_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	modelspawn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func TestStepArgs_NonStringValuesAreRenderedAsText(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  string
	}{
		{name: "integer", value: 42, want: "42"},
		{name: "boolean", value: true, want: "true"},
		{name: "nil", value: nil, want: ""},
		{name: "string", value: "{segid}", want: "SEG"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			plan := &modelspawn.Plan{}
			step := spawn.Step{Verb: "pass_arg", Args: map[string]any{"positional": tc.value}}

			require.NoError(t, spawn.Inject(probe(t, ""), template.Ctx{Segid: "SEG"}, plan, []spawn.Step{step}))

			assert.Equal(t, []string{tc.want}, plan.Argv)
		})
	}
}
