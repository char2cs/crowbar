package mcp_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp"
	"github.com/char2cs/crowbar/api/internal/app/model/mcpview"
	repofolder "github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	extshape "github.com/char2cs/crowbar/api/internal/engine/extension/shape"
	enginemcp "github.com/char2cs/crowbar/api/internal/engine/mcp"
)

const (
	token    = "tok"
	runnerID = "run-1"
	spaceID  = "space-1"
	threadID = "thread-1"
)

type fakeRunners struct {
	caller mcp.DispatchVerified
	err    error
	relay  bool
}

func (f *fakeRunners) Verify(
	_ context.Context,
	_ string,
	_ string,
) (
	mcp.DispatchVerified,
	error,
) {
	return f.caller, f.err
}

func (f *fakeRunners) VerifyRelay(
	_ context.Context,
	_ string,
	_ string,
) (
	mcp.DispatchVerified,
	error,
) {
	f.relay = true
	return f.caller, f.err
}

type fakeFolders struct{ snapshot repofolder.Snapshot }

func (f fakeFolders) Tree(
	_ context.Context,
	_ string,
) (
	repofolder.Snapshot,
	error,
) {
	return f.snapshot, nil
}

type fakeSpaces struct{}

func (fakeSpaces) Get(
	_ context.Context,
	id string,
) (
	space.Space,
	error,
) {
	return space.Space{ID: id, Root: "/spaces/one"}, nil
}

type fakeServers struct {
	tools []enginemcp.Tool
	err   error
}

func (f fakeServers) Tools(
	_ context.Context,
	_ string,
	_ string,
) (
	[]enginemcp.Tool,
	error,
) {
	return f.tools, f.err
}

type fakeCore struct{ called []string }

func (f *fakeCore) Call(
	_ context.Context,
	caller mcp.DispatchCaller,
	name string,
	_ json.RawMessage,
) (
	string,
	[]enginemcp.Image,
	error,
) {
	f.called = append(f.called, name+"@"+caller.Folder.ID)
	return "core ok", nil, nil
}

type toolCall struct {
	id       domainextension.ID
	name     string
	args     string
	provider string
	call     extshape.CallContext
}

type fakeExtensions struct {
	result wittypes.ToolResult
	err    error
	calls  []toolCall
}

func (f *fakeExtensions) Tool(
	_ context.Context,
	id domainextension.ID,
	name string,
	args string,
	provider string,
	call extshape.CallContext,
) (
	wittypes.ToolResult,
	error,
) {
	f.calls = append(f.calls, toolCall{id: id, name: name, args: args, provider: provider, call: call})
	return f.result, f.err
}

type fakeIDs struct{ count int }

func (f *fakeIDs) New() string {
	f.count++
	return fmt.Sprintf("id-%d", f.count)
}

type fakeBus struct {
	handler func(ctx context.Context, fact event.Fact) error
	err     error
}

func (f *fakeBus) Subscribe(
	_ context.Context,
	_ string,
	_ map[string]int64,
	handler func(ctx context.Context, fact event.Fact) error,
) error {
	f.handler = handler
	return f.err
}

type rig struct {
	access     *mcp.Dispatch
	runners    *fakeRunners
	core       *fakeCore
	extensions *fakeExtensions
	bus        *fakeBus
	standing   *mcp.ExtcallStanding
	servers    *fakeServers
}

func newRig() *rig {
	return newRigPlaced(folder.Placement{Folder: "wt"})
}

func newRigPlaced(
	placement folder.Placement,
) (
	r *rig,
) {
	owned := folder.Restore(folder.Folder{ID: "wt", Space: spaceID, Parent: "root", OwnerKey: "wt-key", Path: "/spaces/one/wt"}, folder.ExtensionOwner("git"), "")
	root := folder.Restore(folder.Folder{ID: "root", Space: spaceID, OwnerKey: "root-key", Path: "/spaces/one"}, folder.UserOwner(), "")
	tree := tree.Load(spaceID, []folder.Folder{root, owned}, map[thread.ID]folder.Placement{threadID: placement})
	r = &rig{
		runners:    &fakeRunners{caller: mcp.DispatchVerified{ThreadID: threadID, SpaceID: spaceID, ProviderID: "claude"}},
		core:       &fakeCore{},
		extensions: &fakeExtensions{result: wittypes.ToolResult{Text: "hello"}},
		bus:        &fakeBus{},
		standing:   &mcp.ExtcallStanding{Name: "Git", Description: "Branches and reviews", Enabled: true, Granted: true},
		servers:    &fakeServers{tools: []enginemcp.Tool{{Name: "branch_out", InputSchema: json.RawMessage(`{"type":"object"}`)}}},
	}
	r.access = mcp.New(enginemcp.New("test"), r.runners, fakeFolders{snapshot: repofolder.Snapshot{Tree: tree}}, fakeSpaces{}, r.servers,
		r.core, standingRef{held: r.standing}, r.extensions, &fakeIDs{}, r.bus)
	return r
}

type standingRef struct{ held *mcp.ExtcallStanding }

func (s standingRef) Standing(
	_ context.Context,
	_ domainextension.ID,
) (
	mcp.ExtcallStanding,
	error,
) {
	return *s.held, nil
}

func rpc(
	method string,
	id int,
	params string,
) (
	body []byte,
) {
	body = fmt.Appendf(nil, `{"jsonrpc":"2.0","id":%d,"method":%q,"params":%s}`, id, method, params)
	return body
}

func callBody(
	id int,
	tool string,
) []byte {
	return rpc("tools/call", id, fmt.Sprintf(`{"name":%q,"arguments":{"a":1}}`, tool))
}

type reply struct {
	Result struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
			Data string `json:"data"`
		} `json:"content"`
		IsError      bool `json:"isError"`
		Instructions string
		Tools        []struct{ Name string }
		ServerInfo   struct{ Name string }
		Capabilities struct {
			Tools struct{ ListChanged bool }
		}
	} `json:"result"`
	Error *struct{ Message string } `json:"error"`
}

func decode(
	t *testing.T,
	resp mcpview.Response,
) (
	out reply,
) {
	t.Helper()
	require.NoError(t, json.Unmarshal(resp.Body, &out), string(resp.Body))
	return out
}

func gitRequest(
	body []byte,
) (
	req mcpview.Request,
) {
	req = mcpview.Request{Token: token, Owner: runnerID, Server: "crw_git", SessionID: "sess-9", Body: body}
	return req
}

func TestRunner_Failures(t *testing.T) {
	tests := []struct {
		name  string
		setup func(r *rig)
		want  error
	}{
		{"token for a server not injected", func(r *rig) { r.runners.err = problem.ErrNotFound }, problem.ErrNotFound},
		{"listing fails", func(r *rig) { r.servers.err = problem.ErrUnavailable }, problem.ErrUnavailable},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			tc.setup(r)

			_, err := r.access.Runner(context.Background(), gitRequest(rpc("tools/list", 1, `{}`)))

			require.ErrorIs(t, err, tc.want)
		})
	}
}
