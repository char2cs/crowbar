package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

func TestAnnounce_PayloadCarriesTheWholeSpace(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	rows, err := store.New(db)
	require.NoError(t, err)
	announced := space.Space{
		ID:    "s1",
		Name:  "Work",
		Root:  "/work",
		Order: 2,
		Theme: `{}`,
		Icon:  space.Icon{Emoji: "R", HasImage: true, ImageVersion: 3},
	}

	require.NoError(t, rows.Atomically(ctx, func(tx store.Tx) error {
		return tx.Announce(ctx, event.SpaceChanged, announced)
	}))

	box, err := outbox.New(ctx, db)
	require.NoError(t, err)
	entries, err := box.ReadFrom(ctx, 0, 1)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Contains(t, string(entries[0].Fact),
		`"payload":{"id":"s1","name":"Work","root":"/work","order":2,"emoji":"R","hasImage":true,"imageVersion":3,"theme":"{}"}`)
}
