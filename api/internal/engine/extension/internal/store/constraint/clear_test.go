package constraint_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
)

func TestClear(t *testing.T) {
	tests := []struct {
		name   string
		folder string
		wantF1 []constraint.Rule
		wantF2 []constraint.Rule
	}{
		{name: "drops the folder only", folder: "f1", wantF2: []constraint.Rule{reparent()}},
		{name: "unknown folder changes nothing", folder: "f3", wantF1: []constraint.Rule{lockDeny()}, wantF2: []constraint.Rule{reparent()}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := constraint.New(newMemoryRecords())
			ctx := context.Background()
			require.NoError(t, store.Set(ctx, "git", "f1", []constraint.Rule{lockDeny()}))
			require.NoError(t, store.Set(ctx, "git", "f2", []constraint.Rule{reparent()}))

			require.NoError(t, store.Clear(ctx, "git", tt.folder))

			gotF1, err := store.Constraints(ctx, "git", "f1")
			require.NoError(t, err)
			gotF2, err := store.Constraints(ctx, "git", "f2")
			require.NoError(t, err)
			require.Equal(t, tt.wantF1, gotF1)
			require.Equal(t, tt.wantF2, gotF2)
		})
	}
}

func TestClearLastFolderDeletesRecord(t *testing.T) {
	records := newMemoryRecords()
	store := constraint.New(records)
	ctx := context.Background()
	require.NoError(t, store.Set(ctx, "git", "f1", []constraint.Rule{lockDeny()}))

	require.NoError(t, store.Clear(ctx, "git", "f1"))

	require.False(t, records.has("git"))
}
