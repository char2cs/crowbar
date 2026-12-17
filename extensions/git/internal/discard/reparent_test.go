package discard_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
)

func TestDiscardReparentsKeptLockedDescendantsBeforeRemoving(t *testing.T) {
	cases := []discardCase{
		{
			name:    "the kept row takes the discarded row's parent",
			setup:   nothing,
			request: withConsent(request(aKey), discard.ConsentDiscard),
			wantCalls: []string{
				"folder.reparent wt:l repo:/r",
				"folder.remove wt:b",
				"worktree.force /crowbar/b",
				"folder.remove wt:c",
				"worktree.force /crowbar/c",
				"folder.remove ph:p",
				"folder.remove wt:a",
				"worktree.force /crowbar/a",
			},
		},
		{
			name:      "a row that cannot be reparented stops before anything is removed",
			setup:     failing("folder.reparent wt:l repo:/r"),
			request:   withConsent(request(aKey), discard.ConsentDiscard),
			wantErr:   requireIs(errBoom),
			wantCalls: []string{"folder.reparent wt:l repo:/r"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
