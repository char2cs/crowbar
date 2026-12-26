package badge_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	surface "github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	ignorebadge "github.com/char2cs/crowbar/extensions/git/internal/ignore/badge"

	"go.bytecodealliance.org/cm"

	witdecorations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/decorations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/ignore/internal/badge"
)

type outcome = cm.Result[witdecorations.Error, struct{}, witdecorations.Error]

type shown struct {
	target  witdecorations.Target
	surface string
	items   []witdecorations.Decoration
}

type screen struct {
	sets    []shown
	clears  []shown
	failure *types.Error
}

func (s *screen) imports() surface.Imports {
	return surface.Imports{
		Release: handover.Free,
		Set: func(
			target witdecorations.Target,
			surfaceName string,
			items cm.List[witdecorations.Decoration],
		) outcome {
			s.sets = append(s.sets, shown{target: target, surface: surfaceName, items: items.Slice()})
			return s.settle()
		},
		Clear: func(
			target witdecorations.Target,
			surfaceName string,
		) outcome {
			s.clears = append(s.clears, shown{target: target, surface: surfaceName})
			return s.settle()
		},
	}
}

func (s *screen) settle() outcome {
	if s.failure != nil {
		return cm.Err[outcome](*s.failure)
	}
	return cm.OK[outcome](struct{}{})
}

func repoFolders() *folders {
	return &folders{listed: []spec.Folder{{ID: "f1", Spec: spec.Spec{Key: "repo:/r"}}}}
}

func TestBadgesSetShowsTheWarningOnTheRepoRow(t *testing.T) {
	display := &screen{}
	badges := badge.NewBadges(repoFolders(), display.imports())
	mark := ignorebadge.Badge{Icon: ignorebadge.IconWarning, Tone: ignorebadge.ToneNegative, Tooltip: "too many patterns"}
	if err := badges.Set("space", "repo:/r", mark); err != nil {
		t.Fatalf("set: %v", err)
	}
	wantItem := types.DecorationBadge(types.Badge{
		Icon:    cm.Some("warning"),
		Text:    cm.None[string](),
		Tone:    types.ToneNegative,
		Tooltip: cm.Some("too many patterns"),
	})
	want := []shown{{target: types.TargetFolder("f1"), surface: "row.badges", items: []witdecorations.Decoration{wantItem}}}
	if !reflect.DeepEqual(display.sets, want) {
		t.Fatalf("sets = %+v, want %+v", display.sets, want)
	}
}

func TestBadgesClearRemovesTheRowBadges(t *testing.T) {
	display := &screen{}
	if err := badge.NewBadges(repoFolders(), display.imports()).Clear("space", "repo:/r"); err != nil {
		t.Fatalf("clear: %v", err)
	}
	want := []shown{{target: types.TargetFolder("f1"), surface: "row.badges"}}
	if !reflect.DeepEqual(display.clears, want) {
		t.Fatalf("clears = %+v, want %+v", display.clears, want)
	}
}

type badgeFailureCase struct {
	name    string
	folders *folders
	display *screen
	kind    problem.ErrorKind
}

func (tc badgeFailureCase) check(
	t *testing.T,
	err error,
) {
	t.Helper()
	var host problem.Error
	hostFailed := errors.As(err, &host) && host.Kind == tc.kind
	unexpected := tc.kind != "" && !hostFailed
	if err == nil || unexpected {
		t.Fatalf("err = %v, want kind %q", err, tc.kind)
	}
}

func (tc badgeFailureCase) run(t *testing.T) {
	badges := badge.NewBadges(tc.folders, tc.display.imports())
	tc.check(t, badges.Set("space", "repo:/r", ignorebadge.Badge{}))
	tc.check(t, badges.Clear("space", "repo:/r"))
}

func TestBadgesFailWhenTheFolderOrTheHostFails(t *testing.T) {
	failure := types.ErrorFull()
	cases := []badgeFailureCase{
		{"unknown folder", &folders{}, &screen{}, ""},
		{"listing fails", &folders{failure: errors.New("boom")}, &screen{}, ""},
		{"host fails", repoFolders(), &screen{failure: &failure}, problem.KindFull},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type folders struct {
	listed  []spec.Folder
	pushed  []patternPush
	failure error
}

func (f *folders) List(space string) (
	listed []spec.Folder,
	err error,
) {
	return f.listed, f.failure
}

func (f *folders) SetIgnorePatterns(
	space string,
	key string,
	patterns []string,
) error {
	f.pushed = append(f.pushed, patternPush{space: space, key: key, patterns: patterns})
	return f.failure
}

type patternPush struct {
	space    string
	key      string
	patterns []string
}
