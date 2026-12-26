package decorationhost_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestDecorationsItemKindFollowsTheVariant(t *testing.T) {
	tests := []struct {
		name string
		item wittypes.Decoration
		kind subject.Kind
		surf string
	}{
		{name: "subtitle", item: subtitle("a"), kind: subject.KindSubtitle, surf: "row.subtitle"},
		{name: "badge", item: wittypes.DecorationBadge{Value: wittypes.Badge{Text: ptr("M")}}, kind: subject.KindBadge, surf: "row.badges"},
		{name: "chip", item: wittypes.DecorationChip{}, kind: subject.KindChip, surf: "thread-header.chips"},
		{name: "notice", item: wittypes.DecorationNotice{}, kind: subject.KindNotice, surf: "thread.notices"},
		{name: "actions", item: wittypes.DecorationActions{}, kind: subject.KindActions, surf: "composer.actions"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newDecorationRig()

			result, err := rig.imports.Set(callContext(), wittypes.TargetThread{Value: "t1"}, tt.surf, []wittypes.Decoration{tt.item})

			require.NoError(t, err)
			require.False(t, result.Failed, "%v", result.Err)
			kept := rig.store.items[rowKey(subject.TargetThread, "t1", tt.surf)]
			require.Len(t, kept, 1)
			require.Equal(t, tt.kind, kept[0].Kind)
		})
	}
}

func TestDecorationsItemRejectsAnUnknownVariant(t *testing.T) {
	rig := newDecorationRig()

	result, err := rig.imports.Set(callContext(), wittypes.TargetFolder{Value: "repo-1"}, "row.subtitle", []wittypes.Decoration{nil})

	require.NoError(t, err)
	require.IsType(t, wittypes.ErrorInvalid{}, result.Err)
}

func TestDecorationsGetRejectsAStoredItemItCannotRead(t *testing.T) {
	tests := []struct {
		name string
		item stored.Item
	}{
		{name: "unknown kind", item: stored.Item{Kind: "mystery", Data: []byte(`{}`)}},
		{name: "unreadable data", item: stored.Item{Kind: subject.KindSubtitle, Data: []byte(`[`)}},
		{name: "unknown tone", item: stored.Item{Kind: subject.KindBadge, Data: []byte(`{"tone":"loud"}`)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newDecorationRig()
			rig.store.items[rowKey(subject.TargetFolder, "repo-1", "row.subtitle")] = []stored.Item{tt.item}

			_, err := rig.imports.Get(callContext(), wittypes.TargetFolder{Value: "repo-1"}, "row.subtitle")

			require.Error(t, err)
		})
	}
}

func segments(
	values ...wittypes.Segment,
) []wittypes.Segment {
	return append([]wittypes.Segment{}, values...)
}

func pairs(
	values ...witabi.Tuple2[string, string],
) []witabi.Tuple2[string, string] {
	return append([]witabi.Tuple2[string, string]{}, values...)
}

