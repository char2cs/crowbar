package command_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestOwnerLoad_AnUnreadableAggregateRefusesTheWrite(t *testing.T) {
	broken := ledger.Aggregate{Space: testSpace, Folders: []record.FolderRecord{{ID: "x", Owner: "Not Valid"}}}
	cmd := upsertOf(t, func(*command.OwnerUpsert) {})

	require.Error(t, cmd.Validate(&broken))
	assert.Equal(t, broken, cmd.EmitEvent(&broken))
}

func TestOwnerLoad_AFolderIsFoundByItsOwnerAndKeyOnly(t *testing.T) {
	git := extensionOwner(t, "git")
	flow := extensionOwner(t, "flow")
	current := seeded(t, ownedFolder(t, "a", noParent, git, "same"), ownedFolder(t, "b", noParent, flow, "same"))
	tests := []keyCase{
		{"git's key", git, "a"},
		{"flow's key", flow, "b"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { tc.run(t, current) })
	}
}

type keyCase struct {
	name    string
	owner   folder.Owner
	removed string
}

func (tc keyCase) run(
	t *testing.T,
	current ledger.Aggregate,
) {
	t.Helper()
	cmd := removeOf(t, func(c *command.OwnerRemove) {
		c.Owner = tc.owner
		c.Key = "same"
	})

	got := cmd.EmitEvent(&current)

	_, present := treeOf(t, got).Folder(tc.removed)
	assert.False(t, present)
	assert.Len(t, got.Folders, 1)
}
