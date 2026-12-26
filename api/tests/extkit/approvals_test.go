package extkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
)

func TestApprovals(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		mode    string
		wantErr error
	}{
		{name: "a revoked grant fails the call and approving restores it"},
		{name: "a revoke that leaves the call open", mode: "open", wantErr: extkit.ErrStillCallable},
		{name: "a failure that does not say needs approval", mode: "unclear", wantErr: extkit.ErrNoClearResult},
		{name: "a revoke the engine does not record", mode: "sticky", wantErr: extkit.ErrGrantState},
		{name: "an approval that does not restore the grant", mode: "unrestoring", wantErr: extkit.ErrGrantState},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, sess := crowbar.CasesSession(t, tt.mode)
			probe := session.Action{ID: "guarded", Origin: session.OriginUser}
			err := extkit.Approvals(ctx, sess, crowbar.CasesSubject("sample"), crowbar.CasesGrant, probe)
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestApprovalsNamesAnUnknownGrant(t *testing.T) {
	t.Parallel()
	ctx, sess := crowbar.CasesSession(t, "")
	probe := session.Action{ID: "guarded", Origin: session.OriginUser}
	err := extkit.Approvals(ctx, sess, crowbar.CasesSubject("sample"), "absent", probe)
	require.ErrorIs(t, err, extkit.ErrGrantUnknown)
}
