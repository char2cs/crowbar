package alloc_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/alloc"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func allocateOf(
	hint string,
) alloc.Path {
	return alloc.Path{Home: TestHome, Space: TestSpace, Extension: Extension, Hint: hint, Key: "call-1"}
}

func allocated(
	paths ...string,
) *ledger.Aggregate {
	aggregate := ledger.NewAggregate(TestSpace)
	for _, path := range paths {
		aggregate.Allocations = append(aggregate.Allocations, record.AllocationRecord{Space: TestSpace, Path: path, Extension: Extension})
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
		{"first allocation", nil, "feat-x", ExtDir + "feat-x.1"},
		{"empty aggregate", allocated(), "feat-x", ExtDir + "feat-x.1"},
		{"after one", allocated(ExtDir + "feat-x.1"), "feat-x", ExtDir + "feat-x.2"},
		{"after a gap", allocated(ExtDir+"feat-x.1", ExtDir+"feat-x.5"), "feat-x", ExtDir + "feat-x.6"},
		{"other hint is unaffected", allocated(ExtDir + "feat-y.4"), "feat-x", ExtDir + "feat-x.1"},
		{"a longer name is not a generation", allocated(ExtDir + "feat-x.2.bak"), "feat-x", ExtDir + "feat-x.1"},
		{"nested hint", allocated(ExtDir + "a/b.1"), "a/b", ExtDir + "a/b.2"},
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
	current := allocated(ExtDir + "feat-x.1")

	got := Applied(t, allocateOf("feat-x"), current)

	assert.Len(t, current.Allocations, 1)
	require.Len(t, got.Allocations, 2)
	assert.Equal(t, record.AllocationRecord{Space: TestSpace, Path: ExtDir + "feat-x.2", Extension: Extension}, got.Allocations[1])
	assert.True(t, alloc.Held(&got, Extension, ExtDir+"feat-x.2"))
}

func TestAllocate_AnAggregateThatNeverExistedGetsTheFirstRecord(t *testing.T) {
	got := Applied(t, allocateOf("feat-x"), nil)

	assert.Equal(t, TestSpace, got.Space)
	assert.Len(t, got.Allocations, 1)
}

func TestAllocate_RefusesAHintOutsideTheExtensionDirectory(t *testing.T) {
	for _, hint := range []string{"", ".", "..", "../other", "/etc", "a/../../b"} {
		t.Run(hint, func(t *testing.T) {
			RefusedWith(t, allocateOf(hint), allocated(), problem.InvalidArgument)
		})
	}
}

func TestAllocate_RefusesWithoutASpaceOrAnExtension(t *testing.T) {
	noSpace := allocateOf("feat-x")
	noSpace.Space = ""
	noExtension := allocateOf("feat-x")
	noExtension.Extension = ""

	RefusedWith(t, noSpace, nil, problem.InvalidArgument)
	RefusedWith(t, noExtension, allocated(), problem.InvalidArgument)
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

	assert.Equal(t, TestSpace, cmd.AggregateID())
	assert.Equal(t, "folder.allocated."+TestSpace, cmd.EventName())
	assert.True(t, cmd.ShouldSnapshot())
}
