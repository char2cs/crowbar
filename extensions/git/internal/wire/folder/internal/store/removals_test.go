package store_test

import (
	"errors"
	"reflect"
	"testing"

	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"

	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/store"
)

func TestRemovalsRemoveTheKeyFromTheSpace(t *testing.T) {
	source := &folders{}
	if err := store.NewRemovals(source).Remove("space", "repo:/r"); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if want := []removal{{space: "space", key: "repo:/r"}}; !reflect.DeepEqual(source.removed, want) {
		t.Fatalf("removed = %+v, want %+v", source.removed, want)
	}
}

func TestRemovalsReturnHostFailure(t *testing.T) {
	boom := errors.New("boom")
	if err := store.NewRemovals(&folders{failure: boom}).Remove("space", "k"); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want %v", err, boom)
	}
}

type folders struct {
	listed    []spec.Folder
	upserted  []spec.Spec
	revisions []*uint64
	removed   []removal
	pushed    []patternPush
	failure   error
}

func (f *folders) List(space string) (
	listed []spec.Folder,
	err error,
) {
	return f.listed, f.failure
}

func (f *folders) Upsert(
	item spec.Spec,
	expectedRev *uint64,
) (
	folder spec.Folder,
	err error,
) {
	f.upserted = append(f.upserted, item)
	f.revisions = append(f.revisions, expectedRev)
	var held uint64
	if expectedRev != nil {
		held = *expectedRev
	}
	return spec.Folder{Spec: item, ID: "id-1", Rev: held + 1}, f.failure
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

type removal struct {
	space string
	key   string
}

type patternPush struct {
	space    string
	key      string
	patterns []string
}
