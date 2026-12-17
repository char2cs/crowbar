package thread_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func collectChanges(
	h harness,
) (
	changes *[]thread.Change,
) {
	changes = &[]thread.Change{}
	h.records.Subscribe(func(
		_ context.Context,
		change thread.Change,
	) {
		*changes = append(*changes, change)
	})
	return changes
}

func TestRecordChanges_ObserversSeeEveryApplyAndForget(t *testing.T) {
	tests := []struct {
		name          string
		observers     int
		forget        bool
		wantPerWatch  int
		wantForgotten bool
	}{
		{name: "one observer sees a create", observers: 1, wantPerWatch: 1},
		{name: "every observer sees a create", observers: 3, wantPerWatch: 1},
		{name: "a forget is announced as forgotten", observers: 2, forget: true, wantPerWatch: 2, wantForgotten: true},
		{name: "no observers is fine", observers: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := open(t)
			seen := collectAll(h, tt.observers)

			h.create(t, threadID, spaceID)
			if tt.forget {
				require.NoError(t, h.records.Forget(t.Context(), threadID))
			}

			requireLastChange(t, seen, tt.wantPerWatch, thread.Change{ThreadID: threadID, Forgotten: tt.wantForgotten})
		})
	}
}

func collectAll(
	h harness,
	observers int,
) (
	seen []*[]thread.Change,
) {
	seen = make([]*[]thread.Change, observers)
	for i := range seen {
		seen[i] = collectChanges(h)
	}
	return seen
}

func requireLastChange(
	t *testing.T,
	seen []*[]thread.Change,
	count int,
	want thread.Change,
) {
	t.Helper()
	for _, changes := range seen {
		require.Len(t, *changes, count)
		last := (*changes)[len(*changes)-1]
		assert.Equal(t, want.ThreadID, last.ThreadID)
		assert.Equal(t, want.Forgotten, last.Forgotten)
	}
}
