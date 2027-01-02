package spawnplan_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/spawnplan"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const wiredProbe = "config_injection:\n  - pass_arg: { arg: -c, value: cfg }\n" +
	"hooks_injection:\n  - pass_arg: { arg: -c, value: hooks }\n"

func TestInject_HookWiringReachesAPTYButNeverAServeProcess(t *testing.T) {
	d := probe(t, wiredProbe)
	tests := []struct {
		name   string
		inject func(*spawn.Plan) error
		want   []string
	}{
		{
			name:   "pty",
			inject: func(plan *spawn.Plan) error { return spawnplan.Inject(d, template.Values{}, plan, nil) },
			want:   []string{"-c", "cfg", "-c", "hooks"},
		},
		{
			name:   "serve",
			inject: func(plan *spawn.Plan) error { return spawnplan.InjectServe(d, template.Values{}, plan, nil) },
			want:   []string{"-c", "cfg"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			plan := &spawn.Plan{}

			require.NoError(t, tc.inject(plan))

			assert.Equal(t, tc.want, plan.Argv)
		})
	}
}

func TestPrependArgs_RendersStaticArgsBeforeWhatIsThere(t *testing.T) {
	d := probe(t, "  args: ['--segment', '{segid}']\n")
	plan := &spawn.Plan{Argv: []string{"tail"}}

	spawnplan.PrependArgs(d, template.Values{Segid: "SEG"}, plan)

	assert.Equal(t, []string{"--segment", "SEG", "tail"}, plan.Argv)
}
