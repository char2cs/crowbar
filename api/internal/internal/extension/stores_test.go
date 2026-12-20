package extension

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	engineextension "github.com/char2cs/crowbar/api/internal/engine/extension"
)

func TestExtensionStores_SaveAConstraintBesideIdempotencyRows(t *testing.T) {
	built := openSteps(t, testEnv(t), beforeExtension()).Layers

	stores, err := extensionStores(built)

	require.NoError(t, err)
	ctx := context.Background()
	require.NoError(t, stores.Idempotency.Save(ctx, engineextension.IdempotencyRecord{Key: "k"}))
	require.NoError(t, stores.Constraints.Save(ctx, engineextension.ConstraintRecord{Extension: "git", Folders: []byte("{}")}))
	found, err := stores.Constraints.FindByKey(ctx, "git")
	require.NoError(t, err)
	require.NotNil(t, found)
	assert.Equal(t, "git", found.Extension)
}
