package space_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/space"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
)

func gitSpaceWorld() *spaceWorld {
	return newSpaceWorld([]owned.Owner{removingOwner(gitOwner)}, spaceOwned(gitOwner, "repo", ""))
}

func requireKeepConsent(
	t *testing.T,
	intent fact.Intent,
) {
	t.Helper()
	keepsOnStore := intent.Consent == consent.KeepWorkAtRisk
	keepsOnResume := intent.ResumeConsent == consent.KeepWorkAtRisk
	if !keepsOnStore || !keepsOnResume {
		t.Fatalf("consents = %v/%v, want keep-work-at-risk", intent.Consent, intent.ResumeConsent)
	}
}

func requireSpaceDeleteSpec(
	t *testing.T,
	w *spaceWorld,
) {
	t.Helper()
	if len(w.specs) != 1 {
		t.Fatalf("specs = %+v", w.specs)
	}
	spec := w.specs[0]
	rightSubject := spec.Kind == space.DeleteKind && spec.Subject.Space == spaceID
	if !rightSubject || !spec.Origin.IsUser() {
		t.Fatalf("spec = %+v", spec)
	}
	action := w.intents[0].Action
	rightAction := action != nil && action.Target == spaceID
	if !rightAction || action.ID != space.DeleteKind.String() {
		t.Fatalf("action = %+v", action)
	}
}

func TestSpaceDelete_StoresTheConfirmedOperationBeforeAnyOwnerRuns(t *testing.T) {
	w := gitSpaceWorld()

	err := w.space().Delete(context.Background(), spaceID)
	if err != nil {
		t.Fatalf("err = %v", err)
	}

	requireSpaceDeleteSpec(t, w)
	requireKeepConsent(t, w.intents[0])
	assertLog(t, w.log, []string{"remove:git:repo", "forget", "record", "finish"})
	removal := w.removals[0]
	if removal.Consent != consent.KeepWorkAtRisk || !removal.Origin.Equal(event.UserOrigin()) {
		t.Fatalf("removal = %+v", removal)
	}
}

type spaceDeleteCase struct {
	name       string
	arrange    func(w *spaceWorld)
	wantFailed bool
	wantLog    []string
}

func runSpaceDeleteCase(
	t *testing.T,
	tt spaceDeleteCase,
) {
	t.Helper()
	w := gitSpaceWorld()
	tt.arrange(w)

	err := w.space().Delete(context.Background(), spaceID)

	if !errors.Is(err, errBoom) {
		t.Fatalf("err = %v, want %v", err, errBoom)
	}
	if (len(w.failed) == 1) != tt.wantFailed {
		t.Fatalf("failed = %v, want failed %v", w.failed, tt.wantFailed)
	}
	assertLog(t, w.log, tt.wantLog)
}

func TestSpaceDelete_Failures(t *testing.T) {
	tests := []spaceDeleteCase{
		{
			name:    "start refused",
			arrange: func(w *spaceWorld) { w.startErr = errBoom },
		},
		{
			name:       "intent not stored",
			arrange:    func(w *spaceWorld) { w.storeErr = errBoom },
			wantFailed: true,
		},
		{
			name:       "an owner refuses",
			arrange:    func(w *spaceWorld) { w.removeErrs["git"] = errBoom },
			wantFailed: true,
			wantLog:    []string{"remove:git:repo"},
		},
		{
			name:    "finish fails",
			arrange: func(w *spaceWorld) { w.finishErr = errBoom },
			wantLog: []string{"remove:git:repo", "forget", "record", "finish"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { runSpaceDeleteCase(t, tt) })
	}
}

func TestSpaceDelete_ReportsTheRefusalAndTheRecordingFailure(t *testing.T) {
	w := gitSpaceWorld()
	w.removeErrs["git"] = errBoom
	w.failErr = errors.New("ledger down")

	err := w.space().Delete(context.Background(), spaceID)

	refusalReported := errors.Is(err, errBoom)
	ledgerReported := errors.Is(err, w.failErr)
	if !refusalReported || !ledgerReported {
		t.Fatalf("err = %v, want both the refusal and the ledger failure", err)
	}
}

func TestSpaceDelete_TheDaemonStopsIsLeftForTheNextStart(t *testing.T) {
	w := gitSpaceWorld()
	w.removeErrs["git"] = context.Canceled
	stopping, stop := context.WithCancel(t.Context())
	stop()

	err := w.space().Delete(stopping, spaceID)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want %v", err, context.Canceled)
	}
	if len(w.failed) != 0 {
		t.Fatalf("failed = %v, want the operation left open", w.failed)
	}
}
