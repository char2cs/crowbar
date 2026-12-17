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
				"folder.remove wt:b",
				"worktree.force /crowbar/b",
				"thread.delete t-c",
				"folder.remove wt:c",
				"worktree.force /crowbar/c",
				"thread.delete t-p",
				"folder.remove ph:p",
				"thread.delete t-a",
				"folder.remove wt:a",
				"worktree.force /crowbar/a",
				"operation.finish ok",
			},
			wantRisks: subtreeQueries(),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
