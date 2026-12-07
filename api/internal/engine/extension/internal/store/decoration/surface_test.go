package decoration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
)

func TestSurfacesTakeTheirKind(t *testing.T) {
	tests := []struct {
		surface string
		kind    decoration.Kind
	}{
		{"row.subtitle", decoration.KindSubtitle},
		{"row.badges", decoration.KindBadge},
		{"thread-header.chips", decoration.KindChip},
		{"thread.notices", decoration.KindNotice},
		{"row.actions", decoration.KindActions},
		{"space.actions", decoration.KindActions},
		{"composer.actions", decoration.KindActions},
	}
	for _, tt := range tests {
		t.Run(tt.surface, func(t *testing.T) {
			store, backing := newStore()
			key := keyOf(gitOwner, spaceOne, decoration.TargetFolder, "f1", tt.surface)

			require.NoError(t, store.Set(context.Background(), key, itemsOf(tt.kind, `{}`)))

			require.Contains(t, backing.entries, key)
		})
	}
}
