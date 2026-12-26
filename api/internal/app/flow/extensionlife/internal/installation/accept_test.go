package installation_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestAcceptCancelsTheQueuedRequestsFirst(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		spoil func(r *rig)
		steps []string
		fail  error
	}{
		{name: "accepted", spoil: func(*rig) {}, steps: []string{"cancel flow", "accept flow by phone"}},
		{name: "cancel refused", spoil: func(r *rig) { r.cancel.fail = errBoom }, steps: []string{"cancel flow"}, fail: errBoom},
		{name: "engine refused", spoil: func(r *rig) { r.packages.fail = errBoom }, steps: []string{"cancel flow", "accept flow by phone"}, fail: errBoom},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			setup := newRig()
			tt.spoil(setup)

			err := setup.life().Accept(context.Background(), extensionID, registry.Decision{Client: "phone"})

			require.ErrorIs(t, err, tt.fail)
			assert.Equal(t, tt.steps, setup.journal.steps)
		})
	}
}
