package structure_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func twoOwnerWorld() *spaceWorld {
	w := newSpaceWorld(
		[]structure.SpaceOwner{removingOwner(gitOwner), removingOwner(otherOwner)},
		user("home", ""),
		spaceOwned(gitOwner, "repo", ""),
		spaceOwned(otherOwner, "board", "home"),
	)
	w.records = []agent.Thread{threadFixture("a", "ready")}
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

func heldTask(
	w *spaceWorld,
	folderID string,
) owned.Task {
	task := w.task()
	task.Operation.Kind = "git.discard"
	task.Operation.Folder = folderID
	task.Operation.Action = &call.Action{ID: "git.discard", Target: folderID, Values: []byte(`{"a":1}`)}
	task.Operation.RetryState = nil
	task.State = []byte(`{"checked":true}`)
	task.Consent = consent.DiscardWorkAtRisk
	return task
}

func TestSpaceRun_OtherKindsRunTheOwnerActionOnTheFolder(t *testing.T) {
	w := twoOwnerWorld()

	err := w.space().Run(context.Background(), heldTask(w, "board"))
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	assertLog(t, w.log, []string{"act:git.discard:board"})
	got := w.actions[0]
	want := structure.SpaceAction{
		Owner:     otherOwner,
		Folder:    w.folders[2],
		Action:    "git.discard",
		Values:    `{"a":1}`,
		Origin:    event.UserOrigin(),
		Key:       "op-1/attempt-1",
		Consent:   consent.DiscardWorkAtRisk,
		Operation: opID,
		State:     []byte(`{"checked":true}`),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("action = %+v, want %+v", got, want)
	}
}

func TestSpaceRun_OtherKindsStopOnFailureOrAMissingFolder(t *testing.T) {
	tests := []heldFailureCase{
		{name: "folder already gone", folder: "missing"},
		{name: "owner refuses", folder: "repo", arrange: func(w *spaceWorld) { w.actErr = errBoom }, wantErr: errBoom, wantLog: []string{"act:git.discard:repo"}},
		{name: "tree unreadable", folder: "repo", arrange: func(w *spaceWorld) { w.treeErr = errBoom }, wantErr: errBoom},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func TestSpaceRun_AHeldOperationWithoutAnActionIsRefused(t *testing.T) {
	w := twoOwnerWorld()
	task := heldTask(w, "repo")
	task.Operation.Action = nil

	err := w.space().Run(context.Background(), task)

	if err == nil {
		t.Fatal("err = nil, want a refusal")
	}
	assertLog(t, w.log, nil)
}

type heldFailureCase struct {
	name    string
	arrange func(w *spaceWorld)
	folder  string
	wantErr error
	wantLog []string
}

func (c heldFailureCase) check(t *testing.T) {
	w := twoOwnerWorld()
	if c.arrange != nil {
		c.arrange(w)
	}

	err := w.space().Run(context.Background(), heldTask(w, c.folder))

	if !errors.Is(err, c.wantErr) {
		t.Fatalf("err = %v, want %v", err, c.wantErr)
	}
	assertLog(t, w.log, c.wantLog)
}

type resumeWorld struct {
	*spaceWorld
	unfinished []domainoperation.Operation
}

func (r resumeWorld) Unfinished(
	context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	return r.unfinished, nil
}

func (r resumeWorld) BeginAttempt(
	_ context.Context,
	id string,
) (
	idempotency.Key,
	error,
) {
	return idempotency.AttemptKey(id, 2), nil
}

func (r resumeWorld) Get(
	context.Context,
	string,
) (
	agent.Thread,
	error,
) {
	return agent.Thread{}, notFound()
}

func TestSpaceRun_AHeldDiscardResumesAtBootAsTheOwnerActionNeverASpaceDelete(t *testing.T) {
	w := twoOwnerWorld()
	held := heldTask(w, "board").Operation
	held.State = domainoperation.Lapsed
	held.ResumeConsent = consent.KeepWorkAtRisk
	boot := resumeWorld{spaceWorld: w, unfinished: []domainoperation.Operation{held}}
	removals := reconcile.NewStoredRemovals(boot, boot, spaceOperations{world: w}, boot, boot, boot, w.space(), spaceOperations{world: w}, boot)

	err := removals.Resume(context.Background())
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	assertLog(t, w.log, []string{"act:git.discard:board", "finish"})
	if got := w.actions[0]; got.Key != idempotency.AttemptKey(opID, 2) || got.Consent != consent.KeepWorkAtRisk {
		t.Fatalf("action = %+v", got)
	}
}
