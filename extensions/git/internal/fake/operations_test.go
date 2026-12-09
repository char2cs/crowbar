package fake_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func TestOperationsStart(t *testing.T) {
	operations := fake.NewOperations(fake.NewFaults())
	folder, thread := "repo:/a", "thread-1"
	first, err := operations.Start("git.merge", "Merging", &folder, &thread)
	requireNoError(t, err)
	second, err := operations.Start("git.discard", "Discarding", nil, nil)
	requireNoError(t, err)
	requireEqual(t, first.ID(), "operation-1")
	requireEqual(t, second.ID(), "operation-2")
	requireEqual(t, first.Kind(), "git.merge")
	requireEqual(t, first.Label(), "Merging")
	requireEqual(t, *first.Folder(), folder)
	requireEqual(t, *first.Thread(), thread)
	requireEqual(t, operations.Started(), []*fake.Operation{first, second})
}

func TestOperationsStartFault(t *testing.T) {
	faults := fake.NewFaults()
	faults.Inject(fake.CallOperationsStart, fake.NewError(fake.KindFull, "slots"), 1)
	operations := fake.NewOperations(faults)
	_, err := operations.Start("k", "l", nil, nil)
	requireKind(t, err, fake.KindFull)
	requireEqual(t, len(operations.Started()), 0)
}
