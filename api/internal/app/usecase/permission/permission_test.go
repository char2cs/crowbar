package permission_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/permission"
)

func TestDecisionsRequireAClient(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		run  func(permission.Approvals) error
	}{
		{name: "approve", run: func(a permission.Approvals) error { return a.Approve(context.Background(), "demo:secret", "") }},
		{name: "revoke", run: func(a permission.Approvals) error { return a.Revoke(context.Background(), "demo:secret", "") }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			held := &fake{}

			err := tc.run(newApprovals(held))

			require.ErrorIs(t, err, permission.ErrClientRequired)
			assert.Empty(t, held.steps)
		})
	}
}
