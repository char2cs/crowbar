package extension_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/extension"
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife"
	"github.com/char2cs/crowbar/api/internal/domain"
)

var _ extensionlife.CommandStorage = (*extension.Storage)(nil)

var errPurge = errors.New("purge failed")

type failingPurger struct{}

func (failingPurger) Purge(
	context.Context,
	domain.ExtensionID,
) error {
	return errPurge
}

func TestStorage_PurgeDeletesOnlyTheOwnersEntriesAndBlobs(t *testing.T) {
	ctx := context.Background()
	r := open(t)
	entries, err := extension.NewEntries(r.db)
	require.NoError(t, err)
	for _, owner := range []domain.ExtensionID{git, flow} {
		_, err = entries.Set(ctx, owner, "k", []byte("v"), nil)
		require.NoError(t, err)
		require.NoError(t, r.blobs.PutBlob(ctx, owner, state, []byte("blob-"+string(owner))))
	}

	require.NoError(t, extension.NewStorage(entries, r.blobs).Purge(ctx, git))

	tests := []struct {
		name  string
		owner domain.ExtensionID
		found bool
	}{
		{"purged owner", git, false},
		{"other owner", flow, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, entryFound, err := entries.Get(ctx, tt.owner, "k")
			require.NoError(t, err)
			_, blobFound, err := r.blobs.GetBlob(ctx, tt.owner, state)
			require.NoError(t, err)

			assert.Equal(t, tt.found, entryFound)
			assert.Equal(t, tt.found, blobFound)
		})
	}
	assert.Equal(t, 1, files(t, r.root))
}

func TestStorage_PurgeReportsTheFailingBackend(t *testing.T) {
	r := open(t)
	entries, err := extension.NewEntries(r.db)
	require.NoError(t, err)
	tests := []struct {
		name    string
		storage *extension.Storage
	}{
		{"entries fail", extension.NewStorage(failingPurger{}, r.blobs)},
		{"blobs fail", extension.NewStorage(entries, failingPurger{})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.storage.Purge(context.Background(), git)

			require.ErrorIs(t, err, errPurge)
		})
	}
}
