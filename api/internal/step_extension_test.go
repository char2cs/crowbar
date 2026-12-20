package internal

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

func checkOpenExtension_BuildsTheExtensionHost(
	t *testing.T,
	built builtStack,
) {
	assert.True(t, built.Extension != nil && built.Storage != nil)
}

func checkOpenExtension_CreatesTheDecorationTables(
	t *testing.T,
	built builtStack,
) {
	snapshot, err := built.Extension.Decorations(context.Background(), "space")

	require.NoError(t, err)
	assert.Empty(t, snapshot)
}

func checkExtensionStores_SaveAConstraintBesideIdempotencyRows(
	t *testing.T,
	built builtStack,
) {
	stores, err := extensionStores(built.Layers)
	require.NoError(t, err)
	ctx := context.Background()

	require.NoError(t, stores.Idempotency.Save(ctx, extension.IdempotencyRecord{Key: "k"}))
	require.NoError(t, stores.Constraints.Save(ctx, extension.ConstraintRecord{Extension: "git", Folders: []byte("{}")}))
	found, err := stores.Constraints.FindByKey(ctx, "git")

	require.NoError(t, err)
	require.NotNil(t, found)
	assert.Equal(t, "git", found.Extension)
}

func checkBindExtensionCrash(
	t *testing.T,
	built builtStack,
) {
	tests := []struct {
		name    string
		id      string
		wantErr bool
	}{
		{"a well-formed id crashes without an error", "git", false},
		{"a malformed id is refused", "Not An Id", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			run := boundCrash(built.Extension)
			require.NotNil(t, run)

			err := run(t.Context(), tt.id)

			assert.Equal(t, tt.wantErr, err != nil)
		})
	}
	bindExtensionCrash(nil, built.Extension)
}

func boundCrash(
	host *extension.Extension,
) (
	run func(ctx context.Context, id string) error,
) {
	bindExtensionCrash(func(bound func(ctx context.Context, id string) error) { run = bound }, host)
	return run
}
