package decoration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/decorationtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/facet"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func TestSurfacesTakeTheirKind(t *testing.T) {
	tests := []struct {
		surface string
		kind    facet.Kind
	}{
		{"row.subtitle", facet.KindSubtitle},
		{"row.badges", facet.KindBadge},
		{"thread-header.chips", facet.KindChip},
		{"thread.notices", facet.KindNotice},
		{"row.actions", facet.KindActions},
		{"space.actions", facet.KindActions},
		{"composer.actions", facet.KindActions},
	}
	for _, tt := range tests {
		t.Run(tt.surface, func(t *testing.T) {
			store, backing := decorationtest.NewStore()
			key := decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFolder, "f1", tt.surface)

			require.NoError(t, store.Set(context.Background(), key, decorationtest.ItemsOf(tt.kind, `{}`)))

			require.Contains(t, backing.Entries, key)
		})
	}
}
