package store_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

func TestAnnounce_CommitsAndRollsBackWithTheRow(t *testing.T) {
	tests := []struct {
		name string
		fail error
		want int
	}{
		{name: "committed", want: 1},
		{name: "rolled back", fail: assert.AnError},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			db, err := sqlite.OpenDB(":memory:")
			require.NoError(t, err)
			rows, err := store.New(db)
			require.NoError(t, err)

			err = rows.Atomically(ctx, func(tx store.Tx) error {
				require.NoError(t, tx.Announce(ctx, event.SpaceChanged, space.Space{ID: "s1", Name: "Work"}))
				return tc.fail
			})

			require.ErrorIs(t, err, tc.fail)
			box, err := outbox.New(ctx, db)
			require.NoError(t, err)
			entries, err := box.ReadFrom(ctx, 0, 10)
			require.NoError(t, err)
			require.Len(t, entries, tc.want)
			for _, entry := range entries {
				var fact struct {
					Name    string `json:"name"`
					Space   string `json:"space"`
					Payload struct {
						Name string `json:"name"`
					} `json:"payload"`
				}
				require.NoError(t, json.Unmarshal(entry.Fact, &fact))
				assert.Equal(t, "space.changed", fact.Name)
				assert.Equal(t, "s1", fact.Space)
				assert.Equal(t, "Work", fact.Payload.Name)
			}
		})
	}
}
