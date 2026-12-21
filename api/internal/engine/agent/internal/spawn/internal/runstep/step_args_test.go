package runstep_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/runstep"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/spawnplan"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
			plan := &spawn.Plan{}
			step := runstep.Step{Verb: "pass_arg", Args: map[string]any{"positional": tc.value}}

			require.NoError(t, spawnplan.Inject(probe(t, ""), template.Values{Segid: "SEG"}, plan, []runstep.Step{step}))

			assert.Equal(t, []string{tc.want}, plan.Argv)
		})
	}
}

func probe(
	t *testing.T,
	extra string,
) *descriptor.Descriptor {
	t.Helper()
	d, _ := descriptor.New("").Validate([]byte(probeHeader + extra))
	require.NotNil(t, d)
	return d
}

const probeHeader = "id: probe\nspawn:\n  cmd: probe-cli\n"
