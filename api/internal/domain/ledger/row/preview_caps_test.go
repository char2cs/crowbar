package row_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func TestPreviewCaps_GiveWorkAndMessagesTheirOwnRoom(t *testing.T) {
	caps := row.PreviewCaps{Detail: 1, Message: 2}

	for kind, want := range map[row.Kind]int64{
		row.KindToolCall:      1,
		row.KindReasoning:     1,
		row.KindAssistantText: 2,
		row.KindUserMessage:   2,
		row.KindTurnStarted:   0,
	} {
		assert.Equal(t, want, caps.Of(kind), string(kind))
	}
}
