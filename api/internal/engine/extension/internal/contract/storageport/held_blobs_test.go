package storageport_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/storage/held"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storageport"
)

func TestHeldBlobsShowTheirWritesAndKeepTheStoreAsItWas(t *testing.T) {
	ctx := context.Background()
	stored := newBase()
	subject := storageport.NewHeld(owner, stored.ports())
	ports := subject.Ports()
	data := []byte("pixels")

	require.NoError(t, ports.Puts.PutBlob(ctx, owner, "picture", data))
	data[0] = 'X'
	require.NoError(t, ports.Puts.DeleteBlob(ctx, owner, "old"))
	got, found, err := ports.Blobs.GetBlob(ctx, owner, "picture")
	require.NoError(t, err)
	keys, err := ports.Blobs.ListBlobs(ctx, owner, "")
	require.NoError(t, err)

	require.True(t, found)
	require.Equal(t, "pixels", string(got))
	require.Equal(t, []string{"icon", "picture"}, keys)
	require.Equal(t, newBase().blobs, stored.blobs)
	require.Equal(t, []held.Blob{{Key: "old", Deleted: true}, {Key: "picture", Data: []byte("pixels")}}, subject.Changes().Blobs)
}

func TestHeldBlobsRefuseWhatTheStoreWouldRefuse(t *testing.T) {
	stored := newBase()
	stored.refusal = errors.New("too large")
	subject := storageport.NewHeld(owner, stored.ports())

	err := subject.Ports().Puts.PutBlob(context.Background(), owner, "picture", []byte("v"))

	require.ErrorIs(t, err, stored.refusal)
	require.Empty(t, subject.Changes().Blobs)
}
