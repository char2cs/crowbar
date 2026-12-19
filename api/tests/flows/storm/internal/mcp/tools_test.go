package mcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	domainprovider "github.com/char2cs/crowbar/api/tests/flows/engine/provider"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/link"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/mcp"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/runner"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/scene"
	"github.com/char2cs/crowbar/api/tests/flows/storm/rig"
)

func TestTools(t *testing.T) {
	tests := []struct {
		name    string
		server  *mcpServer
		wantErr error
	}{
		{name: "a repeated call id returns the stored result", server: &mcpServer{stored: map[string]string{}}},
		{name: "a tool that runs again is caught", server: &mcpServer{stored: map[string]string{}, repeats: true}, wantErr: link.ErrDiverged},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			env := mcpEnv(t, tc.server)

			err := mcp.Tools(context.Background(), env, scene.World{SpaceID: "s", ThreadID: "t"}, scene.Runner{Segid: "seg-1", Token: "tok"}, "crw")

			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestArguments(t *testing.T) {
	tests := []struct {
		name   string
		schema string
		want   map[string]any
	}{
		{name: "no required property", schema: `{"type":"object","properties":{"a":{"type":"string"}}}`, want: map[string]any{}},
		{
			name:   "one sample per required type",
			schema: `{"required":["s","i","b","a","o","e"],"properties":{"s":{"type":"string"},"i":{"type":"integer","minimum":5},"b":{"type":"boolean"},"a":{"type":"array"},"o":{"type":"object"},"e":{"enum":["x","y"]}}}`,
			want:   map[string]any{"s": "storm", "i": float64(5), "b": false, "a": []any{}, "o": map[string]any{}, "e": "x"},
		},
		{name: "an integer without a minimum is one", schema: `{"required":["n"],"properties":{"n":{"type":"number"}}}`, want: map[string]any{"n": 1}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var schema map[string]any
			require.NoError(t, json.Unmarshal([]byte(tc.schema), &schema))
			require.Equal(t, tc.want, mcp.Arguments(schema))
		})
	}
}

func TestEveryToolTheRunningEngineListsIsCalledTwiceWithOneRequestID(t *testing.T) {
	if domainprovider.FakesDir() == "" {
		t.Skip("a live runner needs the fake provider CLIs; set CROWBAR_FLOWS_FAKES")
	}
	script, err := filepath.Abs(filepath.Join(double.ProviderScripts(), "hang.yaml"))
	require.NoError(t, err)
	rig := double.StartRig(t, rig.Config{Provider: script})
	ctx, cancel := context.WithTimeout(context.Background(), double.FaultDeadline)
	defer cancel()
	env := double.EnvOver(t, rig)
	world := double.Seeded(ctx, t, rig)
	require.Equal(t, http.StatusOK, double.Call(ctx, t, rig, "home.thread.prompt", map[string]any{
		"projectId": world.SpaceID, "id": world.ThreadID, "text": "hold the runner", "clientRequestId": uuid.NewString(),
	}).Status)
	var live scene.Runner
	require.Eventually(t, func() bool {
		var findErr error
		live, findErr = runner.Find(ctx, env, world)
		return findErr == nil
	}, time.Minute, 100*time.Millisecond, "the thread never got a live runner")

	require.Contains(t, live.Servers, "crw")
	for _, server := range live.Servers {
		t.Run(server, func(t *testing.T) {
			require.NoError(t, mcp.Tools(ctx, env, world, live, server))
		})
	}
}
