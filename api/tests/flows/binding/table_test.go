package binding_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
)

func TestParseTable(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		want    binding.Table
		wantErr error
	}{
		{
			name:   "route with fields",
			source: "thread.send: {method: POST, path: /v1/send, fields: {text: body}}\n",
			want: binding.Table{"thread.send": {
				Method: "POST", Path: "/v1/send", Fields: map[string]string{"text": "body"},
			}},
		},
		{name: "missing path", source: "thread.get: {method: GET}\n", wantErr: binding.ErrIncompleteRoute},
		{name: "missing method", source: "thread.get: {path: /v1/t}\n", wantErr: binding.ErrIncompleteRoute},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := binding.ParseTable([]byte(tc.source))
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestParseTable_RejectsUnknownKeys(t *testing.T) {
	_, err := binding.ParseTable([]byte("thread.get: {method: GET, path: /v1/t, verb: x}\n"))
	require.Error(t, err)
}
