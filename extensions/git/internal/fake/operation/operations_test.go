package operation_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/operation"
	fakeoperation "github.com/char2cs/crowbar/extensions/git/internal/fake/operation"
)

func startOperation(
	t *testing.T,
	faults *fault.Faults,
) *fakeoperation.Operation {
	t.Helper()
	operation, err := fakeoperation.NewOperations(faults).Start("git.merge", "Merging", nil, nil)
	expect.NoError(t, err)
	return operation
}

func TestOperationsStart(t *testing.T) {
	operations := operation.NewOperations(fault.NewFaults())
	folder, thread := "repo:/a", "thread-1"
	first, err := operations.Start("git.merge", "Merging", &folder, &thread)
	expect.NoError(t, err)
	second, err := operations.Start("git.discard", "Discarding", nil, nil)
	expect.NoError(t, err)
	expect.Equal(t, first.ID(), "operation-1")
	expect.Equal(t, second.ID(), "operation-2")
	expect.Equal(t, first.Kind(), "git.merge")
	expect.Equal(t, first.Label(), "Merging")
	expect.Equal(t, *first.Folder(), folder)
	expect.Equal(t, *first.Thread(), thread)
	expect.Equal(t, operations.Started(), []*operation.Operation{first, second})
}

func TestOperationsStartFault(t *testing.T) {
	faults := fault.NewFaults()
	faults.Inject(fault.CallOperationsStart, fault.NewError(fault.KindFull, "slots"), 1)
	operations := operation.NewOperations(faults)
	_, err := operations.Start("k", "l", nil, nil)
	expect.Kind(t, err, fault.KindFull)
	expect.Equal(t, len(operations.Started()), 0)
}
