package structure_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func twoOwnerWorld() *spaceWorld {
	w := newSpaceWorld(
		[]structure.SpaceOwner{removingOwner(gitOwner), removingOwner(otherOwner)},
		user("home", ""),
		spaceOwned(gitOwner, "repo", ""),
		spaceOwned(otherOwner, "board", "home"),
	)
	w.records = []agent.Thread{thread("a", "ready")}
	return w
}

func TestSpaceRun_OrdersOwnersThreadsFoldersAndRecord(t *testing.T) {
	w := twoOwnerWorld()

	err := w.space().Run(context.Background(), w.task())
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	assertLog(t, w.log, []string{"remove:git:repo", "remove:other:board", "delete:a", "forget", "record"})
}

type spaceCrashCase struct {
	name         string
	failingOwner string
	firstLog     []string
	resumeLog    []string
}

func runSpaceCrashCase(
	t *testing.T,
	tt spaceCrashCase,
) {
	t.Helper()
	w := twoOwnerWorld()
	w.removeErrs[tt.failingOwner] = errBoom

	err := w.space().Run(context.Background(), w.task())

	if !errors.Is(err, errBoom) {
		t.Fatalf("err = %v, want %v", err, errBoom)
	}
	assertLog(t, w.log, tt.firstLog)
	delete(w.removeErrs, tt.failingOwner)

	if err = w.space().Run(context.Background(), w.task()); err != nil {
		t.Fatalf("resume err = %v", err)
	}
	assertLog(t, w.log, tt.resumeLog)
}

func TestSpaceRun_ResumesAfterACrashBetweenOwners(t *testing.T) {
	tests := []spaceCrashCase{
		{
			name:         "first owner refuses",
			failingOwner: "git",
			firstLog:     []string{"remove:git:repo"},
			resumeLog:    []string{"remove:git:repo", "remove:git:repo", "remove:other:board", "delete:a", "forget", "record"},
		},
		{
			name:         "second owner refuses",
			failingOwner: "other",
			firstLog:     []string{"remove:git:repo", "remove:other:board"},
			resumeLog:    []string{"remove:git:repo", "remove:other:board", "remove:other:board", "delete:a", "forget", "record"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { runSpaceCrashCase(t, tt) })
	}
}

type spaceFailureCase struct {
	name    string
	arrange func(w *spaceWorld)
	wantLog []string
}

func runSpaceFailureCase(
	t *testing.T,
	tt spaceFailureCase,
) {
	t.Helper()
	w := twoOwnerWorld()
	tt.arrange(w)

	err := w.space().Run(context.Background(), w.task())

	if !errors.Is(err, errBoom) {
		t.Fatalf("err = %v, want %v", err, errBoom)
	}
	assertLog(t, w.log, tt.wantLog)
}

func TestSpaceRun_FailuresStopTheDelete(t *testing.T) {
	tests := []spaceFailureCase{
		{
			name:    "tree unreadable",
			arrange: func(w *spaceWorld) { w.treeErr = errBoom },
		},
		{
			name:    "thread list unreadable",
			arrange: func(w *spaceWorld) { w.listErr = errBoom },
			wantLog: []string{"remove:git:repo", "remove:other:board"},
		},
		{
			name:    "folders cannot be forgotten",
			arrange: func(w *spaceWorld) { w.forgetErr = errBoom },
			wantLog: []string{"remove:git:repo", "remove:other:board", "delete:a", "forget"},
		},
		{
			name:    "record cannot be deleted",
			arrange: func(w *spaceWorld) { w.recordErr = errBoom },
			wantLog: []string{"remove:git:repo", "remove:other:board", "delete:a", "forget", "record"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { runSpaceFailureCase(t, tt) })
	}
}

func TestSpaceRun_ARecordAlreadyGoneIsDone(t *testing.T) {
	w := twoOwnerWorld()
	w.recordErr = notFound()

	if err := w.space().Run(context.Background(), w.task()); err != nil {
		t.Fatalf("err = %v", err)
	}
}

func TestSpaceRun_DeletesRemainingFoldersWithTheSpace(t *testing.T) {
	w := newSpaceWorld(nil, user("home", ""), spaceOwned(gitOwner, "repo", ""))

	if err := w.space().Run(context.Background(), w.task()); err != nil {
		t.Fatalf("err = %v", err)
	}

	assertLog(t, w.log, []string{"forget", "record"})
	if len(w.folders) != 2 {
		t.Fatalf("folders left = %d, want 2 for the folder repository to forget", len(w.folders))
	}
}
