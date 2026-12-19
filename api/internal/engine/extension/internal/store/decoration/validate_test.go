package decoration_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"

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
		{"wrong kind for surface", KeyOf(GitOwner, SpaceOne, subject.TargetFolder, "f1", "row.badges"), ItemsOf(facet.KindChip, `{}`)},
		{"mixed kinds", KeyOf(GitOwner, SpaceOne, subject.TargetFolder, "f1", "row.badges"), append(ItemsOf(facet.KindBadge, `{}`), ItemsOf(facet.KindNotice, `{}`)...)},
		{"unknown surface", KeyOf(GitOwner, SpaceOne, subject.TargetFolder, "f1", "row.unknown"), ItemsOf(facet.KindBadge, `{}`)},
		{"unknown target kind", KeyOf(GitOwner, SpaceOne, "branch", "f1", "row.badges"), ItemsOf(facet.KindBadge, `{}`)},
		{"missing target id", KeyOf(GitOwner, SpaceOne, subject.TargetFolder, "", "row.badges"), ItemsOf(facet.KindBadge, `{}`)},
		{"missing space", KeyOf(GitOwner, "", subject.TargetFolder, "f1", "row.badges"), ItemsOf(facet.KindBadge, `{}`)},
		{"entry over 4 KiB", KeyOf(GitOwner, SpaceOne, subject.TargetFolder, "f1", "row.subtitle"), ItemsOf(facet.KindSubtitle, oversize)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, backing := NewStore()

			err := store.Set(context.Background(), tt.key, tt.items)

			require.ErrorIs(t, err, fault.ErrInvalid)
			require.Empty(t, backing.Entries)
			require.Empty(t, backing.Signals)
		})
	}
}
