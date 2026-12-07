package constraint_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
)

func TestDropExtension(t *testing.T) {
	records := newMemoryRecords()
	store := constraint.New(records)
	ctx := context.Background()
	require.NoError(t, store.Set(ctx, "git", "f1", []constraint.Rule{lockDeny()}))
	require.NoError(t, store.Set(ctx, "notes", "f9", []constraint.Rule{lockDeny()}))

	require.NoError(t, store.DropExtension(ctx, "git"))

	require.False(t, records.has("git"))
	require.True(t, records.has("notes"))
}

func TestDropFileWrite(t *testing.T) {
	tests := []struct {
		name    string
		covered func(string) bool
		wantF1  []constraint.Rule
		wantF2  []constraint.Rule
	}{
		{name: "nothing covered", covered: func(string) bool { return false }, wantF1: []constraint.Rule{lockDeny(), reparent()}, wantF2: []constraint.Rule{lockDeny()}},
		{name: "covered folder loses file-write only", covered: func(folder string) bool { return folder == "f1" }, wantF1: []constraint.Rule{reparent()}, wantF2: []constraint.Rule{lockDeny()}},
		{name: "everything covered", covered: func(string) bool { return true }, wantF1: []constraint.Rule{reparent()}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := constraint.New(newMemoryRecords())
			ctx := context.Background()
			require.NoError(t, store.Set(ctx, "git", "f1", []constraint.Rule{lockDeny(), reparent()}))
			require.NoError(t, store.Set(ctx, "git", "f2", []constraint.Rule{lockDeny()}))

			require.NoError(t, store.DropFileWrite(ctx, "git", tt.covered))

			gotF1, err := store.Constraints(ctx, "git", "f1")
			require.NoError(t, err)
			gotF2, err := store.Constraints(ctx, "git", "f2")
			require.NoError(t, err)
			require.Equal(t, tt.wantF1, gotF1)
			require.Equal(t, tt.wantF2, gotF2)
		})
	}
}
