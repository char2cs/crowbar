package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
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
		{"a user message", row.KindUserMessage, "T1", prompt.UserMessage{Text: "a"}, true},
		{"a user message without a turn", row.KindUserMessage, "", prompt.UserMessage{Text: "a"}, false},
		{"a settled prompt", row.KindPromptSettled, "", prompt.Settled{RequestID: "r1"}, true},
		{"a settled prompt that is not an object", row.KindPromptSettled, "", []int{1}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry, err := row.NewRow(tc.kind, tc.turnID, "", tc.body)
			require.NoError(t, err)
			assert.Equal(t, tc.ok, prompt.Check(entry) == nil)
		})
	}
}
