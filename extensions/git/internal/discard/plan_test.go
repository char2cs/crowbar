package discard_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
)

func TestDiscardRefusesRowsThatCannotBeDiscarded(t *testing.T) {
	cases := []discardCase{
		{name: "a repository row", setup: nothing, request: request(repoKey), wantErr: requireType[discard.RefusedError]},
		{name: "a locked row", setup: nothing, request: request(lockedKey), wantErr: requireType[discard.RefusedError]},
		{name: "an unknown row", setup: nothing, request: request("wt:none"), wantErr: requireType[discard.NotFoundError]},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
