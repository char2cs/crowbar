package grant_test

import (
	"context"
	"maps"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

func registerBundled(grants *grant.Approvals) error {
	return grants.RegisterBundled(context.Background(), gitID, gitAsk(), grant.Decision{At: moment()})
}

func registerThenRevoke(grants *grant.Approvals) error {
	if err := registerBundled(grants); err != nil {
		return err
	}
	return grants.Revoke(context.Background(), "git:fs:read-write", grant.Decision{Client: clientA, At: later()})
}

func assertDenial(
	t *testing.T,
	err error,
	denial verdict.Denial,
) {
	t.Helper()
	require.ErrorIs(t, err, verdict.ErrDenied)
	var denied verdict.Denied
	require.ErrorAs(t, err, &denied)
	require.Equal(t, denial, denied.Denial)
}

func TestCheckApproved(t *testing.T) {
	grants, _ := newGrants()
	require.NoError(t, registerBundled(grants))

	require.NoError(t, grants.Check(context.Background(), gitID, grant.Process("git")))
}

func TestCheckDenied(t *testing.T) {
	tests := []struct {
		name       string
		capability grant.Capability
		prepare    func(grants *grant.Approvals) error
		denial     verdict.Denial
	}{
		{
			name:       "not yet approved",
			capability: grant.Process("git"),
			prepare: func(grants *grant.Approvals) error {
				return grants.Register(context.Background(), gitID, gitAsk())
			},
			denial: verdict.NeedsApproval{Grant: "process:git"},
		},
		{
			name:       "revoked reads as needing approval",
			capability: grant.FSReadWrite,
			prepare:    registerThenRevoke,
			denial:     verdict.NeedsApproval{Grant: "fs:read-write"},
		},
		{
			name:       "not in the manifest",
			capability: grant.Net("example.com"),
			prepare:    registerBundled,
			denial:     verdict.Refused{Reason: "not in manifest"},
		},
		{
			name:       "extension not registered",
			capability: grant.MCP,
			prepare:    func(*grant.Approvals) error { return nil },
			denial:     verdict.Refused{Reason: "not in manifest"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grants, _ := newGrants()
			require.NoError(t, tt.prepare(grants))

			assertDenial(t, grants.Check(context.Background(), gitID, tt.capability), tt.denial)
		})
	}
}

func TestCheckLeavesStateUntouched(t *testing.T) {
	grants, store := newGrants()
	require.NoError(t, grants.Register(context.Background(), gitID, gitAsk()))
	before := maps.Clone(store.items)

	require.Error(t, grants.Check(context.Background(), gitID, grant.MCP))

	require.Equal(t, before, store.items)
}