func TestDecorationsItemIsStoredAsTheClientsReadIt(t *testing.T) {
	param := witabi.Tuple2[string, string]{F0: "name", F1: "value"}
	folder := wittypes.TargetFolder{Value: "repo-1"}
	thread := wittypes.TargetThread{Value: "t1"}
	tests := []struct {
		name    string
		target  wittypes.Target
		surface string
		item    wittypes.Decoration
		want    string
	}{
		{
			name:    "subtitle with everything",
			target:  thread,
			surface: "row.subtitle",
			item: wittypes.DecorationSubtitle{Value: wittypes.Subtitle{
				Segments: segments(wittypes.Segment{Text: "main", Tone: wittypes.ToneMuted, Mono: true}),
				Priority: 2,
			}},
			want: `{"segments":[{"text":"main","tone":"muted","mono":true}],"priority":2}`,
		},
		{
			name:    "subtitle with nothing",
			target:  thread,
			surface: "row.subtitle",
			item:    wittypes.DecorationSubtitle{Value: wittypes.Subtitle{Segments: segments()}},
			want:    `{"segments":[],"priority":0}`,
		},
		{
			name:    "badge with everything",
			target:  folder,
			surface: "row.badges",
			item: wittypes.DecorationBadge{Value: wittypes.Badge{
				Icon:    ptr("lock"),
				Text:    ptr("M"),
				Tone:    wittypes.ToneWarning,
				Tooltip: ptr("Modified"),
				Lead:    true,
				Compact: true,
			}},
			want: `{"icon":"lock","text":"M","tone":"warning","tooltip":"Modified","lead":true,"compact":true}`,
		},
		{
			name:    "badge with nothing",
			target:  thread,
			surface: "row.badges",
			item:    wittypes.DecorationBadge{},
			want:    `{"tone":"neutral","lead":false,"compact":false}`,
		},
		{
			name:    "chip with everything",
			target:  thread,
			surface: "thread-header.chips",
			item: wittypes.DecorationChip{Value: wittypes.Chip{
				Icon:     ptr("branch"),
				Segments: segments(wittypes.Segment{Text: "+1", Tone: wittypes.TonePositive}, wittypes.Segment{Text: "-2", Tone: wittypes.ToneNegative}),
				Tooltip:  ptr("Changes"),
				Action:   ptr("git.openReview"),
			}},
			want: `{"icon":"branch","segments":[{"text":"+1","tone":"positive","mono":false},{"text":"-2","tone":"negative","mono":false}],"tooltip":"Changes","action":"git.openReview"}`,
		},
		{
			name:    "chip with nothing",
			target:  thread,
			surface: "thread-header.chips",
			item:    wittypes.DecorationChip{Value: wittypes.Chip{Segments: segments()}},
			want:    `{"segments":[]}`,
		},
		{
			name:    "notice with everything",
			target:  thread,
			surface: "thread.notices",
			item: wittypes.DecorationNotice{Value: wittypes.Notice{
				Text:   "moved",
				Tone:   wittypes.ToneAccent,
				Action: ptr("git.openReview"),
				TurnId: ptr("turn-1"),
				Params: pairs(param),
			}},
			want: `{"text":"moved","tone":"accent","action":"git.openReview","turnId":"turn-1","params":{"name":"value"}}`,
		},
		{
			name:    "notice with nothing",
			target:  thread,
			surface: "thread.notices",
			item:    wittypes.DecorationNotice{Value: wittypes.Notice{Text: "x", Params: pairs()}},
			want:    `{"text":"x","tone":"neutral","params":{}}`,
		},
		{
			name:    "actions with everything",
			target:  thread,
			surface: "composer.actions",
			item: wittypes.DecorationActions{Value: []wittypes.ActionState{{
				Id:      "git.x",
				Enabled: true,
				Checked: ptr(true),
				Label:   ptr("Lock"),
				Tooltip: ptr("Lock it"),
				Params:  pairs(param),
			}}},
			want: `[{"id":"git.x","enabled":true,"checked":true,"label":"Lock","tooltip":"Lock it","params":[["name","value"]]}]`,
		},
		{
			name:    "actions with nothing",
			target:  thread,
			surface: "composer.actions",
			item:    wittypes.DecorationActions{Value: []wittypes.ActionState{{Id: "git.x", Params: pairs()}}},
			want:    `[{"id":"git.x","enabled":false,"params":[]}]`,
		},
		{
			name:    "no actions",
			target:  thread,
			surface: "composer.actions",
			item:    wittypes.DecorationActions{Value: []wittypes.ActionState{}},
			want:    `[]`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newDecorationRig()

			result, err := rig.imports.Set(callContext(), tt.target, tt.surface, []wittypes.Decoration{tt.item})
			require.NoError(t, err)
			require.False(t, result.Failed, "%v", result.Err)
			got, err := rig.imports.Get(callContext(), tt.target, tt.surface)
			require.NoError(t, err)

			kept := rig.store.items[firstKey(rig.store)]
			require.Len(t, kept, 1)
			require.Equal(t, tt.want, string(kept[0].Data))
			require.Equal(t, []wittypes.Decoration{tt.item}, got)
		})
	}
}

func TestDecorationsNoticeParamsAreGivenBackSortedByName(t *testing.T) {
	unsorted := pairs(witabi.Tuple2[string, string]{F0: "b", F1: "2"}, witabi.Tuple2[string, string]{F0: "a", F1: "1"}, witabi.Tuple2[string, string]{F0: "c", F1: "3"})
	sorted := pairs(witabi.Tuple2[string, string]{F0: "a", F1: "1"}, witabi.Tuple2[string, string]{F0: "b", F1: "2"}, witabi.Tuple2[string, string]{F0: "c", F1: "3"})
	rig := newDecorationRig()
	target := wittypes.TargetThread{Value: "t1"}
	item := wittypes.DecorationNotice{Value: wittypes.Notice{Text: "x", Params: unsorted}}

	result, err := rig.imports.Set(callContext(), target, "thread.notices", []wittypes.Decoration{item})
	require.NoError(t, err)
	require.False(t, result.Failed, "%v", result.Err)
	got, err := rig.imports.Get(callContext(), target, "thread.notices")

	require.NoError(t, err)
	require.Equal(t, []wittypes.Decoration{wittypes.DecorationNotice{Value: wittypes.Notice{Text: "x", Params: sorted}}}, got)
}

