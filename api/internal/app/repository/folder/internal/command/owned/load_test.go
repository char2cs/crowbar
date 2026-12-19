package owned_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/icon"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owner"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestOwnerLoad_AnUnreadableAggregateRefusesTheWrite(t *testing.T) {
	broken := ledger.Aggregate{Space: spy.TestSpace, Folders: []record.FolderRecord{{ID: "x", Owner: "Not Valid"}}}
	cmd := spy.UpsertOf(t, func(*owner.OwnerUpsert) {})

	require.Error(t, cmd.Validate(&broken))
	assert.Equal(t, broken, cmd.EmitEvent(&broken))
}

func TestOwnerLoad_AFolderIsFoundByItsOwnerAndKeyOnly(t *testing.T) {
	git := spy.ExtensionOwner(t, "git")
	flow := spy.ExtensionOwner(t, "flow")
	current := spy.Seeded(t, spy.OwnedFolder(t, "a", spy.NoParent, git, "same"), spy.OwnedFolder(t, "b", spy.NoParent, flow, "same"))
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
	cmd := spy.RemoveOf(t, func(c *owner.OwnerRemove) {
		c.Owner = tc.owner
		c.Key = "same"
	})

	got := cmd.EmitEvent(&current)

	_, present := spy.TreeOf(t, got).Folder(tc.removed)
	assert.False(t, present)
	assert.Len(t, got.Folders, 1)
}

func TestIgnoreOwned_TheOwnerReachesItsFolderByID(t *testing.T) {
	current := spy.OwnedFixture(t)
	cmd := icon.IconPut{Space: spy.TestSpace, Owner: spy.ExtensionOwner(t, "git"), ID: "repo", Image: []byte("x")}

	require.NoError(t, cmd.Validate(&current))
}

func TestIgnoreOwned_NobodyElseReachesIt(t *testing.T) {
	current := spy.OwnedFixture(t)
	tests := []struct {
		name  string
		owner string
		id    string
		want  problem.Code
	}{
		{"other extension", "flow", "repo", problem.Forbidden},
		{"missing", "git", "nope", problem.NotFound},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmd := icon.IconPut{Space: spy.TestSpace, Owner: spy.ExtensionOwner(t, tc.owner), ID: tc.id, Image: []byte("x")}

			assert.Equal(t, tc.want, problem.CodeOf(cmd.Validate(&current)))
		})
	}
}
