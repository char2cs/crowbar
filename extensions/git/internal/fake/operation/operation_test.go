package operation_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakeoperation "github.com/char2cs/crowbar/extensions/git/internal/fake/operation"
)

func TestOperationSavedState(t *testing.T) {
	operation := startOperation(t, fault.NewFaults())
	_, saved := operation.SavedState()
	expect.Equal(t, saved, false)
	operation.SaveState(`{"checked":true}`)
	operation.SaveState(`{"checked":true,"removed":1}`)
	state, saved := operation.SavedState()
	expect.Equal(t, saved, true)
	expect.Equal(t, state, `{"checked":true,"removed":1}`)
}

func TestOperationProgress(t *testing.T) {
	operation := startOperation(t, fault.NewFaults())
	half := uint8(50)
	operation.Progress(&half, "half")
	operation.Progress(nil, "working")
	expect.Equal(t, operation.Updates(), []fakeoperation.ProgressUpdate{{Percent: &half, Text: "half"}, {Text: "working"}})
}

func TestOperationCancel(t *testing.T) {
	operation := startOperation(t, fault.NewFaults())
	expect.Equal(t, operation.Cancelled(), false)
	operation.Cancel()
	expect.Equal(t, operation.Cancelled(), true)
}

func TestOperationFinishRecordsTheOutcome(t *testing.T) {
	cases := []struct {
		name    string
		outcome fakeoperation.Outcome
	}{
		{name: "success", outcome: fakeoperation.Outcome{Succeeded: true, Text: "merged"}},
		{name: "failure", outcome: fakeoperation.Outcome{Text: "conflict"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			operation := startOperation(t, fault.NewFaults())
			expect.NoError(t, operation.Finish(tc.outcome))
			got, finished := operation.Result()
			expect.Equal(t, finished, true)
			expect.Equal(t, got, tc.outcome)
		})
	}
}

func TestOperationFinishTwiceIsInvalid(t *testing.T) {
	operation := startOperation(t, fault.NewFaults())
	expect.NoError(t, operation.Finish(fakeoperation.Outcome{Succeeded: true}))
	expect.Kind(t, operation.Finish(fakeoperation.Outcome{Text: "late"}), fault.KindInvalid)
	got, _ := operation.Result()
	expect.Equal(t, got.Succeeded, true)
}

func TestOperationFinishFault(t *testing.T) {
	faults := fault.NewFaults()
	operation := startOperation(t, faults)
	faults.Inject(fault.CallOperationFinish, fault.NewError(fault.KindUnavailable, "down"), 1)
	expect.Kind(t, operation.Finish(fakeoperation.Outcome{Succeeded: true}), fault.KindUnavailable)
	_, finished := operation.Result()
	expect.Equal(t, finished, false)
}
