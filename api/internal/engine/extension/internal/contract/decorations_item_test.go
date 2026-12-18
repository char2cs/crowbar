package contract_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func TestDecorationsItemKindFollowsTheVariant(t *testing.T) {
	tests := []struct {
		name string
		item wit.Decoration
		kind decoration.Kind
		surf string
	}{
		{name: "subtitle", item: subtitle("a"), kind: decoration.KindSubtitle, surf: "row.subtitle"},
		{name: "badge", item: wit.DecorationBadge{Value: wit.Badge{Text: ptr("M")}}, kind: decoration.KindBadge, surf: "row.badges"},
		{name: "chip", item: wit.DecorationChip{}, kind: decoration.KindChip, surf: "thread-header.chips"},
		{name: "notice", item: wit.DecorationNotice{}, kind: decoration.KindNotice, surf: "thread.notices"},
		{name: "actions", item: wit.DecorationActions{}, kind: decoration.KindActions, surf: "composer.actions"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newDecorationRig()

			result, err := rig.imports.Set(callContext(), wit.TargetThread{Value: "t1"}, tt.surf, []wit.Decoration{tt.item})

			require.NoError(t, err)
			require.False(t, result.Failed, "%v", result.Err)
			stored := rig.store.items[rowKey(decoration.TargetThread, "t1", tt.surf)]
			require.Len(t, stored, 1)
			require.Equal(t, tt.kind, stored[0].Kind)
		})
	}
}

func TestDecorationsItemRejectsAnUnknownVariant(t *testing.T) {
	rig := newDecorationRig()

	result, err := rig.imports.Set(callContext(), wit.TargetFolder{Value: "repo-1"}, "row.subtitle", []wit.Decoration{nil})

	require.NoError(t, err)
	require.IsType(t, wit.ErrorInvalid{}, result.Err)
}

func TestDecorationsGetRejectsAStoredItemItCannotRead(t *testing.T) {
	tests := []struct {
		name string
		item decoration.Item
	}{
		{name: "unknown kind", item: decoration.Item{Kind: "mystery", Data: []byte(`{}`)}},
		{name: "unreadable data", item: decoration.Item{Kind: decoration.KindSubtitle, Data: []byte(`[`)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newDecorationRig()
			rig.store.items[rowKey(decoration.TargetFolder, "repo-1", "row.subtitle")] = []decoration.Item{tt.item}

			_, err := rig.imports.Get(callContext(), wit.TargetFolder{Value: "repo-1"}, "row.subtitle")

			require.Error(t, err)
		})
	}
}
