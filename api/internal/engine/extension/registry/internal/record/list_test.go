package record_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

var errListed = errors.New("disk")

type unreadableTx struct {
	*fakeBackend
}

func (unreadableTx) FindAll(
	context.Context,
) (
	[]record.Record,
	error,
) {
	return nil, errListed
}

type unreadableStore struct {
	*fakeBackend
}

func (s unreadableStore) Atomically(
	_ context.Context,
	fn func(tx store.StoreTx[record.Record, domain.ExtensionID]) error,
) error {
	return fn(unreadableTx(s))
}

func TestRepositoryList(t *testing.T) {
	ctx := context.Background()
	backend := newBackend()
	repo := repositoryOn(backend)
	for _, id := range []domain.ExtensionID{"alpha", "beta"} {
		require.NoError(t, repo.Put(ctx, record.New(record.Candidate{ID: id})))
	}

	listed, err := repo.List(ctx)

	require.NoError(t, err)
	var ids []domain.ExtensionID
	for _, held := range listed {
		ids = append(ids, held.ID)
	}
	assert.ElementsMatch(t, []domain.ExtensionID{"alpha", "beta"}, ids)
}

func TestRepositoryListWrapsAFailedRead(t *testing.T) {
	backend := newBackend()

	_, err := record.NewRepository(backend, unreadableStore{fakeBackend: backend}, backend, sequentialIDs()).List(context.Background())

	require.ErrorIs(t, err, errListed)
}
