package folder_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
)

func TestUpsertsSendTheSpecInTheSpaceGuardedByTheRevision(t *testing.T) {
	source := &folders{}
	spec := record.Spec{
		Key:   "repo:/r",
		Path:  pointerTo("/r"),
		Style: record.Style{Font: record.FontText, Label: "r", TitleFrom: record.TitleFromThread},
		State: record.State{Phase: record.PhaseReady},
	}
	stored, err := wire.NewUpserts(source).Upsert("space", spec, 7)
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}
	wantSpec := hostfolder.Spec{
		SpaceID: "space",
		Key:     "repo:/r",
		Path:    pointerTo("/r"),
		Style:   hostfolder.Style{Font: hostfolder.FontText, Label: "r", TitleFrom: hostfolder.TitleFromThread},
		State:   hostfolder.State{Phase: hostfolder.PhaseReady},
	}
	if !reflect.DeepEqual(source.upserted, []hostfolder.Spec{wantSpec}) || *source.revisions[0] != 7 {
		t.Fatalf("sent %+v revisions %v", source.upserted, source.revisions)
	}
	want := store.Stored{ID: "id-1", Rev: 8, Spec: spec}
	if !reflect.DeepEqual(stored, want) {
		t.Fatalf("stored = %+v, want %+v", stored, want)
	}
}

func TestUpsertsReturnHostFailure(t *testing.T) {
	boom := errors.New("boom")
	_, err := wire.NewUpserts(&folders{failure: boom}).Upsert("space", record.Spec{}, 1)
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want %v", err, boom)
	}
}

func TestUpsertsOfANewFolderHoldNoRevision(t *testing.T) {
	source := &folders{}
	if _, err := wire.NewUpserts(source).Upsert("space", record.Spec{Key: "repo:/r"}, 0); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if len(source.revisions) != 1 || source.revisions[0] != nil {
		t.Fatalf("revisions = %v, want one nil", source.revisions)
	}
}
