package threadview_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
)

func TestThreadPendingMoveViewOf(t *testing.T) {
	tests := []struct {
		name   string
		source *move.Move
		want   *threadview.PendingMoveView
	}{
		{"no move", nil, nil},
		{
			"queued move",
			&move.Move{RequestID: "r1", To: "f1", ParentID: "t0", Label: "Docs", Phase: "queued"},
			&threadview.PendingMoveView{RequestID: "r1", Folder: "f1", Parent: "t0", Label: "Docs"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, threadview.PendingMoveViewOf(tc.source))
		})
	}
}
