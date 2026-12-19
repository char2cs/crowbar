package folder_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
)

func TestListingDecodesEveryFolderOfTheSpace(t *testing.T) {
	source := &folders{listed: []folder.Folder{{
		ID:       "f1",
		Rev:      4,
		Detached: true,
		Spec: folder.Spec{
			SpaceID:   "space",
			Key:       "repo:/r/wt:/w",
			Parent:    pointerTo("repo:/r"),
			Path:      pointerTo("/w"),
			Style:     folder.Style{Icon: "i", Font: folder.FontMono, Label: "feat", Subtext: pointerTo("s"), TitleFrom: folder.TitleFromLabel, View: pointerTo("v")},
			State:     folder.State{Phase: folder.PhaseBusy, Detail: "setting up"},
			ForThread: pointerTo("t1"),
		},
	}}}
	want := []store.Stored{{
		ID:       "f1",
		Rev:      4,
		Detached: true,
		Spec: record.Spec{
			Key:       "repo:/r/wt:/w",
			Parent:    pointerTo("repo:/r"),
			Path:      pointerTo("/w"),
			Style:     record.Style{Icon: "i", Font: record.FontMono, Label: "feat", Subtext: pointerTo("s"), TitleFrom: record.TitleFromLabel, View: pointerTo("v")},
			State:     record.State{Phase: record.PhaseBusy, Detail: "setting up"},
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
