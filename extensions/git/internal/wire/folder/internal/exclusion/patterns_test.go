package exclusion_test

import (
	"errors"
	"reflect"
	"testing"

	domainfailure "github.com/char2cs/crowbar/extensions/git/internal/folder/failure"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/exclusion"
)

func TestPatternsPushToTheFolder(t *testing.T) {
	source := &folders{}
	if err := exclusion.NewPatterns(source).SetIgnorePatterns("space", "k", []string{"a", "b"}); err != nil {
		t.Fatalf("push: %v", err)
	}
	want := []patternPush{{space: "space", key: "k", patterns: []string{"a", "b"}}}
	if !reflect.DeepEqual(source.pushed, want) {
		t.Fatalf("pushed = %+v, want %+v", source.pushed, want)
	}
}

type refusalCase struct {
	name    string
	failure error
	refused bool
}

func (tc refusalCase) run(t *testing.T) {
	err := exclusion.NewPatterns(&folders{failure: tc.failure}).SetIgnorePatterns("space", "k", nil)
	var refusal domainfailure.RefusedError
	if err == nil || errors.As(err, &refusal) != tc.refused {
		t.Fatalf("err = %v, refused want %v", err, tc.refused)
	}
	if tc.refused && refusal.Reason != "no" {
		t.Fatalf("reason = %q", refusal.Reason)
	}
}

func TestPatternsMapDenialsToRefusals(t *testing.T) {
	cases := []refusalCase{
		{"refused", denied(problem.KindRefused), true},
		{"needs approval", denied(problem.KindNeedsApproval), true},
		{"failed", denied(problem.KindFailed), false},
		{"plain", errors.New("boom"), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type folders struct {
	listed    []domainfolder.Folder
	upserted  []domainfolder.Spec
	revisions []*uint64
	removed   []removal
	pushed    []patternPush
	failure   error
}

func (f *folders) List(space string) (
	listed []domainfolder.Folder,
	err error,
) {
	return f.listed, f.failure
}

func (f *folders) Upsert(
	spec domainfolder.Spec,
	expectedRev *uint64,
) (
	folder domainfolder.Folder,
	err error,
) {
	f.upserted = append(f.upserted, spec)
	f.revisions = append(f.revisions, expectedRev)
	var held uint64
	if expectedRev != nil {
		held = *expectedRev
	}
	return domainfolder.Folder{Spec: spec, ID: "id-1", Rev: held + 1}, f.failure
}

func (f *folders) Remove(
	space string,
	key string,
) error {
	f.removed = append(f.removed, removal{space: space, key: key})
	return f.failure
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

func denied(kind problem.ErrorKind) error {
	return problem.Error{Kind: kind, Message: "no"}
}

type removal struct {
	space string
	key   string
}
