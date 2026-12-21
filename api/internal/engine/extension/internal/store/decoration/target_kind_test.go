package decoration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
)

func TestSpaceAndPanelTargetsCountWithFoldersAndThreads(t *testing.T) {
	tests := []struct {
		name string
		kind decoration.TargetKind
		item decoration.Kind
	}{
		{"space", decoration.TargetSpace, decoration.KindActions},
		{"panel", decoration.TargetPanel, decoration.KindActions},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, backing := newStore()
			fill(backing, decoration.TargetFolder, "row.actions", quota.MaxDecorationsPerKind)

			err := store.Set(context.Background(), keyOf(gitOwner, spaceOne, tt.kind, "x", "row.actions"), itemsOf(tt.item, `{}`))

			require.ErrorIs(t, err, ceiling.ErrFull)
		})
	}
}
