package folder_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestRefusals_SayWhatTheUserSees(t *testing.T) {
	tree := fixture(t)
	stale := updateOf(t, tree, "wt-b")
	stale.Rev = 0
	tests := []struct {
		name string
		run  func() error
		code problem.Code
		said string
	}{
		{"a cycle", func() error { _, err := tree.MoveFolder("u-ideas", "u-deep", 0, workingSet{}); return err }, problem.TreeCycle, "A row can't be moved inside itself"},
		{"not a container", func() error { _, err := tree.MoveFolder("u-deep", "t-notes", 0, workingSet{}); return err }, problem.TreeNotAContainer, "That row can't hold this one"},
		{"another owner's tree", func() error { _, err := tree.MoveFolder("repo", "repo2", 0, workingSet{}); return err }, problem.TreeCrossContext, "This row can't be moved there."},
		{"a working thread", func() error { _, err := tree.MoveFolder("wt-a", "repo", 0, workingSet{"t-a": true}); return err }, problem.TreeSubtreeWorking, "A chat in here is still working; stop it first"},
		{"a blank name", func() error { _, err := tree.Rename("u-ideas", " "); return err }, problem.InvalidArgument, "A folder needs a name"},
		{"a stale write", func() error { _, err := tree.Update("wt-b", stale); return err }, problem.InvalidArgument, "stale"},
		{"an existing id", func() error { _, err := tree.InsertThread("t-a", folder.Placement{}, 0); return err }, problem.IDConflict, "the row is already placed"},
		{"an unknown row", func() error { _, err := tree.Rename("nowhere", "x"); return err }, problem.NotFound, "no such row"},
		{"an owned folder's rename", func() error { _, err := tree.Rename("repo", "x"); return err }, problem.Forbidden, "only its owner changes this row"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.run()

			require.Error(t, err)
			assert.Equal(t, tc.code, problem.CodeOf(err))
			assert.Equal(t, tc.said, problem.Of(err).Message)
		})
	}
}

func TestRefusals_NameNoGitConcept(t *testing.T) {
	err := func() error {
		_, err := fixture(t).MoveFolder("repo", "repo2", 0, workingSet{})
		return err
	}()

	assert.NotContains(t, problem.Of(err).Message, "repo")
	assert.NotContains(t, problem.Of(err).Message, "folder")
}
