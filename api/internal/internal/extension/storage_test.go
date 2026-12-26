package extension

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/storage/changeset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	"github.com/char2cs/crowbar/api/internal/engine/extension/record"
)

func TestExtensionStorage_OpensEntriesAndBlobs(t *testing.T) {
	built := openSteps(t, testEnv(t), beforeExtension()).Layers

	ports, storage, err := extensionStorage(built)

	require.NoError(t, err)
	assert.NotNil(t, storage)
	assert.NotNil(t, ports.Entries)
	assert.NotNil(t, ports.Blobs)
}

func TestExtensionStorage_CommitDropsTheHandoffOfTheOwner(t *testing.T) {
	built := openSteps(t, testEnv(t), beforeExtension()).Layers
	ports, _, err := extensionStorage(built)
	require.NoError(t, err)
	stores, err := extensionStores(built)
	require.NoError(t, err)
	ctx := context.Background()
	require.NoError(t, stores.Migration.Save(ctx, record.Migration{Extension: "git", Entries: []byte("{}")}))
	require.NoError(t, stores.Migration.Save(ctx, record.Migration{Extension: "flow", Entries: []byte("{}")}))

	err = ports.Commits.Commit(ctx, "git", changeset.Changes{}, func(write func(native any) error) error {
		return stores.Revisions.Atomically(ctx, func(tx store.Tx[record.Revision, string]) error {
			return write(tx.Native())
		})
	})

	require.NoError(t, err)
	dropped, err := stores.Migration.FindByKey(ctx, "git")
	require.NoError(t, err)
	assert.Nil(t, dropped)
	kept, err := stores.Migration.FindByKey(ctx, "flow")
	require.NoError(t, err)
	assert.NotNil(t, kept)
}
