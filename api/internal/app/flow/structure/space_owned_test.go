package structure_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestSpaceRun_OwnersRunOneAfterAnotherOnTheirRootFoldersOnly(t *testing.T) {
	w := newSpaceWorld(
		[]structure.SpaceOwner{removingOwner(gitOwner)},
		spaceOwned(gitOwner, "b", ""),
		spaceOwned(gitOwner, "a", ""),
		spaceOwned(gitOwner, "worktree", "a"),
		user("inner", "a"),
		spaceOwned(gitOwner, "under-user", "inner"),
	)

	if err := w.space().Run(context.Background(), w.task()); err != nil {
		t.Fatalf("err = %v", err)
	}

	assertLog(t, w.log, []string{"remove:git:a", "remove:git:b", "forget", "record"})
}

func TestSpaceRun_PassesTheStoredOriginConsentAndAPerFolderKey(t *testing.T) {
	w := newSpaceWorld(
		[]structure.SpaceOwner{removingOwner(gitOwner)},
		spaceOwned(gitOwner, "a", ""),
		spaceOwned(gitOwner, "b", ""),
	)

	if err := w.space().Run(context.Background(), w.task()); err != nil {
		t.Fatalf("err = %v", err)
	}

	keys := []string{string(w.removals[0].Key), string(w.removals[1].Key)}
	if keys[0] != "op-1/attempt-1/a" || keys[1] != "op-1/attempt-1/b" {
		t.Fatalf("keys = %v", keys)
	}
	for _, removal := range w.removals {
		requireStoredRemoval(t, w, removal)
	}
}

func requireStoredRemoval(
	t *testing.T,
	w *spaceWorld,
	removal structure.SpaceRemoval,
) {
	t.Helper()
	storedConsent := removal.Consent == w.task().Consent
	fromTheConfirm := removal.Origin.IsUser() && storedConsent
	if !fromTheConfirm || removal.Owner != gitOwner {
		t.Fatalf("removal = %+v", removal)
	}
}

func TestSpaceRun_OwnerWithoutRemoveHasItsFoldersDeletedAsRecords(t *testing.T) {
	w := newSpaceWorld(
		[]structure.SpaceOwner{recordsOnlyOwner(gitOwner), removingOwner(otherOwner)},
		spaceOwned(gitOwner, "repo", ""),
		spaceOwned(otherOwner, "board", ""),
	)

	if err := w.space().Run(context.Background(), w.task()); err != nil {
		t.Fatalf("err = %v", err)
	}

	assertLog(t, w.log, []string{"remove:other:board", "forget", "record"})
}

type spaceOffCase struct {
	name    string
	owner   structure.SpaceOwner
	wantLog []string
	wantErr string
}

func requireOwnerOff(
	t *testing.T,
	err error,
	wantErr string,
) {
	t.Helper()
	mentionsOwner := err != nil && strings.Contains(err.Error(), wantErr)
	if !mentionsOwner || problem.CodeOf(err) != problem.Unavailable {
		t.Fatalf("err = %v, want unavailable %q", err, wantErr)
	}
}

func runSpaceOffCase(
	t *testing.T,
	tt spaceOffCase,
) {
	t.Helper()
	w := newSpaceWorld(
		[]structure.SpaceOwner{tt.owner, removingOwner(otherOwner)},
		spaceOwned(gitOwner, "repo", ""),
		spaceOwned(otherOwner, "board", ""),
	)

	err := w.space().Run(context.Background(), w.task())

	if tt.wantErr == "" {
		assertLog(t, w.log, tt.wantLog)
		return
	}
	requireOwnerOff(t, err, tt.wantErr)
	assertLog(t, w.log, nil)
}

func TestSpaceRun_AnOwnerThatIsOffStopsTheDelete(t *testing.T) {
	tests := []spaceOffCase{
		{
			name:    "off with root folders",
			owner:   structure.SpaceOwner{ID: gitOwner, Name: "Git", Removes: true},
			wantErr: "Git is off",
		},
		{
			name:    "off with root folders and no remove",
			owner:   structure.SpaceOwner{ID: gitOwner, Name: "Git"},
			wantErr: "Git is off",
		},
		{
			name:    "off with no root folders in this Space",
			owner:   structure.SpaceOwner{ID: "idle", Name: "Idle"},
			wantLog: []string{"remove:other:board", "forget", "record"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { runSpaceOffCase(t, tt) })
	}
}

func TestSpaceRun_TheFirstRefusalLeavesEarlierOwnersRemovedAndTheRestUntouched(t *testing.T) {
	refusal := errors.New("2 branches would lose work")
	w := newSpaceWorld(
		[]structure.SpaceOwner{removingOwner(gitOwner), removingOwner(otherOwner)},
		spaceOwned(gitOwner, "repo", ""),
		spaceOwned(otherOwner, "board", ""),
	)
	w.removeErrs["other"] = refusal

	err := w.space().Run(context.Background(), w.task())

	if !errors.Is(err, refusal) {
		t.Fatalf("err = %v, want %v", err, refusal)
	}
	assertLog(t, w.log, []string{"remove:git:repo", "remove:other:board"})
	if len(w.folders) != 1 || w.folders[0].ID != "board" {
		t.Fatalf("folders left = %v, want only the refusing owner's", w.folders)
	}
}
