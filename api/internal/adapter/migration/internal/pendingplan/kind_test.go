package pendingplan_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/pendingfix"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestPendingImpl_LeavesEachInterruptedDeleteUnfinished(t *testing.T) {
	written := pendingfix.WritePending(t, testutil.FixtureHome(t))

	tests := []struct {
		name    string
		space   string
		folder  string
		kind    operation.Kind
		action  string
		label   string
		consent consent.DeleteConsent
	}{
		{"a deleting project", "p1", "", "space.delete", "space.delete", "Delete space Alpha", consent.KeepWorkAtRisk},
		{"a deleting repo", "p2", "r1", "git.remove", "git.remove-done", "Delete repository app", consent.KeepWorkAtRisk},
		{"a deleted workspace", "p2", "t1", "git.discard", "git.discard-done", "Discard worktree gone", consent.DiscardWorkAtRisk},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			op, found := pendingfix.OperationOn(written, tt.space, tt.folder)

			require.True(t, found)
			assert.Equal(t, tt.kind, op.Kind)
			assert.Equal(t, tt.label, op.Label)
			assert.True(t, op.Origin.IsUser())
			assert.Equal(t, tt.consent, op.Consent)
			assert.Equal(t, tt.consent, op.ResumeConsent)
			require.NotNil(t, op.Action)
			assert.Equal(t, tt.action, op.Action.ID)
		})
	}
	assert.Len(t, written.Operations, 3)
}
