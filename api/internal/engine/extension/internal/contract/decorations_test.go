package contract_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type memoryDecorations struct {
	items   map[decoration.Key][]decoration.Item
	failure error
}

func (m *memoryDecorations) Get(
	_ context.Context,
	key decoration.Key,
) (
	[]decoration.Item,
	error,
) {
	return m.items[key], m.failure
}

func (m *memoryDecorations) Set(
	_ context.Context,
	key decoration.Key,
	items []decoration.Item,
) error {
	m.items[key] = items
	return m.failure
}

func (m *memoryDecorations) Clear(
	_ context.Context,
	key decoration.Key,
) error {
	delete(m.items, key)
	return m.failure
}

type ownedPanels map[string]bool

func (p ownedPanels) Owns(
	_ extension.ID,
	panel string,
) bool {
	return p[panel]
}

type decorationRig struct {
	store   *memoryDecorations
	folders *memoryFolders
	cover   *fakeCover
	imports *contract.Decorations
}

func newDecorationRig() (
	rig *decorationRig,
) {
	rig = &decorationRig{
		store: &memoryDecorations{items: map[decoration.Key][]decoration.Item{}},
		folders: &memoryFolders{owned: []folder.Folder{
			{ID: "repo-1", Path: "/src/crowbar"},
			{ID: "no-path"},
		}},
		cover: &fakeCover{paths: map[string]bool{"/src/crowbar": true}},
	}
	rig.imports = contract.NewDecorations(owner, contract.DecorationsPorts{
		Store:   rig.store,
		Folders: rig.folders,
		Cover:   rig.cover,
		Panels:  ownedPanels{"changes": true},
	})
	return rig
}

func rowKey(
	kind decoration.TargetKind,
	id string,
	surface string,
) decoration.Key {
	return decoration.Key{Owner: owner, Space: "space-1", Target: decoration.Target{Kind: kind, ID: id}, Surface: surface}
}

func subtitle(
	text string,
) runtime.Decoration {
	return runtime.DecorationSubtitle{Value: runtime.Subtitle{Segments: []runtime.Segment{{Text: text, Tone: runtime.ToneMuted}}, Priority: 3}}
}

func TestDecorationsSetThenGetRoundTripsEveryKind(t *testing.T) {
	tests := []struct {
		name    string
		target  runtime.Target
		surface string
		items   []runtime.Decoration
	}{
		{name: "subtitle", target: runtime.TargetFolder{Value: "repo-1"}, surface: "row.subtitle", items: []runtime.Decoration{subtitle("main")}},
		{name: "badge", target: runtime.TargetFolder{Value: "repo-1"}, surface: "row.badges", items: []runtime.Decoration{runtime.DecorationBadge{Value: runtime.Badge{Text: ptr("M"), Tone: runtime.ToneWarning}}}},
		{name: "chip", target: runtime.TargetThread{Value: "t1"}, surface: "thread-header.chips", items: []runtime.Decoration{runtime.DecorationChip{Value: runtime.Chip{Icon: ptr("pr"), Segments: []runtime.Segment{{Text: "+3"}}}}}},
		{name: "notice", target: runtime.TargetThread{Value: "t1"}, surface: "thread.notices", items: []runtime.Decoration{runtime.DecorationNotice{Value: runtime.Notice{Text: "Failed", Tone: runtime.ToneNegative, Params: []runtime.Tuple2[string, string]{{F0: "branch", F1: "x"}}}}}},
		{name: "actions", target: runtime.TargetSpace{Value: "space-1"}, surface: "space.actions", items: []runtime.Decoration{runtime.DecorationActions{Value: []runtime.ActionState{{Id: "import", Enabled: true, Checked: ptr(false)}}}}},
		{name: "panel", target: runtime.TargetPanel{Value: "changes"}, surface: "row.subtitle", items: []runtime.Decoration{subtitle("x")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newDecorationRig()

			set, err := rig.imports.Set(callContext(), tt.target, tt.surface, tt.items)
			require.NoError(t, err)
			require.False(t, set.Failed, "%v", set.Err)
			got, err := rig.imports.Get(callContext(), tt.target, tt.surface)

			require.NoError(t, err)
			require.Equal(t, tt.items, got)
		})
	}
}

func TestDecorationsSetKeysByOwnerSpaceTargetAndSurface(t *testing.T) {
	rig := newDecorationRig()

	_, err := rig.imports.Set(callContext(), runtime.TargetFile{Value: runtime.Tuple2[string, string]{F0: "space-1", F1: "/src/a.go"}}, "row.badges", []runtime.Decoration{runtime.DecorationBadge{Value: runtime.Badge{Text: ptr("A")}}})

	require.NoError(t, err)
	require.Contains(t, rig.store.items, rowKey(decoration.TargetFile, "/src/a.go", "row.badges"))
}

func TestDecorationsClear(t *testing.T) {
	tests := []struct {
		name   string
		open   func() context.Context
		failed bool
		left   int
	}{
		{name: "drops what was pushed", open: callContext, left: 0},
		{name: "outside a call it fails", open: context.Background, failed: true, left: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newDecorationRig()
			rig.store.items[rowKey(decoration.TargetFolder, "repo-1", "row.subtitle")] = []decoration.Item{{Kind: decoration.KindSubtitle, Data: []byte(`{}`)}}

			result, err := rig.imports.Clear(tt.open(), runtime.TargetFolder{Value: "repo-1"}, "row.subtitle")

			require.NoError(t, err)
			require.Equal(t, tt.failed, result.Failed)
			require.Len(t, rig.store.items, tt.left)
		})
	}
}

func TestDecorationsGetOfWhatCannotExistIsEmpty(t *testing.T) {
	tests := []struct {
		name   string
		target runtime.Target
	}{
		{name: "a file in another space", target: runtime.TargetFile{Value: runtime.Tuple2[string, string]{F0: "other-space", F1: "/a"}}},
		{name: "nothing was pushed", target: runtime.TargetFolder{Value: "repo-1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := newDecorationRig().imports.Get(callContext(), tt.target, "row.subtitle")

			require.NoError(t, err)
			require.Empty(t, got)
		})
	}
}

func TestDecorationsSurfaceStoreFailures(t *testing.T) {
	boom := errors.New("disk")
	rig := newDecorationRig()
	rig.store.failure = boom

	set, setErr := rig.imports.Set(callContext(), runtime.TargetFolder{Value: "repo-1"}, "row.subtitle", []runtime.Decoration{subtitle("x")})
	_, getErr := rig.imports.Get(callContext(), runtime.TargetFolder{Value: "repo-1"}, "row.subtitle")
	cleared, clearErr := rig.imports.Clear(callContext(), runtime.TargetFolder{Value: "repo-1"}, "row.subtitle")

	require.NoError(t, setErr)
	require.True(t, set.Failed)
	require.ErrorIs(t, getErr, boom)
	require.NoError(t, clearErr)
	require.True(t, cleared.Failed)
}

func TestDecorationsSetReportsTheStoreQuotaAsFull(t *testing.T) {
	rig := newDecorationRig()
	rig.store.failure = model.ErrFull

	result, err := rig.imports.Set(callContext(), runtime.TargetFolder{Value: "repo-1"}, "row.subtitle", []runtime.Decoration{subtitle("x")})

	require.NoError(t, err)
	require.Equal(t, runtime.ErrorFull{}, result.Err)
}
