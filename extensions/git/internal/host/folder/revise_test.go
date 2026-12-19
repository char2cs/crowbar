package folder_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	folderfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/spec"
)

func TestSetStateRewritesOnlyTheState(t *testing.T) {
	_, writer, reviser, host := folderfake.NewPort(t.TempDir())
	_, err := writer.Upsert(repoSpec("s1", "wt:/b"), nil)
	requireNoError(t, err)
	requireNoError(t, reviser.SetState("s1", "wt:/b", spec.State{Phase: spec.PhaseBusy, Detail: "Merging"}))
	stored, _ := host.Folders.Find("s1", "wt:/b")
	want := domainfolder.FolderState{Phase: domainfolder.PhaseBusy, Detail: "Merging"}
	if stored.Spec.State != want || stored.Rev != 2 {
		t.Fatalf("stored = %+v", stored)
	}
	if stored.Spec.Style.Label != "wt:/b" {
		t.Fatalf("style = %+v", stored.Spec.Style)
	}
}

func TestMoveRewritesOnlyTheParent(t *testing.T) {
	_, writer, reviser, host := folderfake.NewPort(t.TempDir())
	_, err := writer.Upsert(repoSpec("s1", "wt:/b"), nil)
	requireNoError(t, err)
	requireNoError(t, reviser.Move("s1", "wt:/b", "repo:/a"))
	stored, _ := host.Folders.Find("s1", "wt:/b")
	if !reflect.DeepEqual(stored.Spec.Parent, text("repo:/a")) || stored.Rev != 2 {
		t.Fatalf("stored = %+v", stored)
	}
}

type reviseCase struct {
	name   string
	revise func(reviser folder.Reviser) error
}

func (c reviseCase) runConflict(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	imports := folderfake.TableOver(host.Folders)
	list := imports.List
	imports.List = func(spaceID string) folderfake.ListResult {
		listed := list(spaceID)
		other := domainfolder.FolderSpec{SpaceID: spaceID, Key: "wt:/b", Style: domainfolder.Style{Label: "other"}}
		_, err := host.Folders.Upsert(other, nil)
		requireNoError(t, err)
		return listed
	}
	_, err := host.Folders.Upsert(domainfolder.FolderSpec{SpaceID: "s1", Key: "wt:/b"}, nil)
	requireNoError(t, err)
	_, _, reviser := folder.New(imports)
	requireRevision(t, c.revise(reviser), 2)
}

func (c reviseCase) runUnknownKey(t *testing.T) {
	_, _, reviser, _ := folderfake.NewPort(t.TempDir())
	requireKind(t, c.revise(reviser), problem.KindNotFound)
}

func (c reviseCase) runListFailure(t *testing.T) {
	_, _, reviser, host := folderfake.NewPort(t.TempDir())
	host.Faults.Inject(fault.CallFoldersList, fault.NewError(fault.KindUnavailable, "down"), 1)
	requireKind(t, c.revise(reviser), problem.KindUnavailable)
}

func TestRevisionsRefuseWithoutRetrying(t *testing.T) {
	cases := []reviseCase{
		{name: "set state", revise: func(reviser folder.Reviser) error {
			return reviser.SetState("s1", "wt:/b", spec.State{Phase: spec.PhaseReady})
		}},
		{name: "move", revise: func(reviser folder.Reviser) error {
			return reviser.Move("s1", "wt:/b", "repo:/a")
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name+" returns a conflict when another writer won", tc.runConflict)
		t.Run(tc.name+" refuses an unknown key", tc.runUnknownKey)
		t.Run(tc.name+" returns a list failure", tc.runListFailure)
	}
}
