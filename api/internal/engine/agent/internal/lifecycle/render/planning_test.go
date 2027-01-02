package render_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/render"

	modelspawn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func TestSpawnPlannerBuild(t *testing.T) {
	d := render.ShippedDescriptor(t, "codex")
	cwd := t.TempDir()
	injected := mcpinject.Injection{Args: []string{"--injected"}, Env: []string{"INJECTED=1"}}
	tests := []struct {
		name       string
		tools      mcpinject.Injection
		attachArgv []string
		wantArgv   string
		wantEnv    string
	}{
		{name: "appends the injected argv and env", tools: injected, wantArgv: "--injected", wantEnv: "INJECTED=1"},
		{name: "attach argv replaces the command", attachArgv: []string{"attach-bin", "--remote"}, wantArgv: "--remote", wantEnv: "PWD=" + cwd},
		{name: "attaching keeps the injected env", tools: injected, attachArgv: []string{"attach-bin"}, wantEnv: "INJECTED=1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tctx := template.Values{Segid: "r1", Provider: "codex", Cwd: cwd, Tmp: t.TempDir(), Tools: tc.tools}

			plan, err := render.NewPlanner(render.FakeBinPath{}).Build(d, tctx, nil, tc.attachArgv)

			require.NoError(t, err)
			require.Contains(t, argvOf(plan), tc.wantArgv)
			require.Contains(t, envOf(plan), tc.wantEnv)
		})
	}
}

func TestSpawnPlannerBuild_InjectedFlagsPrecedeTheOptionsEnd(t *testing.T) {
	d := render.ShippedDescriptor(t, "claude")
	tools := mcpinject.Injection{Args: []string{"--mcp-config", "mcp.json"}}
	tctx := template.Values{Segid: "r1", Provider: "claude", Cwd: t.TempDir(), Tmp: t.TempDir(), Tools: tools}
	steps := []spawn.Step{positional("--"), positional("hello")}

	plan, err := render.NewPlanner(render.FakeBinPath{}).Build(d, tctx, steps, nil)

	require.NoError(t, err)
	require.Equal(t, []string{"--mcp-config", "mcp.json", "--", "hello"}, plan.Argv[len(plan.Argv)-4:])
}

func argvOf(
	plan *modelspawn.Plan,
) string {
	if plan == nil {
		return ""
	}
	return strings.Join(plan.Argv, " ")
}

func envOf(
	plan *modelspawn.Plan,
) string {
	if plan == nil {
		return ""
	}
	return strings.Join(plan.Env, "\n")
}

func positional(
	text string,
) spawn.Step {
	return spawn.Step{Verb: "pass_arg", Args: map[string]any{"positional": text}}
}
