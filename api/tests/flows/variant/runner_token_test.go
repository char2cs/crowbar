package variant_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

const (
	runnerAction = "v1/spaces/sp-1/runners/seg-1/hooks/claude/stop"
	mcpAction    = "v1/runners/seg-1/mcp/crowbar"
)

func runnerStep(
	action string,
	args map[string]any,
) scenario.Step {
	return scenario.Step{As: scenario.AsRunner, Post: &scenario.Call{Action: action, Args: args}}
}

func TestRunnerStepCarriesTheIssuedToken(t *testing.T) {
	r := newRig()
	r.sequence = []string{`{"token":"tok-1"}`, `{"data":{}}`}
	step := runnerStep(runnerAction, map[string]any{"chat": "c1", "event": "stop"})
	job := jobOf(scenario.VariantSteady, []scenario.Step{step}, []scenario.Check{{Stream: "x"}})

	require.NoError(t, variant.NewPlayer(daemon.V1, r).Execute(context.Background(), job))

	require.Len(t, r.requests, 2)
	issue, call := r.requests[0], r.requests[1]
	require.Equal(t, http.MethodGet, issue.Method)
	require.Equal(t, "/testhooks/token", issue.Path)
	require.Equal(t, "/v1/spaces/sp-1/threads/c1", issue.Query.Get("chat"))
	require.Equal(t, "/"+runnerAction, call.Path)
	require.Equal(t, "tok-1", call.Header.Get("X-Crowbar-Runner-Token"))
	require.Equal(t, map[string]any{"event": "stop"}, r.args[runnerAction])
}

func TestRunnerStepFailures(t *testing.T) {
	tests := []struct {
		name    string
		action  string
		args    map[string]any
		status  int
		body    string
		wantErr error
	}{
		{name: "no chat argument", action: runnerAction, status: 200, body: `{"token":"t"}`, wantErr: variant.ErrNoRunnerChat},
		{name: "mcp route without a space", action: mcpAction, args: map[string]any{"chat": "c1"}, status: 200, body: `{"token":"t"}`, wantErr: variant.ErrNoRunnerSpace},
		{name: "off the runner routes without a device listener", action: "permission.approve", args: map[string]any{"chat": "c1", "space": "sp-1"}, status: 200, body: `{"token":"t"}`, wantErr: variant.ErrNoDeviceLink},
		{name: "off the runner routes without a space", action: "permission.approve", args: map[string]any{"chat": "c1"}, status: 200, body: `{"token":"t"}`, wantErr: variant.ErrNoRunnerSpace},
		{name: "engine refuses the token", action: runnerAction, args: map[string]any{"chat": "c1"}, status: 404, body: `Not Found`, wantErr: variant.ErrNoRunnerToken},
		{name: "empty token", action: runnerAction, args: map[string]any{"chat": "c1"}, status: 200, body: `{"token":""}`, wantErr: variant.ErrNoRunnerToken},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.status, r.body = tc.status, tc.body
			job := jobOf(scenario.VariantSteady, []scenario.Step{runnerStep(tc.action, tc.args)}, []scenario.Check{{Stream: "x"}})
			require.ErrorIs(t, variant.NewPlayer(daemon.V1, r).Execute(context.Background(), job), tc.wantErr)
		})
	}
}

func TestStepsWithoutAsKeepTheDefaultTransport(t *testing.T) {
	r := newRig()
	job := jobOf(scenario.VariantSteady, []scenario.Step{post("space.create")}, []scenario.Check{{Stream: "x"}})

	require.NoError(t, variant.NewPlayer(daemon.V1, r).Execute(context.Background(), job))

	require.Len(t, r.requests, 1)
	require.Empty(t, r.requests[0].Header.Get("X-Crowbar-Runner-Token"))
}

func TestRunnerStepOffTheRunnerRoutesSendsTheTokenAsBearerOverTheDeviceLink(t *testing.T) {
	r := newRig()
	r.sequence = []string{`{"token":"tok-1"}`}
	device := newRig()
	r.device = device
	step := runnerStep("permission.approve", map[string]any{"chat": "c1", "space": "sp-1"})
	job := jobOf(scenario.VariantSteady, []scenario.Step{step}, []scenario.Check{{Stream: "x"}})

	require.NoError(t, variant.NewPlayer(daemon.V1, r).Execute(context.Background(), job))

	require.Len(t, r.requests, 1)
	require.Equal(t, "/testhooks/token", r.requests[0].Path)
	require.Equal(t, "/v1/spaces/sp-1/threads/c1", r.requests[0].Query.Get("chat"))
	require.Len(t, device.requests, 1)
	require.Equal(t, "/permission.approve", device.requests[0].Path)
	require.Equal(t, "Bearer tok-1", device.requests[0].Header.Get("Authorization"))
	require.Empty(t, device.requests[0].Header.Get("X-Crowbar-Runner-Token"))
}
