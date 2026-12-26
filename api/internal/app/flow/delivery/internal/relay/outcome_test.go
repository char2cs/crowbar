package relay_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestDeliveryOutcome(t *testing.T) {
	boom := errors.New("boom")
	denied := problem.New(problem.Forbidden, "denied")
	tests := []struct {
		name    string
		failure error
		wantErr error
	}{
		{name: "success is acknowledged"},
		{name: "denied counts as acknowledged", failure: denied},
		{name: "denied wrapped by the call counts as acknowledged", failure: fmt.Errorf("call: %w", denied)},
		{name: "a missing approval counts as acknowledged", failure: problem.New(problem.NeedsApproval, "needs approval")},
		{name: "another failure goes back to the bus", failure: boom, wantErr: boom},
		{name: "refusals in every space count as acknowledged", failure: fmt.Errorf("call: %w", errors.Join(denied, fmt.Errorf("space: %w", denied)))},
		{name: "a refusal does not hide another space's failure", failure: fmt.Errorf("call: %w", errors.Join(denied, boom)), wantErr: boom},
		{name: "a refusal does not hide a nested failure", failure: errors.Join(denied, errors.Join(denied, boom)), wantErr: boom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := newDeliverRig()
			require.NoError(t, rig.relay.Start(t.Context()))
			rig.extensions.err = tc.failure
			fact := event.Fact{ID: "f1", Name: event.FolderChanged, Target: "repo", Payload: []byte(`{"owner":"git"}`)}

			err := rig.bus.subscriptions[gitName].handler(t.Context(), fact)

			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}
