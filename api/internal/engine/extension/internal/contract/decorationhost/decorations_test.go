package decorationhost_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/decorationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type memoryDecorations struct {
	items   map[subject.Key][]stored.Item
	failure error
}

func (m *memoryDecorations) Get(
	_ context.Context,
	key subject.Key,
) (
	[]stored.Item,
	error,
) {
	return m.items[key], m.failure
}

func (m *memoryDecorations) Set(
	_ context.Context,
	key subject.Key,
	items []stored.Item,
) error {
	m.items[key] = items
	return m.failure
}

func (m *memoryDecorations) Clear(
	_ context.Context,
	key subject.Key,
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
	imports *decorationhost.Decorations
}

func newDecorationRig() (
	rig *decorationRig,
) {
	rig = &decorationRig{
		store: &memoryDecorations{items: map[subject.Key][]stored.Item{}},
		folders: &memoryFolders{owned: []folder.Folder{
			{ID: "repo-1", Path: "/src/crowbar"},
			{ID: "no-path"},
		}},
		cover: &fakeCover{paths: map[string]bool{"/src/crowbar": true}},
	}
	rig.imports = decorationhost.NewDecorations(owner, decorationhost.DecorationsPorts{
		Store:   rig.store,
		Folders: rig.folders,
		Cover:   rig.cover,
		Panels:  ownedPanels{"changes": true},
	})
	return rig
}

func rowKey(
	kind subject.TargetKind,
	id string,
	surface string,
) subject.Key {
	return subject.Key{Owner: owner, Space: "space-1", Target: subject.Target{Kind: kind, ID: id}, Surface: surface}
}

func subtitle(
	text string,
) wittypes.Decoration {
	return wittypes.DecorationSubtitle{Value: wittypes.Subtitle{Segments: []wittypes.Segment{{Text: text, Tone: wittypes.ToneMuted}}, Priority: 3}}
}

func TestDecorationsSetThenGetRoundTripsEveryKind(t *testing.T) {
	tests := []struct {
		name    string
		target  wittypes.Target
		surface string
		items   []wittypes.Decoration
	}{
		{name: "subtitle", target: wittypes.TargetFolder{Value: "repo-1"}, surface: "row.subtitle", items: []wittypes.Decoration{subtitle("main")}},
		{name: "badge", target: wittypes.TargetFolder{Value: "repo-1"}, surface: "row.badges", items: []wittypes.Decoration{wittypes.DecorationBadge{Value: wittypes.Badge{Text: ptr("M"), Tone: wittypes.ToneWarning}}}},
		{name: "chip", target: wittypes.TargetThread{Value: "t1"}, surface: "thread-header.chips", items: []wittypes.Decoration{wittypes.DecorationChip{Value: wittypes.Chip{Icon: ptr("pr"), Segments: []wittypes.Segment{{Text: "+3"}}}}}},
		{name: "notice", target: wittypes.TargetThread{Value: "t1"}, surface: "thread.notices", items: []wittypes.Decoration{wittypes.DecorationNotice{Value: wittypes.Notice{Text: "Failed", Tone: wittypes.ToneNegative, Params: []witabi.Tuple2[string, string]{{F0: "branch", F1: "x"}}}}}},
		{name: "actions", target: wittypes.TargetSpace{Value: "space-1"}, surface: "space.actions", items: []wittypes.Decoration{wittypes.DecorationActions{Value: []wittypes.ActionState{{Id: "import", Enabled: true, Checked: ptr(false)}}}}},
		{name: "panel", target: wittypes.TargetPanel{Value: "changes"}, surface: "row.subtitle", items: []wittypes.Decoration{subtitle("x")}},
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

	_, err := rig.imports.Set(callContext(), wittypes.TargetFile{Value: witabi.Tuple2[string, string]{F0: "space-1", F1: "/src/a.go"}}, "row.badges", []wittypes.Decoration{wittypes.DecorationBadge{Value: wittypes.Badge{Text: ptr("A")}}})

	require.NoError(t, err)
	require.Contains(t, rig.store.items, rowKey(subject.TargetFile, "/src/a.go", "row.badges"))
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
			rig.store.items[rowKey(subject.TargetFolder, "repo-1", "row.subtitle")] = []stored.Item{{Kind: subject.KindSubtitle, Data: []byte(`{}`)}}

			result, err := rig.imports.Clear(tt.open(), wittypes.TargetFolder{Value: "repo-1"}, "row.subtitle")

			require.NoError(t, err)
			require.Equal(t, tt.failed, result.Failed)
			require.Len(t, rig.store.items, tt.left)
		})
	}
}

func TestDecorationsGetOfWhatCannotExistIsEmpty(t *testing.T) {
	tests := []struct {
		name   string
		target wittypes.Target
	}{
		{name: "a file in another space", target: wittypes.TargetFile{Value: witabi.Tuple2[string, string]{F0: "other-space", F1: "/a"}}},
		{name: "nothing was pushed", target: wittypes.TargetFolder{Value: "repo-1"}},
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

	set, setErr := rig.imports.Set(callContext(), wittypes.TargetFolder{Value: "repo-1"}, "row.subtitle", []wittypes.Decoration{subtitle("x")})
	_, getErr := rig.imports.Get(callContext(), wittypes.TargetFolder{Value: "repo-1"}, "row.subtitle")
	cleared, clearErr := rig.imports.Clear(callContext(), wittypes.TargetFolder{Value: "repo-1"}, "row.subtitle")

	require.NoError(t, setErr)
	require.True(t, set.Failed)
	require.ErrorIs(t, getErr, boom)
	require.NoError(t, clearErr)
	require.True(t, cleared.Failed)
}

func TestDecorationsSetReportsTheStoreQuotaAsFull(t *testing.T) {
	rig := newDecorationRig()
	rig.store.failure = ceiling.ErrFull

	result, err := rig.imports.Set(callContext(), wittypes.TargetFolder{Value: "repo-1"}, "row.subtitle", []wittypes.Decoration{subtitle("x")})

	require.NoError(t, err)
	require.Equal(t, wittypes.ErrorFull{}, result.Err)
}
