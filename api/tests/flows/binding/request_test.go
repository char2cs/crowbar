package binding_test

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

func TestRequest_Payload(t *testing.T) {
	tables := map[engine.APIVersion]binding.Table{engine.V0: {
		"thread.send":  {Method: "POST", Path: "/v0/chats/{id}/messages"},
		"thread.list":  {Method: "GET", Path: "/v0/chats"},
		"thread.purge": {Method: "DELETE", Path: "/v0/chats/{id}"},
	}}
	tests := []struct {
		name      string
		action    string
		args      map[string]any
		wantBody  string
		wantQuery url.Values
	}{
		{name: "post sends the rest as a json body", action: "thread.send", args: map[string]any{"id": "c1", "text": "hi"}, wantBody: `{"text":"hi"}`},
		{name: "get sends the rest as a query", action: "thread.list", args: map[string]any{"limit": 5}, wantQuery: url.Values{"limit": {"5"}}},
		{name: "delete without leftovers has no payload", action: "thread.purge", args: map[string]any{"id": "c1"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := binding.New(tables).Resolve(engine.V0, tc.action, tc.args)
			require.NoError(t, err)
			require.Equal(t, tc.wantBody, string(got.Body))
			require.Equal(t, tc.wantQuery, got.Query)
		})
	}
}
