package decoration_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func TestSetRejectsInvalid(t *testing.T) {
	oversize := `{"text":"` + strings.Repeat("x", quota.MaxDecorationBytes) + `"}`
	tests := []struct {
		name  string
		key   subject.Key
		items []stored.Item
	}{
		{"wrong kind for surface", keyOf(gitOwner, spaceOne, subject.TargetFolder, "f1", "row.badges"), itemsOf(subject.KindChip, `{}`)},
		{"mixed kinds", keyOf(gitOwner, spaceOne, subject.TargetFolder, "f1", "row.badges"), append(itemsOf(subject.KindBadge, `{}`), itemsOf(subject.KindNotice, `{}`)...)},
		{"unknown surface", keyOf(gitOwner, spaceOne, subject.TargetFolder, "f1", "row.unknown"), itemsOf(subject.KindBadge, `{}`)},
		{"unknown target kind", keyOf(gitOwner, spaceOne, "branch", "f1", "row.badges"), itemsOf(subject.KindBadge, `{}`)},
		{"missing target id", keyOf(gitOwner, spaceOne, subject.TargetFolder, "", "row.badges"), itemsOf(subject.KindBadge, `{}`)},
		{"missing space", keyOf(gitOwner, "", subject.TargetFolder, "f1", "row.badges"), itemsOf(subject.KindBadge, `{}`)},
		{"entry over 4 KiB", keyOf(gitOwner, spaceOne, subject.TargetFolder, "f1", "row.subtitle"), itemsOf(subject.KindSubtitle, oversize)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, backing := newStore()

			err := store.Items.Set(context.Background(), tt.key, tt.items)

			require.ErrorIs(t, err, fault.ErrInvalid)
			require.Empty(t, backing.entries)
			require.Empty(t, backing.signals)
		})
	}
}

func TestSurfacesTakeTheirKind(t *testing.T) {
	tests := []struct {
		surface string
		kind    subject.Kind
	}{
		{"row.subtitle", subject.KindSubtitle},
		{"row.badges", subject.KindBadge},
		{"thread-header.chips", subject.KindChip},
		{"thread.notices", subject.KindNotice},
		{"row.actions", subject.KindActions},
		{"space.actions", subject.KindActions},
		{"composer.actions", subject.KindActions},
	}
	for _, tt := range tests {
		t.Run(tt.surface, func(t *testing.T) {
			store, backing := newStore()
			key := keyOf(gitOwner, spaceOne, subject.TargetFolder, "f1", tt.surface)

			require.NoError(t, store.Items.Set(context.Background(), key, itemsOf(tt.kind, `{}`)))

			require.Contains(t, backing.entries, key)
		})
	}
}
