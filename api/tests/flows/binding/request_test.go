package binding_test

import (
	"cmp"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

func TestRequest_UnusedArgsRideAlongOnV0(t *testing.T) {
	tables := map[daemon.APIVersion]binding.Table{
		daemon.V0: {
			"thread.kill": {Method: "POST", Path: "/v0/chats/{chatId}/kill"},
			"thread.rows": {Method: "GET", Path: "/v0/chats/{chatId}/rows"},
		},
		daemon.V1: {
			"thread.kill": {Method: "POST", Path: "/v1/spaces/{projectId}/threads/{chatId}/kill"},
			"thread.rows": {Method: "GET", Path: "/v1/spaces/{projectId}/threads/{chatId}/rows"},
		},
	}
	args := map[string]any{"projectId": "p1", "chatId": "c1"}

	kill0, err := binding.New(tables).Resolve(daemon.V0, "thread.kill", args)
	require.NoError(t, err)
	require.Equal(t, "/v0/chats/c1/kill", kill0.Path)
	require.JSONEq(t, `{"projectId":"p1"}`, string(kill0.Body))
	rows0, err := binding.New(tables).Resolve(daemon.V0, "thread.rows", args)
	require.NoError(t, err)
	require.Equal(t, url.Values{"projectId": {"p1"}}, rows0.Query)

	kill1, err := binding.New(tables).Resolve(daemon.V1, "thread.kill", args)
	require.NoError(t, err)
	require.Equal(t, "/v1/spaces/p1/threads/c1/kill", kill1.Path)
	require.Empty(t, kill1.Body)
}

func TestRequest_Payload(t *testing.T) {
	tables := map[daemon.APIVersion]binding.Table{daemon.V0: {
		"thread.send":   {Method: "POST", Path: "/v0/chats/{id}/messages"},
		"thread.list":   {Method: "GET", Path: "/v0/chats"},
		"thread.purge":  {Method: "DELETE", Path: "/v0/chats/{id}"},
		"upload.append": {Method: "PUT", Path: "/v0/uploads/{id}", Query: []string{"offset"}, Raw: "data"},
		"thread.reply":  {Method: "POST", Path: "/v0/chats/{id}/replies", Fields: map[string]string{"replyId": "id"}},
	}}
	tests := []struct {
		name      string
		action    string
		args      map[string]any
		wantBody  string
		wantQuery url.Values
		wantPath  string
	}{
		{name: "post sends the rest as a json body", action: "thread.send", args: map[string]any{"id": "c1", "text": "hi"}, wantBody: `{"text":"hi"}`},
		{name: "get sends the rest as a query", action: "thread.list", args: map[string]any{"limit": 5}, wantQuery: url.Values{"limit": {"5"}}},
		{name: "a raw argument is the body and the listed arguments the query", action: "upload.append", args: map[string]any{"id": "u1", "offset": 4, "data": "abc"}, wantBody: "abc", wantQuery: url.Values{"offset": {"4"}}, wantPath: "/v0/uploads/u1"},
		{name: "a raw route without its raw argument has no body", action: "upload.append", args: map[string]any{"id": "u1", "offset": 0}, wantQuery: url.Values{"offset": {"0"}}, wantPath: "/v0/uploads/u1"},
		{name: "a path placeholder and a renamed body field coexist", action: "thread.reply", args: map[string]any{"id": "c1", "replyId": "r9"}, wantBody: `{"id":"r9"}`, wantPath: "/v0/chats/c1/replies"},
		{name: "delete without leftovers has no payload", action: "thread.purge", args: map[string]any{"id": "c1"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := binding.New(tables).Resolve(daemon.V0, tc.action, tc.args)
			require.NoError(t, err)
			require.Equal(t, tc.wantBody, string(got.Body))
			require.Equal(t, tc.wantQuery, got.Query)
			require.Equal(t, cmp.Or(tc.wantPath, got.Path), got.Path)
		})
	}
}
