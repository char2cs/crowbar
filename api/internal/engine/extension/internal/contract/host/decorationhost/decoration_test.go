package decorationhost_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/decorationhost/decorationtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/foldertest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost/storagetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/facet"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func rowKey(
	kind subject.TargetKind,
	id string,
	surface string,
) subject.Key {
	return subject.Key{Owner: storagetest.Owner, Space: "space-1", Target: subject.Target{Kind: kind, ID: id}, Surface: surface}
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
		{name: "badge", target: runtime.TargetFolder{Value: "repo-1"}, surface: "row.badges", items: []runtime.Decoration{runtime.DecorationBadge{Value: runtime.Badge{Text: foldertest.Ptr("M"), Tone: runtime.ToneWarning}}}},
		{name: "chip", target: runtime.TargetThread{Value: "t1"}, surface: "thread-header.chips", items: []runtime.Decoration{runtime.DecorationChip{Value: runtime.Chip{Icon: foldertest.Ptr("pr"), Segments: []runtime.Segment{{Text: "+3"}}}}}},
		{name: "notice", target: runtime.TargetThread{Value: "t1"}, surface: "thread.notices", items: []runtime.Decoration{runtime.DecorationNotice{Value: runtime.Notice{Text: "Failed", Tone: runtime.ToneNegative, Params: []runtime.Tuple2[string, string]{{F0: "branch", F1: "x"}}}}}},
		{name: "actions", target: runtime.TargetSpace{Value: "space-1"}, surface: "space.actions", items: []runtime.Decoration{runtime.DecorationActions{Value: []runtime.ActionState{{Id: "import", Enabled: true, Checked: foldertest.Ptr(false)}}}}},
		{name: "panel", target: runtime.TargetPanel{Value: "changes"}, surface: "row.subtitle", items: []runtime.Decoration{subtitle("x")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := decorationtest.NewDecorationRig()

			set, err := rig.Imports.Set(storagetest.CallContext(), tt.target, tt.surface, tt.items)
			require.NoError(t, err)
			require.False(t, set.Failed, "%v", set.Err)
			got, err := rig.Imports.Get(storagetest.CallContext(), tt.target, tt.surface)

			require.NoError(t, err)
			require.Equal(t, tt.items, got)
		})
	}
}

func TestDecorationsSetKeysByOwnerSpaceTargetAndSurface(t *testing.T) {
	rig := decorationtest.NewDecorationRig()

	_, err := rig.Imports.Set(storagetest.CallContext(), runtime.TargetFile{Value: runtime.Tuple2[string, string]{F0: "space-1", F1: "/src/a.go"}}, "row.badges", []runtime.Decoration{runtime.DecorationBadge{Value: runtime.Badge{Text: foldertest.Ptr("A")}}})

	require.NoError(t, err)
	require.Contains(t, rig.Store.Items, rowKey(subject.TargetFile, "/src/a.go", "row.badges"))
}

func TestDecorationsClear(t *testing.T) {
	tests := []struct {
		name   string
		open   func() context.Context
		failed bool
		left   int
	}{
		{name: "drops what was pushed", open: storagetest.CallContext, left: 0},
		{name: "outside a call it fails", open: context.Background, failed: true, left: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := decorationtest.NewDecorationRig()
			rig.Store.Items[rowKey(subject.TargetFolder, "repo-1", "row.subtitle")] = []facet.Item{{Kind: facet.KindSubtitle, Data: []byte(`{}`)}}

			result, err := rig.Imports.Clear(tt.open(), runtime.TargetFolder{Value: "repo-1"}, "row.subtitle")

			require.NoError(t, err)
			require.Equal(t, tt.failed, result.Failed)
			require.Len(t, rig.Store.Items, tt.left)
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
			got, err := decorationtest.NewDecorationRig().Imports.Get(storagetest.CallContext(), tt.target, "row.subtitle")

			require.NoError(t, err)
			require.Empty(t, got)
		})
	}
}

