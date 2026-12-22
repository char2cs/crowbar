package jsonrpcwire_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/jsonrpcwire"

	"github.com/stretchr/testify/require"
)

func TestJSONRPCCallError_Error(t *testing.T) {
	tests := []struct {
		name string
		err  jsonrpcwire.CallError
		want string
	}{
		{
			name: "without detail",
			err:  jsonrpcwire.CallError{Method: "thread/start", Code: -32600, Message: "invalid request"},
			want: "jsonrpc: thread/start: invalid request (code -32600)",
		},
		{
			name: "with detail",
			err:  jsonrpcwire.CallError{Method: "prompt.submit", Code: 4001, Message: "invalid_params", Detail: "missing"},
			want: "jsonrpc: prompt.submit: invalid_params (code 4001): missing",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.err.Error())
		})
	}
}

func TestErrorDetail(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "reason", raw: `{"reason":"bad input"}`, want: "bad input"},
		{name: "reason and fields", raw: `{"reason":"bad","fields":["a","b"]}`, want: "bad; fields: a, b"},
		{name: "unreadable", raw: `"plain"`, want: ""},
		{name: "truncated", raw: `{"reason":"` + strings.Repeat("é", 300) + `"}`, want: strings.Repeat("é", 200) + "…"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, jsonrpcwire.ErrorDetail(json.RawMessage(tc.raw)))
		})
	}
}
