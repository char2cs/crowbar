package pairing_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	repoclient "github.com/char2cs/crowbar/api/internal/app/repository/client"
	"github.com/char2cs/crowbar/api/internal/app/usecase/pairing"
	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

type fakeClients struct {
	mu      sync.Mutex
	clients []domainclient.Client
	saveErr error
}

func (f *fakeClients) List(
	_ context.Context,
) (
	[]domainclient.Client,
	error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]domainclient.Client(nil), f.clients...), nil
}

func (f *fakeClients) Save(
	_ context.Context,
	c domainclient.Client,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.saveErr != nil {
		return f.saveErr
	}
	f.clients = append(f.clients, c)
	return nil
}

func (f *fakeClients) Revoke(
	_ context.Context,
	id string,
	at time.Time,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := range f.clients {
		if f.clients[i].ID == id {
			f.clients[i].RevokedAt = &at
			return nil
		}
	}
	return repoclient.ErrNotFound
}

func pairedAt() time.Time {
	return time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
}

func TestListReturnsEveryPairedClient(t *testing.T) {
	t.Parallel()

	revoked := pairedAt()
	tests := []struct {
		name    string
		seeded  []domainclient.Client
		wantLen int
	}{
		{name: "no clients", wantLen: 0},
		{
			name: "active and revoked clients are both listed",
			seeded: []domainclient.Client{
				{ID: "c1", Name: "laptop", PairedAt: pairedAt()},
				{ID: "c2", Name: "tablet", PairedAt: pairedAt(), RevokedAt: &revoked},
			},
			wantLen: 2,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			checkListLen(t, tc.seeded, tc.wantLen)
		})
	}
}

func checkListLen(
	t *testing.T,
	seeded []domainclient.Client,
	wantLen int,
) {
	t.Helper()
	store := &fakeClients{clients: seeded}
	_, clients := pairing.New(store, store)

	got, err := clients.List(context.Background())
	require.NoError(t, err)
	assert.Len(t, got, wantLen)
}

func TestRevokeMarksClientOrReportsNotFound(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		id      string
		wantErr error
	}{
		{name: "known client is revoked", id: "c1"},
		{name: "unknown client is not found", id: "missing", wantErr: pairing.ErrClientNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			checkRevoke(t, tc.id, tc.wantErr)
		})
	}
}

func checkRevoke(
	t *testing.T,
	id string,
	wantErr error,
) {
	t.Helper()
	store := &fakeClients{clients: []domainclient.Client{{ID: "c1", Name: "laptop", PairedAt: pairedAt()}}}
	_, clients := pairing.New(store, store)

	err := clients.Revoke(context.Background(), id, pairedAt())
	if wantErr != nil {
		require.ErrorIs(t, err, wantErr)
		return
	}
	require.NoError(t, err)
	listed, err := clients.List(context.Background())
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Equal(t, pairedAt(), *listed[0].RevokedAt)
}
