package command_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const importedPath = "/home/u/.crowbar/projects/p/slug/feat/worktree"

func registerOf(
	path string,
) command.AllocRegister {
	return command.AllocRegister{Space: testSpace, Extension: extension, Path: path}
}

func TestRegisterAllocation_RecordsAnImportedPath(t *testing.T) {
	got := applied(t, registerOf(importedPath), nil)

	assert.True(t, command.Allocated(&got, extension, importedPath))
	assert.Len(t, got.Allocations, 1)
}

func TestRegisterAllocation_RegisteringAgainChangesNothing(t *testing.T) {
	first := applied(t, registerOf(importedPath), nil)

	second := applied(t, registerOf(importedPath+"/"), &first)

	assert.Equal(t, first, second)
}

func TestRegisterAllocation_ARegisteredPathCountsTowardTheNextGeneration(t *testing.T) {
	got := applied(t, registerOf(extDir+"feat-x.4"), nil)

	path, err := allocateOf("feat-x").Path(&got)

	require.NoError(t, err)
	assert.Equal(t, extDir+"feat-x.5", path)
}

func TestRegisterAllocation_Refusals(t *testing.T) {
	held := allocated(importedPath)
	foreign := registerOf(importedPath)
	foreign.Extension = "flow"
	noSpace := registerOf(importedPath)
	noSpace.Space = ""
	noExtension := registerOf(importedPath)
	noExtension.Extension = ""
	tests := []struct {
		name string
		cmd  command.AllocRegister
		want problem.Code
	}{
		{"path held by another extension", foreign, problem.Conflict},
		{"relative path", registerOf("relative/path"), problem.InvalidArgument},
		{"no space", noSpace, problem.InvalidArgument},
		{"no extension", noExtension, problem.InvalidArgument},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			refusedWith(t, tc.cmd, held, tc.want)
		})
	}
}

func TestRegisterAllocation_IdentifiesItsAggregateAndEvent(t *testing.T) {
	cmd := registerOf(importedPath)

	assert.Equal(t, testSpace, cmd.AggregateID())
	assert.Equal(t, "folder.allocation-registered."+testSpace, cmd.EventName())
	assert.True(t, cmd.ShouldSnapshot())
}
