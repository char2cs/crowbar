package alloc_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/alloc"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func registerOf(
	path string,
) alloc.AllocRegister {
	return alloc.AllocRegister{Space: spy.TestSpace, Extension: spy.Extension, Path: path}
}

func TestRegisterAllocation_RecordsAnImportedPath(t *testing.T) {
	got := spy.Applied(t, registerOf(spy.ImportedPath), nil)

	assert.True(t, alloc.Allocated(&got, spy.Extension, spy.ImportedPath))
	assert.Len(t, got.Allocations, 1)
}

func TestRegisterAllocation_RegisteringAgainChangesNothing(t *testing.T) {
	first := spy.Applied(t, registerOf(spy.ImportedPath), nil)

	second := spy.Applied(t, registerOf(spy.ImportedPath+"/"), &first)

	assert.Equal(t, first, second)
}

func TestRegisterAllocation_ARegisteredPathCountsTowardTheNextGeneration(t *testing.T) {
	got := spy.Applied(t, registerOf(spy.ExtDir+"feat-x.4"), nil)

	path, err := allocateOf("feat-x").Path(&got)

	require.NoError(t, err)
	assert.Equal(t, spy.ExtDir+"feat-x.5", path)
}

func TestRegisterAllocation_Refusals(t *testing.T) {
	held := allocated(spy.ImportedPath)
	foreign := registerOf(spy.ImportedPath)
	foreign.Extension = "flow"
	noSpace := registerOf(spy.ImportedPath)
	noSpace.Space = ""
	noExtension := registerOf(spy.ImportedPath)
	noExtension.Extension = ""
	tests := []struct {
		name string
		cmd  alloc.AllocRegister
		want problem.Code
	}{
		{"path held by another extension", foreign, problem.Conflict},
		{"relative path", registerOf("relative/path"), problem.InvalidArgument},
		{"no space", noSpace, problem.InvalidArgument},
		{"no extension", noExtension, problem.InvalidArgument},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			spy.RefusedWith(t, tc.cmd, held, tc.want)
		})
	}
}

func TestRegisterAllocation_IdentifiesItsAggregateAndEvent(t *testing.T) {
	cmd := registerOf(spy.ImportedPath)

	assert.Equal(t, spy.TestSpace, cmd.AggregateID())
	assert.Equal(t, "folder.allocation-registered."+spy.TestSpace, cmd.EventName())
	assert.True(t, cmd.ShouldSnapshot())
}
