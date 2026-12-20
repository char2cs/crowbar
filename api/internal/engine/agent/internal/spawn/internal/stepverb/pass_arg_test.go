package stepverb_test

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

func TestPassArg(t *testing.T) {
	tests := []struct {
		name string
		args map[string]any
		want []string
	}{
		{name: "positional only", args: map[string]any{"positional": "p"}, want: []string{"p"}},
		{name: "flag only", args: map[string]any{"arg": "--verbose"}, want: []string{"--verbose"}},
		{name: "flag and value", args: map[string]any{"arg": "--model", "value": "m"}, want: []string{"--model", "m"}},
		{name: "positional wins", args: map[string]any{"positional": "p", "arg": "--x"}, want: []string{"p"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			plan := &spawn.Plan{}

			err := spawnplan.Inject(probe(t, ""), template.Values{}, plan, []runstep.Step{{Verb: "pass_arg", Args: tc.args}})

			require.NoError(t, err)
			assert.Equal(t, tc.want, plan.Argv)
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
