package client_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/client"
	"github.com/char2cs/crowbar/api/internal/app/repository/client/internal/store"
	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

func at(offset time.Duration) time.Time {
	return time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC).Add(offset)
}

func laptop() domainclient.Client {
	return domainclient.Client{
		ID:        "c1",
		TokenHash: "hash-laptop",
		Name:      "laptop",
		PairedAt:  at(0),
		LastSeen:  at(0),
	}
}

func revokedPhone() domainclient.Client {
	revoked := at(time.Hour)
	return domainclient.Client{
		ID:        "c2",
		TokenHash: "hash-phone",
		Name:      "phone",
		PairedAt:  at(0),
		LastSeen:  at(0),
		RevokedAt: &revoked,
	}
}

func newRepos(
	t *testing.T,
) (
	reader client.Reader,
	writer client.Writer,
) {
	t.Helper()
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	reader, writer, err = client.New(db)
	require.NoError(t, err)
	return reader, writer
}

func ptr[T any](v T) *T {
	return &v
}

func TestFindByKey(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		id   string
		want *domainclient.Client
	}{
		{name: "finds a saved client by id", id: "c1", want: ptr(laptop())},
		{name: "returns nil for an unknown id", id: "missing"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			reader, writer := newRepos(t)
			require.NoError(t, writer.Save(ctx, laptop()))

			got, err := reader.FindByKey(ctx, tc.id)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestFindByTokenHash(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		tokenHash string
		want      *domainclient.Client
	}{
		{name: "finds a paired client by its token hash", tokenHash: "hash-laptop", want: ptr(laptop())},
		{name: "does not return a revoked client", tokenHash: "hash-phone"},
		{name: "returns nil for an unknown token hash", tokenHash: "hash-unknown"},
		{name: "returns nil for an empty token hash", tokenHash: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			reader, writer := newRepos(t)
			require.NoError(t, writer.Save(ctx, laptop()))
			require.NoError(t, writer.Save(ctx, revokedPhone()))

			got, err := reader.FindByTokenHash(ctx, tc.tokenHash)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestSaveRejectsDuplicateTokenHash(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	_, writer := newRepos(t)
	require.NoError(t, writer.Save(ctx, laptop()))

	duplicate := laptop()
	duplicate.ID = "c3"
	require.Error(t, writer.Save(ctx, duplicate))
}

func TestListReturnsEverySavedClient(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	reader, writer := newRepos(t)
	require.NoError(t, writer.Save(ctx, laptop()))
	require.NoError(t, writer.Save(ctx, revokedPhone()))

	got, err := reader.List(ctx)
	require.NoError(t, err)
	assert.ElementsMatch(t, []domainclient.Client{laptop(), revokedPhone()}, got)
}

func TestListIsEmptyWithoutClients(t *testing.T) {
	t.Parallel()

	reader, _ := newRepos(t)
	got, err := reader.List(context.Background())
	require.NoError(t, err)
	assert.NotNil(t, got)
	assert.Empty(t, got)
}

func TestRevokeStampsRevokedAt(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	reader, writer := newRepos(t)
	require.NoError(t, writer.Save(ctx, laptop()))

	require.NoError(t, writer.Revoke(ctx, "c1", at(2*time.Hour)))

	got, err := reader.FindByKey(ctx, "c1")
	require.NoError(t, err)
	require.NotNil(t, got)
	require.NotNil(t, got.RevokedAt)
	assert.True(t, got.RevokedAt.Equal(at(2*time.Hour)))

	byToken, err := reader.FindByTokenHash(ctx, "hash-laptop")
	require.NoError(t, err)
	assert.Nil(t, byToken)
}

func TestRevokeUnknownClientFails(t *testing.T) {
	t.Parallel()

	_, writer := newRepos(t)
	err := writer.Revoke(context.Background(), "missing", at(time.Hour))
	require.ErrorIs(t, err, store.ErrNotFound)
}

func TestTouchMovesLastSeenOnly(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	reader, writer := newRepos(t)
	require.NoError(t, writer.Save(ctx, laptop()))

	require.NoError(t, writer.Touch(ctx, "c1", at(time.Hour)))

	got, err := reader.FindByKey(ctx, "c1")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.True(t, got.LastSeen.Equal(at(time.Hour)))
	assert.True(t, got.PairedAt.Equal(at(0)))
}

func TestTouchUnknownClientFails(t *testing.T) {
	t.Parallel()

	_, writer := newRepos(t)
	err := writer.Touch(context.Background(), "missing", at(time.Hour))
	require.ErrorIs(t, err, store.ErrNotFound)
}
