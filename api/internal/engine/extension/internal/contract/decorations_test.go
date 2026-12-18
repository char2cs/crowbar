package contract_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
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
	_ domain.ExtensionID,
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
) wit.Decoration {
	return wit.DecorationSubtitle{Value: wit.Subtitle{Segments: []wit.Segment{{Text: text, Tone: wit.ToneMuted}}, Priority: 3}}
}

func TestDecorationsSetThenGetRoundTripsEveryKind(t *testing.T) {
	tests := []struct {
		name    string
		target  wit.Target
		surface string
		items   []wit.Decoration
	}{
		{name: "subtitle", target: wit.TargetFolder{Value: "repo-1"}, surface: "row.subtitle", items: []wit.Decoration{subtitle("main")}},
		{name: "badge", target: wit.TargetFolder{Value: "repo-1"}, surface: "row.badges", items: []wit.Decoration{wit.DecorationBadge{Value: wit.Badge{Text: ptr("M"), Tone: wit.ToneWarning}}}},
		{name: "chip", target: wit.TargetThread{Value: "t1"}, surface: "thread-header.chips", items: []wit.Decoration{wit.DecorationChip{Value: wit.Chip{Icon: ptr("pr"), Segments: []wit.Segment{{Text: "+3"}}}}}},
		{name: "notice", target: wit.TargetThread{Value: "t1"}, surface: "thread.notices", items: []wit.Decoration{wit.DecorationNotice{Value: wit.Notice{Text: "Failed", Tone: wit.ToneNegative, Params: []wit.Tuple2[string, string]{{F0: "branch", F1: "x"}}}}}},
		{name: "actions", target: wit.TargetSpace{Value: "space-1"}, surface: "space.actions", items: []wit.Decoration{wit.DecorationActions{Value: []wit.ActionState{{Id: "import", Enabled: true, Checked: ptr(false)}}}}},
		{name: "panel", target: wit.TargetPanel{Value: "changes"}, surface: "row.subtitle", items: []wit.Decoration{subtitle("x")}},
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

	_, err := rig.imports.Set(callContext(), wit.TargetFile{Value: wit.Tuple2[string, string]{F0: "space-1", F1: "/src/a.go"}}, "row.badges", []wit.Decoration{wit.DecorationBadge{Value: wit.Badge{Text: ptr("A")}}})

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

			result, err := rig.imports.Clear(tt.open(), wit.TargetFolder{Value: "repo-1"}, "row.subtitle")

			require.NoError(t, err)
			require.Equal(t, tt.failed, result.Failed)
			require.Len(t, rig.store.items, tt.left)
		})
	}
}

func TestDecorationsGetOfWhatCannotExistIsEmpty(t *testing.T) {
	tests := []struct {
		name   string
		target wit.Target
	}{
		{name: "a file in another space", target: wit.TargetFile{Value: wit.Tuple2[string, string]{F0: "other-space", F1: "/a"}}},
		{name: "nothing was pushed", target: wit.TargetFolder{Value: "repo-1"}},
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

	set, setErr := rig.imports.Set(callContext(), wit.TargetFolder{Value: "repo-1"}, "row.subtitle", []wit.Decoration{subtitle("x")})
	_, getErr := rig.imports.Get(callContext(), wit.TargetFolder{Value: "repo-1"}, "row.subtitle")
	cleared, clearErr := rig.imports.Clear(callContext(), wit.TargetFolder{Value: "repo-1"}, "row.subtitle")

	require.NoError(t, setErr)
	require.True(t, set.Failed)
	require.ErrorIs(t, getErr, boom)
	require.NoError(t, clearErr)
	require.True(t, cleared.Failed)
}

func TestDecorationsSetReportsTheStoreQuotaAsFull(t *testing.T) {
	rig := newDecorationRig()
	rig.store.failure = model.ErrFull

	result, err := rig.imports.Set(callContext(), wit.TargetFolder{Value: "repo-1"}, "row.subtitle", []wit.Decoration{subtitle("x")})

	require.NoError(t, err)
	require.Equal(t, wit.ErrorFull{}, result.Err)
}