func TestDecorationsSurfaceStoreFailures(t *testing.T) {
	boom := errors.New("disk")
	rig := decorationtest.NewDecorationRig()
	rig.Store.Failure = boom

	set, setErr := rig.Imports.Set(storagetest.CallContext(), runtime.TargetFolder{Value: "repo-1"}, "row.subtitle", []runtime.Decoration{subtitle("x")})
	_, getErr := rig.Imports.Get(storagetest.CallContext(), runtime.TargetFolder{Value: "repo-1"}, "row.subtitle")
	cleared, clearErr := rig.Imports.Clear(storagetest.CallContext(), runtime.TargetFolder{Value: "repo-1"}, "row.subtitle")

	require.NoError(t, setErr)
	require.True(t, set.Failed)
	require.ErrorIs(t, getErr, boom)
	require.NoError(t, clearErr)
	require.True(t, cleared.Failed)
}

func TestDecorationsSetReportsTheStoreQuotaAsFull(t *testing.T) {
	rig := decorationtest.NewDecorationRig()
	rig.Store.Failure = ceiling.ErrFull

	result, err := rig.Imports.Set(storagetest.CallContext(), runtime.TargetFolder{Value: "repo-1"}, "row.subtitle", []runtime.Decoration{subtitle("x")})

	require.NoError(t, err)
	require.Equal(t, runtime.ErrorFull{}, result.Err)
}

func fileTarget(
	path string,
) runtime.Target {
	return runtime.TargetFile{Value: runtime.Tuple2[string, string]{F0: "space-1", F1: path}}
}

func badge(
	value runtime.Badge,
) []runtime.Decoration {
	return []runtime.Decoration{runtime.DecorationBadge{Value: value}}
}

func TestDecorationsAdmitRules(t *testing.T) {
	dim := runtime.Badge{Tone: runtime.ToneMuted}
	tests := []struct {
		name      string
		target    runtime.Target
		items     []runtime.Decoration
		want      runtime.Error
		uncovered bool
		surface   string
	}{
		{surface: "row.badges", name: "a lead badge on an owned folder", target: runtime.TargetFolder{Value: "repo-1"}, items: badge(runtime.Badge{Lead: true, Icon: foldertest.Ptr("lock")})},
		{surface: "row.badges", name: "a lead badge on a folder it does not own is invalid", target: runtime.TargetFolder{Value: "user-folder"}, items: badge(runtime.Badge{Lead: true, Icon: foldertest.Ptr("lock")}), want: runtime.ErrorInvalid{Value: "a lead badge needs a folder this extension owns"}},
		{surface: "row.badges", name: "a lead badge on a thread is invalid", target: runtime.TargetThread{Value: "t1"}, items: badge(runtime.Badge{Lead: true, Icon: foldertest.Ptr("lock")}), want: runtime.ErrorInvalid{Value: "a lead badge needs a folder this extension owns"}},
		{surface: "row.badges", name: "a dimming badge on a file under a covered owned path", target: fileTarget("/src/crowbar/node_modules/a.js"), items: badge(dim)},
		{surface: "row.badges", name: "a dimming badge on a file outside every owned path is refused", target: fileTarget("/elsewhere/a.js"), items: badge(dim), want: runtime.ErrorDenied{Value: runtime.DenialRefused{Value: "a dimming badge needs a file under an owned folder with an allocated or granted path"}}},
		{surface: "row.badges", name: "a dimming badge under an owned folder nothing covers is refused", target: fileTarget("/src/crowbar/a.js"), items: badge(dim), uncovered: true, want: runtime.ErrorDenied{Value: runtime.DenialRefused{Value: "a dimming badge needs a file under an owned folder with an allocated or granted path"}}},
		{surface: "row.badges", name: "a text badge on any file needs no path", target: fileTarget("/elsewhere/a.js"), items: badge(runtime.Badge{Text: foldertest.Ptr("M")})},
		{surface: "row.badges", name: "a muted badge on a folder is plain", target: runtime.TargetFolder{Value: "repo-1"}, items: badge(dim)},
		{surface: "row.subtitle", name: "one of its own panels", target: runtime.TargetPanel{Value: "changes"}, items: []runtime.Decoration{subtitle("x")}},
		{surface: "row.subtitle", name: "someone else's panel is invalid", target: runtime.TargetPanel{Value: "foreign"}, items: []runtime.Decoration{subtitle("x")}, want: runtime.ErrorInvalid{Value: "panel foreign is not one of this extension's panels"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := decorationtest.NewDecorationRig()
			rig.Cover.Paths["/src/crowbar"] = !tt.uncovered

			result, err := rig.Imports.Set(storagetest.CallContext(), tt.target, tt.surface, tt.items)

			require.NoError(t, err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.Equal(t, tt.want, result.Err)
		})
	}
}
