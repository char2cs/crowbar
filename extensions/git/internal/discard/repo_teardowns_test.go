package discard_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
)

func TestRemoveDoneRefusesRowsThatAreNotRepositories(t *testing.T) {
	tc := repoCase{
		name:    "a worktree row",
		setup:   nothing,
		request: repoRequest(aKey, discard.ConsentKeep),
		wantErr: requireType[discard.RefusedError],
	}
	tc.run(t)
}

func TestRemoveFailsOnAnUnreadableDefaultBranch(t *testing.T) {
	cases := []repoCase{
		{
			name:    "an unreadable default branch",
			setup:   failing("default-branch"),
			request: repoRequest(repoKey, discard.ConsentKeep),
			wantErr: requireIs(errBoom),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.runSpace)
	}
}
