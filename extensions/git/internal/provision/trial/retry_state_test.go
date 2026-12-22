package trial_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/trial"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/provisionrig"
)

func TestRetryStateIsSavedAgainByEachAttempt(t *testing.T) {
	f := provisionrig.FailedFolder(t, fake.NewRepo(t), t.TempDir())
	if _, err := f.R.Service.Retry(f.Call(f.State()), ""); err != nil {
		t.Fatalf("retry: %v", err)
	}
	operations := f.R.Host.Operations.Started()
	assertion.RequireEqual(t, len(operations), 1)
	saved, _ := operations[0].SavedState()
	assertion.RequireEqual(t, saved, `{"kind":"provision","branch":"feat/x","sha":"`+f.Sha+`"}`)
	assertion.RequireEqual(t, *operations[0].Thread(), provisionrig.ThreadID)
	assertion.RequireEqual(t, *operations[0].Folder(), f.Key)
}

func TestRetryStateCodec(t *testing.T) {
	state := trial.RetryState{Kind: trial.RetryKind, Branch: "feat/x", Sha: "abc"}
	encoded, err := state.Encode()
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	assertion.RequireEqual(t, encoded, `{"kind":"provision","branch":"feat/x","sha":"abc"}`)
	decoded, err := trial.DecodeRetryState(encoded)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	assertion.RequireEqual(t, decoded, state)
	for _, raw := range []string{`{`, `{"kind":"integrate"}`} {
		_, err = trial.DecodeRetryState(raw)
		provisionrig.RequireKind(t, err, problem.KindInvalid)
	}
}