func fileTarget(
	path string,
) wittypes.Target {
	return wittypes.TargetFile{Value: witabi.Tuple2[string, string]{F0: "space-1", F1: path}}
}

func badge(
	value wittypes.Badge,
) []wittypes.Decoration {
	return []wittypes.Decoration{wittypes.DecorationBadge{Value: value}}
}

func TestDecorationsAdmitRules(t *testing.T) {
	dim := wittypes.Badge{Tone: wittypes.ToneMuted}
	tests := []struct {
		name      string
		target    wittypes.Target
		items     []wittypes.Decoration
		want      wittypes.Error
		uncovered bool
		surface   string
	}{
		{surface: "row.badges", name: "a lead badge on an owned folder", target: wittypes.TargetFolder{Value: "repo-1"}, items: badge(wittypes.Badge{Lead: true, Icon: ptr("lock")})},
		{surface: "row.badges", name: "a lead badge on a folder it does not own is invalid", target: wittypes.TargetFolder{Value: "user-folder"}, items: badge(wittypes.Badge{Lead: true, Icon: ptr("lock")}), want: wittypes.ErrorInvalid{Value: "a lead badge needs a folder this extension owns"}},
		{surface: "row.badges", name: "a lead badge on a thread is invalid", target: wittypes.TargetThread{Value: "t1"}, items: badge(wittypes.Badge{Lead: true, Icon: ptr("lock")}), want: wittypes.ErrorInvalid{Value: "a lead badge needs a folder this extension owns"}},
		{surface: "row.badges", name: "a dimming badge on a file under a covered owned path", target: fileTarget("/src/crowbar/node_modules/a.js"), items: badge(dim)},
		{surface: "row.badges", name: "a dimming badge on a file outside every owned path is refused", target: fileTarget("/elsewhere/a.js"), items: badge(dim), want: wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: "a dimming badge needs a file under an owned folder with an allocated or granted path"}}},
		{surface: "row.badges", name: "a dimming badge under an owned folder nothing covers is refused", target: fileTarget("/src/crowbar/a.js"), items: badge(dim), uncovered: true, want: wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: "a dimming badge needs a file under an owned folder with an allocated or granted path"}}},
		{surface: "row.badges", name: "a text badge on any file needs no path", target: fileTarget("/elsewhere/a.js"), items: badge(wittypes.Badge{Text: ptr("M")})},
		{surface: "row.badges", name: "a muted badge on a folder is plain", target: wittypes.TargetFolder{Value: "repo-1"}, items: badge(dim)},
		{surface: "row.subtitle", name: "one of its own panels", target: wittypes.TargetPanel{Value: "changes"}, items: []wittypes.Decoration{subtitle("x")}},
		{surface: "row.subtitle", name: "someone else's panel is invalid", target: wittypes.TargetPanel{Value: "foreign"}, items: []wittypes.Decoration{subtitle("x")}, want: wittypes.ErrorInvalid{Value: "panel foreign is not one of this extension's panels"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newDecorationRig()
			rig.cover.paths["/src/crowbar"] = !tt.uncovered

			result, err := rig.imports.Set(callContext(), tt.target, tt.surface, tt.items)

			require.NoError(t, err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.Equal(t, tt.want, result.Err)
		})
	}
}

