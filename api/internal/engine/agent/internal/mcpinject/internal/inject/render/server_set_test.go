package render_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/inject/render"
)

func TestServerSetNames(t *testing.T) {
	boom := errors.New("boom")
	cases := []struct {
		name    string
		servers fakeServers
		tools   fakeSwitch
		want    []string
		err     error
	}{
		{
			name:    "core and extensions",
			servers: fakeServers{names: []string{"crw_git", "crw_docs"}},
			tools:   fakeSwitch{on: true},
			want:    []string{"crw", "crw_git", "crw_docs"},
		},
		{
			name:    "core not duplicated",
			servers: fakeServers{names: []string{"crw", "crw_git"}},
			tools:   fakeSwitch{on: true},
			want:    []string{"crw", "crw_git"},
		},
		{
			name:    "tools off",
			servers: fakeServers{names: []string{"crw_git"}},
		},
		{
			name:  "switch error",
			tools: fakeSwitch{err: boom},
			err:   boom,
		},
		{
			name:    "servers error",
			servers: fakeServers{err: boom},
			tools:   fakeSwitch{on: true},
			err:     boom,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := render.ServerNames(context.Background(), tc.servers, tc.tools.MCPEnabled, "runner", "claude")
			require.ErrorIs(t, err, tc.err)
			require.Equal(t, tc.want, got)
		})
	}
}

type fakeServers struct {
	names []string
	err   error
}

func (f fakeServers) Names(
	_ context.Context,
	_ string,
	_ string,
) (
	[]string,
	error,
) {
	return f.names, f.err
}

type fakeSwitch struct {
	on  bool
	err error
}

func (f fakeSwitch) MCPEnabled(
	_ context.Context,
	_ string,
) (
	bool,
	error,
) {
	return f.on, f.err
}
