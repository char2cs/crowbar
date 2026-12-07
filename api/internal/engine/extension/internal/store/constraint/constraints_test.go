package constraint_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
)

func TestConstraints(t *testing.T) {
	tests := []struct {
		name      string
		extension string
		folder    string
		want      []constraint.Rule
	}{
		{name: "owner's folder", extension: "git", folder: "f1", want: []constraint.Rule{lockDeny(), reparent()}},
		{name: "other folder", extension: "git", folder: "f2"},
		{name: "other extension", extension: "notes", folder: "f1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := constraint.New(newMemoryRecords())
			ctx := context.Background()
			require.NoError(t, store.Set(ctx, "git", "f1", []constraint.Rule{lockDeny(), reparent()}))

			got, err := store.Constraints(ctx, tt.extension, tt.folder)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}
