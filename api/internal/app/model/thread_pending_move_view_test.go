package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
)

func TestThreadPendingMoveViewOf(t *testing.T) {
	tests := []struct {
		name   string
		source *ledgermove.Move
		want   *model.ThreadPendingMoveView
	}{
		{"no move", nil, nil},
		{
			"queued move",
			&ledgermove.Move{RequestID: "r1", To: "f1", ParentID: "t0", Label: "Docs", Phase: "queued"},
			&model.ThreadPendingMoveView{RequestID: "r1", Folder: "f1", Parent: "t0", Label: "Docs"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, model.ThreadPendingMoveViewOf(tc.source))
		})
	}
}
