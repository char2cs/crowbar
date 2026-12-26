package mcp_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/extcall"
	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
	"github.com/char2cs/crowbar/api/internal/app/model/mcpview"
	extshape "github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

func TestRunner_ToolsCallOnExtension(t *testing.T) {
	long := strings.Repeat("a", 1<<20+10)
	tests := []struct {
		name     string
		standing extcall.Standing
		result   wittypes.ToolResult
		err      error
		text     string
		isError  bool
		images   int
		ran      bool
	}{
		{
			name:     "result is prefixed",
			standing: extcall.Standing{Name: "Git", Enabled: true, Granted: true},
			result:   wittypes.ToolResult{Text: "hello"},
			text:     "[from extension git]\nhello",
			ran:      true,
		},
		{
			name:     "control and tag characters are stripped",
			standing: extcall.Standing{Name: "Git", Enabled: true, Granted: true},
			result:   wittypes.ToolResult{Text: "a\x00b\u001b[0m\U000E0041c\nd\xff"},
			text:     "[from extension git]\nab[0mc\nd",
			ran:      true,
		},
		{
			name:     "result over 1 MiB is cut and says so",
			standing: extcall.Standing{Name: "Git", Enabled: true, Granted: true},
			result:   wittypes.ToolResult{Text: long},
			text:     "[from extension git]\n" + strings.Repeat("a", 1<<20) + "\n[result truncated: it exceeded 1 MiB]",
			ran:      true,
		},
		{
			name:     "images count toward the cap",
			standing: extcall.Standing{Name: "Git", Enabled: true, Granted: true},
			result: wittypes.ToolResult{
				Text: "shot",
				Images: []witabi.Tuple2[string, []uint8]{
					{F0: "image/png", F1: []byte("png")},
					{F0: "image/png", F1: make([]byte, 1<<20)},
				},
			},
			text:   "[from extension git]\nshot\n[result truncated: it exceeded 1 MiB]",
			images: 1,
			ran:    true,
		},
		{
			name:     "guest error result is an isError result",
			standing: extcall.Standing{Name: "Git", Enabled: true, Granted: true},
			result:   wittypes.ToolResult{Text: "no such branch", IsError: true},
			text:     "[from extension git]\nno such branch",
			isError:  true,
			ran:      true,
		},
		{
			name:     "host error is an isError result",
			standing: extcall.Standing{Name: "Git", Enabled: true, Granted: true},
			err:      errors.New("extension crashed"),
			text:     "extension crashed",
			isError:  true,
			ran:      true,
		},
		{
			name:     "off",
			standing: extcall.Standing{Name: "Git", Granted: true},
			text:     "Git is off",
			isError:  true,
		},
		{
			name:     "mcp grant revoked",
			standing: extcall.Standing{Name: "Git", Enabled: true},
			text:     "Git needs approval in Settings › Extensions",
			isError:  true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			*r.standing = tc.standing
			r.extensions.result = tc.result
			r.extensions.err = tc.err

			resp, err := r.access.Runner(context.Background(), gitRequest(callBody(7, "branch_out")))

			require.NoError(t, err)
			out := decode(t, resp)
			require.Nil(t, out.Error)
			require.Equal(t, tc.isError, out.Result.IsError)
			require.Equal(t, tc.text, out.Result.Content[0].Text)
			require.Len(t, out.Result.Content, 1+tc.images)
			require.Equal(t, tc.ran, len(r.extensions.calls) == 1)
		})
	}
}

func TestRunner_ACallWithoutASessionIsNeverARepeat(t *testing.T) {
	r := newRig()
	req := gitRequest(callBody(7, "branch_out"))
	req.SessionID = ""

	first, err := r.access.Runner(context.Background(), req)
	require.NoError(t, err)
	_, err = r.access.Runner(context.Background(), req)
	require.NoError(t, err)

	require.Empty(t, first.SessionID)
	require.Len(t, r.extensions.calls, 2)
	require.NotEqual(t, r.extensions.calls[0].call.IdempotencyKey, r.extensions.calls[1].call.IdempotencyKey)
}

