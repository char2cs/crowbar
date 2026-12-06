package binding_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

func newBinding() *binding.Binding {
	return binding.New(map[engine.APIVersion]binding.Table{
		engine.V0: {
			"thread.get":  {Method: "GET", Path: "/v0/threads/{id}"},
			"thread.send": {Method: "POST", Path: "/v0/chats/{id}/messages"},
		},
		engine.V1: {
			"thread.get": {Method: "GET", Path: "/v1/threads/{id}"},
		},
	})
}

func TestBinding_Resolve(t *testing.T) {
	tests := []struct {
		name    string
		version engine.APIVersion
		action  string
		args    map[string]any
		want    string
		wantErr error
	}{
		{name: "v0 route", version: engine.V0, action: "thread.get", args: map[string]any{"id": "t1"}, want: "/v0/threads/t1"},
		{name: "same action on v1", version: engine.V1, action: "thread.get", args: map[string]any{"id": "t1"}, want: "/v1/threads/t1"},
		{name: "path escapes the argument", version: engine.V0, action: "thread.get", args: map[string]any{"id": "a/b"}, want: "/v0/threads/a%2Fb"},
		{name: "action missing on a version", version: engine.V1, action: "thread.send", wantErr: binding.ErrUnknownAction},
		{name: "unknown version", version: engine.APIVersion("v9"), action: "thread.get", wantErr: binding.ErrUnknownAction},
		{name: "missing placeholder argument", version: engine.V0, action: "thread.get", args: map[string]any{}, wantErr: binding.ErrMissingArg},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := newBinding().Resolve(tc.version, tc.action, tc.args)
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, got.Path)
		})
	}
}
