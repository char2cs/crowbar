package fake_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func startOperation(
	t *testing.T,
	faults *fake.Faults,
) *fake.Operation {
	t.Helper()
	operation, err := fake.NewOperations(faults).Start("git.merge", "Merging", nil, nil)
	requireNoError(t, err)
	return operation
}

func TestOperationSavedState(t *testing.T) {
	operation := startOperation(t, fake.NewFaults())
	_, saved := operation.SavedState()
	requireEqual(t, saved, false)
	operation.SaveState(`{"checked":true}`)
	operation.SaveState(`{"checked":true,"removed":1}`)
	state, saved := operation.SavedState()
	requireEqual(t, saved, true)
	requireEqual(t, state, `{"checked":true,"removed":1}`)
}

func TestOperationProgress(t *testing.T) {
	operation := startOperation(t, fake.NewFaults())
	half := uint8(50)
	operation.Progress(&half, "half")
	operation.Progress(nil, "working")
	requireEqual(t, operation.Updates(), []fake.ProgressUpdate{{Percent: &half, Text: "half"}, {Text: "working"}})
}

func TestOperationCancel(t *testing.T) {
	operation := startOperation(t, fake.NewFaults())
	requireEqual(t, operation.Cancelled(), false)
	operation.Cancel()
	requireEqual(t, operation.Cancelled(), true)
}

func TestOperationFinishRecordsTheOutcome(t *testing.T) {
	cases := []struct {
		name    string
		outcome fake.Outcome
	}{
		{name: "success", outcome: fake.Outcome{Succeeded: true, Text: "merged"}},
		{name: "failure", outcome: fake.Outcome{Text: "conflict"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			operation := startOperation(t, fake.NewFaults())
			requireNoError(t, operation.Finish(tc.outcome))
			got, finished := operation.Result()
			requireEqual(t, finished, true)
			requireEqual(t, got, tc.outcome)
		})
	}
}

func TestOperationFinishTwiceIsInvalid(t *testing.T) {
	operation := startOperation(t, fake.NewFaults())
	requireNoError(t, operation.Finish(fake.Outcome{Succeeded: true}))
	requireKind(t, operation.Finish(fake.Outcome{Text: "late"}), fake.KindInvalid)
	got, _ := operation.Result()
	requireEqual(t, got.Succeeded, true)
}

func TestOperationFinishFault(t *testing.T) {
	faults := fake.NewFaults()
	operation := startOperation(t, faults)
	faults.Inject(fake.CallOperationFinish, fake.NewError(fake.KindUnavailable, "down"), 1)
	requireKind(t, operation.Finish(fake.Outcome{Succeeded: true}), fake.KindUnavailable)
	_, finished := operation.Result()
	requireEqual(t, finished, false)
}
