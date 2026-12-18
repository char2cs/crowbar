package decorationhost_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/decorationhost/decorationtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/foldertest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost/storagetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/facet"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestDecorationsItemKindFollowsTheVariant(t *testing.T) {
	tests := []struct {
		name string
		item runtime.Decoration
		kind facet.Kind
		surf string
	}{
		{name: "subtitle", item: subtitle("a"), kind: facet.KindSubtitle, surf: "row.subtitle"},
		{name: "badge", item: runtime.DecorationBadge{Value: runtime.Badge{Text: foldertest.Ptr("M")}}, kind: facet.KindBadge, surf: "row.badges"},
		{name: "chip", item: runtime.DecorationChip{}, kind: facet.KindChip, surf: "thread-header.chips"},
		{name: "notice", item: runtime.DecorationNotice{}, kind: facet.KindNotice, surf: "thread.notices"},
		{name: "actions", item: runtime.DecorationActions{}, kind: facet.KindActions, surf: "composer.actions"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := decorationtest.NewDecorationRig()

			result, err := rig.Imports.Set(storagetest.CallContext(), runtime.TargetThread{Value: "t1"}, tt.surf, []runtime.Decoration{tt.item})

			require.NoError(t, err)
			require.False(t, result.Failed, "%v", result.Err)
			stored := rig.Store.Items[rowKey(subject.TargetThread, "t1", tt.surf)]
			require.Len(t, stored, 1)
			require.Equal(t, tt.kind, stored[0].Kind)
		})
	}
}

func TestDecorationsItemRejectsAnUnknownVariant(t *testing.T) {
	rig := decorationtest.NewDecorationRig()

	result, err := rig.Imports.Set(storagetest.CallContext(), runtime.TargetFolder{Value: "repo-1"}, "row.subtitle", []runtime.Decoration{nil})

	require.NoError(t, err)
	require.IsType(t, runtime.ErrorInvalid{}, result.Err)
}

func TestDecorationsGetRejectsAStoredItemItCannotRead(t *testing.T) {
	tests := []struct {
		name string
		item facet.Item
	}{
		{name: "unknown kind", item: facet.Item{Kind: "mystery", Data: []byte(`{}`)}},
		{name: "unreadable data", item: facet.Item{Kind: facet.KindSubtitle, Data: []byte(`[`)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := decorationtest.NewDecorationRig()
			rig.Store.Items[rowKey(subject.TargetFolder, "repo-1", "row.subtitle")] = []facet.Item{tt.item}

			_, err := rig.Imports.Get(storagetest.CallContext(), runtime.TargetFolder{Value: "repo-1"}, "row.subtitle")

			require.Error(t, err)
		})
	}
}
