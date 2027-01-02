package family_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/relocation/family"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestHeading_WentAheadOnlyWhileItStandsWhereItWasSent(t *testing.T) {
	tests := map[string]struct {
		stands string
		to     string
		want   int
	}{
		"it stands there":              {"b", "b", 1},
		"it was put elsewhere since":   {"a", "b", 0},
		"its folder was deleted since": {"a", "deleted", 1},
		"it went out of all folders":   {"", "", 1},
		"it was put in a folder since": {"a", "", 0},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			layout := tree.Load("s1", []folder.Folder{{ID: "a", Space: "s1"}, {ID: "b", Space: "s1"}}, map[thread.ID]folder.Placement{
				"parent": {Folder: "a"},
				"child":  {Folder: tc.stands, ParentThread: "parent"},
			})
			landed := latest{"child": {Phase: ledgermove.Done, To: tc.to, With: "parent"}}
			leader := family.Heading{ID: "parent", Move: ledgermove.Move{To: tc.to}}

			sent, err := family.New(landed).Sent(t.Context(), layout, leader)

			require.NoError(t, err)
			assert.Len(t, sent, tc.want)
		})
	}
}
