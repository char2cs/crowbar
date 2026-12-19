package liverig_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/liverig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/refuse"
)

func TestTablesResolveEveryLiveAction(t *testing.T) {
	resolver := binding.New(liverig.Tables())
	tests := []struct {
		action string
		method string
		path   string
	}{
		{refuse.ActionPairRedeem, "POST", "/pair"},
		{refuse.ActionStreamOpen, "GET", "/stream"},
		{refuse.ActionPermissionList, "GET", "/permissions"},
	}
	for _, tc := range tests {
		request, err := resolver.Resolve(daemon.V1, tc.action, nil)
		require.NoError(t, err)
		require.Equal(t, tc.method, request.Method)
		require.Equal(t, tc.path, request.Path)
	}
}
