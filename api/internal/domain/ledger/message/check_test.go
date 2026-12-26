package message_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func TestCheck(t *testing.T) {
	cases := []struct {
		name   string
		kind   row.Kind
		turnID string
		body   any
		ok     bool
	}{
		{"a streamed chunk", row.KindAssistantText, "T1", message.AssistantText{MessageID: "m", Index: 0}, true},
		{"a complete text", row.KindAssistantText, "T1", message.AssistantText{MessageID: "m", Index: message.IndexComplete}, true},
		{"a chunk before the complete index", row.KindAssistantText, "T1", message.AssistantText{MessageID: "m", Index: -2}, false},
		{"a text without its message", row.KindAssistantText, "T1", message.AssistantText{}, false},
		{"a text without its turn", row.KindAssistantText, "", message.AssistantText{MessageID: "m"}, false},
		{"a reasoning with text", row.KindReasoning, "T1", message.Reasoning{Text: "hm"}, true},
		{"a reasoning without text", row.KindReasoning, "T1", message.Reasoning{}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry, err := row.NewRow(tc.kind, tc.turnID, "", tc.body)
			require.NoError(t, err)
			assert.Equal(t, tc.ok, message.Check(entry) == nil)
		})
	}
}
