package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/client/internal/store"
	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

func TestRowRoundTripKeepsEveryField(t *testing.T) {
	t.Parallel()

	revoked := time.Date(2026, time.January, 2, 5, 4, 5, 0, time.UTC)
	tests := []struct {
		name   string
		client domainclient.Client
	}{
		{
			name: "active client",
			client: domainclient.Client{
				ID:        "c1",
				TokenHash: "hash-active",
				Name:      "laptop",
				PairedAt:  revoked.Add(-time.Hour),
				LastSeen:  revoked.Add(-time.Minute),
				Replaces:  "c0",
			},
		},
		{
			name: "revoked client",
			client: domainclient.Client{
				ID:        "c2",
				TokenHash: "hash-revoked",
				Name:      "tablet",
				PairedAt:  revoked.Add(-time.Hour),
				LastSeen:  revoked.Add(-time.Minute),
				RevokedAt: &revoked,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			db, err := sqlite.OpenDB(":memory:")
			require.NoError(t, err)
			clients, err := store.New(db)
			require.NoError(t, err)
			require.NoError(t, clients.Put(ctx, tc.client))

			got, err := clients.ByKey(ctx, tc.client.ID)
			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, tc.client.ID, got.ID)
			assert.Equal(t, tc.client.TokenHash, got.TokenHash)
			assert.Equal(t, tc.client.Name, got.Name)
			assert.Equal(t, tc.client.Replaces, got.Replaces)
			assert.True(t, tc.client.PairedAt.Equal(got.PairedAt))
			assert.True(t, tc.client.LastSeen.Equal(got.LastSeen))
			assert.Equal(t, tc.client.RevokedAt == nil, got.RevokedAt == nil)
		})
	}
}
