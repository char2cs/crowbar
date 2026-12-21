package decoration_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
)

func TestSetRejectsInvalid(t *testing.T) {
	oversize := `{"text":"` + strings.Repeat("x", quota.MaxDecorationBytes) + `"}`
	tests := []struct {
		name  string
		key   decoration.Key
		items []decoration.Item
	}{
		{"wrong kind for surface", keyOf(gitOwner, spaceOne, decoration.TargetFolder, "f1", "row.badges"), itemsOf(decoration.KindChip, `{}`)},
		{"mixed kinds", keyOf(gitOwner, spaceOne, decoration.TargetFolder, "f1", "row.badges"), append(itemsOf(decoration.KindBadge, `{}`), itemsOf(decoration.KindNotice, `{}`)...)},
		{"unknown surface", keyOf(gitOwner, spaceOne, decoration.TargetFolder, "f1", "row.unknown"), itemsOf(decoration.KindBadge, `{}`)},
		{"unknown target kind", keyOf(gitOwner, spaceOne, "branch", "f1", "row.badges"), itemsOf(decoration.KindBadge, `{}`)},
		{"missing target id", keyOf(gitOwner, spaceOne, decoration.TargetFolder, "", "row.badges"), itemsOf(decoration.KindBadge, `{}`)},
		{"missing space", keyOf(gitOwner, "", decoration.TargetFolder, "f1", "row.badges"), itemsOf(decoration.KindBadge, `{}`)},
		{"entry over 4 KiB", keyOf(gitOwner, spaceOne, decoration.TargetFolder, "f1", "row.subtitle"), itemsOf(decoration.KindSubtitle, oversize)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, backing := newStore()

			err := store.Set(context.Background(), tt.key, tt.items)

			require.ErrorIs(t, err, fault.ErrInvalid)
			require.Empty(t, backing.entries)
			require.Empty(t, backing.signals)
		})
	}
}
