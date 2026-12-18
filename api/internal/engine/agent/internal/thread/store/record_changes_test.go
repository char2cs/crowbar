package store_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

func collectChanges(
	h fixture.Harness,
) (
	changes *[]record.Change,
) {
	changes = &[]record.Change{}
	h.Records.Subscribe(func(
		_ context.Context,
		change record.Change,
	) {
		*changes = append(*changes, change)
	})
	return changes
}

func TestRecordChanges_ObserversSeeEveryApplyAndForget(t *testing.T) {
	tests := []struct {
		name          string
		observers     int
		after         func(t *testing.T, h fixture.Harness)
		wantPerWatch  int
		wantForgotten bool
	}{
		{name: "one observer sees a create", observers: 1, after: keepThread, wantPerWatch: 1},
		{name: "every observer sees a create", observers: 3, after: keepThread, wantPerWatch: 1},
		{name: "a forget is announced as forgotten", observers: 2, after: forgetThread, wantPerWatch: 2, wantForgotten: true},
		{name: "no observers is fine", observers: 0, after: keepThread},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := fixture.Open(t)
			seen := collectAll(h, tt.observers)

			h.Create(t, fixture.ThreadID, fixture.SpaceID)
			tt.after(t, h)

			requireLastChange(t, seen, tt.wantPerWatch, record.Change{ThreadID: fixture.ThreadID, Forgotten: tt.wantForgotten})
		})
	}
}

func keepThread(
	_ *testing.T,
	_ fixture.Harness,
) {
}

func forgetThread(
	t *testing.T,
	h fixture.Harness,
) {
	require.NoError(t, h.Records.Forget(t.Context(), fixture.ThreadID))
}

func collectAll(
	h fixture.Harness,
	observers int,
) (
	seen []*[]record.Change,
) {
	seen = make([]*[]record.Change, observers)
	for i := range seen {
		seen[i] = collectChanges(h)
	}
	return seen
}

func requireLastChange(
	t *testing.T,
	seen []*[]record.Change,
	count int,
	want record.Change,
) {
	t.Helper()
	for _, changes := range seen {
		require.Len(t, *changes, count)
		last := (*changes)[len(*changes)-1]
		assert.Equal(t, want.ThreadID, last.ThreadID)
		assert.Equal(t, want.Forgotten, last.Forgotten)
	}
}
