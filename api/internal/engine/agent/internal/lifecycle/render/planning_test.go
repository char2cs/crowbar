package render_test

import (
	"context"
	"errors"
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
	tctx := template.Values{Segid: "r1", Provider: "codex", Cwd: t.TempDir(), Tmp: t.TempDir()}
	injected := mcpinject.Injection{Args: []string{"--injected"}, Env: []string{"INJECTED=1"}}
	tests := []struct {
		name       string
		injector   *render.FakeInjector
		attachArgv []string
		wantErr    bool
		wantArgv   string
		wantEnv    string
	}{
		{name: "appends the injected argv and env", injector: &render.FakeInjector{Injection: injected}, wantArgv: "--injected", wantEnv: "INJECTED=1"},
		{name: "injection fails", injector: &render.FakeInjector{Err: errors.New("no")}, wantErr: true},
		{name: "attach argv replaces the command", injector: &render.FakeInjector{}, attachArgv: []string{"attach-bin", "--remote"}, wantArgv: "--remote", wantEnv: "PWD=" + tctx.Cwd},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			plan, err := render.NewSpawnPlanner(tc.injector.Inject, render.FakeBinPath{}).Build(context.Background(), d, tctx, nil, tc.attachArgv)
			require.Equal(t, tc.wantErr, err != nil)
			require.Equal(t, "r1", tc.injector.Requests[0].RunnerID)
			require.Contains(t, argvOf(plan), tc.wantArgv)
			require.Contains(t, envOf(plan), tc.wantEnv)
		})
	}
}

func TestSpawnPlannerBuild_InjectedFlagsPrecedeTheOptionsEnd(t *testing.T) {
	d := render.ShippedDescriptor(t, "claude")
	tctx := template.Values{Segid: "r1", Provider: "claude", Cwd: t.TempDir(), Tmp: t.TempDir()}
	injector := &render.FakeInjector{Injection: mcpinject.Injection{Args: []string{"--mcp-config", "mcp.json"}}}
	steps := []spawn.Step{positional("--"), positional("hello")}

	plan, err := render.NewSpawnPlanner(injector.Inject, render.FakeBinPath{}).Build(context.Background(), d, tctx, steps, nil)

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
