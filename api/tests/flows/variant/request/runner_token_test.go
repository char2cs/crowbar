package request_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/fakerig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/playbook"
	"github.com/char2cs/crowbar/api/tests/flows/variant/play"
	"github.com/char2cs/crowbar/api/tests/flows/variant/request"
)

const (
	runnerAction = "v1/spaces/sp-1/runners/seg-1/hooks/claude/stop"
	mcpAction    = "v1/runners/seg-1/mcp/crowbar"
)

func runnerStep(
	action string,
	args map[string]any,
) script.Step {
	return script.Step{As: script.AsRunner, Post: &invoke.Call{Action: action, Args: args}}
}

func TestRunnerStepCarriesTheIssuedToken(t *testing.T) {
	r := fakerig.New()
	r.Sequence = []string{`{"token":"tok-1"}`, `{"data":{}}`}
	step := runnerStep(runnerAction, map[string]any{"chat": "c1", "event": "stop"})
	job := playbook.Job(condition.VariantSteady, []script.Step{step}, []script.Check{{Stream: "x"}})

	require.NoError(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job))

	require.Len(t, r.Requests, 2)
	issue, call := r.Requests[0], r.Requests[1]
	require.Equal(t, http.MethodGet, issue.Method)
	require.Equal(t, "/testhooks/token", issue.Path)
	require.Equal(t, "/v1/spaces/sp-1/threads/c1", issue.Query.Get("chat"))
	require.Equal(t, "/"+runnerAction, call.Path)
	require.Equal(t, "tok-1", call.Header.Get("X-Crowbar-Runner-Token"))
	require.Equal(t, map[string]any{"event": "stop"}, r.Args[runnerAction])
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
		{name: "no chat argument", action: runnerAction, status: 200, body: `{"token":"t"}`, wantErr: request.ErrNoRunnerChat},
		{name: "mcp route without a space", action: mcpAction, args: map[string]any{"chat": "c1"}, status: 200, body: `{"token":"t"}`, wantErr: request.ErrNoRunnerSpace},
		{name: "off the runner routes without a device listener", action: "permission.approve", args: map[string]any{"chat": "c1", "space": "sp-1"}, status: 200, body: `{"token":"t"}`, wantErr: request.ErrNoDeviceLink},
		{name: "off the runner routes without a space", action: "permission.approve", args: map[string]any{"chat": "c1"}, status: 200, body: `{"token":"t"}`, wantErr: request.ErrNoRunnerSpace},
		{name: "engine refuses the token", action: runnerAction, args: map[string]any{"chat": "c1"}, status: 404, body: `Not Found`, wantErr: request.ErrNoRunnerToken},
		{name: "empty token", action: runnerAction, args: map[string]any{"chat": "c1"}, status: 200, body: `{"token":""}`, wantErr: request.ErrNoRunnerToken},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := fakerig.New()
			r.Status, r.Body = tc.status, tc.body
			job := playbook.Job(condition.VariantSteady, []script.Step{runnerStep(tc.action, tc.args)}, []script.Check{{Stream: "x"}})
			require.ErrorIs(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job), tc.wantErr)
		})
	}
}

func TestStepsWithoutAsKeepTheDefaultTransport(t *testing.T) {
	r := fakerig.New()
	job := playbook.Job(condition.VariantSteady, []script.Step{playbook.Post("space.create")}, []script.Check{{Stream: "x"}})

	require.NoError(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job))

	require.Len(t, r.Requests, 1)
	require.Empty(t, r.Requests[0].Header.Get("X-Crowbar-Runner-Token"))
}

func TestRunnerStepOffTheRunnerRoutesSendsTheTokenAsBearerOverTheDeviceLink(t *testing.T) {
	r := fakerig.New()
	r.Sequence = []string{`{"token":"tok-1"}`}
	device := fakerig.New()
	r.Device = device
	step := runnerStep("permission.approve", map[string]any{"chat": "c1", "space": "sp-1"})
	job := playbook.Job(condition.VariantSteady, []script.Step{step}, []script.Check{{Stream: "x"}})

	require.NoError(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job))

	require.Len(t, r.Requests, 1)
	require.Equal(t, "/testhooks/token", r.Requests[0].Path)
	require.Equal(t, "/v1/spaces/sp-1/threads/c1", r.Requests[0].Query.Get("chat"))
	require.Len(t, device.Requests, 1)
	require.Equal(t, "/permission.approve", device.Requests[0].Path)
	require.Equal(t, "Bearer tok-1", device.Requests[0].Header.Get("Authorization"))
	require.Empty(t, device.Requests[0].Header.Get("X-Crowbar-Runner-Token"))
}
