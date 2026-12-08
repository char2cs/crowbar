package mcpinject

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestServerSetNames(t *testing.T) {
	boom := errors.New("boom")
	cases := []struct {
		name string
		set  serverSet
		want []string
		err  error
	}{
		{
			name: "core and extensions",
			set:  serverSet{servers: fakeServers{names: []string{"crw_git", "crw_docs"}}, tools: fakeSwitch{on: true}},
			want: []string{"crw", "crw_git", "crw_docs"},
		},
		{
			name: "core not duplicated",
			set:  serverSet{servers: fakeServers{names: []string{"crw", "crw_git"}}, tools: fakeSwitch{on: true}},
			want: []string{"crw", "crw_git"},
		},
		{
			name: "tools off",
			set:  serverSet{servers: fakeServers{names: []string{"crw_git"}}, tools: fakeSwitch{}},
		},
		{
			name: "switch error",
			set:  serverSet{servers: fakeServers{}, tools: fakeSwitch{err: boom}},
			err:  boom,
		},
		{
			name: "servers error",
			set:  serverSet{servers: fakeServers{err: boom}, tools: fakeSwitch{on: true}},
			err:  boom,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.set.names(context.Background(), "runner", "claude")
			require.ErrorIs(t, err, tc.err)
			require.Equal(t, tc.want, got)
		})
	}
}
