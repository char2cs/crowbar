package subject_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/decorationtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/facet"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func TestSpaceAndPanelTargetsCountWithFoldersAndThreads(t *testing.T) {
	tests := []struct {
		name string
		kind subject.TargetKind
		item facet.Kind
	}{
		{"space", subject.TargetSpace, facet.KindActions},
		{"panel", subject.TargetPanel, facet.KindActions},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, backing := decorationtest.NewStore()
			decorationtest.Fill(backing, subject.TargetFolder, "row.actions", ceiling.MaxDecorationsPerKind)

			err := store.Set(context.Background(), decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, tt.kind, "x", "row.actions"), decorationtest.ItemsOf(tt.item, `{}`))

			require.ErrorIs(t, err, ceiling.ErrFull)
		})
	}
}
