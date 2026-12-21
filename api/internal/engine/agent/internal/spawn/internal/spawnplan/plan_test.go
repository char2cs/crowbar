package spawnplan_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/runstep"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/spawnplan"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const probeHeader = "id: probe\nspawn:\n  cmd: probe-cli\n"

func probe(
	t *testing.T,
	extra string,
) *descriptor.Descriptor {
	t.Helper()
	d, _ := descriptor.New("").Validate([]byte(probeHeader + extra))
	require.NotNil(t, d)
	return d
}

func shipped(
	t *testing.T,
	id string,
) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New("").Get(context.Background(), id, nil)
	require.NoError(t, err)
	return d
}

func scratch(
	t *testing.T,
) template.Values {
	t.Helper()
	return template.Values{Tmp: t.TempDir(), Cwd: t.TempDir()}
}

func TestPlan_Argv(t *testing.T) {
	tests := []struct {
		name  string
		extra string
		steps []runstep.Step
		want  []string
	}{
		{
			name:  "static args come first",
			extra: "  args: [--sandbox, workspace-write]\n",
			want:  []string{"--sandbox", "workspace-write"},
		},
		{
			name: "mcp steps precede config steps precede extras",
			extra: "mcp_injection:\n  - pass_arg: { arg: --mcp-config, value: '{}' }\n" +
				"config_injection:\n  - pass_arg: { arg: --settings, value: s.json }\n",
			steps: []runstep.Step{{Verb: "pass_arg", Args: map[string]any{"positional": "--"}}},
			want:  []string{"--mcp-config", "{}", "--settings", "s.json", "--"},
		},
		{
			name: "hooks and add_dirs follow config",
			extra: "config_injection:\n  - pass_arg: { arg: -c, value: cfg }\n" +
				"hooks_injection:\n  - pass_arg: { arg: -c, value: hooks }\n" +
				"add_dirs:\n  - pass_arg: { arg: --add-dir, value: /x }\n",
			want: []string{"-c", "cfg", "-c", "hooks", "--add-dir", "/x"},
		},
		{
			name: "a present but empty value is its own token",
			extra: "config_injection:\n  - pass_arg: { arg: --repo, value: '' }\n" +
				"  - pass_arg: { arg: --workspace, value: w }\n",
			want: []string{"--repo", "", "--workspace", "w"},
		},
		{
			name:  "no value key emits only the flag",
			extra: "config_injection:\n  - pass_arg: { arg: --verbose }\n",
			want:  []string{"--verbose"},
		},
		{
			name: "a message with spaces stays one element",
			extra: "  args: [--segment, '{segid}']\n" +
				"config_injection:\n  - pass_arg: { positional: '{message}' }\n",
			want: []string{"--segment", "SEG", "hello world"},
		},
		{
			name: "a forbidden string after the end of options is data",
			extra: "  forbid_flags: [--print]\n" +
				"config_injection:\n  - pass_arg: { positional: '--' }\n  - pass_arg: { positional: '--print' }\n",
			want: []string{"--", "--print"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := scratch(t)
			ctx.Segid, ctx.Message = "SEG", "hello world"

			plan, err := spawnplan.Plan(probe(t, tc.extra), ctx, nil, nil, tc.steps)

			require.NoError(t, err)
			assert.Equal(t, tc.want, plan.Argv)
			assert.Equal(t, ctx.Cwd, plan.Cwd)
			assert.Equal(t, ctx.Tmp, plan.TmpDir)
			assert.NotEmpty(t, plan.Executable)
		})
	}
}

func TestPlan_Env(t *testing.T) {
	tests := []struct {
		name  string
		extra string
		base  []string
		want  []string
	}{
		{
			name:  "declared markers are cleared",
			extra: "  env: { clear: [CLAUDECODE] }\n",
			base:  []string{"A=1", "CLAUDECODE=1"},
			want:  []string{"A=1"},
		},
		{
			name:  "set_env appends to the child environment",
			extra: "config_injection:\n  - set_env: { name: CROWBAR_SEG, value: '{segid}' }\n",
			base:  []string{"A=1"},
			want:  []string{"A=1", "CROWBAR_SEG=SEG"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := scratch(t)
			ctx.Segid = "SEG"

			plan, err := spawnplan.Plan(probe(t, tc.extra), ctx, tc.base, nil, nil)

			require.NoError(t, err)
			assert.Equal(t, tc.want, plan.Env)
		})
	}
}

func TestPlan_Refusals(t *testing.T) {
	tests := []struct {
		name  string
		extra string
		is    error
	}{
		{
			name: "forbidden flag",
			extra: "  forbid_flags: [-p, --print]\n" +
				"config_injection:\n  - pass_arg: { arg: --print }\n",
			is: spawnplan.ErrForbiddenFlag,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := scratch(t)

			_, err := spawnplan.Plan(probe(t, tc.extra), ctx, nil, nil, nil)

			require.ErrorIs(t, err, tc.is)
			assert.NoDirExists(t, ctx.Tmp, "a refused plan must not leave its spawn dir behind")
		})
	}
}

func TestPlan_WriteFileFailureCleansUpAndReports(t *testing.T) {
	ctx := scratch(t)
	blocker := filepath.Join(ctx.Tmp, "blocker")
	require.NoError(t, os.WriteFile(blocker, nil, 0o600))
	extra := "config_injection:\n  - write_file: { path: " + filepath.Join(blocker, "x.json") + ", content: '{}' }\n"

	_, err := spawnplan.Plan(probe(t, extra), ctx, nil, nil, nil)

	require.Error(t, err)
	assert.NoDirExists(t, ctx.Tmp)
}

func TestPlan_ShippedProviders(t *testing.T) {
	tests := []struct {
		id    string
		steps []runstep.Step
	}{
		{id: "claude"},
		{id: "codex"},
		{id: "hermes"},
	}
	for _, tc := range tests {
		t.Run(tc.id, func(t *testing.T) {
			ctx := scratch(t)
			ctx.Segid, ctx.CrowbarBin, ctx.RelayID, ctx.RelayDir = "seg", "crowbar", "relay", ctx.Tmp

			plan, err := spawnplan.Plan(shipped(t, tc.id), ctx, []string{"A=1"}, nil, tc.steps)

			require.NoError(t, err)
			assert.NotEmpty(t, plan.Executable)
			assert.Contains(t, plan.Env, "A=1")
		})
	}
}
