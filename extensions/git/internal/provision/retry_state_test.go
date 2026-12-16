package provision_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
)

func TestRetryStateIsSavedAgainByEachAttempt(t *testing.T) {
	f := failedFolder(t)
	if _, err := f.r.service.Retry(f.call(f.state()), ""); err != nil {
		t.Fatalf("retry: %v", err)
	}
	operations := f.r.host.Operations.Started()
	requireEqual(t, len(operations), 1)
	saved, _ := operations[0].SavedState()
	requireEqual(t, saved, `{"kind":"provision","branch":"feat/x","sha":"`+f.sha+`"}`)
	requireEqual(t, *operations[0].Thread(), threadID)
	requireEqual(t, *operations[0].Folder(), f.key)
}

func TestRetryStateCodec(t *testing.T) {
	state := provision.RetryState{Kind: provision.RetryKind, Branch: "feat/x", Sha: "abc"}
	encoded, err := state.Encode()
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	requireEqual(t, encoded, `{"kind":"provision","branch":"feat/x","sha":"abc"}`)
	decoded, err := provision.DecodeRetryState(encoded)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	requireEqual(t, decoded, state)
	for _, raw := range []string{`{`, `{"kind":"integrate"}`} {
		_, err = provision.DecodeRetryState(raw)
		requireKind(t, err, guest.KindInvalid)
	}
}
