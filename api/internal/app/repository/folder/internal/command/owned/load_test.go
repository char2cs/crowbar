package owned_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/icon"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owner"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestOwnerLoad_AnUnreadableAggregateRefusesTheWrite(t *testing.T) {
	broken := ledger.Aggregate{Space: TestSpace, Folders: []record.FolderRecord{{ID: "x", Owner: "Not Valid"}}}
	cmd := UpsertOf(t, func(*owner.Upsert) {})

	require.Error(t, cmd.Validate(&broken))
	assert.Equal(t, broken, cmd.EmitEvent(&broken))
}

func TestOwnerLoad_AFolderIsFoundByItsOwnerAndKeyOnly(t *testing.T) {
	git := ExtensionOwner(t, "git")
	flow := ExtensionOwner(t, "flow")
	current := Seeded(t, OwnedFolder(t, "a", NoParent, git, "same"), OwnedFolder(t, "b", NoParent, flow, "same"))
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
	cmd := RemoveOf(t, func(c *owner.Remove) {
		c.Owner = tc.owner
		c.Key = "same"
	})

	got := cmd.EmitEvent(&current)

	_, present := TreeOf(t, got).Folder(tc.removed)
	assert.False(t, present)
	assert.Len(t, got.Folders, 1)
}

func TestIgnoreOwned_TheOwnerReachesItsFolderByID(t *testing.T) {
	current := OwnedFixture(t)
	cmd := icon.Put{Space: TestSpace, Owner: ExtensionOwner(t, "git"), ID: "repo", Image: []byte("x")}

	require.NoError(t, cmd.Validate(&current))
}

func TestIgnoreOwned_NobodyElseReachesIt(t *testing.T) {
	current := OwnedFixture(t)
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
			cmd := icon.Put{Space: TestSpace, Owner: ExtensionOwner(t, tc.owner), ID: tc.id, Image: []byte("x")}

			assert.Equal(t, tc.want, problem.CodeOf(cmd.Validate(&current)))
		})
	}
}
