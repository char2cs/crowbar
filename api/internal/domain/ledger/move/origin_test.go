package move_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
)

func TestMove_RemembersThePlaceItLeaves(t *testing.T) {
	from := &folder.Placement{Folder: "f1", ParentThread: "t0", Order: 2}

	assert.Equal(t, from, move.Move{To: "f2"}.Leaving(from).Origin())
	assert.Nil(t, move.Move{To: "f2"}.Leaving(nil).Origin())
}