func TestRunner_ToolsCallContext(t *testing.T) {
	r := newRig()

	_, err := r.access.Runner(context.Background(), gitRequest(callBody(7, "branch_out")))

	require.NoError(t, err)
	require.Len(t, r.extensions.calls, 1)
	got := r.extensions.calls[0]
	require.Equal(t, extension.ID("git"), got.id)
	require.Equal(t, "branch_out", got.name)
	require.JSONEq(t, `{"a":1}`, got.args)
	require.Equal(t, "claude", got.provider)
	require.Equal(t, idempotency.Key("run-1/sess-9/7"), got.call.IdempotencyKey)
	require.Equal(t, spaceID, got.call.SpaceID)
	require.Equal(t, "/spaces/one", got.call.SpaceRoot)
	require.Equal(t, "wt", got.call.FolderID)
	require.Equal(t, extshape.FolderKey("wt-key"), got.call.FolderKey)
	require.Equal(t, extshape.FolderKey("wt-key"), got.call.OwnedFolder)
	require.Equal(t, thread.ID(threadID), got.call.ThreadID)
	require.Equal(t, "/spaces/one/wt", got.call.Cwd)
	require.Equal(t, trace.ID("id-1"), got.call.TraceID)
}

const toolsOffText = "agenttools: Crowbar's tools are switched off for this provider (Settings → Providers → Tools); no tool call will be served"

func TestCall_ProviderToolsSwitch(t *testing.T) {
	errLookup := errors.New("preferences unreadable")
	tests := []struct {
		name   string
		server string
		tool   string
		via    func(mcp.Access, context.Context, mcpview.Request) (mcpview.Response, error)
		off    bool
		err    error
		text   string
		served int
	}{
		{name: "core off", server: toolset.CoreServer, via: mcp.Access.Runner, tool: "set_chat_title", off: true, text: toolsOffText},
		{name: "extension off", server: "crw_git", via: mcp.Access.Runner, tool: "branch_out", off: true, text: toolsOffText},
		{name: "core off over the relay", server: toolset.CoreServer, tool: "set_chat_title", via: mcp.Access.Relay, off: true, text: toolsOffText},
		{name: "extension off over the relay", server: "crw_git", tool: "branch_out", via: mcp.Access.Relay, off: true, text: toolsOffText},
		{name: "core lookup fails", server: toolset.CoreServer, via: mcp.Access.Runner, tool: "set_chat_title", err: errLookup, text: "mcp: tools switch of claude: preferences unreadable"},
		{name: "extension lookup fails", server: "crw_git", via: mcp.Access.Runner, tool: "branch_out", err: errLookup, text: "mcp: tools switch of claude: preferences unreadable"},
		{name: "core on", server: toolset.CoreServer, via: mcp.Access.Runner, tool: "set_chat_title", text: "core ok", served: 1},
		{name: "extension on", server: "crw_git", via: mcp.Access.Runner, tool: "branch_out", text: "[from extension git]\nhello", served: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.runners.off = tc.off
			r.runners.toolsErr = tc.err
			req := gitRequest(callBody(7, tc.tool))
			req.Server = tc.server

			resp, err := tc.via(r.access, context.Background(), req)

			require.NoError(t, err)
			out := decode(t, resp)
			require.Equal(t, tc.served == 0, out.Result.IsError)
			require.Equal(t, tc.text, out.Result.Content[0].Text)
			require.Equal(t, tc.served, len(r.core.called)+len(r.extensions.calls))
			require.Equal(t, []string{"claude"}, r.runners.asked)
		})
	}
}

func TestToolsList_IgnoresTheProviderToolsSwitch(t *testing.T) {
	r := newRig()
	r.runners.off = true

	resp, err := r.access.Runner(context.Background(), gitRequest(rpc("tools/list", 2, `{}`)))

	require.NoError(t, err)
	require.Equal(t, "branch_out", decode(t, resp).Result.Tools[0].Name)
}
