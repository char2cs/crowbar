package provision_test

import "testing"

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
