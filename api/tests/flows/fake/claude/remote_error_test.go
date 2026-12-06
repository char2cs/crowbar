package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRemoteError(t *testing.T) {
	tests := []struct {
		name string
		err  RemoteError
		want string
	}{
		{name: "tool failure", err: RemoteError{Server: "crw_git", Code: -32602, Message: "bad args"}, want: "mcp crw_git: error -32602: bad args"},
		{name: "no message", err: RemoteError{Server: "crw", Code: 1}, want: "mcp crw: error 1: "},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.err.Error())
			require.ErrorIs(t, tc.err, ErrRemote)
		})
	}
}
