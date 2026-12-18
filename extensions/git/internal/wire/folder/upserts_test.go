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

func TestUpsertsSendTheSpecInTheSpaceGuardedByTheRevision(t *testing.T) {
	source := &folders{}
	specValue := folder.Spec{
		Key:   "repo:/r",
		Path:  pointerTo("/r"),
		Style: folder.Style{Font: folder.FontText, Label: "r", TitleFrom: folder.TitleFromThread},
		State: folder.State{Phase: folder.PhaseReady},
	}
	stored, err := wire.NewUpserts(source).Upsert("space", specValue, 7)
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}
	wantSpec := spec.Spec{
		SpaceID: "space",
		Key:     "repo:/r",
		Path:    pointerTo("/r"),
		Style:   style.Style{Font: style.FontText, Label: "r", TitleFrom: style.TitleFromThread},
		State:   spec.State{Phase: spec.PhaseReady},
	}
	if !reflect.DeepEqual(source.upserted, []spec.Spec{wantSpec}) || *source.revisions[0] != 7 {
		t.Fatalf("sent %+v revisions %v", source.upserted, source.revisions)
	}
	want := folder.Stored{ID: "id-1", Rev: 8, Spec: specValue}
	if !reflect.DeepEqual(stored, want) {
		t.Fatalf("stored = %+v, want %+v", stored, want)
	}
}

func TestUpsertsReturnHostFailure(t *testing.T) {
	boom := errors.New("boom")
	_, err := wire.NewUpserts(&folders{failure: boom}).Upsert("space", folder.Spec{}, 1)
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want %v", err, boom)
	}
}

func TestUpsertsOfANewFolderHoldNoRevision(t *testing.T) {
	source := &folders{}
	if _, err := wire.NewUpserts(source).Upsert("space", folder.Spec{Key: "repo:/r"}, 0); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if len(source.revisions) != 1 || source.revisions[0] != nil {
		t.Fatalf("revisions = %v, want one nil", source.revisions)
	}
}
