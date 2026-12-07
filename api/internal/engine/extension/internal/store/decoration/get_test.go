package decoration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
)

func TestGet(t *testing.T) {
	store, _ := newStore()
	key := keyOf(gitOwner, spaceOne, decoration.TargetThread, "t1", "thread.notices")
	items := itemsOf(decoration.KindNotice, `{"text":"x"}`)
	require.NoError(t, store.Set(context.Background(), key, items))

	tests := []struct {
		name string
		key  decoration.Key
		want []decoration.Item
	}{
		{"what it last pushed", key, items},
		{"nothing pushed", keyOf(gitOwner, spaceOne, decoration.TargetThread, "t2", "thread.notices"), nil},
		{"another extension's items are not visible", keyOf(other, spaceOne, decoration.TargetThread, "t1", "thread.notices"), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := store.Get(context.Background(), tt.key)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}
