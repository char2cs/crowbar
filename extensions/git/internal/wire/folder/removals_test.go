package folder_test

import (
	"errors"
	"reflect"
	"testing"

	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
)

func TestRemovalsRemoveTheKeyFromTheSpace(t *testing.T) {
	source := &folders{}
	if err := wire.NewRemovals(source).Remove("space", "repo:/r"); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if want := []removal{{space: "space", key: "repo:/r"}}; !reflect.DeepEqual(source.removed, want) {
		t.Fatalf("removed = %+v, want %+v", source.removed, want)
	}
}

func TestRemovalsReturnHostFailure(t *testing.T) {
	boom := errors.New("boom")
	if err := wire.NewRemovals(&folders{failure: boom}).Remove("space", "k"); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want %v", err, boom)
	}
}