func TestDecorationsTargetKinds(t *testing.T) {
	tests := []struct {
		name    string
		target  wittypes.Target
		surface string
		items   []wittypes.Decoration
		want    subject.Target
		failed  bool
	}{
		{name: "folder", target: wittypes.TargetFolder{Value: "f"}, surface: "row.subtitle", items: []wittypes.Decoration{subtitle("x")}, want: subject.Target{Kind: subject.TargetFolder, ID: "f"}},
		{name: "thread", target: wittypes.TargetThread{Value: "t"}, surface: "row.subtitle", items: []wittypes.Decoration{subtitle("x")}, want: subject.Target{Kind: subject.TargetThread, ID: "t"}},
		{name: "space", target: wittypes.TargetSpace{Value: "s"}, surface: "row.subtitle", items: []wittypes.Decoration{subtitle("x")}, want: subject.Target{Kind: subject.TargetSpace, ID: "s"}},
		{name: "file in the call's space", target: fileTarget("/a"), surface: "row.badges", items: badge(wittypes.Badge{Text: ptr("M")}), want: subject.Target{Kind: subject.TargetFile, ID: "/a"}},
		{name: "file in another space", target: wittypes.TargetFile{Value: witabi.Tuple2[string, string]{F0: "other", F1: "/a"}}, surface: "row.badges", items: badge(wittypes.Badge{Text: ptr("M")}), failed: true},
		{name: "unknown shape", surface: "row.subtitle", items: []wittypes.Decoration{subtitle("x")}, failed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newDecorationRig()

			result, err := rig.imports.Set(callContext(), tt.target, tt.surface, tt.items)

			require.NoError(t, err)
			require.Equal(t, tt.failed, result.Failed)
			require.Equal(t, !tt.failed, len(rig.store.items) == 1)
			require.Equal(t, tt.want, firstKey(rig.store).Target)
		})
	}
}

func firstKey(
	store *memoryDecorations,
) (
	key subject.Key,
) {
	for kept := range store.items {
		return kept
	}
	return key
}

func TestDecorationsOnlyDeclaredSurfaces(t *testing.T) {
	undeclared := func(surface string) wittypes.Error {
		return wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: "surface " + surface + " is not listed in contributes.decorations"}}
	}
	unknown := wittypes.ErrorInvalid{Value: "action git.nope is not declared"}
	chip := func(action *string) []wittypes.Decoration {
		return []wittypes.Decoration{wittypes.DecorationChip{Value: wittypes.Chip{Action: action}}}
	}
	notice := func(action *string) []wittypes.Decoration {
		return []wittypes.Decoration{wittypes.DecorationNotice{Value: wittypes.Notice{Text: "x", Action: action}}}
	}
	actions := []wittypes.Decoration{wittypes.DecorationActions{Value: []wittypes.ActionState{{Id: "git.x", Enabled: true}}}}
	thread := wittypes.TargetThread{Value: "t1"}
	tests := []struct {
		name     string
		target   wittypes.Target
		surface  string
		items    []wittypes.Decoration
		declared []string
		want     wittypes.Error
	}{
		{name: "undeclared subtitle", target: thread, surface: "row.subtitle", items: []wittypes.Decoration{subtitle("x")}, want: undeclared("row.subtitle")},
		{name: "undeclared badges", target: thread, surface: "row.badges", items: badge(wittypes.Badge{Text: new("M")}), want: undeclared("row.badges")},
		{name: "undeclared chips", target: thread, surface: "thread-header.chips", items: chip(nil), want: undeclared("thread-header.chips")},
		{name: "undeclared notices", target: thread, surface: "thread.notices", items: notice(nil), want: undeclared("thread.notices")},
		{name: "row actions need no entry", target: thread, surface: "row.actions", items: actions},
		{name: "space actions need no entry", target: wittypes.TargetSpace{Value: "s"}, surface: "space.actions", items: actions},
		{name: "composer actions need no entry", target: thread, surface: "composer.actions", items: actions},
		{name: "an empty set stays open", target: thread, surface: "row.badges"},
		{name: "chip with a named action", target: thread, surface: "thread-header.chips", declared: []string{"thread-header.chips"}, items: chip(new("git.openReview"))},
		{name: "chip with an unknown action", target: thread, surface: "thread-header.chips", declared: []string{"thread-header.chips"}, items: chip(new("git.nope")), want: unknown},
		{name: "notice with a named action", target: thread, surface: "thread.notices", declared: []string{"thread.notices"}, items: notice(new("git.openReview"))},
		{name: "notice with an unknown action", target: thread, surface: "thread.notices", declared: []string{"thread.notices"}, items: notice(new("git.nope")), want: unknown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newDecorationRig()
			rig.declared.surfaces = tt.declared

			result, err := rig.imports.Set(callContext(), tt.target, tt.surface, tt.items)

			require.NoError(t, err)
			require.Equal(t, tt.want, result.Err)
		})
	}
}

func TestDecorationsGetAndClearIgnoreDeclarations(t *testing.T) {
	rig := newDecorationRig()
	rig.declared.surfaces = nil

	cleared, err := rig.imports.Clear(callContext(), wittypes.TargetThread{Value: "t1"}, "row.badges")
	require.NoError(t, err)
	require.False(t, cleared.Failed)
	_, err = rig.imports.Get(callContext(), wittypes.TargetThread{Value: "t1"}, "row.badges")
	require.NoError(t, err)
}
