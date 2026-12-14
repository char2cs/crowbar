package lifecycle_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type fakeInjector struct {
	injection mcpinject.Injection
	err       error
	requests  []mcpinject.Request
}

func (i *fakeInjector) Inject(
	_ context.Context,
	req mcpinject.Request,
) (
	mcpinject.Injection,
	error,
) {
	i.requests = append(i.requests, req)
	return i.injection, i.err
}

func TestSpawnPlannerBuild(t *testing.T) {
	d := shippedDescriptor(t, "codex")
	tctx := model.TemplateCtx{Segid: "r1", Provider: "codex", Cwd: t.TempDir(), Tmp: t.TempDir()}
	injected := mcpinject.Injection{Args: []string{"--injected"}, Env: []string{"INJECTED=1"}}
	tests := []struct {
		name       string
		injector   *fakeInjector
		attachArgv []string
		wantErr    bool
		wantArgv   string
		wantEnv    string
	}{
		{name: "appends the injected argv and env", injector: &fakeInjector{injection: injected}, wantArgv: "--injected", wantEnv: "INJECTED=1"},
		{name: "injection fails", injector: &fakeInjector{err: errors.New("no")}, wantErr: true},
		{name: "attach argv replaces the command", injector: &fakeInjector{}, attachArgv: []string{"attach-bin", "--remote"}, wantArgv: "--remote", wantEnv: "PWD=" + tctx.Cwd},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			plan, err := lifecycle.NewSpawnPlanner(tc.injector, fakeBinPath{}).Build(context.Background(), d, tctx, nil, tc.attachArgv)
			require.Equal(t, tc.wantErr, err != nil)
			require.Equal(t, "r1", tc.injector.requests[0].RunnerID)
			require.Contains(t, argvOf(plan), tc.wantArgv)
			require.Contains(t, envOf(plan), tc.wantEnv)
		})
	}
}

func TestSpawnPlannerBuild_InjectedArgsPrecedeThePromptPositionals(t *testing.T) {
	d := shippedDescriptor(t, "claude")
	tctx := model.TemplateCtx{Segid: "r1", Provider: "claude", Cwd: t.TempDir(), Tmp: t.TempDir()}
	injector := &fakeInjector{injection: mcpinject.Injection{Args: []string{"--mcp-config", "mcp.json"}}}
	prompt := []spawn.Step{
		{Verb: "pass_arg", Args: map[string]any{"positional": "--"}},
		{Verb: "pass_arg", Args: map[string]any{"positional": "hello"}},
	}

	plan, err := lifecycle.NewSpawnPlanner(injector, fakeBinPath{}).Build(context.Background(), d, tctx, prompt, nil)

	require.NoError(t, err)
	require.Equal(t, []string{"--mcp-config", "mcp.json", "--", "hello"}, plan.Argv[len(plan.Argv)-4:])
}

func argvOf(
	plan *model.SpawnPlan,
) string {
	if plan == nil {
		return ""
	}
	return strings.Join(plan.Argv, " ")
}

func envOf(
	plan *model.SpawnPlan,
) string {
	if plan == nil {
		return ""
	}
	return strings.Join(plan.Env, "\n")
}
