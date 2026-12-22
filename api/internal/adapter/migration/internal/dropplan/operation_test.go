package dropplan_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/dropfix"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestDropImpl_KeepsTheKindOpaqueAndTheLabelAndError(t *testing.T) {
	tests := []struct {
		name  string
		label string
		kind  operation.Kind
		space string
		chat  thread.ID
	}{
		{"a git kind", "Push feat", "git.push", "p1", "c1"},
		{"a kind the Engine does not know", "Merge", "forge.merge", "p2", ""},
	}
	h := testutil.FixtureHome(t)
	written := dropfix.NewRecordedDrop()
	require.NoError(t, dropfix.RunDrop(t, h, dropfix.DroppedOperations{Rows: dropfix.LegacyOperations()}, written))

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			op, found := dropfix.CarriedBy(written, tt.label)
			require.True(t, found)
			assert.Equal(t, tt.kind, op.Kind)
			assert.Equal(t, tt.space, op.Space)
			assert.Equal(t, tt.chat, op.Thread)
			assert.Equal(t, dropfix.DropFailure(), op.Error)
			assert.Equal(t, origin.UserOrigin(), op.Origin)
		})
	}
}

func TestDropImpl_CarriesTheItemsOfAFailedOperation(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := dropfix.NewRecordedDrop()
	require.NoError(t, dropfix.RunDrop(t, h, dropfix.DroppedOperations{Rows: dropfix.LegacyOperations()}, written))

	op, found := dropfix.CarriedBy(written, "Push feat")

	require.True(t, found)
	assert.Equal(t, []operation.Item{{ID: "w1", Label: "feat", State: operation.Failed, Error: dropfix.DropFailure()}}, op.Items)
	assert.True(t, op.State.Retryable())
	assert.Equal(t, 3, op.Version)
	assert.Equal(t, dropfix.DropMoment(), op.CreatedAt)
}
