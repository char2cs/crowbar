package decoration_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/decorationtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/facet"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func TestSetRejectsInvalid(t *testing.T) {
	oversize := `{"text":"` + strings.Repeat("x", ceiling.MaxDecorationBytes) + `"}`
	tests := []struct {
		name  string
		key   subject.Key
		items []facet.Item
	}{
		{"wrong kind for surface", decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFolder, "f1", "row.badges"), decorationtest.ItemsOf(facet.KindChip, `{}`)},
		{"mixed kinds", decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFolder, "f1", "row.badges"), append(decorationtest.ItemsOf(facet.KindBadge, `{}`), decorationtest.ItemsOf(facet.KindNotice, `{}`)...)},
		{"unknown surface", decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFolder, "f1", "row.unknown"), decorationtest.ItemsOf(facet.KindBadge, `{}`)},
		{"unknown target kind", decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, "branch", "f1", "row.badges"), decorationtest.ItemsOf(facet.KindBadge, `{}`)},
		{"missing target id", decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFolder, "", "row.badges"), decorationtest.ItemsOf(facet.KindBadge, `{}`)},
		{"missing space", decorationtest.KeyOf(decorationtest.GitOwner, "", subject.TargetFolder, "f1", "row.badges"), decorationtest.ItemsOf(facet.KindBadge, `{}`)},
		{"entry over 4 KiB", decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFolder, "f1", "row.subtitle"), decorationtest.ItemsOf(facet.KindSubtitle, oversize)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, backing := decorationtest.NewStore()

			err := store.Set(context.Background(), tt.key, tt.items)

			require.ErrorIs(t, err, fault.ErrInvalid)
			require.Empty(t, backing.Entries)
			require.Empty(t, backing.Signals)
		})
	}
}
