package spawnplan_test

import (
	"os"
	"path/filepath"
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

func TestWriteMCPFiles_WritesTheTokenFileAndLeavesArgvSteps(t *testing.T) {
	ctx := scratch(t)
	ctx.RunnerToken = "tok-1"
	extra := "mcp_injection:\n  - write_file: { path: '{tmp}/mcp.token', content: '{runner_token}' }\n" +
		"  - pass_arg: { arg: --mcp-config, value: '{}' }\n"

	require.NoError(t, spawnplan.WriteMCPFiles(probe(t, extra), ctx))

	path := filepath.Join(ctx.Tmp, "mcp.token")
	body, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "tok-1", string(body))
	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
}

func TestWriteMCPFiles_WritesNothingWithoutAFileStep(t *testing.T) {
	ctx := scratch(t)
	extra := "mcp_injection:\n  - pass_arg: { arg: --mcp-config, value: '{}' }\n"

	require.NoError(t, spawnplan.WriteMCPFiles(probe(t, extra), ctx))

	entries, err := os.ReadDir(ctx.Tmp)
	require.NoError(t, err)
	assert.Empty(t, entries)
}

func TestWriteMCPFiles_ReportsAWriteFailure(t *testing.T) {
	ctx := scratch(t)
	blocker := filepath.Join(ctx.Tmp, "blocker")
	require.NoError(t, os.WriteFile(blocker, nil, 0o600))
	extra := "mcp_injection:\n  - write_file: { path: " + filepath.Join(blocker, "x") + ", content: c }\n"

	err := spawnplan.WriteMCPFiles(probe(t, extra), ctx)

	assert.Error(t, err)
}
