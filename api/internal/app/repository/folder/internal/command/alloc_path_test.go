package command_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	testHome  = "/h"
	extDir    = "/h/spaces/space-1/git/"
	extension = "git"
)

type step interface {
	Validate(current *ledger.Aggregate) error
	EmitEvent(current *ledger.Aggregate) ledger.Aggregate
}

func applied(
	t *testing.T,
	cmd step,
	current *ledger.Aggregate,
) ledger.Aggregate {
	t.Helper()
	require.NoError(t, cmd.Validate(current))
	return cmd.EmitEvent(current)
}

func refusedWith(
	t *testing.T,
	cmd step,
	current *ledger.Aggregate,
	want problem.Code,
) {
	t.Helper()
	err := cmd.Validate(current)
	require.Error(t, err)
	assert.Equal(t, want, problem.CodeOf(err))
	if current == nil {
		assert.Empty(t, cmd.EmitEvent(nil).Allocations)
		return
	}
	assert.Equal(t, *current, cmd.EmitEvent(current))
}

func allocateOf(
	hint string,
) command.AllocPath {
	return command.AllocPath{Home: testHome, Space: testSpace, Extension: extension, Hint: hint, Key: "call-1"}
}

func allocated(
	paths ...string,
) *ledger.Aggregate {
	aggregate := ledger.NewAggregate(testSpace)
	for _, path := range paths {
		aggregate.Allocations = append(aggregate.Allocations, record.AllocationRecord{Space: testSpace, Path: path, Extension: extension})
	}
	return &aggregate
}

func TestAllocate_ReturnsTheNextGenerationUnderTheExtensionDirectory(t *testing.T) {
	tests := []struct {
		name    string
		current *ledger.Aggregate
		hint    string
		want    string
	}{
		{"first allocation", nil, "feat-x", extDir + "feat-x.1"},
		{"empty aggregate", allocated(), "feat-x", extDir + "feat-x.1"},
		{"after one", allocated(extDir + "feat-x.1"), "feat-x", extDir + "feat-x.2"},
		{"after a gap", allocated(extDir+"feat-x.1", extDir+"feat-x.5"), "feat-x", extDir + "feat-x.6"},
		{"other hint is unaffected", allocated(extDir + "feat-y.4"), "feat-x", extDir + "feat-x.1"},
		{"a longer name is not a generation", allocated(extDir + "feat-x.2.bak"), "feat-x", extDir + "feat-x.1"},
		{"nested hint", allocated(extDir + "a/b.1"), "a/b", extDir + "a/b.2"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path, err := allocateOf(tc.hint).Path(tc.current)

			require.NoError(t, err)
			assert.Equal(t, tc.want, path)
		})
	}
}

func TestAllocate_RecordsTheAllocationDurablyWithoutTouchingTheInput(t *testing.T) {
	current := allocated(extDir + "feat-x.1")

	got := applied(t, allocateOf("feat-x"), current)

	assert.Len(t, current.Allocations, 1)
	require.Len(t, got.Allocations, 2)
	assert.Equal(t, record.AllocationRecord{Space: testSpace, Path: extDir + "feat-x.2", Extension: extension}, got.Allocations[1])
	assert.True(t, command.Allocated(&got, extension, extDir+"feat-x.2"))
}

func TestAllocate_AnAggregateThatNeverExistedGetsTheFirstRecord(t *testing.T) {
	got := applied(t, allocateOf("feat-x"), nil)

	assert.Equal(t, testSpace, got.Space)
	assert.Len(t, got.Allocations, 1)
}

func TestAllocate_RefusesAHintOutsideTheExtensionDirectory(t *testing.T) {
	for _, hint := range []string{"", ".", "..", "../other", "/etc", "a/../../b"} {
		t.Run(hint, func(t *testing.T) {
			refusedWith(t, allocateOf(hint), allocated(), problem.InvalidArgument)
		})
	}
}

func TestAllocate_RefusesWithoutASpaceOrAnExtension(t *testing.T) {
	noSpace := allocateOf("feat-x")
	noSpace.Space = ""
	noExtension := allocateOf("feat-x")
	noExtension.Extension = ""

	refusedWith(t, noSpace, nil, problem.InvalidArgument)
	refusedWith(t, noExtension, allocated(), problem.InvalidArgument)
}

func TestAllocate_AReplayCarriesTheSameCommandID(t *testing.T) {
	first := allocateOf("feat-x")
	replay := allocateOf("feat-x")
	other := allocateOf("feat-x")
	other.Key = "call-2"
	unkeyed := allocateOf("feat-x")
	unkeyed.Key = ""

	assert.Equal(t, first.CommandID(), replay.CommandID())
	assert.NotEqual(t, first.CommandID(), other.CommandID())
	assert.Empty(t, unkeyed.CommandID())
}

func TestAllocate_IdentifiesItsAggregateAndEvent(t *testing.T) {
	cmd := allocateOf("feat-x")

	assert.Equal(t, testSpace, cmd.AggregateID())
	assert.Equal(t, "folder.allocated."+testSpace, cmd.EventName())
	assert.True(t, cmd.ShouldSnapshot())
}
