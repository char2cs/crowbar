package discard_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
)

func TestRemoveDoneStopsWhenTheRepoRowCannotBeCleared(t *testing.T) {
	cases := []repoCase{
		{
			name:      "a thread that cannot be deleted",
			setup:     failingRepo("thread.delete t-r"),
			request:   repoRequest(repoKey, discard.ConsentDiscard),
			wantErr:   requireIs(errBoom),
			wantCalls: append(repoRemoval()[:len(repoRemoval())-2], "thread.delete t-r"),
		},
		{
			name:      "the repo row that cannot be removed",
			setup:     failingRepo("folder.remove repo:/r"),
			request:   repoRequest(repoKey, discard.ConsentDiscard),
			wantErr:   requireIs(errBoom),
			wantCalls: repoRemoval(),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
