package folder_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
)

func TestListingDecodesEveryFolderOfTheSpace(t *testing.T) {
	source := &folders{listed: []spec.Folder{{
		ID:       "f1",
		Rev:      4,
		Detached: true,
		Spec: spec.Spec{
			SpaceID:   "space",
			Key:       "repo:/r/wt:/w",
			Parent:    pointerTo("repo:/r"),
			Path:      pointerTo("/w"),
			Style:     style.Style{Icon: "i", Font: style.FontMono, Label: "feat", Subtext: pointerTo("s"), TitleFrom: style.TitleFromLabel, View: pointerTo("v")},
			State:     spec.State{Phase: spec.PhaseBusy, Detail: "setting up"},
			ForThread: pointerTo("t1"),
		},
	}}}
	want := []folder.Stored{{
		ID:       "f1",
		Rev:      4,
		Detached: true,
		Spec: folder.Spec{
			Key:       "repo:/r/wt:/w",
			Parent:    pointerTo("repo:/r"),
			Path:      pointerTo("/w"),
			Style:     folder.Style{Icon: "i", Font: folder.FontMono, Label: "feat", Subtext: pointerTo("s"), TitleFrom: folder.TitleFromLabel, View: pointerTo("v")},
			State:     folder.State{Phase: folder.PhaseBusy, Detail: "setting up"},
			ForThread: pointerTo("t1"),
		},
	}}
	got, err := wire.NewListing(source).List("space")
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v err=%v, want %+v", got, err, want)
	}
}

func TestListingReturnsHostFailure(t *testing.T) {
	boom := errors.New("boom")
	_, err := wire.NewListing(&folders{failure: boom}).List("space")
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want %v", err, boom)
	}
}
