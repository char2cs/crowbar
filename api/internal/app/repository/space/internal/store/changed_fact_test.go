package store_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type factCase struct {
	name  string
	space space.Space
	want  string
}

func TestAnnounce_TheFactBytes(t *testing.T) {
	tests := []factCase{
		{
			name:  "a space",
			space: space.Space{ID: "s1", Name: "Work"},
			want:  `{"id":"ID","name":"space.changed","target":"s1","space":"s1","payload":{"id":"s1","name":"Work","root":"","order":0,"hasImage":false,"imageVersion":0}}`,
		},
		{
			name: "an empty space id is still written",
			want: `{"id":"ID","name":"space.changed","target":"","space":"","payload":{"id":"","name":"","root":"","order":0,"hasImage":false,"imageVersion":0}}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c factCase) check(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	rows, err := store.New(db)
	require.NoError(t, err)

	require.NoError(t, rows.Atomically(ctx, func(tx store.Tx) error {
		return tx.Announce(ctx, event.SpaceChanged, c.space)
	}))

	box, err := outbox.New(ctx, db)
	require.NoError(t, err)
	entries, err := box.ReadFrom(ctx, 0, 10)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	var fact struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(entries[0].Fact, &fact))
	assert.NotEmpty(t, fact.ID)
	assert.Equal(t, c.want, strings.Replace(string(entries[0].Fact), fact.ID, "ID", 1))
}
