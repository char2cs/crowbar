package discard_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
)

func TestDiscardStopsAtTheFirstFailedTearDownStep(t *testing.T) {
	cases := []discardCase{
		{
			name:    "a row that cannot be removed",
			setup:   failing("folder.remove wt:b"),
			request: withConsent(request(aKey), discard.ConsentDiscard),
			wantErr: requireIs(errBoom),
			wantCalls: []string{
				"folder.reparent wt:l repo:/r",
				"thread.delete t-b",
				"worktree.force /crowbar/b",
				"folder.remove wt:b",
			},
		},
		{
			name:    "a row whose threads cannot be listed",
			setup:   failing("threads.list " + bKey),
			request: request(aKey),
			wantErr: requireIs(errBoom),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
