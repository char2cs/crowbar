package spawn_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	modelspawn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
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
			plan := &modelspawn.Plan{}

			err := spawn.Inject(probe(t, ""), template.Ctx{}, plan, []spawn.Step{{Verb: "pass_arg", Args: tc.args}})

			require.NoError(t, err)
			assert.Equal(t, tc.want, plan.Argv)
		})
	}
}
