package alloc_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/alloc"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func registerOf(
	path string,
) alloc.Register {
	return alloc.Register{Space: TestSpace, Extension: Extension, Path: path}
}

func TestRegisterAllocation_RecordsAnImportedPath(t *testing.T) {
	got := Applied(t, registerOf(ImportedPath), nil)

	assert.True(t, alloc.Held(&got, Extension, ImportedPath))
	assert.Len(t, got.Allocations, 1)
}

func TestRegisterAllocation_RegisteringAgainChangesNothing(t *testing.T) {
	first := Applied(t, registerOf(ImportedPath), nil)

	second := Applied(t, registerOf(ImportedPath+"/"), &first)

	assert.Equal(t, first, second)
}

func TestRegisterAllocation_ARegisteredPathCountsTowardTheNextGeneration(t *testing.T) {
	got := Applied(t, registerOf(ExtDir+"feat-x.4"), nil)

	path, err := allocateOf("feat-x").Path(&got)

	require.NoError(t, err)
	assert.Equal(t, ExtDir+"feat-x.5", path)
}

func TestRegisterAllocation_Refusals(t *testing.T) {
	held := allocated(ImportedPath)
	foreign := registerOf(ImportedPath)
	foreign.Extension = "flow"
	noSpace := registerOf(ImportedPath)
	noSpace.Space = ""
	noExtension := registerOf(ImportedPath)
	noExtension.Extension = ""
	tests := []struct {
		name string
		cmd  alloc.Register
		want problem.Code
	}{
		{"path held by another extension", foreign, problem.Conflict},
		{"relative path", registerOf("relative/path"), problem.InvalidArgument},
		{"no space", noSpace, problem.InvalidArgument},
		{"no extension", noExtension, problem.InvalidArgument},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			RefusedWith(t, tc.cmd, held, tc.want)
		})
	}
}

func TestRegisterAllocation_IdentifiesItsAggregateAndEvent(t *testing.T) {
	cmd := registerOf(ImportedPath)

	assert.Equal(t, TestSpace, cmd.AggregateID())
	assert.Equal(t, "folder.allocation-registered."+TestSpace, cmd.EventName())
	assert.True(t, cmd.ShouldSnapshot())
}
