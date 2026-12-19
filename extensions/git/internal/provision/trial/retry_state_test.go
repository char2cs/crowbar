package trial_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/fixture/retryfix"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/trial"
)

func TestRetryStateIsSavedAgainByEachAttempt(t *testing.T) {
	f := retryfix.FailedFolder(t)
	if _, err := f.R.Service.Retry(f.Call(f.State()), ""); err != nil {
		t.Fatalf("retry: %v", err)
	}
	operations := f.R.Host.Operations.Started()
	rootfix.RequireEqual(t, len(operations), 1)
	saved, _ := operations[0].SavedState()
	rootfix.RequireEqual(t, saved, `{"kind":"provision","branch":"feat/x","sha":"`+f.Sha+`"}`)
	rootfix.RequireEqual(t, *operations[0].Thread(), rootfix.ThreadID)
	rootfix.RequireEqual(t, *operations[0].Folder(), f.Key)
}

func TestRetryStateCodec(t *testing.T) {
	state := trial.RetryState{Kind: trial.RetryKind, Branch: "feat/x", Sha: "abc"}
	encoded, err := state.Encode()
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	rootfix.RequireEqual(t, encoded, `{"kind":"provision","branch":"feat/x","sha":"abc"}`)
	decoded, err := trial.DecodeRetryState(encoded)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	rootfix.RequireEqual(t, decoded, state)
	for _, raw := range []string{`{`, `{"kind":"integrate"}`} {
		_, err = trial.DecodeRetryState(raw)
		rootfix.RequireKind(t, err, problem.KindInvalid)
	}
}
