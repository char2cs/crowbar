package mcp_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/idempotency"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp"
	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestRunner_Initialize(t *testing.T) {
	tests := []struct {
		server       string
		instructions string
	}{
		{server: "crw_git", instructions: "Branches and reviews"},
		{server: toolset.CoreServer, instructions: ""},
	}
	for _, tc := range tests {
		t.Run(tc.server, func(t *testing.T) {
			r := newRig()
			req := gitRequest(rpc("initialize", 1, `{}`))
			req.Server = tc.server
			req.SessionID = ""

			resp, err := r.access.Runner(context.Background(), req)

			require.NoError(t, err)
			out := decode(t, resp)
			require.Equal(t, "id-1", resp.SessionID)
			require.True(t, resp.Send)
			require.Equal(t, tc.server, out.Result.ServerInfo.Name)
			require.Equal(t, tc.instructions, out.Result.Instructions)
			require.True(t, out.Result.Capabilities.Tools.ListChanged)
		})
	}
}

func TestRunner_ToolsListAndNotification(t *testing.T) {
	r := newRig()

	listed, err := r.access.Runner(context.Background(), gitRequest(rpc("tools/list", 2, `{}`)))
	require.NoError(t, err)
	notified, err := r.access.Runner(context.Background(), gitRequest([]byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)))
	require.NoError(t, err)

	require.Equal(t, "branch_out", decode(t, listed).Result.Tools[0].Name)
	require.Empty(t, listed.SessionID)
	require.False(t, notified.Send)
}

func TestRunner_ToolsCallOnCore(t *testing.T) {
	r := newRig()
	req := gitRequest(callBody(3, "set_chat_title"))
	req.Server = toolset.CoreServer

	resp, err := r.access.Runner(context.Background(), req)

	require.NoError(t, err)
	require.Equal(t, "core ok", decode(t, resp).Result.Content[0].Text)
	require.Equal(t, []string{"set_chat_title@wt"}, r.core.called)
	require.Empty(t, r.extensions.calls)
}

func TestRunner_ToolsCallOnCoreForAThreadPlacedInNoFolder(t *testing.T) {
	r := newRigPlaced(folder.Placement{})
	req := gitRequest(callBody(3, "set_chat_title"))
	req.Server = toolset.CoreServer

	resp, err := r.access.Runner(context.Background(), req)

	require.NoError(t, err)
	require.Equal(t, "core ok", decode(t, resp).Result.Content[0].Text)
	require.Equal(t, []string{"set_chat_title@"}, r.core.called)
}

func TestRelay_SharesDispatch(t *testing.T) {
	r := newRig()
	req := gitRequest(callBody(7, "branch_out"))
	req.Owner = "relay-1"

	resp, err := r.access.Relay(context.Background(), req)

	require.NoError(t, err)
	require.True(t, r.runners.relay)
	require.Equal(t, "[from extension git]\nhello", decode(t, resp).Result.Content[0].Text)
	require.Equal(t, idempotency.Key("relay-1/sess-9/7"), r.extensions.calls[0].call.IdempotencyKey)
}

func TestRelay_VerifyFailure(t *testing.T) {
	r := newRig()
	r.runners.err = agent.ErrUnauthorized

	_, err := r.access.Relay(context.Background(), gitRequest(rpc("ping", 1, `{}`)))

	require.ErrorIs(t, err, agent.ErrUnauthorized)
	require.ErrorIs(t, err, mcp.ErrUnauthorized)
}
