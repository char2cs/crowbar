package discard_test

import "testing"

func TestDiscardWalksTheSubtreeDepthFirstKeepingLockedDescendants(t *testing.T) {
	cases := []discardCase{
		{
			name:    "children before parents, locked rows kept and re-parented first",
			setup:   seedSubtree,
			request: request(aKey),
			wantCalls: []string{
				"operation.start git.discard wt:a",
				"operation.save " + checkedJSON,
				"folder.reparent wt:l repo:/r",
				"thread.delete t-b",
				"worktree.force /crowbar/b",
				"folder.remove wt:b",
				"thread.delete t-c",
				"worktree.force /crowbar/c",
				"folder.remove wt:c",
				"thread.delete t-p",
				"folder.remove ph:p",
				"thread.delete t-a",
				"worktree.force /crowbar/a",
				"folder.remove wt:a",
				"operation.finish ok",
			},
			wantRisks: subtreeQueries(),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
